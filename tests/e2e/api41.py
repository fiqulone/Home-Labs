import http.client
import json
import os
import re
import secrets
import socket
import subprocess
import tempfile
import time
from pathlib import Path

binary = Path(os.getenv("HL_BINARY","build/homelabs-linux-amd64")).resolve()
routes = re.findall(r"^\| (GET|POST|PATCH|DELETE) \| `(/_core/[^`]+)`",Path("docs/PENAMAAN-API.md").read_text(),re.M)
assert len(set(routes))==len(routes)==118
with tempfile.TemporaryDirectory() as tmp:
    with socket.socket() as sock:
        sock.bind(("127.0.0.1",0))
        port=sock.getsockname()[1]
    origin=f"http://127.0.0.1:{port}"
    args=[binary,"-state",Path(tmp)/"state","-port",str(port)]
    env={k:v for k,v in os.environ.items() if not k.startswith("HL_")}
    subprocess.run([*args,"-init"],env=env,check=True)
    srv=subprocess.Popen(args,env=env)
    cookie=""
    credentials={"username":"operator","password":secrets.token_urlsafe()}
    def call(method,path,body=None,source=origin):
        global cookie
        conn=http.client.HTTPConnection("127.0.0.1",port,timeout=int(os.getenv("HL_TEST_API_TIMEOUT","6")))
        try:
            headers={"Origin":source,"Cookie":cookie,"Content-Type":"application/json"}
            conn.request(method,path,None if method=="GET" else json.dumps(body or {}),headers)
            res=conn.getresponse()
            if path=="/_core/login" and res.status==204:
                cookie=res.getheader("Set-Cookie").split(";")[0]
            if res.getheader("Content-Type","").startswith("text/event-stream"):
                assert res.readline().startswith((b"id:",b"event:"))
            else:
                data=res.read()
                assert not data.startswith(b"<!doctype") and credentials["password"].encode() not in data
                if res.status==200 and res.getheader("Content-Type","").startswith("application/json"):
                    result=json.loads(data)
                    if path=="/_core/apps":
                        expected=set(json.loads(Path("internal/httpapi/recipes.json").read_text())) | {"qucloud","networkserver"}
                        assert len(result)==len(expected)==27 and {app["id"] for app in result}==expected
                    if path=="/_core/updates":
                        assert result["current"]==int(re.search(rb"v(\d+)",subprocess.check_output([binary,"-version"])).group(1))
            return res.status
        finally:
            conn.close()
    try:
        for _ in range(80):
            try:
                if call("GET","/_core/session")==401:
                    break
            except ConnectionRefusedError:
                time.sleep(.05)
        for method,pattern in sorted(routes,key=lambda pair:pair[1]=="/_core/logout"):
            path=pattern.replace("databases/{id}/files","databases/sqlite/files").replace("apps/{id}","apps/jellyfin")
            path=re.sub(r"\{[^}]+\}","absent",path)
            if method!="GET":
                assert call(method,path,source="http://localhost:9999")==403,pattern
            code=call(method,path,credentials if path in ["/_core/login","/_core/setup"] else None)
            print(method,pattern,code)
            assert code not in (401,405,500),pattern
            if path in ("/_core/setup","/_core/logout"):
                assert code==303
            if path=="/_core/login":
                assert code==204 and cookie
            if path=="/_core/session":
                assert code==200
        assert call("GET","/_core/session")==401
    finally:
        srv.terminate()
        srv.wait()
