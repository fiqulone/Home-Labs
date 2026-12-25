import hashlib
import os
import platform
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

root = Path(__file__).resolve().parents[2]
arch = {"x86_64": "amd64", "aarch64": "arm64"}[platform.machine()]
rel = "build/homelabs-linux-" + arch
prior = Path(sys.argv[1]).resolve()
current = root / rel


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


with tempfile.TemporaryDirectory(dir=root.parent) as work:
    project = Path(work) / "project"
    home = Path(work) / "home"
    (project / "tools").mkdir(parents=True)
    (project / "build").mkdir()
    home.mkdir()
    installer = project / "tools/install.py"
    shutil.copy2(root / "tools/install.py", installer)
    shutil.copy2(current, project / rel)
    (project / "SHA256SUMS").write_text(f"{digest(current)}  {rel}\n")
    env = {"HOME": str(home), "XDG_CONFIG_HOME": str(home / ".config"), "PATH": os.environ["PATH"]}
    binary = home / ".local/bin/homelabs"
    unit = home / ".config/systemd/user/homelabs.service"

    def check(expected, *args):
        subprocess.run([sys.executable, installer, "--unit", *args], env=env, check=True, stdout=subprocess.PIPE)
        assert digest(binary) == digest(expected)
        assert unit.is_file()
        print(subprocess.check_output([binary, "-version"], env=env, text=True).strip())

    check(current)
    initial = unit.read_bytes()
    shutil.copy2(prior, binary)
    check(current, "--upgrade")
    assert digest(binary.with_name("homelabs.v106")) == digest(prior)
    check(prior, "--rollback", "v106")
    check(current, "--upgrade")
    assert unit.read_bytes() == initial
    print("INSTALL107 OK", arch)
