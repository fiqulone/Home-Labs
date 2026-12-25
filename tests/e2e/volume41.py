import os
import sys
import secrets
import sqlite3
from pathlib import Path
from playwright.sync_api import sync_playwright

url=sys.argv[1]
home=Path(sys.argv[2])
assert url.startswith("http://127.0.0.1:") and (home/".homelabs-volume").is_file()
with sync_playwright() as pw:
    b=pw.chromium.launch(executable_path=os.getenv("CHROMIUM"))
    p=b.new_page(viewport={"width":360,"height":780})
    p.set_default_timeout(int(os.getenv("HL_BROWSER_TIMEOUT_MS","6500")))
    errors=[]
    p.on("pageerror",lambda e:errors.append(str(e)))
    p.goto(url)
    p.click("#start")
    password=secrets.token_urlsafe()
    for first in (True,False):
        p.fill("#user","operator")
        p.fill("#pass",password)
        if first:
            p.fill("#confirm",password)
        p.click("#submit")
        p.wait_for_url(url+("/login" if first else "/"))
    p.wait_for_selector("#ramLoad")
    def button(name):
        p.locator("#launch").get_by_role("button",name=name,exact=True).click()
    p.click('[data-s="aplikasi"]')
    p.get_by_text("Paperless-ngx",exact=True).first.click()
    secret=p.get_by_label("Kata sandi awal admin Paperless-ngx",exact=False)
    secret.fill("singkat")
    button("Tinjau pemasangan")
    p.get_by_text("Gunakan 12–128 karakter ASCII tanpa spasi atau tanda dolar.",exact=True).wait_for()
    value=secrets.token_hex(14)
    secret.fill(value)
    with p.expect_response("**/_core/deployments/validate") as pending:
        button("Tinjau pemasangan")
    reply=pending.value
    assert reply.status==503 and value not in reply.text()
    assert value not in p.locator("body").inner_text()
    button("Kembali")
    p.get_by_text("Paperless-ngx",exact=True).first.click()
    assert secret.input_value()==""
    button("Kembali")
    button("Kembali")
    p.click('[data-s="database"]')
    button("＋ Tambah")
    button("Buat berkas SQLite")
    p.get_by_placeholder("Nama database",exact=True).fill("notes")
    with p.expect_response(lambda r:r.request.method=="POST" and r.url==url+"/_core/databases/sqlite/files") as created:
        button("Buat database")
    assert created.value.ok,created.value.status
    p.locator("#launch .entry").filter(has_text="notes").wait_for()
    root=home/"database/SQLite"
    with sqlite3.connect(root/"notes.db") as db:
        db.executescript("create table sample(n integer);insert into sample values(41);")
    p.locator("#launch .entry").filter(has_text="notes").click()
    p.get_by_text("sample",exact=True).wait_for()
    button("sample")
    assert p.locator(".sqlPreview td").inner_text()=="41"
    assert p.request.get(url+"/_core/databases/sqlite/files/notes?table=sqlite_schema").status==404
    assert p.request.get(url+"/_core/databases/sqlite/files/notes?table=sample&offset=-1").status==400
    field=p.get_by_placeholder("Cari isi tabel")
    field.fill("kosong")
    field.press("Enter")
    p.get_by_text("Tidak ada baris.",exact=True).wait_for()
    field.fill("41")
    field.press("Enter")
    p.locator(".sqlPreview th button").click()
    p.locator('.sqlPreview th[aria-sort="ascending"]').wait_for()
    assert p.locator(".sqlPreview td").inner_text()=="41"
    button("Hapus berkas")
    p.wait_for_selector("dialog[open] input")
    p.fill("dialog[open] input","salah")
    assert p.locator("dialog[open] button[type=submit]").is_disabled()
    p.keyboard.press("Escape")
    button("Kembali")
    button("Kembali")
    button("Kembali")
    p.click('[data-s="backup"]')
    button("＋ Buat")
    button("Buat cadangan")
    button("Mulai backup")
    p.get_by_text("Cadangan tersimpan.").wait_for()
    p.locator("#launch .entry").filter(has_text="notes").click()
    button("Verifikasi")
    p.get_by_text("Integritas valid.").wait_for()
    p.get_by_placeholder("Nama database baru").fill("salinan")
    p.locator("#launch .detail .primary").click()
    key=p.locator(".restoreReview code").inner_text()
    p.get_by_placeholder("ID cadangan").fill(key)
    button("Pulihkan sekarang")
    p.get_by_text("Pemulihan selesai",exact=False).wait_for()
    with sqlite3.connect(f"file:{root}/salinan.db?mode=ro",uri=True) as db:
        assert db.execute("select n from sample").fetchall()==[(41,)]
    for op in ("preview","download"):
        res=p.request.get(url+"/_core/files/"+op+"?volume=home&path=Files/note.txt")
        assert res.status==200 and b"isi41" in res.body()
    assert p.request.get(url+"/_core/files?volume=home&path=backup").status==403
    button("Jadwal")
    button("＋ Jadwal")
    button("Frekuensi")
    p.get_by_role("option",name="Mingguan",exact=True).click()
    button("Hari")
    p.get_by_role("option",name="Jumat",exact=True).click()
    button("Buat jadwal")
    p.locator("#launch .entry").filter(has_text="Setiap Jumat").wait_for()
    rows=p.request.get(url+"/_core/backups/schedules").json()
    assert len(rows)==1 and rows[0]["day"]=="Jumat"
    if os.getenv("HL_BROWSER_LARGE49")=="1":
        p.set_default_timeout(25000)
        p.reload()
        p.wait_for_selector("#ramLoad")
        folder=home/"Files"/"large49"
        folder.mkdir()
        dev=p.context.new_cdp_session(p)
        dev.send("Performance.enable")
        p.click('[data-s="file"]')
        p.locator(".fmLine").filter(has_text="Files").first.click()
        count=0
        for size in (10000,50000,99999):
            for i in range(count,size):
                (folder/f"entry{i:06d}").touch()
            if count:
                p.click("#fmRefresh")
                assert p.input_value("#fmSearch")==f"entry{count-1:06d}"
                p.fill("#fmSearch","")
            else:
                p.locator(".fmLine").filter(has_text="large49").first.click()
            count=size
            p.locator("#fmCount").filter(has_text=f"1–1000 dari {size}").wait_for()
            for _ in range(6):
                p.get_by_text("Tampilkan lainnya",exact=True).click()
            p.get_by_text("Berikutnya",exact=True).click()
            p.locator("#fmCount").filter(has_text=f"1001–2000 dari {size}").wait_for()
            dev.send("HeapProfiler.collectGarbage")
            metrics={m["name"]:m["value"] for m in dev.send("Performance.getMetrics")["metrics"]}
            print(size,"JS heap MiB",round(metrics["JSHeapUsedSize"]/1048576,2),flush=True)
            p.fill("#fmSearch",f"entry{size-1:06d}")
            p.locator("#fmCount").filter(has_text="1 hasil").wait_for()
    assert not errors,errors
    b.close()
