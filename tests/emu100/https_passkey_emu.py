import base64
import hashlib
import http.client
import json
import os
import secrets
import socket
import ssl
import subprocess
import sys
import tempfile
import threading
import time
from datetime import datetime, timedelta, timezone
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent / "pylibs"))
from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives.asymmetric.utils import decode_dss_signature, encode_dss_signature
from cryptography.x509.oid import ExtendedKeyUsageOID, NameOID
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[2]
binary = Path(os.environ.get("HL_BINARY", ROOT / "build/homelabs-linux-amd64")).resolve()
HOST = "panel.home.arpa"
IP = "127.0.0.2"
passed = []


def check(name, condition, detail=""):
    if not condition:
        raise AssertionError(f"FAIL {name} {detail}")
    passed.append(name)
    print(f"PASS {name} {detail}".rstrip(), flush=True)


def b64u(data):
    return base64.urlsafe_b64encode(data).rstrip(b"=").decode()


def b64ud(text):
    return base64.urlsafe_b64decode(text + "=" * (-len(text) % 4))


def make_key():
    return ec.generate_private_key(ec.SECP256R1())


def cert(subject, issuer, pub, sign_key, serial, sans, ca=False, path_len=None,
         not_before=None, not_after=None, eku=None):
    now = datetime.now(timezone.utc)
    builder = (x509.CertificateBuilder()
               .subject_name(x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, subject)]))
               .issuer_name(x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, issuer)]))
               .public_key(pub).serial_number(serial)
               .not_valid_before(not_before or now - timedelta(hours=1))
               .not_valid_after(not_after or now + timedelta(days=30))
               .add_extension(x509.BasicConstraints(ca=ca, path_length=path_len), True)
               .add_extension(x509.SubjectKeyIdentifier.from_public_key(pub), False)
               .add_extension(x509.AuthorityKeyIdentifier.from_issuer_public_key(sign_key.public_key()), False))
    if sans:
        builder = builder.add_extension(x509.SubjectAlternativeName(sans), False)
    if eku:
        builder = builder.add_extension(x509.ExtendedKeyUsage(eku), False)
    return builder.sign(sign_key, hashes.SHA256())


def pem_cert(c):
    return c.public_bytes(serialization.Encoding.PEM)


def pem_key(k):
    return k.private_bytes(serialization.Encoding.PEM,
                           serialization.PrivateFormat.PKCS8, serialization.NoEncryption())


def free_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


class Panel:
    def __init__(self, tmp, state, port, bind, hostname, cert_file, key_file):
        args = [str(binary), "-state", str(state), "-port", str(port), "-listen-ip", bind]
        if hostname:
            args += ["-hostname", hostname]
        if cert_file:
            args += ["-tls-cert", str(cert_file), "-tls-key", str(key_file)]
        self.log = open(Path(tmp) / f"panel-{port}-{time.time_ns()}.log", "wb")
        self.proc = subprocess.Popen(args, stdout=self.log, stderr=subprocess.STDOUT)
        self.port = port

    def wait_exit(self, timeout=10):
        try:
            return self.proc.wait(timeout=timeout)
        except subprocess.TimeoutExpired:
            return None

    def stop(self):
        if self.proc.poll() is None:
            self.proc.terminate()
            self.proc.wait(timeout=10)
        self.log.close()


def request(port, method, path, body=None, headers=None, host=None, ip=IP, cafile=None, cookie=None):
    ctx = ssl.create_default_context(cafile=str(cafile)) if cafile else None
    if cafile:
        conn = http.client.HTTPSConnection(ip, port, timeout=10, context=ctx)
        conn._http_vsn = 11
        sock = socket.create_connection((ip, port), timeout=10)
        conn.sock = ctx.wrap_socket(sock, server_hostname=(host or HOST).split(":")[0])
    else:
        conn = http.client.HTTPConnection(ip, port, timeout=10)
    send_headers = {"Host": host or f"{HOST}:{port}"}
    if cafile:
        send_headers["Origin"] = f"https://{send_headers['Host']}"
    else:
        send_headers["Origin"] = f"http://{send_headers['Host']}"
    if body is not None:
        send_headers["Content-Type"] = "application/json"
    if cookie:
        send_headers["Cookie"] = cookie
    send_headers.update(headers or {})
    payload = json.dumps(body).encode() if body is not None else None
    conn.request(method, path, payload, send_headers)
    resp = conn.getresponse()
    data = resp.read()
    result = (resp.status, dict(resp.getheaders()), data)
    conn.close()
    return result


