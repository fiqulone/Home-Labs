import json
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
    url = f"http://127.0.0.1:{port}"
    args = [binary, "-state", Path(tmp) / "state", "-port", str(port)]
    subprocess.run([*args, "-init"], check=True)
    server = subprocess.Popen(args)
    try:
        browser = engine.chromium.launch(executable_path=os.getenv("CHROMIUM"))
        page = browser.new_page(viewport={"width": 390, "height": 844})
        errors = []
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.set_default_timeout(7000)
        page.add_init_script('localStorage.setItem("homeLabs.theme","light")')
        icon="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
        (Path(tmp)/"state"/"history").write_text(json.dumps([{"name":"custom-lab","at":1700000000,"ok":True,"icon":icon}]))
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
        page.wait_for_function("""()=>document.querySelector("#deployList img.projectSymbol")?.naturalWidth===1""",timeout=20000)
        assert page.locator("#deployList img.projectSymbol").first.get_attribute("src")==icon
        for width in (390, 1366):
            page.set_viewport_size({"width": width, "height": 850})
            assert page.locator(".pi").count() == 8
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
            marker="A"*25+("B" if width==390 else "C")
            location=Path(tmp)/"state"/("job-"+marker)
            for mode,notice in [("interrupted","Terputus sebelum layanan dimulai. Draf disimpan di .interrupted-"+marker+". Validasi ulang untuk memasang."),("ready","Instalasi tercatat sebelum interupsi. Periksa status layanan.")]:
                location.write_text(json.dumps({"app":"jellyfin","kind":"deployment","state":mode,"phase":notice,"cancelable":False}))
                page.evaluate("id=>localStorage.setItem('hl-job',id)",marker)
                page.click('[data-s="aplikasi"]')
                page.locator("#launch .msg").filter(has_text=notice).wait_for()
                assert not page.evaluate("localStorage.getItem('hl-job')")
                assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
                page.click('#launch button[aria-label="Kembali"]')
                page.wait_for_selector('[data-s="aplikasi"]')
            job={"app":"jellyfin","phase":"Mengunduh image","state":"running","total":5,"completed":2,"cancelable":True,"events":[{"text":"Mengunduh image","elapsed":3}]}
            location.write_text(json.dumps(job))
            page.evaluate("id=>localStorage.setItem('hl-job',id)",marker)
            page.click('[data-s="aplikasi"]')
            page.click("#launch .job")
            page.wait_for_selector("#launch.console [role=log]")
            page.wait_for_function("""()=>document.getElementById("deployStep")?.innerText==="2/5" """)
            assert page.locator("#deployStep").inner_text()=="2/5"
            page.get_by_role("button",name="Minimalkan",exact=True).click()
            page.click("#launch .job")
            with page.expect_download() as saved:
                page.click('[aria-label="Unduh log instalasi"]')
            assert "00:03 Mengunduh image" in saved.value.path().read_text()
            job.update(state="ready",completed=5,cancelable=False,phase="Terpasang")
            job["events"].append({"text":"Terpasang","elapsed":12})
            staged=location.with_suffix(".next")
            staged.write_text(json.dumps(job))
            staged.replace(location)
            page.wait_for_selector("#launch.console .log .end")
            assert not page.evaluate("localStorage.getItem('hl-job')")
            assert not page.get_by_role("button",name="Batalkan",exact=True).count()
            page.click('#launch button[aria-label="Kembali"]')
            page.wait_for_selector("#launch .entry")
            assert page.locator("#launch .entry").count()==27
            assert page.locator("#launch .entry").filter(has_text="Immich").count()==0
            page.fill("#launch input","Jellyfin")
            assert page.locator("#launch .entry").count()==1
            page.click('#launch button[aria-label="Kisi"]')
            page.wait_for_selector("#launch .tileset")
            page.click('#launch button[aria-label="Daftar"]')
            page.fill("#launch input","")
            page.click('#launch button[aria-label="Urutan"]')
            page.get_by_role("option",name="A–Z",exact=True).click()
            assert "AdGuard" in page.locator("#launch .entry").first.inner_text()
            pattern="**/_core/deployments/options"
            page.route(pattern,lambda route:route.fulfill(json={"enabled":True}))
            page.get_by_role("button",name="＋ Custom",exact=True).click()
            page.get_by_role("button",name="Atur batas CPU dan RAM").click()
            for label,step in [("CPU",.25),("RAM",128)]:
                slider=page.get_by_role("slider",name="Batas "+label)
                current=float(slider.input_value())
                if current>step:
                    page.get_by_role("button",name="Kurangi "+label).click()
                    assert float(slider.input_value())==current-step
                    page.get_by_role("button",name="Tambah "+label).click()
                    assert float(slider.input_value())==current
            page.get_by_role("button",name="＋ Layanan",exact=True).click()
            service=page.locator(".serviceEditor")
            service.get_by_label("Nama layanan").fill("database")
            service.get_by_label("Mulai sebelum layanan utama").check()
            service.get_by_role("button",name="＋ Port",exact=True).click()
            service.locator('input[type=number]').first.fill(page.get_by_label("Port server",exact=True).input_value())
            service.get_by_role("alert").wait_for()
            assert page.get_by_role("button",name="Lanjut",exact=True).is_disabled()
            service.locator("button.field").filter(has_text="TCP").click()
            service.get_by_role("alert").wait_for(state="detached")
            assert page.get_by_role("button",name="Lanjut",exact=True).is_enabled()
            service.locator("button.field").filter(has_text="UDP").wait_for()
            assert page.evaluate("document.documentElement.scrollWidth<=innerWidth")
            service.get_by_role("button",name="＋ Folder",exact=True).click()
            service.get_by_label("Folder 2 di container").fill("/media")
            service.get_by_role("button",name="Jadikan utama",exact=True).click()
            page.get_by_text("Layanan utama · database",exact=True).wait_for()
            page.locator("#app-cpuMax").wait_for()
            assert page.locator("#cpuMax").count()==0
            page.get_by_role("button",name="Jadikan app utama",exact=True).click()
            page.locator("#cpuMax").wait_for()
            assert page.locator("#app-cpuMax").count()==0
            page.get_by_role("button",name="Impor Compose",exact=True).click()
            assert page.locator("#cpuMax").count()==0
            page.get_by_role("button",name="Atur batas CPU dan RAM").click()
            page.locator("#cpuMax").wait_for()
            page.get_by_placeholder("Otomatis",exact=True).fill("web")
            page.locator("#cpuMax").wait_for(state="detached")
            page.get_by_role("button",name="Manual",exact=True).click()
            page.locator("#cpuMax").wait_for()
            service.get_by_role("button",name="Hapus folder 2",exact=True).click()
            service.get_by_role("button",name="Hapus port").click()
            service.get_by_role("button",name="Hapus layanan").click()
            assert service.count()==0
            page.click('#launch button[aria-label="Kembali"]')
            page.unroute(pattern)
            page.get_by_role("button",name="Laporan Docker ›").click()
            page.wait_for_selector("#launch h3:text('Pemeriksaan image')")
            page.click('#launch button[aria-label="Kembali"]')
            page.click('#launch button[aria-label="Kembali"]')
            for key in ("pengaturan","backup","database","container"):
                page.click(f'[data-s="{key}"]')
                page.wait_for_selector("#launch h2")
                page.wait_for_timeout(200)
                if key=="database":
                    page.locator(".database41 .entry").filter(has_text="SQLite").wait_for()
                    page.click('button[aria-label="Urutan database"]')
                    page.get_by_role("option",name="Z–A",exact=True).click()
                    page.get_by_role("button",name="＋ Tambah").click()
                    page.get_by_text("Hubungkan server",exact=True).click()
                    page.get_by_text("＋ Hubungkan server",exact=True).click()
                    page.click('button[aria-label="Mesin database"]')
                    page.get_by_role("option",name="Redis",exact=True).click()
                    assert page.locator('#launch input[type=number]').first.input_value()=="6379"
                    page.click('#launch button[aria-label="Kembali"]')
                if key=="backup":
                    page.click('#launch button[aria-label="Urutan"]')
                    page.get_by_role("option",name="Filter cadangan").click()
                    page.locator("#launch .entry").filter(has_text="Terlindungi").click()
                    page.click('#launch button[aria-label="Hapus filter"]')
                page.click('#launch button[aria-label="Kembali"]')
            assert page.locator("#theme").is_disabled()
            assert page.locator("html").get_attribute("data-theme")=="night"
            page.click('[data-s="storage"]')
            page.click("#smDrive")
            page.click("#smClose")
            page.click("#deployAll")
            page.click("#historyBack")
            page.wait_for_selector("#deployHistory", state="hidden")
        units = [
            dict(id="a"*64,name="homelabs-nextcloud-app-1",project="homelabs-nextcloud",service="app",managed=True,state="running",image="nextcloud:apache",ports=[8080]),
            dict(id="b"*64,name="homelabs-nextcloud-db-1",project="homelabs-nextcloud",service="database",managed=True,state="running",image="postgres:16",ports=[]),
            dict(id="c"*64,name="Worker",managed=False,state="exited",image="worker:v1",ports=[]),
        ]
        samples={}
        def sample(route):
            key=route.request.url.split("/")[-2]
            samples[key]=samples.get(key,0)+1
            tick=samples[key]
            route.fulfill(json={"cpu":{"cpu_usage":{"total_usage":tick*5},"system_cpu_usage":tick*100,"online_cpus":2},"memory":{"usage":(64 if key.startswith("a") else 128)*1048576}})
        page.route("**/_core/containers",lambda route: route.fulfill(json=units))
        page.route("**/_core/containers/*/stats",sample)
        page.route("**/_core/updates",lambda route:route.fulfill(json={"images":{"b"*64:{"app":"nextcloud","service":"database","status":"Update","checkedAt":1}}}))
        page.set_viewport_size({"width":390,"height":844})
        page.click('[data-s="container"]')
        page.wait_for_selector("#launch .meters:has-text('10.0%')",timeout=14000)
        assert page.locator("#launch .entry").count()==3
        assert page.locator("#launch").evaluate("e=>e.scrollWidth<=e.clientWidth")
        page.click('#launch button[aria-label="Urutan container"]')
        page.get_by_role("option",name="RAM",exact=True).click()
        assert "PostgreSQL" in page.locator("#launch .entry").first.inner_text()
        page.locator("#launch .categories button").filter(has_text="Update").click()
        assert page.locator("#launch .entry").count()==1
        page.route("**/_core/installations/nextcloud",lambda route:route.fulfill(json={"primaryService":"app","limits":{"cpuMax":1,"ramMaxMiB":256},"serviceLimits":{"database":{"cpuMax":0.25,"ramMaxMiB":128}}}))
        page.locator("#launch .entry").first.click()
        page.get_by_role("button",name="Batas",exact=True).click()
        page.get_by_text("Batas tersimpan · database",exact=True).wait_for()
        assert page.locator("#launch input[type=range]").evaluate_all("els=>els.map(e=>e.value)")==["0.25","128"]
        page.click('#launch button[aria-label="Kembali"]')
        page.locator("#launch .categories button").filter(has_text="Semua").click()
        page.fill("#launch input","8080")
        assert page.locator("#launch .entry").count()==1
        page.click('#launch button[aria-label="Kembali"]')
        page.click("#bb")
        page.click("#logout")
        page.wait_for_url(url + "/login")
        assert page.request.get(url + "/_core/events").status == 401
        assert not errors, errors
        browser.close()
        print("OK")
    finally:
        server.terminate()
        server.wait()
