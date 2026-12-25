import json
import os
import secrets
import sys
import shutil
import socket
import subprocess
import tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright

binary = Path(os.environ.get("HL_BINARY", "build/homelabs-linux-amd64")).resolve()
password = secrets.token_urlsafe()
attached = len(sys.argv) == 3
home = Path(sys.argv[2]) if attached else Path("/HOME")
created_home = not home.exists()
root = home / "Files" / "panel80"
marker = home / ".homelabs-volume"
created_marker = not marker.exists()


def wait_until(page, expression):
    for _ in range(150):
        if page.evaluate(expression):
            return
        page.wait_for_timeout(100)
    raise AssertionError(expression)


def count_is(page, text):
    wait_until(page, f"() => document.getElementById('fmCount').textContent === {text!r}")


if attached:
    assert sys.argv[1].startswith("http://127.0.0.1:") and marker.is_file()
else:
    assert binary.is_file(), f"biner panel tidak ada: {binary}"
assert not root.exists(), f"{root} sudah ada; panel80 menolak menimpa data"
assert attached or created_marker or created_home, "panel80 butuh /HOME yang belum terdaftar ke state lain"
try:
    small = root / "kecil"
    big = root / "besar"
    (small / "alpha-folder").mkdir(parents=True)
    big.mkdir(parents=True)
    for name in ("alpha-satu.txt", "alpha-dua.txt", "beta.txt", "gamma.log"):
        (small / name).write_text("isi " + name)
    (small / "alpha-folder" / "dalam.txt").write_text("dalam")
    for number in range(1000, 2005):
        (big / f"alpha-{number}.txt").write_text("x")
    (big / "beta.txt").write_text("b")
    with tempfile.TemporaryDirectory() as tmp, sync_playwright() as engine:
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        url = f"http://127.0.0.1:{port}"
        state = str(Path(tmp) / "state")
        args = [str(binary), "-state", state, "-port", str(port), "-files"]
        server = None
        if attached:
            url = sys.argv[1]
        else:
            subprocess.run([*args, "-init"], check=True)
            subprocess.run([str(binary), "-state", state, "-register-home"], check=True)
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
            sent = []

            def terminal_socket(ws):
                ws.on_message(lambda message: sent.append(message))
                ws.send("panel80halo baris satu\r\npanel80halo baris dua\r\nprompt$ ")

            page.route_web_socket("**/_core/terminal/ws", terminal_socket)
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
            assert page.locator("#clock").inner_text()
            for key, heading in (
                ("aplikasi", "Aplikasi"),
                ("container", "Container"),
                ("database", "Database"),
                ("backup", "Backup"),
                ("pengaturan", "Pengaturan"),
            ):
                page.click(f'[data-s="{key}"]')
                page.locator("#launch h2").filter(has_text=heading).first.wait_for()
                page.click('#launch button[aria-label="Kembali"]')
                page.wait_for_timeout(300)
            page.click('[data-s="storage"]')
            page.locator("#smTitle").filter(has_text="Storage Manager").wait_for()
            page.click("#smClose")
            page.click('[data-s="file"]')
            page.wait_for_selector("#fm:not([hidden])")
            page.locator("#fmRows .fmLine").filter(has_text="Files").first.click()
            count_is(page, "1 item")
            page.fill("#fmSearch", "panel80")
            count_is(page, "1 hasil")
            page.click("#fmRefresh")
            count_is(page, "1 hasil")
            assert page.locator("#fmSearch").input_value() == "panel80"
            page.fill("#fmSearch", "")
            count_is(page, "1 item")
            page.locator("#fmRows .fmLine").filter(has_text="panel80").first.click()
            count_is(page, "2 item")
            page.locator("#fmRows .fmLine").filter(has_text="kecil").first.click()
            count_is(page, "5 item")
            page.fill("#fmSearch", "alpha")
            count_is(page, "3 hasil")
            assert page.locator("#fmRows .fmLine").count() == 3
            (small / "alpha-tiga.txt").write_text("baru")
            page.click("#fmRefresh")
            count_is(page, "4 hasil")
            assert page.locator("#fmSearch").input_value() == "alpha"
            page.locator("#fmRows .fmLine").filter(has_text="alpha-tiga.txt").first.wait_for()
            page.fill("#fmSearch", "zzzqqq")
            count_is(page, "0 hasil")
            assert page.locator("#fmRows").inner_text() == "Tidak ada yang cocok."
            page.click("#fmRefresh")
            count_is(page, "0 hasil")
            assert page.locator("#fmSearch").input_value() == "zzzqqq"
            page.locator("#fmSearch").focus()
            page.keyboard.press("Escape")
            count_is(page, "6 item")
            assert page.locator("#fmSearch").input_value() == ""
            assert not page.evaluate("document.getElementById('fm').hidden")
            page.fill("#fmSearch", "alpha")
            count_is(page, "4 hasil")
            page.click("#fmSort")
            wait_until(page, "() => document.getElementById('fmSort').getAttribute('aria-label') === 'Urutkan nama A ke Z'")
            count_is(page, "4 hasil")
            assert page.locator("#fmSearch").input_value() == "alpha"
            page.click("#fmSort")
            wait_until(page, "() => document.getElementById('fmSort').getAttribute('aria-label') === 'Urutkan nama Z ke A'")
            count_is(page, "4 hasil")
            page.fill("#fmSearch", "")
            count_is(page, "6 item")
            page.click("#fmUp")
            count_is(page, "2 item")
            page.locator("#fmRows .fmLine").filter(has_text="besar").first.click()
            count_is(page, "1–1000 dari 1006")
            page.fill("#fmSearch", "alpha")
            count_is(page, "1–1000 dari 1005")
            page.click("#fmRefresh")
            count_is(page, "1–1000 dari 1005")
            assert page.locator("#fmSearch").input_value() == "alpha"
            for _ in range(10):
                more = page.locator("#fmRows .fmLine").filter(has_text="Tampilkan lainnya")
                if not more.count():
                    break
                more.first.click()
                page.wait_for_timeout(150)
            page.locator("#fmRows .fmLine").filter(has_text="Berikutnya").first.click()
            count_is(page, "1001–1005 dari 1005")
            page.click("#fmRefresh")
            count_is(page, "1–1000 dari 1005")
            assert page.locator("#fmSearch").input_value() == "alpha"
            page.click("#fmClose")
            wait_until(page, "() => document.getElementById('fm').hidden")
            page.click('[data-s="terminal"]')
            page.wait_for_selector(".xterm-rows")
            wait_until(page, "() => document.querySelector('.xterm-rows').innerText.includes('panel80halo baris dua')")
            notice = lambda: page.evaluate("document.querySelector('small[role=status]')?.innerText || ''")
            selection = lambda: page.evaluate("document.querySelectorAll('.xterm-selection div').length")
            assert notice() == ""
            page.locator(".terminal").first.click()
            page.keyboard.type("echo panel80\n")
            wait_until(page, "() => true")
            page.wait_for_timeout(400)
            assert "echo panel80" in "".join(json.loads(message).get("data", "") for message in sent), sent
            page.click('button[aria-label="Cari"]')
            box = page.locator('input[aria-label="Cari keluaran"]')
            box.wait_for()
            box.fill("panel80halo")
            page.keyboard.press("Enter")
            wait_until(page, "() => document.querySelectorAll('.xterm-selection div').length > 0")
            assert notice() == ""
            box.focus()
            page.keyboard.press("Control+a")
            page.keyboard.press("Backspace")
            wait_until(page, "() => document.querySelectorAll('.xterm-selection div').length === 0")
            assert box.input_value() == "" and notice() == ""
            box.fill("zzzqqqtiada")
            page.keyboard.press("Enter")
            wait_until(page, "() => (document.querySelector('small[role=status]')?.innerText || '') === 'Teks tidak ditemukan.'")
            box.fill("")
            wait_until(page, "() => (document.querySelector('small[role=status]')?.innerText || '') === ''")
            box.fill("panel80halo")
            page.keyboard.press("Enter")
            wait_until(page, "() => document.querySelectorAll('.xterm-selection div').length > 0")
            page.keyboard.press("Escape")
            wait_until(page, "() => !document.querySelector('.findbar') && document.querySelectorAll('.xterm-selection div').length === 0")
            assert notice() == ""
            page.locator(".terminal").first.click()
            page.keyboard.press("Control+Shift+f")
            box.wait_for()
            assert page.evaluate("document.activeElement?.getAttribute('aria-label')") == "Cari keluaran"
            box.fill("panel80halo")
            page.keyboard.press("Enter")
            wait_until(page, "() => document.querySelectorAll('.xterm-selection div').length > 0")
            page.keyboard.press("Control+Shift+f")
            wait_until(page, "() => !document.querySelector('.findbar') && document.querySelectorAll('.xterm-selection div').length === 0")
            page.click('button[aria-label="Cari"]')
            box.wait_for()
            box.fill("panel80halo")
            page.keyboard.press("Enter")
            wait_until(page, "() => document.querySelectorAll('.xterm-selection div').length > 0")
            page.click('button[aria-label="Opsi terminal"]')
            page.get_by_role("button", name="Bersihkan layar").click()
            wait_until(page, "() => document.querySelectorAll('.xterm-selection div').length === 0")
            assert "panel80halo" not in page.locator(".xterm-rows").inner_text()
            assert not errors, errors
            browser.close()
            print("PANEL80 OK terminal via WebSocket tiruan, PTY sudo belum terbukti di VM ini")
        finally:
            if server:
                server.terminate()
                server.wait(timeout=5)
finally:
    if created_home:
        shutil.rmtree(home, ignore_errors=True)
    else:
        shutil.rmtree(root, ignore_errors=True)
        if created_marker:
            marker.unlink(missing_ok=True)
