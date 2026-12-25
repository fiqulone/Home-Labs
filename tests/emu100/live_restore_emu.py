#!/usr/bin/env python3
import os
import shutil
import signal
import socket
import struct
import subprocess
import sys
import tempfile
import time
import urllib.request

SRV = """
package main

import (
 "fmt"
 "net/http"
 "os"
 "time"
)

func main() {
 start := time.Now().UnixNano()
 go func() {
  for i := 1; ; i++ {
   os.WriteFile("/data/beat", []byte(fmt.Sprintf("%d %d %d\\n", os.Getpid(), start, i)), 0644)
   time.Sleep(500 * time.Millisecond)
  }
 }()
 http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
  fmt.Fprintf(w, "ok %d %d\\n", os.Getpid(), start)
 })
 http.ListenAndServe("127.0.0.1:18099", nil)
}
"""

WRAP = """#!/usr/bin/env python3
import json, os, sys
args = sys.argv[1:]
out = []
for a in args:
 out.append(a)
 if a in ("create", "run"):
  out.append("--no-new-keyring")
if "create" in args:
 bundle = None
 for i, a in enumerate(args):
  if a == "--bundle" and i + 1 < len(args):
   bundle = args[i + 1]
  if a.startswith("--bundle="):
   bundle = a.split("=", 1)[1]
 if bundle:
  p = os.path.join(bundle, "config.json")
  c = json.load(open(p))
  linux = c.get("linux", {})
  for k in ("cgroupsPath", "resources", "maskedPaths", "readonlyPaths"):
   linux.pop(k, None)
  linux["namespaces"] = [n for n in linux.get("namespaces", []) if n.get("type") != "cgroup"]
  c["linux"] = linux
  c["mounts"] = [m for m in c.get("mounts", []) if m.get("type") not in ("proc", "sysfs", "cgroup", "mqueue", "devpts")]
  allowed = {"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_DAC_READ_SEARCH", "CAP_FOWNER", "CAP_FSETID", "CAP_KILL", "CAP_SETGID", "CAP_SETUID", "CAP_SETPCAP", "CAP_LINUX_IMMUTABLE", "CAP_NET_BIND_SERVICE", "CAP_NET_BROADCAST", "CAP_IPC_LOCK", "CAP_IPC_OWNER", "CAP_SYS_MODULE", "CAP_SYS_RAWIO", "CAP_SYS_CHROOT", "CAP_SYS_PTRACE", "CAP_SYS_PACCT", "CAP_SYS_ADMIN", "CAP_SYS_BOOT", "CAP_SYS_NICE", "CAP_SYS_RESOURCE", "CAP_SYS_TIME", "CAP_SYS_TTY_CONFIG", "CAP_MKNOD", "CAP_LEASE", "CAP_AUDIT_WRITE", "CAP_AUDIT_CONTROL", "CAP_SETFCAP", "CAP_MAC_OVERRIDE", "CAP_MAC_ADMIN", "CAP_SYSLOG", "CAP_WAKE_ALARM", "CAP_BLOCK_SUSPEND", "CAP_AUDIT_READ", "CAP_PERFMON", "CAP_BPF", "CAP_CHECKPOINT_RESTORE"}
  caps = c.get("process", {}).get("capabilities", {})
  for k in list(caps):
   caps[k] = [x for x in caps[k] if x in allowed]
  json.dump(c, open(p, "w"))
os.execv(CRUN_PATH, ["crun", "--cgroup-manager=cgroupfs"] + out)
"""


def run(args, env=None, check=False):
    r = subprocess.run(args, capture_output=True, text=True, env=env)
    if check and r.returncode != 0:
        raise RuntimeError(f"{args}: {r.stdout} {r.stderr}")
    return r


def wait(fn, timeout=30):
    end = time.time() + timeout
    while time.time() < end:
        try:
            value = fn()
            if value:
                return value
        except Exception:
            pass
        time.sleep(0.5)
    raise RuntimeError("timeout")


def peer_epoch(path):
    s = socket.socket(socket.AF_UNIX)
    s.connect(path)
    pid, uid, gid = struct.unpack("3i", s.getsockopt(socket.SOL_SOCKET, socket.SO_PEERCRED, struct.calcsize("3i")))
    s.close()
    stat = open(f"/proc/{pid}/stat").read()
    comm = stat[stat.index("(") + 1:stat.rindex(")")]
    start = stat.rsplit(") ", 1)[1].split()[19]
    return pid, comm, start


