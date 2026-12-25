#!/usr/bin/env python3
import ctypes, os, socket, struct, subprocess, sys, threading, time, signal, json

libc = ctypes.CDLL(None, use_errno=True)
CLONE_NEWNET = 0x40000000
CLONE_NEWNS = 0x00020000
MS_BIND = 4096
MS_PRIVATE = 1 << 18
MS_REC = 16384

SERVICES = {"app": ("127.30.0.2", 8000), "database": ("127.30.0.3", 5432), "redis": ("127.30.0.4", 6379)}
WORK = os.path.join(os.path.dirname(os.path.abspath(__file__)), ".run-compose")
os.makedirs(WORK, exist_ok=True)
results = []
def report(name, ok, detail=""):
    results.append((name, ok, detail))
    print(("PASS " if ok else "FAIL ") + name + (" " + detail if detail else ""), flush=True)
def sh(*args, check=False):
    r = subprocess.run(args, capture_output=True, text=True)
    if check and r.returncode != 0:
        raise RuntimeError(f"{args}: {r.stdout} {r.stderr}")
    return r

def child_main(name, ip, port):
    if libc.unshare(CLONE_NEWNET | CLONE_NEWNS) != 0:
        print("unshare errno", ctypes.get_errno(), flush=True); return
    print("READY", os.getpid(), flush=True)
    line = sys.stdin.readline()
    if "GO" not in line:
        return
    libc.mount(None, b"/", None, MS_PRIVATE | MS_REC, None)
    for src, dst in [(f"{WORK}/resolv.conf", "/etc/resolv.conf"), (f"{WORK}/hosts-{name}", "/etc/hosts")]:
        if libc.mount(src.encode(), dst.encode(), None, MS_BIND, None) != 0:
            print("bind", dst, "errno", ctypes.get_errno(), flush=True)
    for k in ("net.ipv4.conf.all.route_localnet=1", "net.ipv4.conf.default.route_localnet=1", "net.ipv4.conf.all.rp_filter=0", "net.ipv4.conf.default.rp_filter=0"):
        sh("sysctl", "-w", k)
    sh("ip", "link", "set", "lo", "up")
    sh("ip", "link", "set", f"eth0-{name}", "name", "eth0")
    sh("ip", "addr", "add", ip + "/24", "dev", "eth0")
    sh("ip", "link", "set", "eth0", "up")
    sh("ip", "route", "add", "default", "via", "127.30.0.1")
    state = {"healthy": True}
    srv = socket.socket(); srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    srv.bind(("0.0.0.0", port)); srv.listen(8); srv.settimeout(0.5)
    stop = threading.Event()
    def serve():
        while not stop.is_set():
            try:
                c, _ = srv.accept()
            except socket.timeout:
                continue
            except OSError:
                break
            try:
                req = c.recv(4096).decode(errors="replace")
                path = req.split(" ")[1] if " " in req else "/"
                if path == "/health" and not state["healthy"]:
                    body, code = b"unhealthy", b"503 Service Unavailable"
                else:
                    body, code = (name + " ok").encode(), b"200 OK"
                c.sendall(b"HTTP/1.1 " + code + b"\r\nContent-Length: " + str(len(body)).encode() + b"\r\n\r\n" + body)
            finally:
                c.close()
    t = threading.Thread(target=serve, daemon=True); t.start()
    print("SERVING", name, flush=True)
    for line in sys.stdin:
        cmd = line.strip()
        if cmd == "QUIT":
            break
        elif cmd == "UNHEALTHY":
            state["healthy"] = False; print("STATE unhealthy", flush=True)
        elif cmd == "HEALTHY":
            state["healthy"] = True; print("STATE healthy", flush=True)
        elif cmd.startswith("GET "):
            host, p = cmd[4:].rsplit(":", 1)
            try:
                resolved = socket.gethostbyname(host)
                s = socket.create_connection((host, int(p)), timeout=3)
                s.sendall(b"GET / HTTP/1.0\r\n\r\n"); data = s.recv(4096).decode(errors="replace"); s.close()
                print(f"GETRESULT {host} resolved={resolved} body={data.splitlines()[-1] if data else ''}", flush=True)
            except Exception as e:
                print(f"GETRESULT {host} error={type(e).__name__}:{e}", flush=True)
        elif cmd.startswith("DNS "):
            host = cmd[4:]
            try:
                print(f"DNSRESULT {host} {socket.gethostbyname(host)}", flush=True)
            except Exception as e:
                print(f"DNSRESULT {host} error={type(e).__name__}:{e}", flush=True)
        elif cmd.startswith("EXEC "):
            r = subprocess.run(cmd[5:], shell=True, capture_output=True, text=True, timeout=5)
            print(f"EXECRESULT rc={r.returncode} out={r.stdout.strip().replace(chr(10),' | ')[:300]} err={r.stderr.strip()[:120]}", flush=True)
    stop.set(); srv.close()

