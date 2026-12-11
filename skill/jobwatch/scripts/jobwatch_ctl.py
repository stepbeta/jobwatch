#!/usr/bin/env python3
"""Manage the jobwatch binary for the jobwatch skill (stdlib only).

Subcommands (all print one JSON object on stdout; exit code 0 = ok):
  locate                       find the binary: ./jobwatch first, then PATH
  check-update [--force]       compare installed vs latest release (cached 24h)
  decline --version vX.Y.Z     remember that the user declined this version
  install --version vX.Y.Z [--dest DIR]
                               download that exact release, verify sha256, install
  start [--binary P] [--db P] [--port N]
                               run `jobwatch serve` in the background (idempotent)
  status [--port N]            is the server up? which pid/db/version?
  stop                         stop the server started by `start`

Runtime state lives in $JOBWATCH_SKILL_HOME (default ~/.config/jobwatch-skill):
state.json (update-check cache, db path), serve.json (pid), serve.log.
"""
import argparse
import hashlib
import json
import os
import platform
import re
import shutil
import subprocess
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

REPO = "stepbeta/jobwatch"
HOME = Path(os.environ.get("JOBWATCH_SKILL_HOME", Path.home() / ".config" / "jobwatch-skill"))
STATE_FILE = HOME / "state.json"
PID_FILE = HOME / "serve.json"
LOG_FILE = HOME / "serve.log"
CHECK_INTERVAL = 24 * 3600
EXE = "jobwatch.exe" if os.name == "nt" else "jobwatch"
TAG_RE = re.compile(r"^v\d+\.\d+\.\d+$")


def out(obj, code=0):
    print(json.dumps(obj, indent=2))
    sys.exit(code)


def fail(msg, **extra):
    out({"ok": False, "error": msg, **extra}, 1)


def load_state():
    try:
        return json.loads(STATE_FILE.read_text())
    except (OSError, ValueError):
        return {}


def save_state(state):
    HOME.mkdir(parents=True, exist_ok=True)
    STATE_FILE.write_text(json.dumps(state, indent=2))


def http_get(url, timeout=20):
    req = urllib.request.Request(url, headers={"User-Agent": "jobwatch-skill"})
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return r.read()


def parse_ver(s):
    m = re.search(r"(\d+)\.(\d+)\.(\d+)", s or "")
    return tuple(int(x) for x in m.groups()) if m else None


def binary_version(path):
    try:
        r = subprocess.run([str(path), "--version"], capture_output=True, text=True, timeout=10)
    except (OSError, subprocess.SubprocessError):
        return None
    v = parse_ver(r.stdout + r.stderr)
    return "v%d.%d.%d" % v if v else None  # None for dev builds


def find_binary():
    local = Path.cwd() / EXE
    if local.is_file() and os.access(local, os.X_OK):
        return str(local), "cwd"
    found = shutil.which("jobwatch")
    return (found, "PATH") if found else (None, None)


def health(port, timeout=2):
    try:
        return json.loads(http_get(f"http://127.0.0.1:{port}/api/health", timeout))
    except (OSError, ValueError):
        return None


def pid_alive(pid):
    try:
        os.kill(pid, 0)
    except OSError:
        return False
    if os.name == "nt":
        return True
    # guard against pid reuse: the process must still look like jobwatch
    r = subprocess.run(["ps", "-p", str(pid), "-o", "comm="], capture_output=True, text=True)
    return "jobwatch" in r.stdout


def latest_tag():
    data = json.loads(http_get(f"https://api.github.com/repos/{REPO}/releases/latest"))
    tag = data.get("tag_name", "")
    if not TAG_RE.match(tag):
        raise ValueError(f"unexpected tag {tag!r}")
    return tag


def cmd_locate(_a):
    path, where = find_binary()
    out({"found": bool(path), "path": path, "location": where,
         "version": binary_version(path) if path else None})


def cmd_check_update(a):
    path, _ = find_binary()
    installed = binary_version(path) if path else None
    st = load_state()
    now = time.time()
    cached = False
    if not a.force and st.get("latest") and now - st.get("checked_at", 0) < CHECK_INTERVAL:
        latest, cached = st["latest"], True
    else:
        try:
            latest = latest_tag()
        except (OSError, ValueError) as e:  # offline / rate limited: never block the user
            out({"ok": True, "installed": installed, "latest": st.get("latest"),
                 "update_available": False, "offer": False, "note": f"check failed: {e}"})
        st.update(latest=latest, checked_at=now)
        save_state(st)
    newer = bool(installed and parse_ver(latest) > parse_ver(installed))
    out({"ok": True, "installed": installed, "latest": latest, "cached": cached,
         "update_available": newer,
         "declined": st.get("declined"),
         # offer only versions the user has not already turned down
         "offer": newer and st.get("declined") != latest})


def cmd_decline(a):
    st = load_state()
    st["declined"] = a.version
    save_state(st)
    out({"ok": True, "declined": a.version})


