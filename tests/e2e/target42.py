import os
import platform
import subprocess
import sys
from pathlib import Path

arch={"x86_64":"amd64","aarch64":"arm64"}[platform.machine()]
runner=[]
python=[sys.executable]
if os.getenv("HL_TEST_ARM64_PYTHON"):
    runner=[str(Path(os.environ["HL_TEST_QEMU"]).resolve())]
    root=Path(os.environ["HL_TEST_ARM64_PYTHON"]).resolve()
    python=[*runner,"-L",root,"-E",f"PYTHONHOME={root}/usr","-E",f"LD_LIBRARY_PATH={root}/usr/lib/aarch64-linux-gnu",root/"usr/bin/python3.13"]
    assert subprocess.check_output([*python,"-c","import platform; print(platform.machine())"]).strip()==b"aarch64"
    arch="arm64"
