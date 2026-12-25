import os
import secrets
import socket
import subprocess
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright

binary = Path(os.environ.get("HL_BINARY", "build/homelabs-linux-amd64")).resolve()
with tempfile.TemporaryDirectory() as tmp, sync_playwright() as engine:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    url = f"https://localhost:{port}"
    args = [binary, "-state", Path(tmp) / "state", "-port", str(port)]
    subprocess.run([*args, "-init"], check=True)
    cert,key=Path(tmp)/"cert.pem",Path(tmp)/"key.pem"
    subprocess.run(["openssl","req","-x509","-newkey","rsa:2048","-nodes","-days","1","-subj","/CN=localhost","-addext","subjectAltName=DNS:localhost","-keyout",key,"-out",cert],check=True,stderr=subprocess.DEVNULL)
    server = subprocess.Popen([*args,"-hostname","localhost","-tls-cert",cert,"-tls-key",key])
    try:
        browser = engine.chromium.launch(executable_path=os.getenv("CHROMIUM"))
        page = browser.new_page(ignore_https_errors=True,viewport={"width": 390, "height": 844})
        errors = []
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.set_default_timeout(7000)
        page.goto(url)
        page.click("#start")
        password = secrets.token_urlsafe()
        for setup in (True, False):
            page.fill("#user", "tester")
            page.fill("#pass", password)
            if setup:
                page.fill("#confirm", password)
            page.click("#submit")
            page.wait_for_url(url + ("/login" if setup else "/"))
            if setup:
                page.wait_for_selector("#success")
                assert page.request.get(url + "/_core/session").status == 401
        page.locator("#ramLoad").filter(has_text="/").wait_for()
        assert any(c["name"]=="hl_session" and c["secure"] for c in page.context.cookies())
        assert page.request.patch(url+"/_core/settings",data={"zone":"UTC"},headers={"Origin":"http://localhost:"+str(port)}).status==403
        page.click('[data-s="pengaturan"]')
        page.wait_for_selector("#list .profile")
        page.locator("#list .pref").filter(has_text="Tampilan").click()
        page.locator(".pick40 summary").click()
        page.get_by_role("button",name="Fahrenheit").click()
        page.locator("#launch button.primary").click()
        page.wait_for_selector("#list .profile")
        page.locator("#list .pref").filter(has_text="Tanggal & waktu").click()
        page.locator(".pick40 summary").first.click()
        page.get_by_role("button",name="Asia/Jayapura").click()
        page.locator("#launch button.primary").click()
        page.wait_for_selector("#list .profile")
        page.locator("#list .pref").filter(has_text="Notifikasi").click()
        page.locator("#launch input[role=switch]").first.click()
        page.locator("#launch button.primary").click()
        page.wait_for_selector("#list .profile")
        page.locator("#list .profile").click()
        page.locator("#launch input").fill("Operator")
        page.locator("#launch button.primary").click()
        page.wait_for_selector("#list .profile")
        page.reload()
        page.wait_for_selector("#ramLoad")
        x=page.request.get(url+"/_core/settings").json()["preferences"]
        assert x["unit"]=="Fahrenheit" and x["zone"]=="Asia/Jayapura" and not x["alerts"]["backup"],x
        assert page.request.get(url+"/_core/me").json()["displayName"]=="Operator"
        dev=page.context.new_cdp_session(page)
        dev.send("WebAuthn.enable")
        dev.send("WebAuthn.addVirtualAuthenticator",{"options":{"protocol":"ctap2","transport":"internal","hasResidentKey":True,"hasUserVerification":True,"isUserVerified":True,"automaticPresenceSimulation":True}})
        page.click('[data-s="pengaturan"]')
        page.locator("#launch .pref").filter(has_text="Keamanan").click()
        page.get_by_placeholder("Kata sandi saat ini").fill(password)
        page.get_by_role("button",name="Tambah passkey").click()
        key_button=page.locator('button:has-text("Hapus Passkey")')
        key_button.wait_for()
        page.get_by_placeholder("Kata sandi saat ini").fill(password)
        key_button.click()
        page.locator("#launch dialog[open]").wait_for()
        page.keyboard.press("Escape")
        page.locator("#launch dialog").wait_for(state="hidden")
        assert key_button.is_visible()
        page.click('#launch button[aria-label="Kembali"]')
        page.click('#launch button[aria-label="Kembali"]')
        page.click("#bb")
        page.click("#logout")
        page.wait_for_url(url+"/login")
        page.get_by_role("button",name="Masuk dengan passkey").click()
        page.wait_for_url(url+"/")
        page.wait_for_selector("#ramLoad")
        assert any(c["name"]=="hl_session" and c["secure"] for c in page.context.cookies())
        page.click('[data-s="pengaturan"]')
        page.locator("#launch .pref").filter(has_text="Keamanan").click()
        key_button.wait_for()
        page.get_by_placeholder("Kata sandi saat ini").fill(password)
        key_button.click()
        with page.expect_response(lambda r: r.request.method=="DELETE" and "/_core/security/passkeys/" in r.url) as deleted:
            page.locator("#launch dialog[open] button[type=submit]").click()
        assert deleted.value.ok
        key_button.wait_for(state="detached")
        assert not page.request.get(url+"/_core/security/passkeys").json()
        assert not errors,errors
        print("PASSKEY OK")
    except Exception:
        print(page.locator("body").inner_text()[-450:])
        raise
    finally:
        server.terminate()
        server.wait()
