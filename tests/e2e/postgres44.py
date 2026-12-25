import os
import re
import secrets
import socket
import subprocess
import tempfile
from pathlib import Path
from playwright.sync_api import expect, sync_playwright

binary = Path(os.environ.get("HL_BINARY", "build/homelabs-linux-amd64")).resolve()
with tempfile.TemporaryDirectory() as tmp, sync_playwright() as engine:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    url = f"http://127.0.0.1:{port}"
    args = [binary, "-state", Path(tmp) / "state", "-port", str(port)]
    subprocess.run([*args, "-init"], check=True)
    pgport = int(os.environ["HL_TEST_PG_PORT"])
    redisport = int(os.getenv("HL_TEST_REDIS_PORT","0"))
    server = subprocess.Popen(args, env={**{k:v for k,v in os.environ.items() if k!="HL_TEST_PASSWORD"}, "HL_DB_ENDPOINTS": f"postgresql@127.0.0.1:{pgport}" + (f",redis@127.0.0.1:{redisport}" if redisport else "")})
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

        response = page.request.post(url + "/_core/databases", headers={"Origin": url}, data={
            "engine": "postgresql", "host": "127.0.0.1", "port": pgport, "name": "Laboratorium",
            "manager": {"username": "tester", "password": os.environ["HL_TEST_PASSWORD"]},
        })
        assert response.ok, response.status
        page.click('[data-s="database"]')
        menu = page.get_by_role("button", name="Menu Laboratorium")
        menu.click()
        page.get_by_role("menuitem", name="Informasi koneksi").click()
        page.get_by_text(f"Laboratorium · 127.0.0.1 · Port {pgport}").wait_for()
        menu.click()
        page.get_by_role("menuitem", name="Uji koneksi").click()
        page.get_by_text("Laboratorium · Terhubung").wait_for()
        menu.click()
        page.get_by_role("menuitem", name="Kelola").click()
        page.locator("#launch .entry").filter(has_text="hl_demo").get_by_role("button", name="Tabel", exact=True).click()
        page.get_by_role("button", name="Pratinjau", exact=True).click()
        view = page.locator(".sqlPreview")
        view.locator("td").filter(has_text="dokumen").first.wait_for()
        for width in (360, 768, 1366):
            page.set_viewport_size({"width": width, "height": 850})
            assert view.locator("tbody tr").count() == 25
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            view.get_by_role("button", name="Berikutnya").click()
            view.get_by_role("button", name="Sebelumnya").wait_for()
            assert view.locator("tbody tr").count() == 1
            view.get_by_role("button", name="Sebelumnya").click()
            view.get_by_role("button", name="Berikutnya").wait_for()
        page.get_by_role("button", name="Tutup pratinjau", exact=True).click()
        def button(label):
            return page.get_by_role("button", name=label, exact=True)
        def dashboard():
            page.goto(url)
            page.locator("#ramLoad").filter(has_text="/").wait_for()
        if redisport:
            response=page.request.post(url+"/_core/databases",headers={"Origin":url},data={
                "engine":"redis","host":"127.0.0.1","port":redisport,"name":"Redis Uji",
                "manager":{"username":"default","password":os.environ["HL_TEST_PASSWORD"]},
            })
            assert response.ok,response.status
            dashboard()
            page.click('[data-s="database"]')
            page.locator(".database41 .manage").filter(has_text="Redis Uji").click()
            for kind in ("List","Set","String"):
                key="hl_"+secrets.token_hex(6)
                key="hl_uji"+key[3:]
                button("Tipe").click()
                page.get_by_role("option",name=kind,exact=True).click()
                page.get_by_placeholder("Nama berawalan hl_").fill(key)
                page.get_by_placeholder("Nilai awal").fill("data")
                page.locator('#launch input[type="number"]').fill("120")
                button("Buat key").click()
                row=page.locator("#launch .entry").filter(has_text=key)
                row.get_by_text("Detail",exact=True).click()
                expect(row).to_contain_text(re.compile(r"\d+ B\b"))
                assert kind.lower() in row.inner_text()
                if kind!="String":
                    expect(row).to_contain_text("1 anggota")
            row.get_by_text("Periksa ACL",exact=True).click()
            row.get_by_text("Tidak ada akun aplikasi hl_.",exact=True).wait_for()
            print("Redis tiga tipe dan pemeriksaan ACL lulus")
            if os.getenv("HL_TEST_ACL46")=="1":
                user="hl_uji"+secrets.token_hex(5)
                button("ACL").click()
                page.get_by_placeholder("Kata sandi administrator panel").fill(password)
                page.get_by_placeholder("Nama berawalan hl_").fill(user)
                page.get_by_placeholder("Nama key persis hl_").fill(key)
                page.get_by_placeholder("Kata sandi baru · minimal 12 karakter").fill(secrets.token_urlsafe())
                button("Buat pengguna").click()
                with page.expect_response(lambda r: r.request.method=="POST" and r.url.endswith("/users")) as pending:
                    page.locator("dialog[open] button[type=submit]").click()
                assert pending.value.ok,pending.value.status
                account=page.locator("#launch .entry").filter(has_text=user)
                expect(account).to_contain_text(key)
                page.get_by_placeholder("Kata sandi administrator panel").fill(password)
                page.get_by_placeholder("Nama key persis hl_").fill(key)
                account.get_by_role("button",name="Cabut").click()
                page.fill("dialog[open] input",user)
                with page.expect_response(lambda r: r.request.method=="DELETE" and r.url.endswith("/grants/"+key)) as pending:
                    page.locator("dialog[open] button[type=submit]").click()
                assert pending.value.ok,pending.value.status
                expect(account).to_contain_text("Akses dicabut")
                print("Pembuatan dan pencabutan ACL lulus")
        dashboard()
        page.click('[data-s="backup"]')
        button("Pengaturan Backup").click()
        button("Retensi versi ›").click()
        button("Jumlah versi yang disimpan").click()
        page.get_by_role("option",name="14",exact=True).click()
        button("Simpan").click()
        button("Riwayat aktivitas ›").click()
        page.locator("#launch h2").filter(has_text="Riwayat aktivitas").wait_for()
        page.click('#launch button[aria-label="Kembali"]')
        button("Retensi versi ›").click()
        button("Jumlah versi yang disimpan").get_by_text("14",exact=True).wait_for()
        assert page.request.get(url+"/_core/settings").json()["preferences"]["backupRetention"]==14
        print("Retensi lulus")
        assert not errors, errors
        browser.close()
        print("Pratinjau PostgreSQL lulus")
    finally:
        server.terminate()
        server.wait()
