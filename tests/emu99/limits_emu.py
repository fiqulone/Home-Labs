#!/usr/bin/env python3
import json, os, resource, signal, subprocess, sys, time

results = []
def report(name, ok, detail=""):
    results.append((name, ok, detail))
    print(("PASS " if ok else "FAIL ") + name + (" " + detail if detail else ""), flush=True)

def child_alloc():
    resource.setrlimit(resource.RLIMIT_AS, (128 << 20, 128 << 20))
    blocks = []
    try:
        for i in range(64):
            b = bytearray(4 << 20)
            for j in range(0, len(b), 4096):
                b[j] = 1
            blocks.append(b)
        print("allocated all", flush=True)
    except MemoryError:
        print("MemoryError after MiB", len(blocks) * 4, flush=True)

def child_cpu():
    resource.setrlimit(resource.RLIMIT_CPU, (1, 1))
    x = 0
    while True:
        x += 1

def main():
    r = subprocess.run([sys.executable, os.path.abspath(__file__), "alloc"], capture_output=True, text=True, timeout=30)
    report("rlimit-as-memory", "MemoryError" in r.stdout, r.stdout.strip())
    r = subprocess.run([sys.executable, os.path.abspath(__file__), "cpu"], capture_output=True, text=True, timeout=30)
    report("rlimit-cpu-kill", r.returncode == -signal.SIGXCPU or r.returncode == -signal.SIGKILL, f"returncode={r.returncode}")
    controllers = open("/sys/fs/cgroup/cgroup.controllers").read().strip()
    report("cgroup-controllers-delegated", controllers != "", repr(controllers))
    os.makedirs("/sys/fs/cgroup/hl99b-limit", exist_ok=True)
    try:
        files = sorted(os.listdir("/sys/fs/cgroup/hl99b-limit"))
        report("cgroup-cpu-memory-max-files", "cpu.max" in files and "memory.max" in files, ",".join(files))
    finally:
        os.rmdir("/sys/fs/cgroup/hl99b-limit")
    print("SUMMARY", json.dumps(results))

if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "alloc":
        child_alloc()
    elif len(sys.argv) > 1 and sys.argv[1] == "cpu":
        child_cpu()
    else:
        main()
