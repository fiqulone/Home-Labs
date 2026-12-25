#!/usr/bin/env python3
import json, os, socket, subprocess, sys, time

WORK = os.path.dirname(os.path.abspath(__file__))
results = []
def report(name, ok, detail=""):
    results.append((name, ok, detail))
    print(("PASS " if ok else "FAIL ") + name + (" " + detail if detail else ""), flush=True)
def sh(*args):
    r = subprocess.run(args, capture_output=True, text=True)
    return r
def http_get(host, port, path="/"):
    s = socket.create_connection((host, port), timeout=3)
    s.sendall(f"GET {path} HTTP/1.0\r\n\r\n".encode())
    data = b""
    while True:
        chunk = s.recv(4096)
        if not chunk:
            break
        data += chunk
    s.close()
    return data.decode(errors="replace")

def make_spec(resources):
    spec = {
        "ociVersion": "1.2.1",
        "process": {
            "terminal": False,
            "user": {"uid": 0, "gid": 0},
            "args": ["/srv"],
            "env": ["NAME=app", "PORT=8000", "PATH=/"],
            "cwd": "/",
            "capabilities": {"bounding": ["CAP_NET_BIND_SERVICE"], "effective": ["CAP_NET_BIND_SERVICE"],
                             "permitted": ["CAP_NET_BIND_SERVICE"], "inheritable": [], "ambient": []},
            "rlimits": [{"type": "RLIMIT_NOFILE", "hard": 1024, "soft": 1024}],
            "noNewPrivileges": True,
        },
        "root": {"path": WORK + "/rootfs", "readonly": False},
        "hostname": "app",
        "mounts": [
            {"destination": "/proc", "type": "proc", "source": "proc"},
            {"destination": "/dev", "type": "tmpfs", "source": "tmpfs", "options": ["nosuid", "mode=755", "size=65536k"]},
            {"destination": "/tmp", "type": "tmpfs", "source": "tmpfs", "options": ["nosuid", "mode=1777", "size=16384k"]},
        ],
        "linux": {
            "namespaces": [{"type": "pid"}, {"type": "network"}, {"type": "mount"}, {"type": "uts"}, {"type": "ipc"}],
            "maskedPaths": ["/proc/kcore"],
            "readonlyPaths": ["/proc/sys"],
        },
    }
    if resources:
        spec["linux"]["resources"] = {
            "memory": {"limit": 67108864},
            "cpu": {"quota": 25000, "period": 100000},
        }
    bundle = WORK + "/bundle"
    os.makedirs(bundle, exist_ok=True)
    with open(bundle + "/config.json", "w") as f:
        json.dump(spec, f)
    return bundle

def setup_veth():
    sh("ip", "link", "del", "vh-app")
    for args in [
        ("ip", "link", "add", "vh-app", "type", "veth", "peer", "name", "eth0-app"),
        ("ip", "addr", "add", "127.30.0.2/24", "dev", "eth0-app"),
        ("ip", "link", "set", "eth0-app", "up"),
        ("ip", "addr", "add", "127.30.0.1/32", "dev", "vh-app"),
        ("ip", "link", "set", "vh-app", "up"),
        ("ip", "route", "add", "127.30.0.2/32", "dev", "vh-app"),
    ]:
        r = sh(*args)
        if r.returncode != 0:
            raise RuntimeError(f"{args}: {r.stderr}")
    with open("/proc/sys/net/ipv4/conf/vh-app/proxy_arp", "w") as f:
        f.write("1")

def runc(*args):
    return sh("runc", "--root", WORK + "/runcroot", *args)

def start_container(resources):
    bundle = make_spec(resources)
    setup_veth()
    r = runc("create", "--bundle", bundle, "hl99app")
    if r.returncode != 0:
        return r
    st = json.loads(runc("state", "hl99app").stdout)
    r2 = sh("ip", "link", "set", "eth0-app", "netns", str(st["pid"]))
    if r2.returncode != 0:
        report("veth-move-into-container", False, r2.stderr.strip())
    r = runc("start", "hl99app")
    return r

def stop_container():
    runc("kill", "hl99app", "KILL")
    time.sleep(0.3)
    runc("delete", "--force", "hl99app")
    sh("ip", "link", "del", "vh-app")

def main():
    for k in ("net.ipv4.conf.all.route_localnet=1", "net.ipv4.conf.default.route_localnet=1",
              "net.ipv4.conf.all.rp_filter=0", "net.ipv4.conf.default.rp_filter=0"):
        sh("sysctl", "-w", k)
    sh("ip", "link", "set", "lo", "up")
    sh("ip", "addr", "add", "127.30.0.1/32", "dev", "lo")
    open("/proc/sys/net/ipv4/ip_forward", "w").write("1")
    try:
        r = start_container(resources=False)
        report("runc-create-start-netns", r.returncode == 0, (r.stderr or "").strip()[:300])
        if r.returncode == 0:
            time.sleep(0.5)
            try:
                body = http_get("127.30.0.2", 8000, "/health")
                report("runc-container-health", "200" in body.splitlines()[0], body.splitlines()[0])
            except Exception as e:
                report("runc-container-health", False, repr(e))
            r = runc("exec", "hl99app", "/srv", "alloc")
            report("runc-exec", r.returncode == 0, (r.stderr or r.stdout).strip()[:300])
            st = runc("state", "hl99app")
            report("runc-state", st.returncode == 0, st.stdout.strip()[:200])
            stop_container()
            r = start_container(resources=False)
            ok = r.returncode == 0
            if ok:
                time.sleep(0.5)
                try:
                    body = http_get("127.30.0.2", 8000, "/health")
                    ok = "200" in body.splitlines()[0]
                except Exception:
                    ok = False
            report("runc-restart-recreate", ok, (r.stderr or "").strip()[:200])
            stop_container()
        r = start_container(resources=True)
        report("runc-create-with-limits", r.returncode == 0, (r.stderr or "").strip()[:300])
        if r.returncode == 0:
            time.sleep(0.5)
            try:
                body = http_get("127.30.0.2", 8000, "/health")
                report("runc-limited-health", "200" in body.splitlines()[0], body.splitlines()[0])
            except Exception as e:
                report("runc-limited-health", False, repr(e))
            stop_container()
    finally:
        stop_container()
    print("SUMMARY", json.dumps(results))

if __name__ == "__main__":
    main()
