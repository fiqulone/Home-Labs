#!/usr/bin/env python3
import hashlib, json, os, shutil, socket, struct, subprocess, sys, time

WORK = os.path.dirname(os.path.abspath(__file__))
EXPORT = WORK + "/nfs-export"
ALLOW = WORK + "/nfs-allow.json"
PORT = 12049
results = []
def report(name, ok, detail=""):
    results.append((name, ok, detail))
    print(("PASS " if ok else "FAIL ") + name + (" " + detail if detail else ""), flush=True)

def xdr_str(s):
    b = s.encode() if isinstance(s, str) else s
    pad = (4 - len(b) % 4) % 4
    return struct.pack(">I", len(b)) + b + b"\x00" * pad
def xdr_opaque(b):
    pad = (4 - len(b) % 4) % 4
    return struct.pack(">I", len(b)) + b + b"\x00" * pad
class Reader:
    def __init__(self, data):
        self.d = data; self.p = 0
    def u32(self):
        v = struct.unpack(">I", self.d[self.p:self.p+4])[0]; self.p += 4; return v
    def u64(self):
        v = struct.unpack(">Q", self.d[self.p:self.p+8])[0]; self.p += 8; return v
    def opaque(self):
        n = self.u32(); v = self.d[self.p:self.p+n]; self.p += n + (4 - n % 4) % 4; return v
    def string(self):
        return self.opaque().decode()

def fattr(path):
    st = os.stat(path)
    typ = 2 if os.path.isdir(path) else 1
    mode = st.st_mode & 0o7777
    return struct.pack(">IIIIIQQIIQQIIIIII", typ, mode, st.st_nlink, st.st_uid, st.st_gid,
                       st.st_size, st.st_size, 0, 0, st.st_dev, st.st_ino,
                       int(st.st_atime), 0, int(st.st_mtime), 0, int(st.st_ctime), 0)

def server_main():
    os.makedirs(EXPORT, exist_ok=True)
    srv = socket.socket(); srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    srv.bind(("127.0.0.1", PORT)); srv.listen(8)
    print("NFS READY", flush=True)
    while True:
        conn, _ = srv.accept()
        try:
            handle(conn)
        except (ConnectionError, struct.error, IndexError):
            pass
        finally:
            conn.close()

def allowed_uids():
    try:
        return set(json.load(open(ALLOW)))
    except Exception:
        return set()

def handle(conn):
    while True:
        hdr = b""
        while len(hdr) < 4:
            chunk = conn.recv(4 - len(hdr))
            if not chunk:
                return
            hdr += chunk
        marker = struct.unpack(">I", hdr)[0]
        length = marker & 0x7fffffff
        data = b""
        while len(data) < length:
            chunk = conn.recv(length - len(data))
            if not chunk:
                return
            data += chunk
        r = Reader(data)
        xid = r.u32(); mtype = r.u32(); rpcvers = r.u32(); prog = r.u32(); vers = r.u32(); proc = r.u32()
        cred_flavor = r.u32(); cred = r.opaque()
        verf_flavor = r.u32(); r.opaque()
        uid = None
        if cred_flavor == 1 and len(cred) >= 20:
            cr = Reader(cred)
            cr.u32(); cr.string(); uid = cr.u32()
        body = data[r.p:]
        status, payload = dispatch(prog, proc, body, uid)
        reply = struct.pack(">IIIIII", xid, 1, 0, 0, 0, status) + payload
        conn.sendall(struct.pack(">I", 0x80000000 | len(reply)) + reply)

