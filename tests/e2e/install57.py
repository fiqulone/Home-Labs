import hashlib
import os
import platform
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

root = Path(__file__).resolve().parents[2]
installer = (root / "tools/install.py").read_text()
panel = int(re.search(r"panelVersion = (\d+)", (root / "internal/httpapi/version.go").read_text()).group(1))
assert panel == 63
assert "PANEL_VERSION = %d" % panel in installer
assert "Home Labs v%d · Linux" % panel in (root / "web/src/Modules.vue").read_text()
arch = {"x86_64": "amd64", "aarch64": "arm64", "arm64": "arm64"}[platform.machine()]
rel = "build/homelabs-linux-" + arch
known58 = re.search(r"v62={'amd64': '([0-9a-f]{64})', 'arm64': '([0-9a-f]{64})'\}", installer)
assert known58

with tempfile.TemporaryDirectory() as d:
    base = Path(d)
    project = base / "project"
    home = base / "home"
    (project / "tools").mkdir(parents=True)
    (project / "build").mkdir()
    home.mkdir()
    shutil.copy(root / "tools/install.py", project / "tools/install.py")
    env = dict(os.environ, HOME=str(home), XDG_CONFIG_HOME=str(home / ".config"))
    cmd = [sys.executable, str(project / "tools/install.py")]
    app = home / ".local/bin/homelabs"
    fake = b"home-labs-v63-test-binary"
    (project / rel).write_bytes(fake)
    digest = hashlib.sha256(fake).hexdigest()

    (project / "SHA256SUMS").write_text("")
    result = subprocess.run(cmd, env=env, capture_output=True, text=True)
    assert result.returncode != 0 and "SHA256SUMS" in result.stderr and not app.exists(), result.stderr

    (project / "SHA256SUMS").write_text("0" * 64 + "  ./" + rel + "\n")
    result = subprocess.run(cmd, env=env, capture_output=True, text=True)
    assert result.returncode != 0 and "tidak cocok" in result.stderr and not app.exists(), result.stderr

    (project / "SHA256SUMS").write_text(digest + "  " + rel + "\n")
    subprocess.run([*cmd, "--unit"], env=env, check=True, capture_output=True)
    assert app.read_bytes() == fake
    subprocess.run([*cmd, "--remove"], env=env, check=True, capture_output=True)
    assert not app.exists()

    app.parent.mkdir(parents=True, exist_ok=True)
    app.write_text("keep")
    result = subprocess.run([*cmd, "--remove"], env=env, capture_output=True, text=True)
    assert result.returncode != 0 and app.read_text() == "keep", result.stderr
    app.unlink()

    shipped = root / rel
    expected58 = known58.group(1 if arch == "amd64" else 2)
    if shipped.is_file() and hashlib.sha256(shipped.read_bytes()).hexdigest() == expected58:
        shutil.copy(shipped, app)
        result = subprocess.run(cmd, env=env, capture_output=True, text=True)
        assert result.returncode != 0 and app.read_bytes() == shipped.read_bytes(), result.stderr
        subprocess.run([*cmd, "--upgrade"], env=env, check=True, capture_output=True)
        assert app.read_bytes() == fake
        assert (app.parent / "homelabs.v62").read_bytes() == shipped.read_bytes()
        subprocess.run([*cmd, "--rollback", "v62"], env=env, check=True, capture_output=True)
        assert app.read_bytes() == shipped.read_bytes()
        assert (app.parent / "homelabs.v63").read_bytes() == fake
        print("INSTALL63 OK upgrade+rollback v62")
    else:
        print("INSTALL63 OK biner v62 tidak tersedia, upgrade dilewati")