def curl(args):
    return subprocess.run(["curl", "-sS", "--noproxy", "*", "-o", "/dev/null", "-w", "%{http_code}", "--max-time", "10", *args],
                          capture_output=True, text=True)


def served_serial(port):
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    ctx.check_hostname = False
    ctx.verify_mode = ssl.CERT_NONE
    with socket.create_connection((IP, port), timeout=10) as sock:
        with ctx.wrap_socket(sock, server_hostname=HOST) as wrapped:
            der = wrapped.getpeercert(binary_form=True)
    return format(x509.load_der_x509_certificate(der).serial_number, "x")


def cbor(value):
    if isinstance(value, int):
        major, arg = (0, value) if value >= 0 else (1, -1 - value)
    elif isinstance(value, bytes):
        return cbor_head(2, len(value)) + value
    elif isinstance(value, str):
        raw = value.encode()
        return cbor_head(3, len(raw)) + raw
    elif isinstance(value, dict):
        return cbor_head(5, len(value)) + b"".join(cbor(k) + cbor(v) for k, v in value.items())
    else:
        raise TypeError(value)
    return cbor_head(major, arg)


def cbor_head(major, arg):
    if arg < 24:
        return bytes([(major << 5) | arg])
    if arg < 256:
        return bytes([(major << 5) | 24, arg])
    return bytes([(major << 5) | 25]) + arg.to_bytes(2, "big")


def assertion(key, cred_id, challenge, origin, rp_id, counter, flags=0x05):
    client = json.dumps({"type": "webauthn.get", "challenge": challenge, "origin": origin,
                         "crossOrigin": False}, separators=(",", ":")).encode()
    auth = hashlib.sha256(rp_id.encode()).digest() + bytes([flags]) + counter.to_bytes(4, "big")
    signature = key.sign(auth + hashlib.sha256(client).digest(), ec.ECDSA(hashes.SHA256()))
    return {"id": b64u(cred_id), "rawId": b64u(cred_id), "type": "public-key",
            "response": {"clientDataJSON": b64u(client), "authenticatorData": b64u(auth),
                         "signature": b64u(signature), "userHandle": None},
            "clientExtensionResults": {}, "authenticatorAttachment": "platform"}


def attestation(key, cred_id, challenge, origin, rp_id, flags=0x45):
    client = json.dumps({"type": "webauthn.create", "challenge": challenge, "origin": origin,
                         "crossOrigin": False}, separators=(",", ":")).encode()
    numbers = key.public_key().public_numbers()
    cose = cbor({1: 2, 3: -7, -1: 1, -2: numbers.x.to_bytes(32, "big"),
                 -3: numbers.y.to_bytes(32, "big")})
    auth = (hashlib.sha256(rp_id.encode()).digest() + bytes([flags]) + (1).to_bytes(4, "big")
            + bytes(16) + len(cred_id).to_bytes(2, "big") + cred_id + cose)
    obj = cbor({"fmt": "none", "attStmt": {}, "authData": auth})
    return {"id": b64u(cred_id), "rawId": b64u(cred_id), "type": "public-key",
            "response": {"clientDataJSON": b64u(client), "attestationObject": b64u(obj),
                         "transports": ["internal"]},
            "clientExtensionResults": {}, "authenticatorAttachment": "platform"}


def begin_login(port, cafile):
    status, _, data = request(port, "POST", "/_core/login", {}, {"X-Passkey": "begin"}, cafile=cafile)
    assert status == 200, (status, data)
    info = json.loads(data)
    return info["id"], info["options"]["publicKey"]["challenge"]


def finish_login(port, cafile, challenge_id, payload, origin_host=None):
    headers = {"X-Passkey": challenge_id}
    if origin_host:
        headers["Origin"] = origin_host
    return request(port, "POST", "/_core/login", payload, headers, cafile=cafile)


