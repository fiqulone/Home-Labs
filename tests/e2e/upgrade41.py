import http.client
import re
import json
import os
import secrets
import shutil
import socket
import subprocess
import sys
import tempfile
import time
from pathlib import Path

old=Path(sys.argv[1]).resolve()
from target42 import arch, python, runner
with tempfile.TemporaryDirectory() as tmp:
    home=Path(tmp)
    app=home/".local/bin/homelabs"
    app.parent.mkdir(parents=True)
    config=home/".config"
    state=config/"homelabs"
    env={k:v for k,v in os.environ.items() if not k.startswith("HL_")}
    env.update(HOME=tmp,XDG_CONFIG_HOME=str(config))
    cmd=[*python,"tools/install.py","--unit"]
    shutil.copyfile(old,app)
    app.chmod(0o700)
    assert subprocess.run(cmd,env=env).returncode!=0
    subprocess.run([*runner,app,"-init"],env=env,check=True)
    credentials={"username":"operator","password":secrets.token_urlsafe()}
    def verify(first):
        with socket.socket() as sock:
            sock.bind(("127.0.0.1",0))
            port=sock.getsockname()[1]
        srv=subprocess.Popen([*runner,app,"-port",str(port)],env=env)
        try:
            h=http.client.HTTPConnection("127.0.0.1",port,timeout=25)
            for _ in range(100):
                try:
                    h.connect()
                    break
                except ConnectionRefusedError:
                    time.sleep(.05)
            for path,status in [("setup",303 if first else 404),("login",204)]:
                h.request("POST","/_core/"+path,json.dumps(credentials),{"Origin":f"http://127.0.0.1:{port}"})
                res=h.getresponse()
                assert res.status==status,(path,res.status)
                res.read()
            cookie=res.getheader("Set-Cookie").split(";")[0]
            headers={"Origin":f"http://127.0.0.1:{port}","Cookie":cookie}
            if first:
                h.request("PATCH","/_core/settings",json.dumps({"unit":"Fahrenheit"}),headers)
                res=h.getresponse()
                assert res.status==200
                res.read()
            h.request("GET","/_core/settings",headers=headers)
            assert json.loads(h.getresponse().read())["preferences"]["unit"]=="Fahrenheit"
            h.close()
        finally:
            srv.terminate()
            srv.wait()
    verify(True)
    before=(state/"account").read_bytes()
    if os.getenv("HL_CHAIN50"):
        mid=Path(os.environ["HL_CHAIN50"]).resolve()
        intermediate=mid/"build"/("homelabs-linux-"+arch)
        saved49=app.with_name("homelabs.v49")
        cmd50=[*python,mid/"tools/install.py","--unit"]
        subprocess.run([*cmd50,"--upgrade"],env=env,check=True)
        assert saved49.read_bytes()==old.read_bytes() and app.read_bytes()==intermediate.read_bytes()
        verify(False)
        subprocess.run([*cmd,"--upgrade"],env=env,check=True)
        assert app.read_bytes()==Path("build/homelabs-linux-"+arch).read_bytes()
        verify(False)
        subprocess.run([*cmd,"--rollback","v50"],env=env,check=True)
        assert app.read_bytes()==intermediate.read_bytes()
        verify(False)
        subprocess.run([*cmd50,"--rollback","v49"],env=env,check=True)
        assert app.read_bytes()==old.read_bytes()
        verify(False)
        subprocess.run([*cmd,"--upgrade"],env=env,check=True)
        verify(False)
        assert app.read_bytes()==Path("build/homelabs-linux-"+arch).read_bytes() and before==(state/"account").read_bytes()
        print("CHAIN OK",arch)
        sys.exit(0)
    backup=app.with_name("homelabs."+ (sys.argv[2] if len(sys.argv)>2 else "v40"))
    backup.write_text("keep")
    assert subprocess.run([*cmd,"--upgrade"],env=env).returncode!=0
    assert backup.read_text()=="keep" and app.read_bytes()==old.read_bytes()
    backup.unlink()
    for _ in range(2):
        subprocess.run([*cmd,"--upgrade"],check=True,env=env)
    assert backup.read_bytes()==old.read_bytes()
    assert app.read_bytes()==Path("build/homelabs-linux-"+arch).read_bytes()
    verify(False)
    label=backup.suffix[1:]
    version=subprocess.check_output([*runner,app,"-version"],env=env,text=True)
    saved=app.with_name("homelabs."+re.search(r"\bv\d+\b",version).group())
    saved.write_text("keep")
    assert subprocess.run([*cmd,"--rollback",label],env=env).returncode!=0
    assert saved.read_text()=="keep" and app.read_bytes()==Path("build/homelabs-linux-"+arch).read_bytes()
    saved.unlink()
    subprocess.run([*cmd,"--rollback",label],check=True,env=env)
    assert saved.read_bytes()==Path("build/homelabs-linux-"+arch).read_bytes()
    assert backup.read_bytes()==app.read_bytes()==old.read_bytes()
    verify(False)
    subprocess.run([*cmd,"--upgrade"],check=True,env=env)
    verify(False)
    subprocess.run([*cmd,"--remove"],check=True,env=env)
    assert before==(state/"account").read_bytes() and backup.exists() and not app.exists()
    print("UPGRADE OK")