def reset_signals():
    for sig in (signal.SIGTERM, signal.SIGINT, signal.SIGHUP):
        signal.signal(sig, signal.SIG_DFL)


def main():
    crun = os.environ.get("HL_CRUN", "")
    go = os.environ.get("HL_GO", "go")
    for name in ("dockerd", "docker", "containerd", "ctr", "unshare"):
        if not shutil.which(name):
            print("SKIP", name)
            return 0
    if not crun or not os.access(crun, os.X_OK):
        print("SKIP HL_CRUN")
        return 0
    root = tempfile.mkdtemp(prefix="hl100-emu-")
    procs = []
    try:
        os.makedirs(f"{root}/rootfs")
        os.makedirs(f"{root}/rl/run/user/1000")
        os.makedirs(f"{root}/rl/data")
        os.makedirs(f"{root}/rl/exec")
        os.makedirs(f"{root}/rl/home")
        os.makedirs(f"{root}/ctd/root")
        os.makedirs(f"{root}/ctd/state")
        os.makedirs(f"{root}/ctd/beat")
        open(f"{root}/srv.go", "w").write(SRV)
        env = dict(os.environ, CGO_ENABLED="0")
        run([go, "build", "-o", f"{root}/rootfs/srv", f"{root}/srv.go"], env=env, check=True)
        run(["tar", "-C", f"{root}/rootfs", "-cf", f"{root}/srv.tar", "srv"], check=True)
        shutil.copy2(crun, f"{root}/crun")
        os.chmod(f"{root}/crun", 0o755)
        open(f"{root}/crun-wrap", "w").write(WRAP.replace("CRUN_PATH", repr(f"{root}/crun")))
        os.chmod(f"{root}/crun-wrap", 0o755)
        sock = f"{root}/rl/run/user/1000/docker.sock"
        dockerd = [
            "unshare", "-Urm", "bash", "-c",
            "mount --make-rprivate / 2>/dev/null; exec dockerd --group=0 " + " ".join([

            f"--host=unix://{sock}", f"--data-root={root}/rl/data",
            f"--exec-root={root}/rl/exec", f"--pidfile={root}/rl/run/user/1000/docker.pid",
            "--iptables=false", "--ip6tables=false", "--bridge=none",
            "--storage-driver=vfs", "--live-restore",
            "--exec-opt", "native.cgroupdriver=cgroupfs",
            f"--add-runtime=crun={root}/crun-wrap",
            ]),
        ]
        denv = dict(os.environ, HOME=f"{root}/rl/home", XDG_RUNTIME_DIR=f"{root}/rl/run/user/1000", DOCKER_HOST=f"unix://{sock}")

        def start_dockerd():
            log = open(f"{root}/dockerd-{len(procs)}.log", "w")
            p = subprocess.Popen(dockerd, stdout=log, stderr=subprocess.STDOUT, env=denv, preexec_fn=reset_signals)
            procs.append(p)
            try:
                wait(lambda: run(["docker", "version", "--format", "{{.Server.Version}}"], env=denv).returncode == 0)
            except Exception:
                log.flush()
                print(open(log.name).read()[-3000:])
                raise
            return p

        docker_proc = start_dockerd()
        info = run(["docker", "info", "--format", "live={{.LiveRestoreEnabled}} driver={{.Driver}}"], env=denv, check=True).stdout.strip()
        print("PASS dockerd-userns", info)
        epoch1 = peer_epoch(sock)
        print("PASS epoch1", epoch1)
        assert epoch1[1] == "dockerd"
        run(["docker", "import", f"{root}/srv.tar", "hl100-srv:latest"], env=denv, check=True)
        run(["docker", "save", "hl100-srv:latest", "-o", f"{root}/img.tar"], env=denv, check=True)

        def start_containerd():
            log = open(f"{root}/containerd-{len(procs)}.log", "w")
            p = subprocess.Popen(["containerd", "--root", f"{root}/ctd/root", "--state", f"{root}/ctd/state", "--address", f"{root}/ctd/containerd.sock", "--log-level", "warn"], stdout=log, stderr=subprocess.STDOUT, preexec_fn=reset_signals)
            procs.append(p)
            wait(lambda: run(["ctr", "--address", f"{root}/ctd/containerd.sock", "version"]).returncode == 0)
            return p

        ctd = start_containerd()
        ctr = ["ctr", "--address", f"{root}/ctd/containerd.sock"]
        run(ctr + ["images", "import", "--no-unpack", f"{root}/img.tar"], check=True)
        run(ctr + ["run", "-d", "--snapshotter", "native", "--runtime", "io.containerd.runc.v2", "--runc-binary", f"{root}/crun-wrap", "--net-host", "--mount", f"type=bind,src={root}/ctd/beat,dst=/data,options=rbind:rw", "docker.io/library/hl100-srv:latest", f"hl100-ctd-{os.getpid()}", "/srv"], check=True)
        health1 = wait(lambda: urllib.request.urlopen("http://127.0.0.1:18099/health", timeout=2).read().decode().strip())
        beat1 = wait(lambda: open(f"{root}/ctd/beat/beat").read().split())
        tasks = run(ctr + ["tasks", "ls"], check=True).stdout
        print("PASS containerd-crun", health1, "beat", beat1)
        print(tasks.strip())

        docker_pid = int(open(f"{root}/rl/run/user/1000/docker.pid").read())
        print("dockerd-pidfile", docker_pid, "epoch", epoch1)
        os.kill(docker_pid, signal.SIGTERM)
        try:
            wait(lambda: not os.path.exists(sock) and docker_proc.poll() is not None, timeout=20)
        except Exception:
            import glob
            for f in sorted(glob.glob(f"{root}/dockerd-*.log")):
                print(f, open(f).read()[-2000:])
            raise
        health2 = urllib.request.urlopen("http://127.0.0.1:18099/health", timeout=2).read().decode().strip()
        assert health2 == health1, (health1, health2)
        print("PASS live-restore-dockerd-down", health2)
        start_dockerd()
        epoch2 = peer_epoch(sock)
        assert epoch2 != epoch1 and epoch2[1] == "dockerd", (epoch1, epoch2)
        health3 = urllib.request.urlopen("http://127.0.0.1:18099/health", timeout=2).read().decode().strip()
        assert health3 == health1
        print("PASS epoch2", epoch2, health3)

        ctd.terminate()
        ctd.wait(timeout=20)
        health4 = urllib.request.urlopen("http://127.0.0.1:18099/health", timeout=2).read().decode().strip()
        assert health4 == health1
        print("PASS shim-survives-containerd-down", health4)
        start_containerd()
        tasks = run(ctr + ["tasks", "ls"], check=True).stdout
        assert f"hl100-ctd-{os.getpid()}" in tasks and "RUNNING" in tasks, tasks
        beat2 = open(f"{root}/ctd/beat/beat").read().split()
        assert beat2[1] == beat1[1] and int(beat2[2]) > int(beat1[2]), (beat1, beat2)
        print("PASS containerd-reconnect-shim", tasks.strip().splitlines()[-1], "beat", beat2)
        for net in ("none", "host"):
            r = run(["docker", "run", "-d", "--name", f"hl100-{net}", "--runtime=crun", f"--network={net}", "hl100-srv:latest", "/srv"], env=denv)
            lines = [x for x in (r.stderr or "").splitlines() if "Error" in x or "failed" in x]
            print("BOUND docker-run", net, r.returncode, lines[0] if lines else "")
            run(["docker", "rm", "-f", f"hl100-{net}"], env=denv)
        r = run(["setpriv", "--reuid=1000", "--regid=1000", "--clear-groups", "unshare", "-Ur", "id"])
        print("BOUND rootless-uid1000", r.returncode, (r.stderr or r.stdout).strip())
        print("PASS live_restore_emu")
        return 0
    finally:
        run(["ctr", "--address", f"{root}/ctd/containerd.sock", "tasks", "kill", "-s", "SIGKILL", f"hl100-ctd-{os.getpid()}"])
        time.sleep(1)
        run(["ctr", "--address", f"{root}/ctd/containerd.sock", "tasks", "delete", f"hl100-ctd-{os.getpid()}"])
        run(["ctr", "--address", f"{root}/ctd/containerd.sock", "containers", "delete", f"hl100-ctd-{os.getpid()}"])
        try:
            os.kill(int(open(f"{root}/rl/run/user/1000/docker.pid").read()), signal.SIGTERM)
        except Exception:
            pass
        time.sleep(1)
        for p in reversed(procs):
            if p.poll() is None:
                p.terminate()
        for p in reversed(procs):
            try:
                p.wait(timeout=15)
            except Exception:
                p.kill()
        shutil.rmtree(root, ignore_errors=True)


if __name__ == "__main__":
    sys.exit(main())