def main():
    tmp = Path(tempfile.mkdtemp(prefix="hl100c-"))
    state = tmp / "state"
    password = secrets.token_urlsafe()
    sans = [x509.DNSName(HOST), x509.IPAddress(socket.inet_aton(IP) and __import__("ipaddress").ip_address(IP))]
    root_key, inter_key = make_key(), make_key()
    root = cert("Home Labs Uji Root", "Home Labs Uji Root", root_key.public_key(), root_key,
                0x1001, [], ca=True, path_len=1)
    inter = cert("Home Labs Uji Menengah", "Home Labs Uji Root", inter_key.public_key(), root_key,
                 0x1002, [], ca=True, path_len=0)
    leaf1_key, leaf2_key = make_key(), make_key()
    leaf1 = cert(HOST, "Home Labs Uji Menengah", leaf1_key.public_key(), inter_key, 0x2001, sans,
                 eku=[ExtendedKeyUsageOID.SERVER_AUTH])
    leaf2 = cert(HOST, "Home Labs Uji Menengah", leaf2_key.public_key(), inter_key, 0x2002, sans,
                 eku=[ExtendedKeyUsageOID.SERVER_AUTH])
    wrong_key = make_key()
    wrong_ca = cert("CA Lain", "CA Lain", wrong_key.public_key(), wrong_key, 0x3001, [], ca=True, path_len=0)
    wrong_leaf_key = make_key()
    wrong_leaf = cert(HOST, "CA Lain", wrong_leaf_key.public_key(), wrong_key, 0x3002, sans,
                      eku=[ExtendedKeyUsageOID.SERVER_AUTH])
    now = datetime.now(timezone.utc)
    expired_key, notyet_key, otherhost_key = make_key(), make_key(), make_key()
    expired = cert(HOST, "Home Labs Uji Menengah", expired_key.public_key(), inter_key, 0x2003, sans,
                   not_before=now - timedelta(days=10), not_after=now - timedelta(days=1),
                   eku=[ExtendedKeyUsageOID.SERVER_AUTH])
    notyet = cert(HOST, "Home Labs Uji Menengah", notyet_key.public_key(), inter_key, 0x2004, sans,
                  not_before=now + timedelta(days=1), not_after=now + timedelta(days=10),
                  eku=[ExtendedKeyUsageOID.SERVER_AUTH])
    otherhost = cert("lain.home.arpa", "Home Labs Uji Menengah", otherhost_key.public_key(), inter_key,
                     0x2005, [x509.DNSName("lain.home.arpa")], eku=[ExtendedKeyUsageOID.SERVER_AUTH])
    root2_key = make_key()
    root2 = cert("Home Labs Uji Root 2", "Home Labs Uji Root 2", root2_key.public_key(), root2_key,
                 0x4001, [], ca=True, path_len=0)
    leaf3_key = make_key()
    leaf3 = cert(HOST, "Home Labs Uji Root 2", leaf3_key.public_key(), root2_key, 0x4002, sans,
                 eku=[ExtendedKeyUsageOID.SERVER_AUTH])
    clientauth_key = make_key()
    clientauth = cert(HOST, "Home Labs Uji Menengah", clientauth_key.public_key(), inter_key, 0x2007,
                      sans, eku=[ExtendedKeyUsageOID.CLIENT_AUTH])
    exp_inter_key = make_key()
    exp_inter = cert("Menengah Kedaluwarsa", "Home Labs Uji Root", exp_inter_key.public_key(), root_key,
                     0x1003, [], ca=True, path_len=0,
                     not_before=now - timedelta(days=10), not_after=now - timedelta(days=1))
    exp_chain_key = make_key()
    exp_chain_leaf = cert(HOST, "Menengah Kedaluwarsa", exp_chain_key.public_key(), exp_inter_key,
                          0x2008, sans, eku=[ExtendedKeyUsageOID.SERVER_AUTH])
    ip_key = make_key()
    ip_leaf = cert("127.0.0.1", "Home Labs Uji Menengah", ip_key.public_key(), inter_key, 0x2006,
                   [x509.IPAddress(__import__("ipaddress").ip_address("127.0.0.1"))],
                   eku=[ExtendedKeyUsageOID.SERVER_AUTH])

    files = {}
    for name, data in {
        "root.pem": pem_cert(root), "root2.pem": pem_cert(root2),
        "chain1.pem": pem_cert(leaf1) + pem_cert(inter), "key1.pem": pem_key(leaf1_key),
        "chain2.pem": pem_cert(leaf2) + pem_cert(inter), "key2.pem": pem_key(leaf2_key),
        "wrong.pem": pem_cert(wrong_leaf), "wrong-key.pem": pem_key(wrong_leaf_key),
        "expired.pem": pem_cert(expired) + pem_cert(inter), "expired-key.pem": pem_key(expired_key),
        "notyet.pem": pem_cert(notyet) + pem_cert(inter), "notyet-key.pem": pem_key(notyet_key),
        "otherhost.pem": pem_cert(otherhost) + pem_cert(inter), "otherhost-key.pem": pem_key(otherhost_key),
        "chain3.pem": pem_cert(leaf3), "key3.pem": pem_key(leaf3_key),
        "ip.pem": pem_cert(ip_leaf) + pem_cert(inter), "ip-key.pem": pem_key(ip_key),
        "clientauth.pem": pem_cert(clientauth) + pem_cert(inter),
        "clientauth-key.pem": pem_key(clientauth_key),
        "expchain.pem": pem_cert(exp_chain_leaf) + pem_cert(exp_inter),
        "expchain-key.pem": pem_key(exp_chain_key),
        "broken.pem": pem_cert(leaf1) + pem_cert(wrong_ca), "broken-key.pem": pem_key(leaf1_key),
    }.items():
        files[name] = tmp / name
        files[name].write_bytes(data)
    check("san-ip-hostname", [str(v.value) for v in leaf1.extensions.get_extension_for_class(
        x509.SubjectAlternativeName).value] == [HOST, IP])

    subprocess.run([str(binary), "-state", str(state), "-init"], check=True, capture_output=True)
    local_port = free_port()
    panel = Panel(tmp, state, local_port, "127.0.0.1", "", None, None)
    try:
        for _ in range(50):
            try:
                status, _, _ = request(local_port, "GET", "/welcome", ip="127.0.0.1",
                                       host=f"127.0.0.1:{local_port}")
                break
            except OSError:
                time.sleep(0.2)
        status, _, _ = request(local_port, "POST", "/_core/setup",
                               {"Username": "tester", "Password": password},
                               ip="127.0.0.1", host=f"127.0.0.1:{local_port}")
        check("setup-lokal", status == 303, str(status))
    finally:
        panel.stop()

    port = free_port()
    origin = f"https://{HOST}:{port}"
    resolve = ["--resolve", f"{HOST}:{port}:{IP}"]
    panel = Panel(tmp, state, port, IP, HOST, files["chain1.pem"], files["key1.pem"])
    browser = None
    try:
        deadline = time.time() + 15
        while True:
            result = curl(["--cacert", str(files["root.pem"]), *resolve, f"{origin}/login"])
            if result.stdout == "200":
                break
            if time.time() > deadline or panel.proc.poll() is not None:
                raise AssertionError(f"panel HTTPS tidak siap {result.stdout} {result.stderr}")
            time.sleep(0.2)
        check("https-ca-rantai-hostname", True)
        result = curl([*resolve, f"{origin}/login"])
        check("https-tanpa-ca-ditolak", result.returncode != 0, result.stderr.strip()[-80:])
        result = curl(["--cacert", str(files["root2.pem"]), *resolve, f"{origin}/login"])
        check("https-ca-salah-ditolak", result.returncode != 0)
        result = curl(["--cacert", str(files["root.pem"]), f"https://{IP}:{port}/login"])
        check("https-san-ip-tls-ok-host-dipin", result.stdout == "403", result.stdout)
        result = curl(["--cacert", str(files["root.pem"]), "--tls-max", "1.1", *resolve, f"{origin}/login"])
        check("tls11-ditolak", result.returncode != 0)
        check("serial-leaf1", served_serial(port) == format(leaf1.serial_number, "x"))

        home = tmp / "home"
        nss = home / ".pki" / "nssdb"
        nss.mkdir(parents=True)
        subprocess.run(["certutil", "-d", f"sql:{nss}", "-N", "--empty-password"], check=True,
                       capture_output=True)
        subprocess.run(["certutil", "-d", f"sql:{nss}", "-A", "-t", "C,,", "-n", "uji-root",
                        "-i", str(files["root.pem"])], check=True, capture_output=True)
        chromium = os.getenv("CHROMIUM") or str(
            Path.home() / ".cache/ms-playwright/chromium-1148/chrome-linux/chrome")
        with sync_playwright() as engine:
            browser = engine.chromium.launch(
                executable_path=chromium,
                args=["--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu", "--no-proxy-server",
                      f"--host-resolver-rules=MAP {HOST} {IP}"],
                env={**os.environ, "HOME": str(home)})
            page = browser.new_page(viewport={"width": 390, "height": 844})
            errors = []
            page.on("pageerror", lambda error: errors.append(str(error)))
            page.set_default_timeout(10000)
            page.goto(origin + "/login")
            check("chromium-verifikasi-ca-nss", page.locator("#user").is_visible())
            page.fill("#user", "tester")
            page.fill("#pass", password)
            page.click("#submit")
            page.wait_for_url(origin + "/")
            page.locator("#ramLoad").filter(has_text="/").wait_for()
            check("login-sandi-https-cookie-secure",
                  any(c["name"] == "hl_session" and c["secure"] for c in page.context.cookies()))
            dev = page.context.new_cdp_session(page)
            dev.send("WebAuthn.enable")
            auth = dev.send("WebAuthn.addVirtualAuthenticator", {"options": {
                "protocol": "ctap2", "transport": "internal", "hasResidentKey": True,
                "hasUserVerification": True, "isUserVerified": True,
                "automaticPresenceSimulation": True}})
            page.click('[data-s="pengaturan"]')
            page.locator("#launch .pref").filter(has_text="Keamanan").click()
            page.get_by_placeholder("Kata sandi saat ini").fill(password)
            page.get_by_role("button", name="Tambah passkey").click()
            page.locator('button:has-text("Hapus Passkey")').wait_for()
            check("passkey-registrasi-cdp-hostname-https", True)
            creds = dev.send("WebAuthn.getCredentials",
                             {"authenticatorId": auth["authenticatorId"]})["credentials"]
            check("kredensial-virtual-ada", len(creds) == 1 and bool(creds[0].get("privateKey")))
            cred_id = b64ud(creds[0]["credentialId"])
            cred_key = serialization.load_der_private_key(base64.b64decode(creds[0]["privateKey"]), None)
            page.click('#launch button[aria-label="Kembali"]')
            page.click('#launch button[aria-label="Kembali"]')
            page.click("#bb")
            page.click("#logout")
            page.wait_for_url(origin + "/login")
            page.get_by_role("button", name="Masuk dengan passkey").click()
            page.wait_for_url(origin + "/")
            page.locator("#ramLoad").wait_for()
            check("passkey-login-cdp", not errors, str(errors))

            counter = [1000]

            def attempt(origin_value, rp_id, challenge_value=None):
                challenge_id, challenge = begin_login(port, files["root.pem"])
                counter[0] += 1
                payload = assertion(cred_key, cred_id, challenge_value or challenge,
                                    origin_value, rp_id, counter[0])
                return finish_login(port, files["root.pem"], challenge_id, payload)[0]

            check("assertion-perangkat-lunak-sah", attempt(origin, HOST) == 204)
            challenge_id, challenge = begin_login(port, files["root.pem"])
            status, _, _ = finish_login(port, files["root.pem"], challenge_id, assertion(
                cred_key, cred_id, challenge, origin, HOST, counter[0]))
            check("assertion-counter-replay-ditolak", status == 401, str(status))
            check("assertion-origin-salah-ditolak",
                  attempt(f"https://lain.home.arpa:{port}", HOST) == 401)
            check("assertion-rp-salah-ditolak", attempt(origin, "lain.home.arpa") == 401)
            check("assertion-challenge-salah-ditolak",
                  attempt(origin, HOST, b64u(secrets.token_bytes(32))) == 401)
            status, _, _ = request(port, "POST", "/_core/login", {},
                                   {"X-Passkey": "begin", "Origin": "https://lain.home.arpa"},
                                   cafile=files["root.pem"])
            check("header-origin-salah-403", status == 403, str(status))

            status, headers, _ = request(port, "POST", "/_core/login",
                                         {"Username": "tester", "Password": password},
                                         cafile=files["root.pem"])
            cookie = headers["Set-Cookie"].split(";")[0]
            status, _, _ = request(port, "POST", "/_core/security/reauthenticate",
                                   {"CurrentPassword": password}, cafile=files["root.pem"], cookie=cookie)
            check("reauth-untuk-registrasi-lunak", status == 200, str(status))
            soft_key, soft_id = make_key(), secrets.token_bytes(32)
            for label, origin_value, rp_id, want in [
                    ("registrasi-origin-salah-ditolak", f"https://lain.home.arpa:{port}", HOST, 422),
                    ("registrasi-rp-salah-ditolak", origin, "lain.home.arpa", 422),
                    ("registrasi-perangkat-lunak-sah", origin, HOST, 200)]:
                status, _, data = request(port, "POST", "/_core/security/passkeys/registrations", {},
                                          cafile=files["root.pem"], cookie=cookie)
                info = json.loads(data)
                challenge = info["options"]["publicKey"]["challenge"]
                status, _, data = request(
                    port, "POST", f"/_core/security/passkeys/registrations/{info['id']}/verify",
                    attestation(soft_key, soft_id, challenge, origin_value, rp_id),
                    cafile=files["root.pem"], cookie=cookie)
                check(label, status == want, f"{status} {data[:120]}")
            challenge_id, challenge = begin_login(port, files["root.pem"])
            status, headers, _ = finish_login(
                port, files["root.pem"], challenge_id,
                assertion(soft_key, soft_id, challenge, origin, HOST, 7))
            check("login-passkey-perangkat-lunak", status == 204
                  and "Secure" in headers.get("Set-Cookie", ""), str(status))
            challenge_id, challenge = begin_login(port, files["root.pem"])
            status, _, _ = finish_login(port, files["root.pem"], challenge_id, assertion(
                soft_key, soft_id, challenge, origin, HOST, 20, flags=0x01))
            check("assertion-tanpa-uv-ditolak", status == 401, str(status))
            challenge_id, challenge = begin_login(port, files["root.pem"])
            status, _, _ = finish_login(port, files["root.pem"], challenge_id, assertion(
                make_key(), secrets.token_bytes(32), challenge, origin, HOST, 1))
            check("assertion-kredensial-asing-ditolak", status == 401, str(status))
            challenge_id, challenge = begin_login(port, files["root.pem"])
            payload = assertion(soft_key, soft_id, challenge, origin, HOST, 21)
            first = finish_login(port, files["root.pem"], challenge_id, payload)[0]
            second = finish_login(port, files["root.pem"], challenge_id, payload)[0]
            check("challenge-sekali-pakai", (first, second) == (204, 403), f"{first} {second}")
            status, headers, _ = request(port, "POST", "/_core/login",
                                         {"Username": "tester", "Password": password},
                                         cafile=files["root.pem"])
            fresh_cookie = headers["Set-Cookie"].split(";")[0]
            status, _, _ = request(port, "POST", "/_core/security/passkeys/registrations", {},
                                   cafile=files["root.pem"], cookie=fresh_cookie)
            check("registrasi-tanpa-proof-ditolak", status == 403, str(status))
            request(port, "POST", "/_core/security/reauthenticate", {"CurrentPassword": password},
                    cafile=files["root.pem"], cookie=fresh_cookie)
            status, _, data = request(port, "POST", "/_core/security/passkeys/registrations", {},
                                      cafile=files["root.pem"], cookie=fresh_cookie)
            info = json.loads(data)
            status, _, _ = request(
                port, "POST", f"/_core/security/passkeys/registrations/{info['id']}/verify",
                attestation(soft_key, soft_id, info["options"]["publicKey"]["challenge"], origin, HOST),
                cafile=files["root.pem"], cookie=fresh_cookie)
            check("registrasi-duplikat-409", status == 409, str(status))
            sync_key, sync_id = make_key(), secrets.token_bytes(32)
            status, _, data = request(port, "POST", "/_core/security/passkeys/registrations", {},
                                      cafile=files["root.pem"], cookie=fresh_cookie)
            info = json.loads(data)
            status, _, data = request(
                port, "POST", f"/_core/security/passkeys/registrations/{info['id']}/verify",
                attestation(sync_key, sync_id, info["options"]["publicKey"]["challenge"],
                            origin, HOST, flags=0x5D),
                cafile=files["root.pem"], cookie=fresh_cookie)
            check("registrasi-sinkron-be-bs", status == 200, f"{status} {data[:100]}")
            challenge_id, challenge = begin_login(port, files["root.pem"])
            status, _, _ = finish_login(port, files["root.pem"], challenge_id, assertion(
                sync_key, sync_id, challenge, origin, HOST, 2, flags=0x1D))
            check("login-sinkron-be-bs", status == 204, str(status))

            files["chain1.pem"].write_bytes(pem_cert(leaf2) + pem_cert(inter))
            files["key1.pem"].write_bytes(pem_key(leaf2_key))
            check("rotasi-tanpa-restart-belum-berlaku",
                  served_serial(port) == format(leaf1.serial_number, "x"))
            panel.stop()
            panel = Panel(tmp, state, port, IP, HOST, files["chain1.pem"], files["key1.pem"])
            deadline = time.time() + 15
            while curl(["--cacert", str(files["root.pem"]), *resolve, f"{origin}/login"]).stdout != "200":
                if time.time() > deadline:
                    raise AssertionError("panel rotasi tidak siap")
                time.sleep(0.2)
            check("rotasi-sertifikat-restart", served_serial(port) == format(leaf2.serial_number, "x"))
            page.goto(origin + "/login")
            check("halaman-login-sesudah-rotasi", page.locator("#user").is_visible())
            challenge_id, challenge = begin_login(port, files["root.pem"])
            status, _, _ = finish_login(port, files["root.pem"], challenge_id, assertion(
                soft_key, soft_id, challenge, origin, HOST, 30))
            check("passkey-tetap-sesudah-rotasi", status == 204, str(status))

            panel.stop()
            panel = Panel(tmp, state, port, IP, HOST, files["wrong.pem"], files["wrong-key.pem"])
            time.sleep(1)
            result = curl(["--cacert", str(files["root.pem"]), *resolve, f"{origin}/login"])
            check("panel-ca-salah-klien-menolak", result.returncode != 0)
            try:
                page.goto(origin + "/login", timeout=8000)
                chromium_error = ""
            except Exception as error:
                chromium_error = str(error)
            check("chromium-ca-salah-ditolak", "ERR_CERT" in chromium_error, chromium_error[:160])
            panel.stop()
            panel = Panel(tmp, state, port, IP, HOST, files["chain3.pem"], files["key3.pem"])
            time.sleep(1)
            check("rotasi-ca-lama-menolak",
                  curl(["--cacert", str(files["root.pem"]), *resolve, f"{origin}/login"]).returncode != 0)
            check("rotasi-ca-baru-menerima",
                  curl(["--cacert", str(files["root2.pem"]), *resolve, f"{origin}/login"]).stdout == "200")
            try:
                page.goto(origin + "/login", timeout=8000)
                chromium_error = ""
            except Exception as error:
                chromium_error = str(error)
            check("chromium-belum-percaya-ca-baru", "ERR_CERT" in chromium_error)
            subprocess.run(["certutil", "-d", f"sql:{nss}", "-A", "-t", "C,,", "-n", "uji-root-2",
                            "-i", str(files["root2.pem"])], check=True, capture_output=True)
            browser.close()
            browser = engine.chromium.launch(
                executable_path=chromium,
                args=["--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu", "--no-proxy-server",
                      f"--host-resolver-rules=MAP {HOST} {IP}"],
                env={**os.environ, "HOME": str(home)})
            page = browser.new_page(viewport={"width": 390, "height": 844})
            page.set_default_timeout(10000)
            page.goto(origin + "/login")
            check("chromium-percaya-ca-baru", page.locator("#user").is_visible())
            browser.close()
            browser = None
    finally:
        panel.stop()

    for label, cert_name, key_name in [("kedaluwarsa", "expired.pem", "expired-key.pem"),
                                       ("belum-berlaku", "notyet.pem", "notyet-key.pem"),
                                       ("hostname-salah", "otherhost.pem", "otherhost-key.pem"),
                                       ("eku-bukan-server", "clientauth.pem", "clientauth-key.pem"),
                                       ("rantai-kedaluwarsa", "expchain.pem", "expchain-key.pem"),
                                       ("rantai-putus", "broken.pem", "broken-key.pem")]:
        bad = Panel(tmp, state, port, IP, HOST, files[cert_name], files[key_name])
        code = bad.wait_exit()
        bad.stop()
        check(f"panel-menolak-sertifikat-{label}", code not in (None, 0), str(code))

    for label, cert_name, key_name in [("kedaluwarsa", "expired.pem", "expired-key.pem"),
                                       ("hostname-salah", "otherhost.pem", "otherhost-key.pem")]:
        ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
        ctx.load_cert_chain(files[cert_name], files[key_name])
        raw_port = free_port()
        listener = socket.socket()
        listener.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        listener.bind((IP, raw_port))
        listener.listen(5)
        stop = threading.Event()

        def serve():
            listener.settimeout(0.5)
            while not stop.is_set():
                try:
                    conn, _ = listener.accept()
                except OSError:
                    continue
                try:
                    wrapped = ctx.wrap_socket(conn, server_side=True)
                    wrapped.recv(4096)
                    wrapped.sendall(b"HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok")
                    wrapped.close()
                except (ssl.SSLError, OSError):
                    conn.close()

        thread = threading.Thread(target=serve, daemon=True)
        thread.start()
        try:
            result = curl(["--cacert", str(files["root.pem"]), "--resolve",
                           f"{HOST}:{raw_port}:{IP}", f"https://{HOST}:{raw_port}/"])
            check(f"klien-menolak-sertifikat-{label}", result.returncode != 0,
                  result.stderr.strip()[-80:])
        finally:
            stop.set()
            listener.close()
            thread.join(timeout=3)

    ip_port = free_port()
    panel = Panel(tmp, state, ip_port, "127.0.0.1", "", files["ip.pem"], files["ip-key.pem"])
    try:
        deadline = time.time() + 15
        while True:
            try:
                status, headers, _ = request(ip_port, "POST", "/_core/login",
                                             {"Username": "tester", "Password": password},
                                             ip="127.0.0.1", host=f"127.0.0.1:{ip_port}",
                                             cafile=files["root.pem"])
                break
            except OSError:
                if time.time() > deadline:
                    raise
                time.sleep(0.2)
        check("https-ip-san-login-sandi", status == 204, str(status))
        cookie = headers["Set-Cookie"].split(";")[0]
        request(ip_port, "POST", "/_core/security/reauthenticate", {"CurrentPassword": password},
                ip="127.0.0.1", host=f"127.0.0.1:{ip_port}", cafile=files["root.pem"], cookie=cookie)
        status, _, data = request(ip_port, "POST", "/_core/security/passkeys/registrations", {},
                                  ip="127.0.0.1", host=f"127.0.0.1:{ip_port}",
                                  cafile=files["root.pem"], cookie=cookie)
        check("passkey-ip-ditolak-422", status == 422, f"{status} {data[:100]}")
        status, _, _ = request(ip_port, "POST", "/_core/login", {}, {"X-Passkey": "begin"},
                               ip="127.0.0.1", host=f"127.0.0.1:{ip_port}", cafile=files["root.pem"])
        check("passkey-login-ip-ditolak-422", status == 422, str(status))
    finally:
        panel.stop()

    print(f"TOTAL {len(passed)} PASS")
    print("OK HTTPS LAN + PASSKEY EMULASI")


if __name__ == "__main__":
    main()