def asset_name():
    sysname = {"Darwin": "darwin", "Linux": "linux", "Windows": "windows"}.get(platform.system())
    m = platform.machine().lower()
    arch = {"x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}.get(m)
    if not sysname or not arch or (sysname == "windows" and arch != "amd64"):
        fail(f"no prebuilt binary for {platform.system()}/{platform.machine()}; build from source")
    return f"jobwatch-{sysname}-{arch}" + (".exe" if sysname == "windows" else "")


def cmd_install(a):
    if not TAG_RE.match(a.version):
        fail("--version must be an exact tag like v0.3.1 (never 'latest': installs are pinned)")
    asset = asset_name()
    base = f"https://github.com/{REPO}/releases/download/{a.version}"
    dest = Path(a.dest).expanduser().resolve()
    dest.mkdir(parents=True, exist_ok=True)
    try:
        sums = http_get(f"{base}/sha256sums.txt").decode()
        want = next(l.split()[0] for l in sums.splitlines() if l.split()[-1:] == [asset])
        blob = http_get(f"{base}/{asset}", timeout=120)
    except (OSError, StopIteration) as e:
        fail(f"download failed for {a.version}/{asset}: {e}")
    got = hashlib.sha256(blob).hexdigest()
    if got != want:
        fail("sha256 mismatch; nothing installed", expected=want, actual=got)
    target = dest / EXE
    tmp = dest / (EXE + ".part")
    tmp.write_bytes(blob)
    tmp.chmod(0o755)
    os.replace(tmp, target)
    out({"ok": True, "path": str(target), "version": binary_version(target) or a.version,
         "sha256": got, "asset": asset})


def cmd_start(a):
    st = load_state()
    h = health(a.port)
    if h:
        info = json.loads(PID_FILE.read_text()) if PID_FILE.exists() else {}
        out({"ok": True, "already_running": True, "url": f"http://127.0.0.1:{a.port}",
             "health": h, "db": info.get("db")})
    binary = a.binary or find_binary()[0]
    if not binary:
        fail("jobwatch binary not found; run locate / install first")
    db = a.db or st.get("db") or str(Path.cwd() / "jobwatch.db")
    db = str(Path(db).expanduser().resolve())
    HOME.mkdir(parents=True, exist_ok=True)
    Path(db).parent.mkdir(parents=True, exist_ok=True)  # sqlite will not create directories
    log = open(LOG_FILE, "ab")
    kw = {"creationflags": 0x00000008 | 0x00000200} if os.name == "nt" else {"start_new_session": True}
    proc = subprocess.Popen([binary, "serve", "--db", db, "--port", str(a.port)],
                            stdin=subprocess.DEVNULL, stdout=log, stderr=log, **kw)
    for _ in range(40):  # up to ~20s: first start may run migrations
        if proc.poll() is not None:
            break
        if health(a.port):
            PID_FILE.write_text(json.dumps({"pid": proc.pid, "port": a.port, "db": db, "binary": binary}))
            st["db"] = db
            save_state(st)
            out({"ok": True, "already_running": False, "pid": proc.pid, "db": db,
                 "url": f"http://127.0.0.1:{a.port}", "log": str(LOG_FILE)})
        time.sleep(0.5)
    tail = LOG_FILE.read_text(errors="replace")[-1500:]
    fail("server did not become healthy", log_tail=tail)


def cmd_status(a):
    info = json.loads(PID_FILE.read_text()) if PID_FILE.exists() else {}
    port = a.port or info.get("port") or 8080  # default to the port `start` recorded
    h = health(port)
    out({"running": bool(h), "health": h, "url": f"http://127.0.0.1:{port}" if h else None,
         "started_by_skill": bool(info and pid_alive(info.get("pid", 0))), **{k: info.get(k) for k in ("pid", "db")}})


def cmd_stop(_a):
    if not PID_FILE.exists():
        fail("no server started by this skill (nothing to stop)")
    info = json.loads(PID_FILE.read_text())
    pid = info["pid"]
    if not pid_alive(pid):
        PID_FILE.unlink()
        out({"ok": True, "note": "process already gone"})
    os.kill(pid, 15)  # SIGTERM lets SQLite close cleanly
    for _ in range(40):
        if not pid_alive(pid):
            PID_FILE.unlink(missing_ok=True)
            out({"ok": True, "stopped": pid})
        time.sleep(0.25)
    fail(f"pid {pid} still running after 10s", pid=pid)


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    sub = p.add_subparsers(dest="cmd", required=True)
    sub.add_parser("locate").set_defaults(fn=cmd_locate)
    s = sub.add_parser("check-update"); s.add_argument("--force", action="store_true"); s.set_defaults(fn=cmd_check_update)
    s = sub.add_parser("decline"); s.add_argument("--version", required=True); s.set_defaults(fn=cmd_decline)
    s = sub.add_parser("install"); s.add_argument("--version", required=True); s.add_argument("--dest", default="."); s.set_defaults(fn=cmd_install)
    s = sub.add_parser("start"); s.add_argument("--binary"); s.add_argument("--db"); s.add_argument("--port", type=int, default=8080); s.set_defaults(fn=cmd_start)
    s = sub.add_parser("status"); s.add_argument("--port", type=int); s.set_defaults(fn=cmd_status)
    sub.add_parser("stop").set_defaults(fn=cmd_stop)
    a = p.parse_args()
    a.fn(a)


if __name__ == "__main__":
    main()
