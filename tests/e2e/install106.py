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
template = (root / "tools/homelabs.service").read_text()
assert "#Environment=HL_POWER=1" in template
assert "#Environment=HL_HOSTNAME=1" in template
assert not re.search(r"^Environment=HL_(POWER|HOSTNAME)=", template, re.M)
arch = {"x86_64": "amd64", "aarch64": "arm64", "arm64": "arm64"}[platform.machine()]
rel = "build/homelabs-linux-" + arch

with tempfile.TemporaryDirectory() as d:
    base = Path(d)
    project = base / "project"
    home = base / "home"
    (project / "tools").mkdir(parents=True)
    (project / "build").mkdir()
    home.mkdir()
    installer = (root / "tools/install.py").read_text()
    old = b"home-labs-v105-test-binary"
    old_digest = hashlib.sha256(old).hexdigest()
    pattern = r"(v105=\{'amd64': ')[0-9a-f]{64}(', 'arm64': ')[0-9a-f]{64}('\})"
    patched, count = re.subn(pattern, r"\g<1>" + old_digest + r"\g<2>" + old_digest + r"\g<3>", installer)
    assert count == 1
    (project / "tools/install.py").write_text(patched)
    fake = b"home-labs-v106-test-binary"
    (project / rel).write_bytes(fake)
    (project / "SHA256SUMS").write_text(hashlib.sha256(fake).hexdigest() + "  " + rel + "\n")
    env = dict(os.environ, HOME=str(home), XDG_CONFIG_HOME=str(home / ".config"))
    env.pop("HL_POWER", None)
    env.pop("HL_HOSTNAME", None)
    cmd = [sys.executable, str(project / "tools/install.py")]
    app = home / ".local/bin/homelabs"
    unit = home / ".config/systemd/user/homelabs.service"

    def run(*flags, extra=None):
        return subprocess.run([*cmd, *flags], env=dict(env, **(extra or {})), capture_output=True, text=True)

    result = run("--power")
    assert result.returncode != 0 and "--unit" in result.stderr and not app.exists() and not unit.exists(), result.stderr
    result = run("--unit", extra={"HL_POWER": "1", "HL_HOSTNAME": "1"})
    assert result.returncode == 0, result.stderr
    assert app.read_bytes() == fake
    assert "HL_POWER" not in unit.read_text() and "HL_HOSTNAME" not in unit.read_text()
    assert "nonaktif bawaan" in result.stdout
    default_unit = unit.read_bytes()

    result = run("--unit", "--power")
    assert result.returncode == 0, result.stderr
    assert "Environment=HL_POWER=1" in unit.read_text()
    assert "HL_HOSTNAME" not in unit.read_text()
    assert "daemon-reload" in result.stdout
    result = run("--unit")
    assert result.returncode == 0 and "Environment=HL_POWER=1" in unit.read_text(), result.stderr
    result = run("--upgrade", "--unit")
    assert result.returncode == 0 and "Environment=HL_POWER=1" in unit.read_text(), result.stderr
    result = run("--unit", "--hostname")
    assert result.returncode == 0, result.stderr
    assert "Environment=HL_POWER=1" in unit.read_text()
    assert "Environment=HL_HOSTNAME=1" in unit.read_text()
    result = run("--unit", "--no-power")
    assert result.returncode == 0, result.stderr
    assert "Environment=HL_POWER=0" in unit.read_text()
    assert "Environment=HL_HOSTNAME=1" in unit.read_text()
    assert "nonaktif eksplisit" in result.stdout
    result = run("--unit", "--power", "--no-hostname")
    assert result.returncode == 0, result.stderr
    assert "Environment=HL_POWER=1" in unit.read_text()
    assert "Environment=HL_HOSTNAME=0" in unit.read_text()
    chosen = unit.read_bytes()

    app.write_bytes(old)
    result = run("--upgrade", "--unit")
    assert result.returncode == 0, result.stderr
    assert app.read_bytes() == fake
    assert (app.parent / "homelabs.v105").read_bytes() == old
    assert unit.read_bytes() == chosen
    result = run("--rollback", "v105", "--power")
    assert result.returncode != 0 and app.read_bytes() == fake and unit.read_bytes() == chosen, result.stderr
    result = run("--rollback", "v105", "--unit")
    assert result.returncode == 0, result.stderr
    assert app.read_bytes() == old
    assert unit.read_bytes() == chosen
    result = run("--upgrade")
    assert result.returncode == 0 and app.read_bytes() == fake and unit.read_bytes() == chosen, result.stderr

    result = run("--remove", "--unit", "--power")
    assert result.returncode != 0 and app.exists() and unit.read_bytes() == chosen, result.stderr
    result = run("--remove", "--unit")
    assert result.returncode == 0 and not app.exists() and not unit.exists(), result.stderr

    unit.parent.mkdir(parents=True, exist_ok=True)
    unit.write_text("[Service]\nExecStart=/bin/true\n")
    result = run("--unit", "--power")
    assert result.returncode != 0 and not app.exists(), result.stderr
    assert unit.read_text() == "[Service]\nExecStart=/bin/true\n"
    result = run("--remove", "--unit")
    assert result.returncode != 0 and unit.exists(), result.stderr
    unit.unlink()
    target = base / "target.service"
    target.write_bytes(default_unit)
    unit.symlink_to(target)
    result = run("--unit", "--power")
    assert result.returncode != 0 and not app.exists() and target.read_bytes() == default_unit, result.stderr
    unit.unlink()

    result = run("--unit", "--hostname")
    assert result.returncode == 0, result.stderr
    assert "HL_POWER" not in unit.read_text()
    assert "Environment=HL_HOSTNAME=1" in unit.read_text()
    print("INSTALL106 OK HL_POWER/HL_HOSTNAME opt-in")
