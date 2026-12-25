import os,sys,subprocess,tempfile,shutil,lzma,re,fcntl
from pathlib import Path
import pexpect
src=Path(__file__).resolve().parent
lab=Path(sys.argv[1]).resolve()
mode=sys.argv[2] if len(sys.argv)>2 else "power"
assert mode in ("docker","registry","power","exchange","before","mysql","maria","system","pull51","installed51","premeta53")
docker=mode!="power"
if os.geteuid()==0:raise SystemExit("Gunakan akun biasa")
if os.environ.get("HL_QEMU_LOCK"):
 lock=open(os.environ["HL_QEMU_LOCK"],"a")
 fcntl.flock(lock,fcntl.LOCK_EX)
with tempfile.TemporaryDirectory(dir=lab) as tmp:
 root=Path(tmp)
 fs=root/"fs"
 for d in ["bin","dev","proc","sys","mnt","root","tmp","run","usr","etc","var","sbin"]:
  (fs/d).mkdir(parents=True)
 for name,target in [(lab/"usr/bin/busybox","bin/busybox"),(lab/"check","check"),(src/"init","init")]:
  shutil.copyfile(name,fs/target)
  (fs/target).chmod(0o755)
 if docker:shutil.copyfile(src/"docker50",fs/"docker50")
 if docker:shutil.copyfile(src/"system",fs/"system")
 if docker:shutil.copyfile(src/"maria",fs/"maria")
 if docker:shutil.copyfile(src/"mysql",fs/"mysqltest")
 if not docker:
  for path in ["usr/bin/lsblk","usr/lib64/ld-linux-x86-64.so.2"]:
   target=fs/path.removeprefix("usr/")
   target.parent.mkdir(exist_ok=True)
   shutil.copy2(lab/path,target)
  shutil.copytree(lab/"usr/lib/x86_64-linux-gnu",fs/"lib/x86_64-linux-gnu")
 module=next(lab.glob('usr/lib/modules/**/virtio_blk.ko.xz'),None)
 if module:
  (fs/"virtio_blk.ko").write_bytes(lzma.decompress(module.read_bytes()))
 subprocess.run("find . -print0 | cpio --null -o -H newc >../initrd",shell=True,cwd=fs,check=True)
 subprocess.run(["mke2fs","-t","ext4","-q","-F","disk","768M"],cwd=root,check=True)
 boots=set()
 for phase in (["premeta53","inspect53"] if mode=="premeta53" else ["installed51","remove51","finish51"] if mode=="installed51" else ["pull51","retry51"] if mode=="pull51" else ["restart","shutdown"] if mode=="system" else ([mode,"recovery"] if mode in ("exchange","before") else [mode]) if docker else ["sql","backup","extract","sync","verify"]):
  firmware=Path(os.environ.get("HL_QEMU_ROOT",lab))
  args=["-L",str(firmware/"usr/share/qemu"),"-bios",str(firmware/"usr/share/seabios/bios-256k.bin"),"-cpu","max","-m","768","-smp","1","-no-reboot","-kernel",str(next(lab.glob("boot/vmlinuz*"))),"-initrd","initrd","-append","console=ttyS0 quiet panic=1 random.trust_cpu=on hlvm50 "+("docker50 " if docker else "")+"cut="+phase,"-nodefaults","-display","none","-serial","stdio","-monitor","none","-nic","none","-drive","file=disk,if=virtio,format=raw,cache=none"]
  if docker:args.extend(["-drive",f"file={lab}/tools.img,if=virtio,format=raw,"+("snapshot=on" if mode=="system" else "readonly=on")])
  if mode=="mysql":args.extend(["-drive",f"file={lab}/mysql.img,if=virtio,format=raw,readonly=on"])
  vm=pexpect.spawn("qemu-system-x86_64",args,cwd=root,encoding="utf8",codec_errors="replace",timeout=100 if mode=="system" else 1200)
  vm.logfile_read=sys.stdout
  try:
   marker=phase.upper()+"-CUT" if phase in ("premeta53","installed51","remove51") else "PULL51-CUT" if phase=="pull51" else "ACCEPT50 "+phase+" 202" if mode=="system" else "CABUT50" if phase=="before" else "CABUT45" if phase=="exchange" else "DOCKER50-DONE" if docker else "POWER50-DONE" if phase=="verify" else "HL41-POWER-CUT" if phase=="sql" else "PUTUS46 "+phase
   if vm.expect_exact([marker,"--- FAIL:","--- SKIP:","Kernel panic","HL50-ABORT","Freezing execution."]) != 0:
    raise RuntimeError("guest failed: "+phase)
   log=vm.before.replace("\r","")
   assert "--- FAIL:" not in log and "I/O error" not in log
   boots.update(re.findall(r"(?m)^[a-f0-9-]{36}$",log))
   if phase=="verify" or docker and phase not in ("premeta53","before","exchange","pull51","installed51","remove51"):
    if not docker:assert all("RECOVERED "+p in log for p in ("backup","extract","sync")) and all("--- PASS: "+name+" " in log for name in ("TestPower41","TestFaults41","TestDrives50")) and log.count("--- PASS: TestCutArchive46 ")==3
    if mode=="system":
     assert "PTY50 UID 1002" in log
     vm.expect_exact("Restarting system" if phase=="restart" else "Power down",timeout=80)
    vm.expect(pexpect.EOF)
    assert "I/O error" not in vm.before
   else:
    vm.kill(9)
    vm.expect(pexpect.EOF,timeout=30)
  finally:vm.close(force=True)
 assert len(boots)==(3 if mode=="installed51" else 2 if mode in ("premeta53","exchange","before","system","pull51","installed51") else 1 if docker else 5)
 print("PASS",len(boots),"boots")
