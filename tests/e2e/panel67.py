import base64
import hashlib
import hmac
import json
import os
import secrets
import socket
import struct
import subprocess
import tempfile
import time
from datetime import datetime, timedelta, timezone
from pathlib import Path
from playwright.sync_api import sync_playwright

binary = Path(os.environ.get("HL_BINARY", "build/homelabs-linux-amd64")).resolve()
password = secrets.token_urlsafe()
apps = [
    {"id": "jellyfin", "name": "Jellyfin", "category": "Media", "installed": True, "ready": True},
    {"id": "qucloud", "name": "Qucloud", "category": "Berkas", "installed": False, "ready": False, "native": True},
    {"id": "adguard", "name": "AdGuard Home", "category": "Jaringan", "installed": False, "ready": True},
    {"id": "navidrome", "name": "Navidrome", "category": "Media", "installed": False, "ready": True},
    {"id": "vaultwarden", "name": "Vaultwarden", "category": "Keamanan", "installed": True, "ready": True},
]


def wait_until(page, expression):
    for _ in range(100):
        if page.evaluate(expression):
            return
        page.wait_for_timeout(100)
    raise AssertionError(expression)


def totp(secret):
    key = base64.b32decode(secret)
    digest = hmac.new(key, struct.pack(">Q", int(time.time()) // 30), hashlib.sha1).digest()
    offset = digest[-1] & 15
    return "%06d" % ((struct.unpack(">I", digest[offset:offset + 4])[0] & 0x7fffffff) % 1000000)


with tempfile.TemporaryDirectory() as tmp, sync_playwright() as engine:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    url = f"http://127.0.0.1:{port}"
    args = [str(binary), "-state", str(Path(tmp) / "state"), "-port", str(port)]
    subprocess.run([*args, "-init"], check=True)
    long_name = "aplikasi-dengan-nama-sangat-panjang-tanpa-spasi-untuk-label-1234567890"
    (Path(tmp) / "state" / "history").write_text(json.dumps([
        {"name": long_name, "at": int(time.time()) - 60, "ok": True},
        {"name": "jellyfin", "at": int(time.time()) - 3600, "ok": False},
        {"name": "nextcloud", "at": int(time.time()) - 7200, "ok": True},
        {"name": "keempat-tidak-tampil", "at": int(time.time()) - 9000, "ok": True},
    ]))
    server = subprocess.Popen(args)
    try:
        browser = engine.chromium.launch(executable_path=os.getenv("CHROMIUM") or None, args=["--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu"])
        context = browser.new_context(viewport={"width": 390, "height": 844}, timezone_id="Asia/Jakarta")
        page = context.new_page()
        errors = []
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.set_default_timeout(15000)
        page.goto(url)
        page.click("#start")
        page.wait_for_selector("#confirm")
        assert page.evaluate("""() => [...document.querySelectorAll('input')].map(i => [i.id, i.name, i.autocomplete])""") == [
            ["user", "username", "username"],
            ["pass", "password", "new-password"],
            ["confirm", "confirm-password", "new-password"],
        ]
        sequence = []
        for _ in range(7):
            page.keyboard.press("Tab")
            sequence.append(page.evaluate("document.activeElement.id || document.activeElement.getAttribute('aria-label')"))
        assert sequence == ["user", "pass", "Tampilkan kata sandi", "confirm", "Tampilkan konfirmasi kata sandi", "back", "submit"], sequence
        page.click("#submit")
        wait_until(page, "() => document.activeElement.id === 'user'")
        assert page.locator("#user").get_attribute("aria-invalid") == "true"
        page.fill("#user", "tester")
        page.fill("#pass", "short")
        page.fill("#confirm", "short")
        page.click("#submit")
        wait_until(page, "() => document.activeElement.id === 'pass'")
        assert page.locator("#pass").get_attribute("aria-invalid") == "true"
        page.fill("#pass", password)
        page.fill("#confirm", password + "x")
        page.click("#submit")
        wait_until(page, "() => document.activeElement.id === 'confirm'")
        assert page.locator("#confirm").get_attribute("aria-invalid") == "true"
        page.fill("#confirm", password)
        page.click("#submit")
        page.wait_for_url(url + "/login")
        page.wait_for_selector("#success")
        assert page.request.get(url + "/setup").status == 404
        assert page.request.get(url + "/welcome").status == 404
        assert page.request.post(url + "/_core/setup", headers={"Origin": url}, data={"username": "evil", "password": "EvilPass-123"}).status == 404
        page.fill("#user", "tester")
        page.fill("#pass", "WrongPass-123")
        page.click("#submit")
        wait_until(page, "() => document.activeElement.id === 'pass'")
        assert page.evaluate("(() => { const i = document.getElementById('pass'); return i.selectionStart === 0 && i.selectionEnd === i.value.length })()")
        page.evaluate("""value => { document.getElementById('user').value = 'tester'; document.getElementById('pass').value = value }""", password)
        page.click("#submit")
        page.wait_for_url(url + "/")
        page.locator("#ramLoad").filter(has_text="/").wait_for()
        page.wait_for_selector("#deployList .deployName")
        assert page.locator("#deployList > *").count() == 3
        assert page.locator("#deployList .deployName").first.get_attribute("title") == long_name
        for width in (320, 639, 640, 1920):
            page.set_viewport_size({"width": width, "height": 900})
            page.wait_for_timeout(250)
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), width
            assert page.locator("#clock").inner_text()
            assert page.locator(".tray").inner_text()
            columns = page.evaluate("getComputedStyle(document.querySelector('.dashboardBody')).gridTemplateColumns")
            assert (columns == "none") == (width < 640), (width, columns)
            page.click("#bb")
            wait_until(page, "() => !document.getElementById('pop').hidden")
            assert page.evaluate("""() => { const r = document.getElementById('pop').getBoundingClientRect(); return r.left >= 0 && r.right <= innerWidth }"""), width
            page.keyboard.press("Escape")
            wait_until(page, "() => document.getElementById('pop').hidden && document.activeElement.id === 'bb'")
        page.set_viewport_size({"width": 390, "height": 844})
        assert page.request.get(url + "/").headers["cache-control"] == "no-store"
        asset = page.evaluate("performance.getEntriesByType('resource').map(r => r.name).find(name => name.includes('/assets/'))")
        assert "immutable" in page.request.get(asset).headers["cache-control"]
        page.goto(url + "/login")
        page.wait_for_selector("#submit")
        page.go_back()
        page.wait_for_url(url + "/")
        page.locator("#ramLoad").filter(has_text="/").wait_for()
        page.go_forward()
        page.wait_for_url(url + "/login")
        page.goto(url + "/")
        page.locator("#ramLoad").filter(has_text="/").wait_for()
        clock_page = context.new_page()
        clock_page.clock.install(time=datetime(2026, 12, 23, 9, 20, 55, tzinfo=timezone(timedelta(hours=7))))
        clock_page.goto(url + "/")
        clock_page.wait_for_selector("#clock")
        assert clock_page.locator("#clock").inner_text() == "09:20", clock_page.locator("#clock").inner_text()
        clock_page.clock.fast_forward(6000)
        wait_until(clock_page, "() => document.getElementById('clock').innerText === '09:21'")
        clock_page.close()
        page.route("**/_core/apps", lambda route: route.fulfill(json=apps))
        page.route("**/_core/updates", lambda route: route.fulfill(json={"images": {
            "a": {"app": "jellyfin", "service": "app", "status": "Update", "checkedAt": 1700000000},
            "b": {"app": "vaultwarden", "service": "app", "status": "Gagal diperiksa", "checkedAt": 1700000000},
        }}))
        page.click('[data-s="aplikasi"]')
        page.wait_for_selector("#launch .entry")
        page.wait_for_timeout(500)

        def entries():
            return page.evaluate("""() => [...document.querySelectorAll('#launch .entry')].map(e => e.innerText.replace(/\\s+/g, ' ').trim())""")

        listed = entries()
        assert listed == [
            "Jellyfin ↑ Update ✓ Terpasang",
            "Vaultwarden Gagal diperiksa ✓ Terpasang",
            "Q Qucloud Segera",
            "AdGuard Home ＋ Pasang",
            "Navidrome ＋ Pasang",
        ], listed
        total = 0
        for category in ("Update", "Media", "Berkas", "Jaringan", "Keamanan"):
            page.locator("#launch .categories button").filter(has_text=category).first.click()
            page.wait_for_timeout(120)
            if category != "Update":
                total += len(entries())
        assert total == len(apps)
        page.locator("#launch .categories button").filter(has_text="Semua").first.click()
        for query, expected in (("media", 2), (" jellyfin ", 1), ("berkas", 1), ("adguard", 1), ("zzzqqq", 0)):
            page.fill("#launch input", query)
            page.wait_for_timeout(120)
            assert len(entries()) == expected, (query, entries())
        page.fill("#launch input", "")
        page.click('#launch button[aria-label="Kisi"]')
        page.wait_for_selector("#launch .tileset")
        assert entries() == listed
        page.click('#launch button[aria-label="Daftar"]')
        page.locator('#launch button[aria-label="Urutan"]').focus()
        page.keyboard.press("ArrowDown")
        wait_until(page, "() => document.activeElement.innerText === 'Urutan'")
        page.keyboard.press("ArrowDown")
        assert page.evaluate("document.activeElement.innerText") == "A–Z"
        page.keyboard.press("Enter")
        page.wait_for_timeout(200)
        ascending = entries()
        assert ascending[0].startswith("AdGuard Home") and ascending[-1].startswith("Vaultwarden")
        page.click('#launch button[aria-label="Urutan"]')
        page.get_by_role("option", name="Z–A", exact=True).click()
        page.wait_for_timeout(200)
        assert entries() == list(reversed(ascending))
        page.click('#launch button[aria-label="Urutan"]')
        page.get_by_role("option", name="Urutan", exact=True).click()
        page.wait_for_timeout(200)
        assert entries() == listed
        page.locator("#launch .entry").filter(has_text="Jellyfin").first.click()
        page.wait_for_timeout(500)
        detail = page.locator("#launch").inner_text()
        assert "Media" in detail and "Update" in detail and "Terpasang · Kelola melalui Container" in detail
        page.click('#launch button[aria-label="Kembali"]')
        page.wait_for_selector("#launch .entry")
        page.locator("#launch .entry").filter(has_text="AdGuard Home").first.click()
        page.wait_for_timeout(500)
        detail = page.locator("#launch").inner_text()
        assert "Jaringan" in detail and "Port lokal" in detail and "Tinjau pemasangan" in detail
        page.click('#launch button[aria-label="Kembali"]')
        page.wait_for_selector("#launch .entry")
        captured = []

        def validate(route):
            captured.append((route.request.post_data_buffer or b"").decode("latin1"))
            route.fulfill(json={"planId": "plan67", "folder": "/HOME/media", "bind": "127.0.0.1:8080", "containerPort": 8080, "data": "/data", "image": "repo/app@sha256:abc", "services": ["app · ./data → /data"]})

        page.route("**/_core/deployments/options", lambda route: route.fulfill(json={"enabled": True, "revision": "rev67"}))
        page.route("**/_core/deployments/validate", validate)
        page.get_by_role("button", name="＋ Custom", exact=True).click()
        page.wait_for_timeout(500)
        labels = page.evaluate("""() => [...document.querySelectorAll('#launch form label')].map(e => e.innerText.replace(/\\s+/g, ' ').trim())""")
        for label in ("Nama instalasi", "Image dan digest", "Server", "Container", "Protokol", "Folder data di container", "Variabel lingkungan"):
            assert label in labels, labels
        page.locator("#launch form label").filter(has_text="Nama instalasi").locator("input").fill("media")
        page.locator("#launch form label").filter(has_text="Image dan digest").first.locator("input").fill("repo/app@sha256:abc")
        page.locator("#launch form label").filter(has_text="Variabel lingkungan").locator("textarea").fill("MODE=prod\nEMPTY=")
        page.locator("#launch input[type=file][accept*='image/png']").set_input_files({
            "name": "icon.png", "mimeType": "image/png",
            "buffer": base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mK8Xw8AAwMCAO+ip1sAAAAASUVORK5CYII="),
        })
        page.get_by_role("button", name="Hapus ikon", exact=True).wait_for()
        page.get_by_role("button", name="Lanjut", exact=True).click()
        page.wait_for_selector("#launch .restoreReview")
        assert '"environment":{"MODE":"prod","EMPTY":""}' in captured[-1]
        assert 'name="icon"' in captured[-1]
        page.get_by_role("button", name="Ubah konfigurasi").click()
        page.wait_for_timeout(250)
        assert page.locator("#launch form label").filter(has_text="Nama instalasi").locator("input").input_value() == "media"
        page.get_by_role("button", name="＋ Layanan", exact=True).click()
        service = page.locator(".serviceEditor")
        service.get_by_label("Nama layanan").fill("db")
        service.locator("label").filter(has_text="Image dan digest").locator("input").fill("repo/db@sha256:def")
        page.get_by_role("button", name="Lanjut", exact=True).click()
        page.wait_for_selector("#launch .restoreReview")
        assert '"app":{"image":"repo/app@sha256:abc","volumes":["./data/app:/data"],"ports":["8080:8080/tcp"],"environment":{"MODE":"prod","EMPTY":""}' in captured[-1]
        assert '"db":{"image":"repo/db@sha256:def","volumes":["./data/db:/data"]' in captured[-1]
        page.get_by_role("button", name="Ubah konfigurasi").click()
        page.wait_for_timeout(250)
        page.get_by_role("button", name="Impor Compose", exact=True).click()
        page.locator("#launch textarea").fill("services:\n  app:\n    image: repo/app@sha256:abc\n")
        page.get_by_role("button", name="Lanjut", exact=True).click()
        page.wait_for_selector("#launch .restoreReview")
        assert "services:\n  app:\n    image: repo/app@sha256:abc" in captured[-1].replace("\r\n", "\n")
        page.get_by_role("button", name="Ubah konfigurasi").click()
        page.wait_for_timeout(250)
        page.get_by_role("button", name="Manual", exact=True).click()
        page.locator("#launch form label").filter(has_text="Variabel lingkungan").first.locator("textarea").fill("MODE=prod\nMODE=dev")
        page.get_by_role("button", name="Lanjut", exact=True).click()
        page.locator("#launch .msg").filter(has_text="Periksa nama variabel").wait_for()
        assert page.locator("#launch form").count() == 1
        enrollment = page.request.post(url + "/_core/security/2fa/enrollments", headers={"Origin": url}, data={"currentPassword": password, "code": ""})
        assert enrollment.status == 200, enrollment.text()
        data = enrollment.json()
        verified = page.request.post(url + f"/_core/security/2fa/enrollments/{data['id']}/verify", headers={"Origin": url}, data={"currentPassword": password, "code": totp(data["secret"])})
        assert verified.status == 200, verified.text()
        page.request.post(url + "/_core/logout", headers={"Origin": url})
        page.goto(url + "/login")
        page.fill("#user", "tester")
        page.fill("#pass", password)
        page.click("#submit")
        page.wait_for_selector("#otp")
        wait_until(page, "() => document.activeElement.id === 'otp'")
        assert page.locator("#otp").get_attribute("autocomplete") == "one-time-code"
        assert page.locator("#otp").get_attribute("aria-invalid") is None
        page.fill("#otp", "000000")
        page.click("#submit")
        wait_until(page, "() => document.activeElement.id === 'otp'")
        page.wait_for_timeout(700)
        assert page.locator("#otp").get_attribute("aria-invalid") == "true"
        assert not errors, errors
        browser.close()
        print("PANEL67 OK")
    finally:
        server.terminate()
        server.wait(timeout=5)
