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
    url = f"http://localhost:{port}"
    args = [binary, "-state", Path(tmp) / "state", "-port", str(port)]
    subprocess.run([*args, "-init"], check=True)
    server = subprocess.Popen(args)
    try:
        browser = engine.chromium.launch(executable_path=os.getenv("CHROMIUM"))
        page = browser.new_page(viewport={"width": 390, "height": 844})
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
        dev=page.context.new_cdp_session(page)
        dev.send("WebAuthn.enable")
        dev.send("WebAuthn.addVirtualAuthenticator",{"options":{"protocol":"ctap2","transport":"internal","hasResidentKey":True,"hasUserVerification":True,"isUserVerified":True,"automaticPresenceSimulation":True}})
        page.click('[data-s="pengaturan"]')
        page.locator("#launch .pref").filter(has_text="Keamanan").click()
        page.get_by_placeholder("Kata sandi saat ini").fill(password)
        page.get_by_role("button",name="Tambah passkey").click()
        page.wait_for_selector('button:has-text("Hapus Passkey")')
        page.click('#launch button[aria-label="Kembali"]')
        page.click('#launch button[aria-label="Kembali"]')
        page.click("#bb")
        page.click("#logout")
        page.wait_for_url(url+"/login")
        page.get_by_role("button",name="Masuk dengan passkey").click()
        page.wait_for_url(url+"/")
        page.wait_for_selector("#ramLoad")
        assert not errors,errors
        print("PASSKEY OK")
    except Exception:
        print(page.locator("body").inner_text()[-450:])
        raise
    finally:
        server.terminate()
        server.wait()
