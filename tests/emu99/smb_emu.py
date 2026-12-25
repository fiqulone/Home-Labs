#!/usr/bin/env python3
import hashlib, io, json, os, signal, subprocess, sys, time

WORK = os.path.dirname(os.path.abspath(__file__))
SHARE = WORK + "/smb-share"
PORT = 14455
results = []
def report(name, ok, detail=""):
    results.append((name, ok, detail))
    print(("PASS " if ok else "FAIL ") + name + (" " + detail if detail else ""), flush=True)

def server_main(password):
    sys.path.insert(0, WORK + "/pylibs")
    from impacket import smbserver
    from impacket.ntlm import compute_nthash
    os.makedirs(SHARE, exist_ok=True)
    srv = smbserver.SimpleSMBServer("127.0.0.1", PORT)
    srv.addShare("backup", SHARE, "hl99 backup")
    srv.setSMB2Support(True)
    srv.addCredential("hl99", 1000, "", compute_nthash(password).hex())
    srv.setLogFile(WORK + "/smb-server.log")
    print("SMB READY", flush=True)
    srv.start()

def start_server(password):
    p = subprocess.Popen([sys.executable, os.path.abspath(__file__), "server", password],
                         stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, bufsize=1,
                         env={**os.environ, "PYTHONPATH": WORK + "/pylibs"})
    for _ in range(50):
        line = p.stdout.readline()
        if "SMB READY" in line:
            break
        if p.poll() is not None:
            raise RuntimeError("smb server died: " + line)
    time.sleep(0.5)
    return p

def connect(password):
    sys.path.insert(0, WORK + "/pylibs")
    from impacket.smbconnection import SMBConnection
    c = SMBConnection("127.0.0.1", "127.0.0.1", sess_port=PORT, timeout=10)
    c.login("hl99", password)
    return c

def read_remote(c, name):
    buf = io.BytesIO()
    c.getFile("backup", name, buf.write)
    return buf.getvalue()

def main():
    import shutil
    shutil.rmtree(SHARE, ignore_errors=True)
    os.makedirs(SHARE)
    good = b"versi-baik-" + os.urandom(1024)
    good_hash = hashlib.sha256(good).hexdigest()
    srv = start_server("SandiLama-99!")
    try:
        try:
            c = connect("SandiSalah-99!")
            report("smb-wrong-password-rejected", False, "login succeeded")
            c.close()
        except Exception as e:
            report("smb-wrong-password-rejected", True, type(e).__name__)
        c = connect("SandiLama-99!")
        report("smb-auth-ok", True, "hl99")
        c.putFile("backup", "data.db.part", io.BytesIO(good).read)
        c.rename("backup", "data.db.part", "data.db")
        got = read_remote(c, "data.db")
        report("smb-publish-good-version", hashlib.sha256(got).hexdigest() == good_hash, good_hash[:16])
        big = os.urandom(8 << 20)
        killed = {"done": False}
        def cb(data):
            if not killed["done"]:
                killed["done"] = True
                srv.kill()
            return data
        src = io.BytesIO(big)
        try:
            c.putFile("backup", "data.db.part", lambda n: cb(src.read(n)))
            report("smb-disconnect-mid-copy", False, "putFile completed")
        except Exception as e:
            report("smb-disconnect-mid-copy", True, type(e).__name__)
        try:
            c.close()
        except Exception:
            pass
        srv.wait(timeout=10)
    finally:
        if srv.poll() is None:
            srv.kill(); srv.wait()
    time.sleep(0.5)
    srv = start_server("SandiBaru-99!")
    try:
        try:
            c = connect("SandiLama-99!")
            report("smb-old-credential-rejected-after-change", False, "login succeeded")
            c.close()
        except Exception as e:
            report("smb-old-credential-rejected-after-change", True, type(e).__name__)
        c = connect("SandiBaru-99!")
        report("smb-reauth-new-credential", True, "hl99")
        got = read_remote(c, "data.db")
        report("smb-good-version-intact-after-disconnect", hashlib.sha256(got).hexdigest() == good_hash, hashlib.sha256(got).hexdigest()[:16])
        names = [f.get_longname() for f in c.listPath("backup", "*")]
        report("smb-partial-not-published", "data.db" in names, ",".join(sorted(names)))
        newer = b"versi-baru-" + os.urandom(2048)
        try:
            c.deleteFile("backup", "data.db.part")
        except Exception:
            pass
        c.putFile("backup", "data.db.part", io.BytesIO(newer).read)
        try:
            c.rename("backup", "data.db.part", "data.db")
            report("smb-republish-after-reauth", read_remote(c, "data.db") == newer, "rename over")
        except Exception as e:
            report("smb-republish-after-reauth", False, f"{type(e).__name__}: {e}")
        c.close()
    finally:
        if srv.poll() is None:
            srv.kill(); srv.wait()
    print("SUMMARY", json.dumps(results))

if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "server":
        server_main(sys.argv[2])
    else:
        main()
