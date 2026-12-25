#!/usr/bin/env python3
import os, shutil, signal, subprocess, sys, time, json

WORK = os.path.dirname(os.path.abspath(__file__)) + "/systemd-emu"
HOME = WORK + "/home"
RUN = WORK + "/run"
LOG = WORK + "/order.log"
results = []
def report(name, ok, detail=""):
    results.append((name, ok, detail))
    print(("PASS " if ok else "FAIL ") + name + (" " + detail if detail else ""), flush=True)

env = dict(os.environ)
env.update({"HOME": HOME, "XDG_RUNTIME_DIR": RUN, "XDG_CONFIG_HOME": HOME + "/.config",
            "DBUS_SESSION_BUS_ADDRESS": "unix:path=" + RUN + "/bus"})
def ctl(*args, timeout=20):
    return subprocess.run(["systemctl", "--user", *args], env=env, capture_output=True, text=True, timeout=timeout)

def write_unit(name, body):
    d = HOME + "/.config/systemd/user"
    os.makedirs(d, exist_ok=True)
    with open(d + "/" + name, "w") as f:
        f.write(body)

def start_manager():
    os.makedirs(RUN, exist_ok=True)
    os.chmod(RUN, 0o700)
    p = subprocess.Popen(["/usr/lib/systemd/systemd", "--user"], env=env,
                         stdout=open(WORK + "/manager.log", "ab"), stderr=subprocess.STDOUT)
    for _ in range(50):
        r = ctl("is-system-running", timeout=5)
        if r.stdout.strip() in ("running", "degraded", "starting"):
            break
        time.sleep(0.2)
    return p

def stop_manager(p):
    ctl("exit", timeout=10)
    try:
        p.wait(timeout=10)
    except subprocess.TimeoutExpired:
        p.kill(); p.wait()

def active(unit):
    return ctl("is-active", unit).stdout.strip()

def main():
    shutil.rmtree(WORK, ignore_errors=True)
    os.makedirs(HOME, exist_ok=True)
    write_unit("docker.service", f"""[Unit]
Description=fake docker
[Service]
Type=simple
ExecStart=/bin/sh -c 'sleep 1; echo docker-ready >> {LOG}; touch {WORK}/docker.sock; exec sleep 300'
[Install]
WantedBy=default.target
""")
    write_unit("homelabs.service", f"""[Unit]
Description=Home Labs
After=network.target docker.service
[Service]
Type=simple
ExecStart=/bin/sh -c 'echo panel-start docker_sock=$([ -e {WORK}/docker.sock ] && echo yes || echo no) >> {LOG}; exec sleep 300'
Restart=on-failure
RestartSec=1s
TimeoutStopSec=5s
[Install]
WantedBy=default.target
""")
    write_unit("media.service", f"""[Unit]
Description=fake media mount
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/bin/sh -c 'sleep 2; echo media-ready >> {LOG}; touch {WORK}/media.mounted'
[Install]
WantedBy=default.target
""")
    write_unit("app-enabled.service", f"""[Unit]
Description=app enabled
After=media.service
[Service]
Type=simple
ExecStart=/bin/sh -c 'echo app-enabled-start media=$([ -e {WORK}/media.mounted ] && echo yes || echo no) >> {LOG}; exec sleep 300'
Restart=on-failure
RestartSec=1s
[Install]
WantedBy=default.target
""")
    write_unit("app-stopped.service", f"""[Unit]
Description=app manually stopped
[Service]
Type=simple
ExecStart=/bin/sh -c 'echo app-stopped-start >> {LOG}; exec sleep 300'
Restart=on-failure
RestartSec=1s
[Install]
WantedBy=default.target
""")
    write_unit("app-disabled.service", f"""[Unit]
Description=app disabled
[Service]
Type=simple
ExecStart=/bin/sh -c 'echo app-disabled-start >> {LOG}; exec sleep 300'
[Install]
WantedBy=default.target
""")
    write_unit("limited.service", f"""[Unit]
Description=limited
[Service]
Type=simple
MemoryMax=64M
CPUQuota=25%
ExecStart=/bin/sh -c 'echo limited-start >> {LOG}; exec sleep 300'
""")
    p = start_manager()
    try:
        for u in ("docker.service", "homelabs.service", "media.service", "app-enabled.service", "app-stopped.service"):
            r = ctl("enable", u)
            if r.returncode != 0:
                report("enable-" + u, False, r.stderr.strip()[:200])
        ctl("daemon-reload")
        r = ctl("start", "default.target")
        report("manager-start-default", r.returncode == 0, r.stderr.strip()[:200])
        time.sleep(4)
        log = open(LOG).read() if os.path.exists(LOG) else ""
        print("ORDER LOG:\n" + log)
        lines = log.strip().splitlines()
        report("panel-after-docker-ready", any("panel-start" in l and "docker_sock=yes" in l for l in lines), log.replace("\n", " | "))
        report("app-after-media", any("app-enabled-start" in l and "media=yes" in l for l in lines), log.replace("\n", " | "))
        report("disabled-not-started", "app-disabled-start" not in log and active("app-disabled.service") != "active", active("app-disabled.service"))
        r = ctl("stop", "app-stopped.service")
        time.sleep(0.5)
        report("manual-stop", active("app-stopped.service") == "inactive", active("app-stopped.service"))
        pid = ctl("show", "-p", "MainPID", "--value", "app-enabled.service").stdout.strip()
        os.kill(int(pid), signal.SIGKILL)
        time.sleep(2.5)
        pid2 = ctl("show", "-p", "MainPID", "--value", "app-enabled.service").stdout.strip()
        report("restart-on-failure-kill", active("app-enabled.service") == "active" and pid2 not in ("", "0", pid), f"pid {pid}->{pid2}")
        r = ctl("start", "limited.service")
        time.sleep(1)
        mem = ctl("show", "-p", "MemoryMax", "--value", "limited.service").stdout.strip()
        cpu = ctl("show", "-p", "CPUQuotaPerSecUSec", "--value", "limited.service").stdout.strip()
        cg = ctl("show", "-p", "ControlGroup", "--value", "limited.service").stdout.strip()
        report("unit-limit-properties", mem == str(64 * 1024 * 1024), f"MemoryMax={mem} CPUQuotaPerSecUSec={cpu} cg={cg}")
        cgpath = "/sys/fs/cgroup" + cg
        files = sorted(os.listdir(cgpath)) if os.path.isdir(cgpath) else []
        report("unit-cgroup-limit-files", "memory.max" in files and "cpu.max" in files, ",".join(files))
        ctl("stop", "limited.service")
    finally:
        stop_manager(p)
    time.sleep(0.5)
    if os.path.exists(WORK + "/docker.sock"):
        os.remove(WORK + "/docker.sock")
    if os.path.exists(WORK + "/media.mounted"):
        os.remove(WORK + "/media.mounted")
    with open(LOG, "a") as f:
        f.write("--- manager restart (reboot emulation) ---\n")
    p = start_manager()
    try:
        ctl("start", "default.target")
        time.sleep(4)
        log = open(LOG).read()
        tail = log.split("--- manager restart (reboot emulation) ---")[-1]
        print("AFTER RESTART:\n" + tail)
        report("enabled-starts-after-reboot", "app-enabled-start" in tail, tail.replace("\n", " | "))
        report("manual-stop-lost-after-reboot", "app-stopped-start" in tail, tail.replace("\n", " | "))
        report("disabled-stays-after-reboot", "app-disabled-start" not in tail, tail.replace("\n", " | "))
    finally:
        stop_manager(p)
    print("SUMMARY", json.dumps(results))

if __name__ == "__main__":
    main()