def dns_answer(data):
    tid, flags, qd = struct.unpack(">HHH", data[:6])
    pos = 12; labels = []
    while data[pos] != 0:
        ln = data[pos]; labels.append(data[pos+1:pos+1+ln].decode()); pos += ln + 1
    qname = ".".join(labels); qtype, qclass = struct.unpack(">HH", data[pos+1:pos+5])
    question = data[12:pos+5]
    ip = SERVICES.get(qname, (None,))[0] if qtype == 1 else None
    if qname in SERVICES and qtype != 1:
        return struct.pack(">HHHHHH", tid, 0x8180, 1, 0, 0, 0) + question
    if ip:
        answer = b"\xc0\x0c" + struct.pack(">HHIH", 1, 1, 10, 4) + socket.inet_aton(ip)
        return struct.pack(">HHHHHH", tid, 0x8180, 1, 1, 0, 0) + question + answer
    return struct.pack(">HHHHHH", tid, 0x8183, 1, 0, 0, 0) + question

def dns_server(stop):
    s = socket.socket(); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.bind(("127.30.0.1", 53)); s.listen(8); s.settimeout(0.5)
    while not stop.is_set():
        try:
            c, _ = s.accept()
        except socket.timeout:
            continue
        except OSError:
            break
        try:
            c.settimeout(3)
            while True:
                hdr = b""
                while len(hdr) < 2:
                    chunk = c.recv(2 - len(hdr))
                    if not chunk:
                        break
                    hdr += chunk
                if len(hdr) < 2:
                    break
                ln = struct.unpack(">H", hdr)[0]
                data = b""
                while len(data) < ln:
                    chunk = c.recv(ln - len(data))
                    if not chunk:
                        break
                    data += chunk
                resp = dns_answer(data)
                c.sendall(struct.pack(">H", len(resp)) + resp)
        except OSError:
            pass
        finally:
            c.close()
    s.close()

class Child:
    def __init__(self, name):
        ip, port = SERVICES[name]
        self.name = name
        self.p = subprocess.Popen([sys.executable, os.path.abspath(__file__), "child", name, ip, str(port)],
                                  stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1)
        line = self.p.stdout.readline()
        assert "READY" in line, (name, line)
    def setup_net(self):
        name = self.name; ip, _ = SERVICES[name]
        sh("ip", "link", "add", f"vh-{name}", "type", "veth", "peer", "name", f"eth0-{name}", check=True)
        sh("ip", "link", "set", f"eth0-{name}", "netns", str(self.p.pid), check=True)
        sh("ip", "addr", "add", "127.30.0.1/32", "dev", f"vh-{name}", check=True)
        sh("ip", "link", "set", f"vh-{name}", "up", check=True)
        sh("ip", "route", "add", ip + "/32", "dev", f"vh-{name}", check=True)
        with open(f"/proc/sys/net/ipv4/conf/vh-{name}/proxy_arp", "w") as f:
            f.write("1")
    def go(self):
        self.p.stdin.write("GO\n"); self.p.stdin.flush()
        line = self.p.stdout.readline()
        assert "SERVING" in line, (self.name, line)
    def cmd(self, c):
        self.p.stdin.write(c + "\n"); self.p.stdin.flush()
        return self.p.stdout.readline().strip()
    def kill(self):
        self.p.kill(); self.p.wait()

def http_get(host, port, path="/"):
    s = socket.create_connection((host, port), timeout=3)
    s.sendall(f"GET {path} HTTP/1.0\r\n\r\n".encode())
    data = b""
    while True:
        chunk = s.recv(4096)
        if not chunk: break
        data += chunk
    s.close()
    return data.decode(errors="replace")

