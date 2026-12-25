import json
import os
import secrets
import socket
import socketserver
import subprocess
import tempfile
import threading
from http.server import BaseHTTPRequestHandler
from pathlib import Path
from playwright.sync_api import sync_playwright

binary = Path(os.environ.get("HL_BINARY", "build/homelabs-linux-amd64")).resolve()
container = {
    "Id": "c" * 64,
    "Names": ["/demo58"],
    "Image": "redis@sha256:" + "a" * 64,
    "State": "running",
    "Status": "Up 1 minute (healthy)",
    "Labels": {},
    "Ports": [],
    "Created": 1700000000,
}


class Engine(BaseHTTPRequestHandler):
    def do_GET(self):
        body = json.dumps([container] if self.path.startswith("/containers/json") else {}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


class UnixServer(socketserver.ThreadingMixIn, socketserver.UnixStreamServer):
    daemon_threads = True


with tempfile.TemporaryDirectory() as tmp, sync_playwright() as engine:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    url = f"http://127.0.0.1:{port}"
    docker_sock = str(Path(tmp) / "docker.sock")
    env = {**os.environ, "HL_DOCKER_SOCKET": docker_sock}
    args = [binary, "-state", Path(tmp) / "state", "-port", str(port)]
    subprocess.run([*args, "-init"], check=True, env=env)
    server = subprocess.Popen(args, env=env)
    fake = None
    try:
        browser = engine.chromium.launch(executable_path=os.getenv("CHROMIUM"))
        page = browser.new_page(viewport={"width": 390, "height": 844})
        errors = []
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.set_default_timeout(15000)
        page.goto(url)
        page.click("#start")
        password = secrets.token_urlsafe(18)
        for setup in (True, False):
            page.fill("#user", "tester")
            page.fill("#pass", password)
            if setup:
                page.fill("#confirm", password)
            page.click("#submit")
            page.wait_for_url(url + ("/login" if setup else "/"))
        page.click('[data-s="container"]')
        page.get_by_text("Docker Engine tidak tersedia. Daftar container belum dapat dimuat; panel mencoba lagi otomatis.").wait_for()
        assert page.request.get(url + "/_core/containers").status == 503
        page.click('#launch button[aria-label="Kembali"]')
        page.click('[data-s="aplikasi"]')
        page.locator("#launch .entry").first.wait_for()
        assert page.locator("#launch .entry").count() >= 20
        page.click('#launch button[aria-label="Kembali"]')
        page.click('[data-s="container"]')
        page.get_by_text("Docker Engine tidak tersedia. Daftar container belum dapat dimuat; panel mencoba lagi otomatis.").wait_for()
        fake = UnixServer(docker_sock, Engine)
        threading.Thread(target=fake.serve_forever, daemon=True).start()
        page.get_by_text("demo58").wait_for(timeout=20000)
        page.locator(".run39.online").filter(has_text="Berjalan").wait_for()
        assert not page.get_by_text("Docker Engine tidak tersedia. Daftar container belum dapat dimuat; panel mencoba lagi otomatis.").count()
        fake.shutdown()
        fake.server_close()
        fake = None
        Path(docker_sock).unlink(missing_ok=True)
        page.get_by_text("Koneksi Docker terputus. Data terakhir ditampilkan.").wait_for(timeout=20000)
        page.get_by_text("demo58").wait_for()
        assert not errors, errors
        browser.close()
        print("engine58 ok: hilang, navigasi, pulih, data terakhir")
    finally:
        if fake is not None:
            fake.shutdown()
            fake.server_close()
        server.terminate()
        server.wait(timeout=10)
