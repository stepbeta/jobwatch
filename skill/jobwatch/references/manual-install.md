# Manual install and start (no Python)

Use this reference only when the host has no Python 3 interpreter that
reports `3.x`. The helper (`scripts/jobwatch_ctl.py`) is the preferred
path: it locates the binary, verifies the checksum, starts the server and
tracks the database path. The commands below do the same steps by hand.

Pin an explicit release tag, never `latest`: replace `vX.Y.Z` with the
tag you chose (for example the newest non-prerelease entry on
<https://github.com/stepbeta/jobwatch/releases>). Asset names are stable
across releases; the tag identifies the version.

## Linux and macOS

Run the block for your platform from the folder where the binary should
live.

```sh
tag=vX.Y.Z
base="https://github.com/stepbeta/jobwatch/releases/download/$tag"

# Linux amd64; use jobwatch-linux-arm64 on arm64.
asset=jobwatch-linux-amd64
curl -fLo jobwatch "$base/$asset"
curl -fLo sha256sums.txt "$base/sha256sums.txt"

# Verify the download against the release checksums.
expected=$(grep " $asset\$" sha256sums.txt | awk '{print $1}')
actual=$(sha256sum jobwatch | awk '{print $1}')
[ -n "$expected" ] && [ "$actual" = "$expected" ] || { echo "checksum mismatch" >&2; exit 1; }

chmod +x jobwatch
./jobwatch --db "$HOME/jobwatch/jobwatch.db" serve
```

```sh
tag=vX.Y.Z
base="https://github.com/stepbeta/jobwatch/releases/download/$tag"

# macOS: jobwatch-darwin-amd64 or jobwatch-darwin-arm64.
asset=jobwatch-darwin-arm64
curl -fLo jobwatch "$base/$asset"
curl -fLo sha256sums.txt "$base/sha256sums.txt"

expected=$(grep " $asset\$" sha256sums.txt | awk '{print $1}')
actual=$(shasum -a 256 jobwatch | awk '{print $1}')
[ -n "$expected" ] && [ "$actual" = "$expected" ] || { echo "checksum mismatch" >&2; exit 1; }

chmod +x jobwatch
./jobwatch --db "$HOME/jobwatch/jobwatch.db" serve
```

macOS quarantines binaries downloaded by some tools; if Gatekeeper
refuses the binary, allow it in System Settings or re-download it with
`curl` as shown. The server prints its UI URL
(`http://127.0.0.1:8080`); keep it on loopback and do not pass
`--unsafe-bind`.

The versioned archives (`jobwatch_<version>_<os>_<arch>.tar.gz`) contain
the same binary and the README; their checksum lines are also in
`sha256sums.txt`. They are convenient when the host cannot download a raw
file, but the raw asset above is the simplest path.

## Windows (PowerShell)

```powershell
$tag = "vX.Y.Z"
$asset = "jobwatch-windows-amd64.exe"
$base = "https://github.com/stepbeta/jobwatch/releases/download/$tag"

Invoke-WebRequest "$base/$asset" -OutFile jobwatch.exe
Invoke-WebRequest "$base/sha256sums.txt" -OutFile sha256sums.txt

$expected = (Select-String -Path sha256sums.txt -Pattern " $asset$").Line.Split()[0]
$actual = (Get-FileHash jobwatch.exe -Algorithm SHA256).Hash.ToLower()
if ($actual -ne $expected) { throw "checksum mismatch" }

.\jobwatch.exe --db "$HOME\jobwatch\jobwatch.db" serve
```

The archive form `jobwatch_<version>_windows_amd64.zip` contains the same
`jobwatch-windows-amd64.exe` and the README; extract it and use the
`.exe` from inside.

## Starting, updating and stopping

Always pass an explicit `--db <path>`; a bare `jobwatch serve` creates
`./jobwatch.db` in the current folder and silently gives a different
tracker from another directory. Create the parent folder first if needed.

- Start: `jobwatch --db <path> serve`
- Health check: `curl -f http://127.0.0.1:8080/api/health`
- Stop: end the process (`Ctrl+C` in its terminal, or stop the job or
  process you started).
- Update: stop the server, back up with
  `jobwatch --db <path> backup <path>.<date>.bkp` (the destination must
  not exist), then repeat the download and checksum steps with the new
  pinned tag.

Do not send application data anywhere. The only network access in this
flow is downloading the release assets from GitHub.
