import os
import subprocess
from target42 import python, runner
import tempfile
from pathlib import Path

with tempfile.TemporaryDirectory() as d:
    home = Path(d)
    env = dict(os.environ, HOME=d, XDG_CONFIG_HOME=str(home/".config"))
    cmd = [*python,"tools/install.py","--unit"]
    app = home/".local/bin/homelabs"
    unit = home/".config/systemd/user/homelabs.service"
    state = home/".config/homelabs/account"
    for _ in range(2):
        subprocess.run(cmd,env=env,check=True)
    assert app.is_file() and unit.is_file()
    subprocess.run([*runner,app,"-init"],env=env,check=True)
    assert state.read_text()=="pending"
    for flags in [["-listen-ip","0.0.0.0"],["-listen-ip","192.168.1.20"],["-tls-key","absent"],["-hostname","bad"]]:
        result=subprocess.run([*runner,app,*flags],env=env,timeout=4)
        assert result.returncode!=0
    subprocess.run([*cmd,"--remove"],env=env,check=True)
    assert not app.exists() and not unit.exists() and state.read_text()=="pending"
    app.write_text("keep")
    assert subprocess.run(cmd,env=env).returncode!=0
    assert app.read_text()=="keep"
    print("INSTALL OK")
