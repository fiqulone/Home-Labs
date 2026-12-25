import json
import os
import secrets
import socket
import subprocess
import tempfile
import time
from pathlib import Path
from urllib.parse import parse_qs, urlparse
from playwright.sync_api import sync_playwright

binary = Path(os.environ.get("HL_BINARY", "build/homelabs-linux-amd64")).resolve()
password = secrets.token_urlsafe()
now = int(time.time())
apps = [
    {"id": "jellyfin", "name": "Jellyfin", "category": "Media", "installed": True, "ready": True},
    {"id": "navidrome", "name": "Navidrome", "category": "Media", "installed": False, "ready": True},
    {"id": "vaultwarden", "name": "Vaultwarden", "category": "Keamanan", "installed": True, "ready": True},
]
containers = [
    {"id": "c1", "name": "jellyfin-app", "state": "running", "image": "jellyfin/jellyfin", "managed": False, "ports": [8096]},
    {"id": "c2", "name": "arsip-lama", "state": "exited", "image": "busybox", "managed": False},
]
backups = [
    {"id": "b1", "name": "cadangan-folder", "at": now, "bytes": 2048, "kind": "files", "bundle": True},
    {"id": "b2", "name": "cadangan-sqlite", "at": now - 60, "bytes": 1024, "kind": "database", "bundle": False},
]
schedules = [
    {"id": "s1", "name": "jadwal-folder", "frequency": "Harian", "clock": "02:00", "enabled": True},
    {"id": "s2", "name": "jadwal-database", "frequency": "Harian", "clock": "03:00", "enabled": False},
]
sources = [
    {"id": "sqlite", "name": "SQLite", "engine": "sqlite", "available": True},
    {"id": "pg1", "name": "PostgreSQL Utama", "engine": "postgresql", "connected": False, "host": "127.0.0.1", "port": 5432},
]
sqlite_files = [
    {"id": "db1", "name": "catatan.db"},
    {"id": "db2", "name": "arsip.db"},
]


def wait_until(page, expression):
    for _ in range(150):
        if page.evaluate(expression):
            return
        page.wait_for_timeout(100)
    raise AssertionError(expression)


def entries(page):
    return page.locator("#launch .entry").count()


def heading(page, text):
    wait_until(page, f"() => document.querySelector('#launch h2')?.innerText === {text!r}")


def escape_clears(page, label, query, expected):
    box = page.get_by_label(label, exact=True)
    box.fill(query)
    wait_until(page, f"() => document.querySelectorAll('#launch .entry').length === {expected}")
    box.focus()
    page.keyboard.press("Escape")
    selector = json.dumps(f'input[aria-label="{label}"]')
    wait_until(page, f"() => document.querySelector({selector})?.value === ''")
    assert page.evaluate("!document.getElementById('launch').hidden && getComputedStyle(document.getElementById('launch')).display !== 'none'")
    return box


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

        def route(handler):
            parsed = urlparse(handler.request.url)
            path = parsed.path.removeprefix("/_core/")
            if path == "apps":
                handler.fulfill(json=apps)
            elif path == "updates":
                handler.fulfill(json={"images": {}})
            elif path == "containers":
                handler.fulfill(json=containers)
            elif path == "backups":
                handler.fulfill(json=backups)
            elif path == "backups/schedules":
                handler.fulfill(json=schedules)
            elif path == "databases/discovery":
                handler.fulfill(json=sources)
            elif path == "databases/sqlite/files":
                handler.fulfill(json=sqlite_files)
            elif path == "databases/sqlite/files/db1":
                params = parse_qs(parsed.query)
                if "table" not in params:
                    handler.fulfill(json={"tables": ["catatan"]})
                else:
                    term = params.get("q", [""])[0]
                    rows = [[name] for name in ("apel", "mangga") if term in name]
                    handler.fulfill(json={"columns": ["nama"], "rows": rows, "offset": 0, "more": False})
            else:
                handler.continue_()

        page.route("**/_core/**", route)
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

        page.click('[data-s="aplikasi"]')
        heading(page, "Aplikasi")
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 3")
        page.locator("#launch .categories button").filter(has_text="Media").first.click()
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        box = escape_clears(page, "Cari aplikasi", "jellyfin", 1)
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        assert page.locator("#launch .categories button[aria-pressed='true']").inner_text() == "Media"
        box.fill("zzzqqq")
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 0")
        page.evaluate("document.querySelector('input[aria-label=\"Cari aplikasi\"]').dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true, isComposing: true}))")
        page.wait_for_timeout(200)
        assert box.input_value() == "zzzqqq"
        heading(page, "Aplikasi")
        box.focus()
        page.keyboard.press("Escape")
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        page.keyboard.press("Escape")
        wait_until(page, "() => getComputedStyle(document.getElementById('launch')).display === 'none'")

        page.click('[data-s="container"]')
        heading(page, "Container")
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        escape_clears(page, "Cari container", "jellyfin", 1)
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        page.click('#launch button[aria-label="Kembali"]')
        wait_until(page, "() => getComputedStyle(document.getElementById('launch')).display === 'none'")

        page.click('[data-s="database"]')
        heading(page, "Database")
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        escape_clears(page, "Cari database", "postgres", 1)
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        page.locator("#launch .entry").filter(has_text="SQLite").first.locator("button.manage").click()
        heading(page, "SQLite")
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        escape_clears(page, "Cari database", "catatan", 1)
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        page.locator("#launch .entry").filter(has_text="catatan.db").first.click()
        heading(page, "catatan.db")
        page.locator("#launch .categories button").filter(has_text="catatan").first.click()
        wait_until(page, "() => document.querySelectorAll('#launch .sqlPreview tbody tr').length === 2")
        row_box = page.get_by_label("Cari isi tabel", exact=True)
        row_box.fill("apel")
        page.locator("#launch .sqlPreview form button[type='submit']").click()
        wait_until(page, "() => document.querySelectorAll('#launch .sqlPreview tbody tr').length === 1")
        row_box.focus()
        page.keyboard.press("Escape")
        wait_until(page, "() => document.querySelector('input[aria-label=\"Cari isi tabel\"]')?.value === ''")
        wait_until(page, "() => document.querySelectorAll('#launch .sqlPreview tbody tr').length === 2")
        heading(page, "catatan.db")
        page.keyboard.press("Escape")
        heading(page, "SQLite")
        page.click('#launch button[aria-label="Kembali"]')
        heading(page, "Database")
        page.click('#launch button[aria-label="Kembali"]')
        wait_until(page, "() => getComputedStyle(document.getElementById('launch')).display === 'none'")

        page.click('[data-s="backup"]')
        heading(page, "Backup")
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        escape_clears(page, "Cari cadangan", "folder", 1)
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        page.locator("#launch .categories button").filter(has_text="Jadwal").first.click()
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        escape_clears(page, "Cari jadwal", "database", 1)
        wait_until(page, "() => document.querySelectorAll('#launch .entry').length === 2")
        assert page.locator("#launch .categories button[aria-pressed='true']").inner_text() == "Jadwal"
        page.keyboard.press("Escape")
        wait_until(page, "() => getComputedStyle(document.getElementById('launch')).display === 'none'")
        assert not errors, errors
        browser.close()
        print("PANEL81 OK Escape membersihkan pencarian modul tanpa menutup halaman")
    finally:
        server.terminate()
        server.wait(timeout=5)
