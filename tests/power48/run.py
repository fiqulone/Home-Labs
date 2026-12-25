import os, pexpect, subprocess, sys, tempfile
from pathlib import Path

if len(sys.argv)!=5 or os.geteuid()==0:
    raise SystemExit("run.py fs.ext4 kernel initrd test.tar")
base,kernel,initrd,payload=map(lambda p:Path(p).resolve(strict=True),sys.argv[1:])
guest=Path(__file__).resolve().with_name("guest")
with tempfile.TemporaryDirectory(dir=Path.cwd()) as folder:
    root=Path(folder)
    subprocess.run(["cp","--sparse=always",base,root/"fs"],check=True)
    for cmd in [f"write {guest} /root/power48","set_inode_field /root/power48 mode 0100700"]:
        subprocess.run(["debugfs","-w","-R",cmd,"fs"],cwd=root,check=True)
    subprocess.run(["mkfs.ext4","-q","-F","disk","512M"],cwd=root,check=True)
    for phase in ["backup","extract","sync","verify"]:
        opts=f"root=/dev/vda rw quiet console=ttyS0 init=/root/power48 hl-power48 cut={phase} panic=1"
        args=["-cpu","max","-m","600","-smp","1","-no-reboot","-kernel",str(kernel),"-initrd",str(initrd),"-append",opts,"-display","none","-serial","stdio","-monitor","none","-nic","none","-drive","file=fs,if=virtio,format=raw,snapshot=on","-drive",f"file={payload},if=virtio,format=raw,readonly=on","-drive","file=disk,if=virtio,format=raw"]
        machine=pexpect.spawn("qemu-system-x86_64",args,cwd=root,encoding="utf8",codec_errors="replace",timeout=400)
        machine.logfile_read=sys.stdout
        try:
            if phase!="verify":
                machine.expect_exact("PUTUS46 "+phase)
                machine.kill(9)
            else:
                machine.expect_exact("POWER48-DONE")
                assert all("RECOVERED "+p in machine.before for p in ("backup","extract","sync"))
                machine.expect(pexpect.EOF)
        finally:
            machine.close(force=True)
