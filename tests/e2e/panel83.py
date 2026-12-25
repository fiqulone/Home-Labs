import os
import secrets
import socket
import subprocess
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright

binary = Path(os.environ.get("HL_BINARY", "build/homelabs-linux-amd64")).resolve()
password = secrets.token_urlsafe()
apps = [
    {"id": "jellyfin", "name": "Jellyfin", "category": "Media", "installed": False, "ready": True, "images": ["jellyfin/jellyfin:latest"]},
    {"id": "nextcloud", "name": "Nextcloud", "category": "Berkas", "installed": False, "ready": True, "images": ["nextcloud:apache", "postgres:16-alpine", "redis:7-alpine"]},
    {"id": "paperlessngx", "name": "Paperless-ngx", "category": "Berkas", "installed": False, "ready": True, "images": ["ghcr.io/paperless-ngx/paperless-ngx:latest", "postgres:16-alpine", "redis:7-alpine"]},
    {"id": "navidrome", "name": "Navidrome", "category": "Media", "installed": False, "ready": True, "images": ["deluan/navidrome:latest"]},
]

assert binary.is_file(), f"biner panel tidak ada: {binary}"
with tempfile.TemporaryDirectory() as tmp, sync_playwright() as engine:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    url = f"http://127.0.0.1:{port}"
    args = [str(binary), "-state", str(Path(tmp) / "state"), "-port", str(port)]
    subprocess.run([*args, "-init"], check=True)
    server = subprocess.Popen(args)
    try:
        browser = engine.chromium.launch(
            executable_path=os.getenv("CHROMIUM") or None,
            args=["--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu"],
        )
        page = browser.new_page(viewport={"width": 1280, "height": 900})
        errors = []
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.set_default_timeout(20000)
        page.goto(url)
        page.click("#start")
        page.fill("#user", "tester")
        page.fill("#pass", password)
        page.fill("#confirm", password)
        page.click("#submit")
        page.wait_for_url(url + "/login")
        page.fill("#user", "tester")
        page.fill("#pass", password)
        page.click("#submit")
        page.wait_for_url(url + "/")
        page.locator("#ramLoad").filter(has_text="/").wait_for()
        page.route("**/_core/apps", lambda route: route.fulfill(json=apps))
        page.route("**/_core/updates", lambda route: route.fulfill(json={"images": {}}))
        page.click('[data-s="aplikasi"]')
        page.wait_for_selector("#launch .entry")

        def entries():
            return page.evaluate(
                "() => [...document.querySelectorAll('#launch .entry')].map(e => e.innerText.replace(/\\s+/g, ' ').trim())"
            )

        assert len(entries()) == len(apps), entries()
        for query, expected in (
            ("postgres:16-alpine", ["Nextcloud", "Paperless-ngx"]),
            ("redis:7", ["Nextcloud", "Paperless-ngx"]),
            ("jellyfin/jellyfin", ["Jellyfin"]),
            ("berkas postgres", ["Nextcloud", "Paperless-ngx"]),
            ("navidrome", ["Navidrome"]),
            ("zzzqqq", []),
        ):
            page.fill("#launch input", query)
            page.wait_for_timeout(200)
            found = entries()
            assert len(found) == len(expected) and all(
                any(name in row for row in found) for name in expected
            ), (query, found)
        assert not errors, errors
        browser.close()
        print("PANEL83 OK")
    finally:
        server.terminate()
        server.wait(timeout=10)