def dispatch(prog, proc, body, uid):
    if prog == 100005:
        if proc == 0:
            return 0, b""
        if proc == 1:
            r = Reader(body); path = r.string()
            if uid not in allowed_uids():
                return 0, struct.pack(">I", 13)
            return 0, struct.pack(">I", 0) + xdr_opaque(b"root") + struct.pack(">I", 1) + struct.pack(">I", 1)
        return 0, struct.pack(">I", 0)
    if prog != 100003:
        return 1, b""
    if proc == 0:
        return 0, b""
    if uid not in allowed_uids():
        return 0, struct.pack(">I", 13)
    r = Reader(body)
    try:
        if proc == 1:
            fh = r.opaque().decode()
            path = os.path.join(EXPORT, fh) if fh != "root" else EXPORT
            if not os.path.exists(path):
                return 0, struct.pack(">I", 2)
            return 0, struct.pack(">I", 0) + fattr(path)
        if proc == 3:
            fh = r.opaque().decode(); name = r.string()
            path = os.path.join(EXPORT, name)
            if not os.path.exists(path):
                return 0, struct.pack(">I", 2) + struct.pack(">I", 0)
            return 0, struct.pack(">I", 0) + xdr_opaque(name.encode()) + struct.pack(">I", 1) + fattr(path) + struct.pack(">I", 0)
        if proc == 6:
            fh = r.opaque().decode(); offset = r.u64(); count = r.u32()
            path = os.path.join(EXPORT, fh)
            with open(path, "rb") as f:
                f.seek(offset); data = f.read(count)
            return 0, struct.pack(">I", 0) + struct.pack(">I", 1) + fattr(path) + struct.pack(">II", len(data), 1) + xdr_opaque(data)
        if proc == 7:
            fh = r.opaque().decode(); offset = r.u64(); count = r.u32(); stable = r.u32(); data = r.opaque()
            path = os.path.join(EXPORT, fh)
            with open(path, "r+b") as f:
                f.seek(offset); f.write(data); f.flush(); os.fsync(f.fileno())
            return 0, struct.pack(">I", 0) + struct.pack(">I", 0) + struct.pack(">I", 0) + struct.pack(">II", len(data), stable) + b"\x00" * 8
        if proc == 8:
            fh = r.opaque().decode(); name = r.string(); mode = r.u32()
            path = os.path.join(EXPORT, name)
            if mode == 0:
                r.u32(); r.u32(); r.u32()
            open(path, "ab").close()
            return 0, struct.pack(">I", 0) + struct.pack(">I", 1) + xdr_opaque(name.encode()) + struct.pack(">I", 1) + fattr(path) + struct.pack(">I", 0)
        if proc == 12:
            fh = r.opaque().decode(); name = r.string()
            os.remove(os.path.join(EXPORT, name))
            return 0, struct.pack(">I", 0) + struct.pack(">I", 0) + struct.pack(">I", 0)
        if proc == 14:
            fh = r.opaque().decode(); old = r.string(); fh2 = r.opaque().decode(); new = r.string()
            os.rename(os.path.join(EXPORT, old), os.path.join(EXPORT, new))
            return 0, struct.pack(">I", 0) + struct.pack(">I", 0) + struct.pack(">I", 0) + struct.pack(">I", 0) + struct.pack(">I", 0)
        if proc == 18:
            return 0, struct.pack(">I", 0) + struct.pack(">I", 1) + fattr(EXPORT) + struct.pack(">QQQQQII", 1 << 30, 1 << 29, 1 << 29, 100000, 90000, 90000, 0)
        if proc == 21:
            fh = r.opaque().decode(); offset = r.u64(); count = r.u32()
            return 0, struct.pack(">I", 0) + struct.pack(">I", 0) + struct.pack(">I", 0) + b"\x00" * 8
    except FileNotFoundError:
        return 0, struct.pack(">I", 2)
    except PermissionError:
        return 0, struct.pack(">I", 13)
    return 0, struct.pack(">I", 5)

