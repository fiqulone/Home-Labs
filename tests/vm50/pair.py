import os,socket,subprocess,tempfile,shutil,lzma,secrets,sys,queue,threading,fcntl
from pathlib import Path
if os.geteuid()==0:raise SystemExit("Gunakan akun biasa")
lab=Path(sys.argv[1]).resolve()
if os.environ.get("HL_QEMU_LOCK"):
 lock=open(os.environ["HL_QEMU_LOCK"],"a")
 fcntl.flock(lock,fcntl.LOCK_EX)
src=Path(__file__).resolve().parent
events=queue.Queue()
passed=[]
def stream(proc,name):
 for line in proc.stdout:
  print(name,line.rstrip(),flush=True)
  events.put((name,line))
 events.put((name,None))
def expect(marker):
 while True:
  name,line=events.get(timeout=900)
  if line is None or "I/O error" in line or "--- FAIL:" in line or "--- SKIP:" in line:raise RuntimeError(name)
  if name=="client" and line.startswith("--- PASS: "):passed.append(line.split()[2])
  if marker in line:return
with tempfile.TemporaryDirectory(dir=lab) as tmp:
 root=Path(tmp)
 fs=root/"fs"
 for d in "bin dev proc sys mnt root tmp run usr etc var sbin".split():(fs/d).mkdir(parents=True)
 for name in ["init","docker50","nas"]:shutil.copyfile(src/name,fs/name)
 for name in ["maria","mysqltest","system"]:(fs/name).touch()
 (fs/"init").chmod(0o755)
 shutil.copy2(lab/"check",fs/"check")
 shutil.copy2(lab/"usr/bin/busybox",fs/"bin/busybox")
 (fs/"key").write_text(secrets.token_hex(20))
 module=next(lab.glob("usr/lib/modules/**/virtio_blk.ko.xz"),None)
 if module:(fs/"virtio_blk.ko").write_bytes(lzma.decompress(module.read_bytes()))
 subprocess.run("find . -print0 | cpio --null -o -H newc >../initrd",shell=True,cwd=fs,check=True)
 peers=socket.socketpair()
 running=[]
 try:
  for i,role in enumerate(["server","client"]):
   subprocess.run(["mke2fs","-t","ext4","-q","-F",role,"768M"],cwd=root,check=True)
   fd=peers[i].fileno()
   args=["qemu-system-x86_64","-L",str(lab/"usr/share/qemu"),"-bios",str(lab/"usr/share/seabios/bios-256k.bin"),"-cpu","max","-m","640","-no-reboot","-kernel",str(next(lab.glob("boot/vmlinuz*"))),"-initrd","initrd","-append","console=ttyS0 quiet panic=1 hlvm50 docker50 cut="+role,"-nodefaults","-display","none","-serial","stdio","-monitor","none","-netdev",f"socket,id=lan,fd={fd}","-device",f"virtio-net-pci,romfile=,netdev=lan,mac=52:54:00:00:50:0{i}","-drive",f"file={role},if=virtio,format=raw","-drive",f"file={lab}/nas.img,if=virtio,format=raw,readonly=on"]
   if os.environ.get("HL_QEMU_ROOT"):
    fw=Path(os.environ["HL_QEMU_ROOT"])
    args[2],args[4]=str(fw/"usr/share/qemu"),str(fw/"usr/share/seabios/bios-256k.bin")
   proc=subprocess.Popen(args,pass_fds=(fd,),cwd=root,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,stdin=subprocess.DEVNULL,text=True,errors="replace")
   running.append(proc)
   threading.Thread(target=stream,args=(proc,role),daemon=True).start()
   expect("NAS50-READY" if i==0 else "NAS50-PASS")
  common=["TestLinkLoss47","TestNFS36","TestReadOnlyNAS53"]
  if passed!=common+["TestSMBInterrupt40"]+common:raise RuntimeError(passed)
  print("PASS two guests")
 finally:
  for proc in running:proc.terminate();proc.wait()
  for peer in peers:peer.close()
