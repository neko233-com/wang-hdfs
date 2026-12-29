#!/usr/bin/env bash
# Exact public same-snapshot graph, existing reviewed native archive, no build
# of framework or TLS archive. Disposable credentials and local-only peer.
set -euo pipefail
umask 077
script_root="$(cd "$(dirname "$0")/.." && pwd)"
pin="${1:-}"
http_pin=10438542735efc1cada32c6839fe6da36e35032d
[[ "$pin" =~ ^[0-9a-f]{40}$ ]] || { echo "usage: $0 <reviewed HDFS full commit>"; exit 2; }
: "${WANG_GATE_COMPILER:?set reviewed compiler absolute path}"
: "${WANG_TLS_STATIC_ARCHIVE:?set exact trusted archive absolute path}"
: "${WANG_TLS_UNWIND_ARCHIVE:?set exact trusted libunwind absolute path}"
scratch=$(mktemp -d /tmp/wang-hdfs-https-gate.XXXXXX)
trap 'rm -rf -- "$scratch"' EXIT HUP INT TERM
mkdir "$scratch/app" "$scratch/run"
export WANG_HOME="$scratch/cache" GIT_TERMINAL_PROMPT=0
profile="${WANG_HDFS_NATIVE_PROFILE:-standard}"
case "$profile" in standard) fixture=NativeGate;; batch) fixture=NativeBatchGate;; create) fixture=NativeCreateGate; http_pin=9be501bf0fae9df267ceb480c91050b86bba401d;; stream) fixture=NativeStreamCreateGate; http_pin=9697fb051a748dc016437ac3d7295254a0d5a1cb;; *) echo "unsupported gate profile" >&2; exit 2;; esac
cp "$script_root/tests/$fixture.wang" "$scratch/app/Main.wang"
cat > "$scratch/app/wang.toml" <<'MANIFEST'
[package]
name = "wang-hdfs-https-gate"
version = "0.1.0"
entry = "Main.wang"
[dependencies]
hdfs = { git = "https://github.com/neko233-com/wang-hdfs", branch = "main" }
hdfs_https = { git_package = { origin = "https://github.com/neko233-com/wang-hdfs", branch = "main", subdir = "https" } }
http = { git = "https://github.com/neko233-com/wang-http", branch = "main" }
https = { git_package = { origin = "https://github.com/neko233-com/wang-http", branch = "main", subdir = "https" } }
MANIFEST
python3 -B - "$WANG_GATE_COMPILER" "$scratch/app" "$pin" "$http_pin" <<'PY'
import os,signal,subprocess,sys,tomllib
compiler,app,pin,http_pin=sys.argv[1:]
p=subprocess.Popen([compiler,"get",app,"--install","hdfs_https","--commit",pin,"--install","https","--commit",http_pin,"--reachable"],start_new_session=True)
try: code=p.wait(timeout=60)
except subprocess.TimeoutExpired:
 os.killpg(p.pid,signal.SIGKILL);p.wait();raise SystemExit(124)
if code:raise SystemExit(code)
with open(app+"/wang.lock","rb") as f: lock=tomllib.load(f)
rows={r["name"]:r for r in lock["packages"]}
assert lock["version"]==3 and set(rows)=={"hdfs","hdfs_https","http","https"}
assert all(rows[k]["commit"]==pin for k in ("hdfs","hdfs_https"))
assert all(rows[k]["commit"]==http_pin for k in ("http","https"))
assert rows["hdfs_https"]["subdir"]=="https" and rows["https"]["subdir"]=="https"
PY
"$WANG_GATE_COMPILER" check "$scratch/app"
"$WANG_GATE_COMPILER" build-bin "$scratch/app" --backend native --no-plugins --target x86_64-unknown-linux-musl -o "$scratch/run/client"
file "$scratch/run/client/wang-hdfs-https-gate"
shasum -a256 "$WANG_GATE_COMPILER" "$WANG_TLS_STATIC_ARCHIVE" "$WANG_TLS_UNWIND_ARCHIVE" "$scratch/run/client/wang-hdfs-https-gate"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local go build -o "$scratch/run/peer" "$script_root/tests/$fixture.go"
cd "$scratch/run"
for node in nn dn; do
 openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 1 -sha256 -subj "/CN=Ephemeral $node Gate CA" -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign,cRLSign' -keyout "$node-ca.key" -out "$node-ca.pem" >/dev/null 2>&1
 openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=$node.fixture" -keyout "$node.key" -out "$node.csr" >/dev/null 2>&1
 printf 'basicConstraints=critical,CA:FALSE\nkeyUsage=critical,digitalSignature\nextendedKeyUsage=serverAuth\nsubjectAltName=DNS:%s.fixture\n' "$node" > "$node.ext"
 openssl x509 -req -in "$node.csr" -CA "$node-ca.pem" -CAkey "$node-ca.key" -set_serial 1 -days 1 -sha256 -extfile "$node.ext" -out "$node.pem" >/dev/null 2>&1
 openssl x509 -in "$node-ca.pem" -outform DER -out "$node.der"
 rm "$node-ca.key" "$node-ca.pem" "$node.csr" "$node.ext"
done
[[ -z "$(docker --context kiri ps -q)" ]];sleep 2;[[ -z "$(docker --context kiri ps -q)" ]]
if [[ "$profile" == stream ]]; then
 docker --context kiri run --rm --pull=never --platform linux/amd64 --network none --memory 256m --cpus 1 --pids-limit 128 --tmpfs /fixture:rw,size=8m,mode=0700 --mount type=bind,src="$scratch/run",dst=/bench,readonly --workdir /fixture ubuntu:24.04 timeout -k 3s 17s sh -c 'cp /bench/nn.der /bench/dn.der . && /bench/peer /bench/client/wang-hdfs-https-gate'
else
 docker --context kiri run --rm --pull=never --platform linux/amd64 --network none --memory 256m --cpus 1 --pids-limit 128 --mount type=bind,src="$scratch/run",dst=/bench,readonly --workdir /bench ubuntu:24.04 timeout -k 3s 35s /bench/peer /bench/client/wang-hdfs-https-gate
fi