def main():
    with open(f"{WORK}/resolv.conf", "w") as f:
        f.write("nameserver 127.30.0.1\noptions ndots:0 use-vc\n")
    for name, (ip, _) in SERVICES.items():
        with open(f"{WORK}/hosts-{name}", "w") as f:
            f.write(f"127.0.0.1 localhost\n{ip} {name}\n")
    for k in ("net.ipv4.conf.all.route_localnet=1", "net.ipv4.conf.default.route_localnet=1", "net.ipv4.conf.all.rp_filter=0", "net.ipv4.conf.default.rp_filter=0"):
        sh("sysctl", "-w", k)
    sh("ip", "link", "set", "lo", "up", check=True)
    sh("ip", "addr", "add", "127.30.0.1/32", "dev", "lo", check=True)
    with open("/proc/sys/net/ipv4/ip_forward", "w") as f:
        f.write("1")
    r = sh("ip", "link", "add", "br0", "type", "bridge")
    report("bridge-device", r.returncode == 0, (r.stderr or r.stdout).strip())
    stop = threading.Event()
    threading.Thread(target=dns_server, args=(stop,), daemon=True).start()
    children = {}
    try:
        for name in SERVICES:
            c = Child(name); c.setup_net(); children[name] = c
        for c in children.values():
            c.go()
        report("veth-netns-topology", True, "3 netns, proxy_arp+forward host ns")
        out = children["app"].cmd("DNS database")
        report("dns-service-name", "127.30.0.3" in out, out)
        out = children["app"].cmd("DNS redis")
        report("dns-service-name-redis", "127.30.0.4" in out, out)
        out = children["app"].cmd("DNS tidakada")
        report("dns-nxdomain", "error=" in out, out)
        out = children["app"].cmd("GET database:5432")
        report("app-to-database-by-name", "database ok" in out, out)
        out = children["database"].cmd("GET redis:6379")
        report("database-to-redis-by-name", "redis ok" in out, out)
        with open(f"{WORK}/hosts-app", "w") as f:
            f.write("127.0.0.1 localhost\n" + "".join(f"{ip} {n}\n" for n, (ip, _) in SERVICES.items()))
        with open(f"{WORK}/resolv.conf", "w") as f:
            f.write("")
        out = children["app"].cmd("DNS database")
        report("hosts-file-fallback", "127.30.0.3" in out, out)
        with open(f"{WORK}/resolv.conf", "w") as f:
            f.write("nameserver 127.30.0.1\noptions ndots:0 use-vc\n")
        out = children["app"].cmd("EXEC ip -brief addr; cat /etc/resolv.conf; cat /etc/hosts")
        report("exec-in-container-ns", "127.30.0.2" in out and "127.30.0.1" in out, out[:200])
        r = sh("nsenter", "-t", str(children["app"].p.pid), "-n", "true")
        report("nsenter-setns", r.returncode == 0, (r.stderr or "").strip())
        body = http_get("127.30.0.2", 8000, "/health")
        report("healthcheck-healthy", "200" in body.splitlines()[0], body.splitlines()[0])
        children["app"].cmd("UNHEALTHY")
        body = http_get("127.30.0.2", 8000, "/health")
        report("healthcheck-unhealthy", "503" in body.splitlines()[0], body.splitlines()[0])
        children["app"].cmd("HEALTHY")
        body = http_get("127.30.0.2", 8000, "/health")
        report("healthcheck-recover", "200" in body.splitlines()[0], body.splitlines()[0])
        r = sh("iptables", "-t", "nat", "-A", "OUTPUT", "-p", "tcp", "-d", "127.0.0.1", "--dport", "18080",
               "-j", "DNAT", "--to-destination", "127.30.0.2:8000")
        report("iptables-dnat-rule", r.returncode == 0, (r.stderr or "").strip()[:200])
        if r.returncode == 0:
            try:
                body = http_get("127.0.0.1", 18080, "/")
                report("port-publish-dnat", "app ok" in body, body.splitlines()[-1])
            except Exception as e:
                report("port-publish-dnat", False, str(e))
        proxy = subprocess.Popen(["socat", "TCP-LISTEN:18081,bind=127.0.0.1,reuseaddr,fork", "TCP:127.30.0.2:8000"],
                                 stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        try:
            time.sleep(0.5)
            body = http_get("127.0.0.1", 18081, "/")
            report("port-publish-proxy", "app ok" in body, body.splitlines()[-1])
        except Exception as e:
            report("port-publish-proxy", False, str(e))
        finally:
            proxy.terminate(); proxy.wait()
        intent = {"app": True, "database": True, "redis": False}
        with open(f"{WORK}/intent.json", "w") as f:
            json.dump(intent, f)
        children["app"].kill()
        time.sleep(0.3)
        try:
            http_get("127.30.0.2", 8000, "/health"); report("app-killed-down", False, "still up")
        except Exception as e:
            report("app-killed-down", True, type(e).__name__)
        c = Child("app"); c.setup_net(); c.go(); children["app"] = c
        body = http_get("127.30.0.2", 8000, "/health")
        report("restart-after-kill-enabled", "200" in body.splitlines()[0], body.splitlines()[0])
        children["redis"].kill()
        saved = json.load(open(f"{WORK}/intent.json"))
        report("manual-stop-intent-persisted", saved["redis"] is False and saved["app"] is True, json.dumps(saved))
        try:
            http_get("127.30.0.4", 6379, "/"); report("manual-stop-stays-down", False, "still up")
        except Exception as e:
            report("manual-stop-stays-down", True, type(e).__name__)
    finally:
        for c in children.values():
            try: c.kill()
            except Exception: pass
        stop.set()
    print("SUMMARY", json.dumps(results))

if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "child":
        child_main(sys.argv[2], sys.argv[3], int(sys.argv[4]))
    else:
        main()
