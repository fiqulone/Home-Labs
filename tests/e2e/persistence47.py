import http.client
import json
import os
import secrets
import socket
import subprocess
import tempfile
import time
from pathlib import Path
import psutil

binary=Path(os.getenv("HL_BINARY","build/homelabs-linux-amd64")).resolve()
env={k:v for k,v in os.environ.items() if not k.startswith("HL_")}
with tempfile.TemporaryDirectory() as tmp:
    with socket.socket() as s:
        s.bind(("127.0.0.1",0))
        port=s.getsockname()[1]
    origin=f"http://127.0.0.1:{port}"
    args=[binary,"-state",Path(tmp)/"state","-port",str(port)]
    subprocess.run([*args,"-init"],env=env,check=True)
    user={"username":"operator","password":secrets.token_urlsafe()}
    cookie=""
    def request(method,name,status,payload=None):
        global cookie
        h=http.client.HTTPConnection("127.0.0.1",port,timeout=60)
        try:
            h.request(method,"/_core/"+name,json.dumps(payload) if payload else None,{"Origin":origin,"Cookie":cookie,"Content-Type":"application/json"})
            res=h.getresponse()
            assert res.status==status,(name,res.status)
            if name=="login":
                cookie=res.getheader("Set-Cookie").split(";")[0]
            if name=="events":
                assert res.readline().startswith((b"id:",b"event:"))
                return res
            raw=res.read()
            assert user["password"].encode() not in raw
            if status==200:
                return json.loads(raw)
        finally:
            h.close()
    for first in [True,False]:
        start=time.monotonic()
        proc=subprocess.Popen(args,env=env)
        try:
            for attempt in range(400):
                try:
                    request("GET","session",401)
                    break
                except ConnectionRefusedError:
                    time.sleep(.01)
            else:
                raise RuntimeError("startup")
            print("startup ms",round((time.monotonic()-start)*1000))
            request("POST","setup",303 if first else 404,user)
            request("GET","session",401)
            request("POST","login",204,user)
            prefs={"serverName":"Lab 47","unit":"Fahrenheit","clock":"12 jam","zone":"UTC","backupRetention":14}
            if first:
                request("PATCH","settings",200,prefs)
                for bad,status in [({"theme":"light"},422),({"timeout":15},403),({"backupRetention":0},422),({"serverName":" "},422)]:
                    request("PATCH","settings",status,bad)
            data=request("GET","settings",200)
            assert data["theme"]=="night" and prefs.items()<=data["preferences"].items()
            if not first:
                p=psutil.Process(proc.pid)
                def measure(label):
                    p.cpu_percent()
                    time.sleep(6)
                    print(label,"CPU %",p.cpu_percent(),"RSS MiB",round(p.memory_info().rss/1048576,2),"threads",p.num_threads())
                measure("idle")
                streams=[request("GET","events",200) for _ in range(3)]
                measure("3 SSE")
                for stream in streams:
                    stream.close()
                measure("closed")
                if os.getenv("HL_TABS47")=="1":
                    from playwright.sync_api import sync_playwright
                    with sync_playwright() as driver:
                        browser=driver.chromium.launch(executable_path=os.getenv("CHROMIUM"))
                        context=browser.new_context()
                        context.add_cookies([dict(name="hl_session",value=cookie.split("=",1)[1],url=origin,httpOnly=True)])
                        requests=[]
                        context.on("request",lambda event:requests.append(event.url.split("?")[0]))
                        tabs=[]
                        for width in [360,768,1366]:
                            tab=context.new_page()
                            tab.set_viewport_size({"width":width,"height":850})
                            tabs.append(tab)
                            tab.goto(origin)
                            tab.locator("#ramLoad").filter(has_text="/").wait_for()
                        before=len(requests)
                        p.cpu_percent()
                        tabs[-1].wait_for_timeout(10000)
                        streams=requests.count(origin+"/_core/events")
                        print("3 tabs RSS MiB",round(p.memory_info().rss/1048576,2),"CPU %",p.cpu_percent(),"initial",before,"next 10s",len(requests)-before,"SSE",streams)
                        assert streams==3
                        for tab in tabs:
                            tab.close()
                        for cycle in range(int(os.getenv("HL_TAB_CYCLES","0"))):
                            group=[context.new_page() for _ in range(3)]
                            for tab in group:
                                tab.goto(origin)
                                tab.locator("#ramLoad").filter(has_text="/").wait_for()
                            for tab in group:
                                tab.close()
                            time.sleep(.3)
                            print("cycle",cycle+1,"RSS",round(p.memory_info().rss/1048576,2),"threads",p.num_threads(),"fd",p.num_fds())
                            assert requests.count(origin+"/_core/events")==3*(cycle+2)
                        browser.close()
                        measure("tabs closed")
                request("POST","logout",303)
                request("GET","settings",401)
        finally:
            proc.terminate()
            proc.wait(timeout=30)
    print("PERSISTENCE OK")