class Client:
    def __init__(self, uid):
        self.uid = uid; self.xid = 0
        self.sock = socket.create_connection(("127.0.0.1", PORT), timeout=10)
    def call(self, prog, proc, body=b""):
        self.xid += 1
        cred = struct.pack(">I", 0) + xdr_str("hl99") + struct.pack(">III", self.uid, self.uid, 0)
        msg = struct.pack(">IIIIII", self.xid, 0, 2, prog, 3, proc)
        msg += struct.pack(">I", 1) + xdr_opaque(cred) + struct.pack(">I", 0) + xdr_opaque(b"") + body
        self.sock.sendall(struct.pack(">I", 0x80000000 | len(msg)) + msg)
        hdr = self.sock.recv(4)
        length = struct.unpack(">I", hdr)[0] & 0x7fffffff
        data = b""
        while len(data) < length:
            chunk = self.sock.recv(length - len(data))
            if not chunk:
                raise ConnectionError("nfs server closed")
            data += chunk
        r = Reader(data)
        r.u32(); r.u32(); r.u32(); r.u32(); r.u32()
        status = r.u32()
        return status, data[r.p:]
    def mount(self):
        status, payload = self.call(100005, 1, xdr_str("/backup"))
        return Reader(payload).u32()
    def write_file(self, name, data, kill_after=None, srv=None):
        status, payload = self.call(100003, 8, xdr_opaque(b"root") + xdr_str(name) + struct.pack(">IIII", 0, 0, 0, 0))
        code = Reader(payload).u32()
        if code != 0:
            return code
        offset = 0
        while offset < len(data):
            chunk = data[offset:offset + 65536]
            body = xdr_opaque(name.encode()) + struct.pack(">QII", offset, len(chunk), 2) + xdr_opaque(chunk)
            status, payload = self.call(100003, 7, body)
            code = Reader(payload).u32()
            if code != 0:
                return code
            offset += len(chunk)
            if kill_after is not None and offset >= kill_after and srv is not None:
                srv.kill()
                kill_after = None
        return 0
    def read_file(self, name):
        out = b""; offset = 0
        while True:
            body = xdr_opaque(name.encode()) + struct.pack(">QI", offset, 65536)
            status, payload = self.call(100003, 6, body)
            r = Reader(payload)
            code = r.u32()
            if code != 0:
                raise OSError(code, "nfs read")
            r.u32(); r.d = payload; r.p = 8 + 84
            count = r.u32(); eof = r.u32(); data = r.opaque()
            out += data; offset += len(data)
            if eof or not data:
                return out
    def remove(self, name):
        body = xdr_opaque(b"root") + xdr_str(name)
        status, payload = self.call(100003, 12, body)
        return Reader(payload).u32()
    def rename(self, old, new):
        body = xdr_opaque(b"root") + xdr_str(old) + xdr_opaque(b"root") + xdr_str(new)
        status, payload = self.call(100003, 14, body)
        return Reader(payload).u32()
    def close(self):
        self.sock.close()

def start_server():
    p = subprocess.Popen([sys.executable, os.path.abspath(__file__), "server"],
                         stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, bufsize=1)
    line = p.stdout.readline()
    assert "NFS READY" in line, line
    return p

def main():
    shutil.rmtree(EXPORT, ignore_errors=True)
    os.makedirs(EXPORT)
    json.dump([1000], open(ALLOW, "w"))
    good = b"versi-baik-nfs-" + os.urandom(1024)
    good_hash = hashlib.sha256(good).hexdigest()
    srv = start_server()
    try:
        c = Client(2000)
        report("nfs-mount-uid-rejected", c.mount() == 13, "NFS3ERR_ACCES")
        c.close()
        c = Client(1000)
        report("nfs-mount-uid-ok", c.mount() == 0, "uid 1000")
        code = c.write_file("data.db.part", good)
        code2 = c.rename("data.db.part", "data.db")
        got = c.read_file("data.db")
        report("nfs-publish-good-version", code == 0 and code2 == 0 and hashlib.sha256(got).hexdigest() == good_hash, good_hash[:16])
        big = os.urandom(4 << 20)
        try:
            c.write_file("data.db.part", big, kill_after=1 << 20, srv=srv)
            report("nfs-disconnect-mid-write", False, "write completed")
        except Exception as e:
            report("nfs-disconnect-mid-write", True, type(e).__name__)
        c.close()
        srv.wait(timeout=10)
    finally:
        if srv.poll() is None:
            srv.kill(); srv.wait()
    time.sleep(0.5)
    json.dump([], open(ALLOW, "w"))
    srv = start_server()
    try:
        c = Client(1000)
        report("nfs-credential-revoked", c.mount() == 13, "uid 1000 removed from export")
        c.close()
        json.dump([1000], open(ALLOW, "w"))
        c = Client(1000)
        report("nfs-reauth-restored", c.mount() == 0, "uid 1000 restored")
        got = c.read_file("data.db")
        report("nfs-good-version-intact-after-disconnect", hashlib.sha256(got).hexdigest() == good_hash, hashlib.sha256(got).hexdigest()[:16])
        names = sorted(os.listdir(EXPORT))
        report("nfs-partial-not-published", "data.db" in names, ",".join(names))
        newer = b"versi-baru-nfs-" + os.urandom(2048)
        c.remove("data.db.part")
        code = c.write_file("data.db.part", newer)
        code2 = c.rename("data.db.part", "data.db")
        report("nfs-republish-after-reauth", code == 0 and code2 == 0 and c.read_file("data.db") == newer, "rename over")
        c.close()
    finally:
        if srv.poll() is None:
            srv.kill(); srv.wait()
    print("SUMMARY", json.dumps(results))

if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "server":
        server_main()
    else:
        main()
