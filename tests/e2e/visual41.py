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
        page.set_default_timeout(30000)
        referenceWidths=[320,360,390,412,639,640,768,834,1024,1366,1440,1920]
        from PIL import Image, ImageChops, ImageStat
        from io import BytesIO
        out=Path(os.environ.get("HL_CAPTURE",tmp))
        out.mkdir(exist_ok=True,parents=True)
        sizes=[(360,780),(768,1024),(1366,768)]
        reference=browser.new_page()
        reference.route("https://**/*",lambda r:r.abort())
        shots={}
        def capture(p,label,width,height):
            p.set_viewport_size(dict(width=width,height=height))
            p.wait_for_timeout(120)
            data=p.screenshot(animations="disabled")
            (out/f"{label}-{width}.png").write_bytes(data)
            overflow=p.evaluate("document.documentElement.scrollWidth-innerWidth")
            if overflow>0: print("Lebar berlebih",label,width,overflow)
            return data
        for f in sorted(Path(".").glob("Home-Labs-*.html")):
            name=f.stem[10:]
            reference.goto(f.resolve().as_uri())
            action=name.split("-")[0].lower()
            if action in ["katalog","deploy","custom"]:action="aplikasi"
            btn=reference.locator('[data-s="'+action+'"]').first
            if btn.is_visible() and btn.evaluate("el=>{const r=el.getBoundingClientRect();return el.contains(document.elementFromPoint(r.x+8,r.y+8))}"): btn.click(timeout=1400)
            if action=="aplikasi" and name.startswith("Custom") and reference.locator("#manual").is_visible():reference.click("#manual")
            print(name,reference.locator("body").inner_text()[:40].replace("\n"," "))
            for w,h in sizes:
                shots[name,w]=capture(reference,"acuan-"+name,w,h)
            if name=="Deploy-v6":
                reference.wait_for_selector("dialog#launch[open]")
                for w,h in sizes:
                    shots["Deploy",w]=capture(reference,"acuan-deploy",w,h)
            if name=="Android":
                for key,close in [("file","fmClose"),("storage","smClose")]:
                    reference.click(f'[data-s="{key}"]')
                    reference.wait_for_selector("#"+close)
                    for w,h in sizes:
                        shots[key,w]=capture(reference,"acuan-"+key,w,h)
                    reference.click("#"+close)
            if name=="Welcome-Admin-Glass-v5":
                reference.click("#start")
                for w,h in sizes:
                    shots["Setup",w]=capture(reference,"acuan-setup",w,h)
                reference.evaluate("show('login',true)")
                for w,h in sizes:
                    shots["Success",w]=capture(reference,"acuan-sukses",w,h)
        def compare(key,ref):
            for width in referenceWidths:
                page.set_viewport_size(dict(width=width,height=844 if width<640 else 900))
                page.wait_for_timeout(75)
                overflow=page.evaluate("""() => Math.max(...[document.documentElement,...document.querySelectorAll('dialog[open]')].map(e=>e.scrollWidth-e.clientWidth))""")
                print("Lebar",key,width,overflow,flush=True)
                assert overflow<=0,(key,width,overflow)
            for w,h in sizes:
                data=capture(page,key,w,h)
                actual=Image.open(BytesIO(data)).convert("RGB")
                original=Image.open(BytesIO(shots[ref,w])).convert("RGB")
                diff=ImageStat.Stat(ImageChops.difference(actual,original)).mean
                print("Selisih RGB",key,w,round(sum(diff)/3,2),flush=True)
        page.goto(url)
        page.wait_for_selector("#start")
        compare("welcome","Welcome-Admin-Glass-v5")
        page.click("#start")
        page.wait_for_selector("#confirm")
        compare("setup","Setup")
        password = secrets.token_urlsafe()
        for setup in (True, False):
            if not setup:
                compare("sukses","Success")
                page.reload()
                page.wait_for_selector("#user")
                assert not page.locator("#success").is_visible()
                compare("login","Login-Glass-v5")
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
        compare("dashboard","Android")
        for width in [320,639,640,1024,1920]:
            capture(page,"dashboard",width,780)
        for key,ref in [("aplikasi","Katalog-v10.3-Night"),("container","Container-v2.3-Night"),("database","Database-v1.2-Night"),("backup","Backup-v2-Night"),("pengaturan","Settings-v2-Night")]:
            page.click(f'[data-s="{key}"]')
            page.wait_for_selector("#launch h2")
            page.wait_for_timeout(350)
            compare(key,ref)
            if key=="aplikasi":
                compare("aplikasi-v9","Aplikasi-v9")
                page.locator("#launch .entry").filter(has_text="Jellyfin").first.get_by_text("Jellyfin",exact=True).first.click()
                page.wait_for_selector("#launch .detail")
                compare("deploy","Deploy")
                page.click('#launch button[aria-label="Kembali"]')
                page.wait_for_selector("#launch .entry")
            page.click('#launch button[aria-label="Kembali"]')
        for key,close in [("file","fmClose"),("storage","smClose")]:
            page.click(f'[data-s="{key}"]')
            page.wait_for_selector("#"+close)
            compare(key,key)
            page.click("#"+close)
        page.click('[data-s="aplikasi"]')
        page.get_by_role("button",name="＋ Custom",exact=True).click()
        page.get_by_role("button",name="Impor Compose",exact=True).wait_for()
        compare("custom","Custom-Install-v2-Night")
        for _ in range(2):
            page.click('#launch button[aria-label="Kembali"]')
        page.click('[data-s="terminal"]')
        page.wait_for_selector('#launch button[aria-label="Minimalkan"]')
        compare("terminal","Terminal-Server-v2.1-Night")
        page.click('#launch button[aria-label="Cari"]')
        page.get_by_placeholder("Cari keluaran").fill("uji")
        page.get_by_role("button",name="Tutup",exact=True).click()
        page.get_by_role("button",name="Opsi terminal").click()
        page.locator(".tty .dropList").wait_for()
        page.keyboard.press("Escape")
        page.locator(".tty .dropList").wait_for(state="hidden")
        page.click('#launch button[aria-label="Minimalkan"]')
        page.click('[data-s="terminal"]')
        page.wait_for_selector('#launch button[aria-label="Akhiri sesi"]')
        for f in sorted(Path("arsip").glob("Home-Labs-*.html")):
            reference.goto(f.resolve().as_uri())
            for w,h in sizes:
                capture(reference,"arsip-"+f.stem,w,h)
        assert not errors,errors
        browser.close()
    finally:
        server.terminate()
        server.wait()
