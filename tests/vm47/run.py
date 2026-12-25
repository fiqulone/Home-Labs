import argparse
import hashlib
import os
from pathlib import Path
import re
import shutil
import subprocess
import tarfile
import tempfile
import pexpect
import sys

parser=argparse.ArgumentParser()
parser.add_argument("ext4",type=Path)
parser.add_argument("kernel",type=Path)
parser.add_argument("initrd",type=Path)
parser.add_argument("guest_tar",type=Path)
args=parser.parse_args()
files=Path(__file__).resolve().parent
project=files.parents[1]
for item in vars(args).values():
    if not item.is_file() or item.is_symlink():
        parser.error("Gunakan berkas biasa khusus VM.")
if os.geteuid()==0:
    parser.error("Jalankan dari akun Linux biasa.")
binary="build/homelabs-linux-amd64"
checksum=hashlib.sha256((project/binary).read_bytes()).hexdigest()
assert checksum+"  ./"+binary in (project/"SHA256SUMS").read_text().splitlines()
with tempfile.TemporaryDirectory(dir=Path.cwd()) as tmp:
    work=Path(tmp)
    subprocess.run(["cp","--sparse=always",args.ext4,work/"fs"],check=True)
    for name in ["commands","guest","init","dockerlab","lab.service"]:
        shutil.copyfile(files/name,work/name)
    subprocess.run(["debugfs","-w","-f","commands","fs"],cwd=work,check=True)
    subprocess.run(["go","test","-buildvcs=false","-c","-o",work/"check","./internal/httpapi"],cwd=project,env=dict(os.environ,CGO_ENABLED="0",GOARCH="amd64",GOOS="linux"),check=True)
    with tarfile.open(work/"pkg.tar","w") as pkg:
        for name in ["tools/install.py",binary,"SHA256SUMS"]:
            pkg.add(project/name,arcname=name)
    with tarfile.open(work/"payload","w") as data:
        for name in ["pkg.tar","check","init","dockerlab"]:
            data.add(work/name,arcname=name)
        data.add(args.guest_tar,arcname="guest.tar")
    masks=["apparmor","systemd-networkd","systemd-networkd-wait-online","systemd-timesyncd","systemd-resolved","serial-getty@ttyS0","systemd-firstboot","systemd-journal-catalog-update","ldconfig"]
    kernel="root=/dev/vda rw console=ttyS0 earlyprintk=serial net.ifnames=0 random.trust_cpu=on hlvm47 systemd.mask=systemd-networkd.socket audit=0 systemd.firstboot=no"
    kernel+="".join(" systemd.mask="+unit+".service" for unit in masks)
    cmd=["-cpu","qemu64","-smp","1","-m","960","-kernel",str(args.kernel.resolve()),"-initrd",str(args.initrd.resolve()),"-append",kernel,"-vga","none","-display","none","-serial","stdio","-monitor","none","-nic","none","-drive","file=fs,if=virtio,format=raw","-drive","file=payload,if=virtio,format=raw,readonly=on"]
    records=[]
    for phase in ["HL41-POWER-CUT","VM-FINISH"]:
        vm=pexpect.spawn("qemu-system-x86_64",cmd,cwd=work,encoding="utf8",codec_errors="replace",timeout=1500)
        vm.logfile_read=sys.stdout
        try:
            vm.expect_exact(phase)
            records.append(vm.before)
            if phase=="HL41-POWER-CUT":
                vm.kill(9)
            else:
                vm.expect(pexpect.EOF)
        finally:
            vm.close(force=True)
    log="".join(records).replace("\r","")
    boots=set(re.findall(r"systemd\n([0-9a-f-]{36})\nSessions=[^\n]*\nLinger=yes\nactive\nHTTP/1.0 401",log))
    assert len(boots)>=3,boots
    for name in ["TestFaults41","TestPower41","TestStackRestore44","TestLab35Engine"]:
        assert "--- PASS: "+name in log,name
    assert "--- FAIL:" not in log and "+ systemctl restart docker" in log
