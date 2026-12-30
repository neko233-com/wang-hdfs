#!/usr/bin/env bash
# Exact public same-snapshot graph, compiler-owned stock provider by default; no build
# of framework or TLS archive. Disposable credentials and local-only peer.
set -euo pipefail
umask 077
script_root="$(cd "$(dirname "$0")/.." && pwd)"
pin="${1:-}"
http_pin=efa2511f6d8a63b89f3a1be14b043e4e487c2206
[[ "$pin" =~ ^[0-9a-f]{40}$ ]] || { echo "usage: $0 <reviewed HDFS full commit>"; exit 2; }
: "${WANG_GATE_COMPILER:?set reviewed compiler absolute path}"
[[ "$WANG_GATE_COMPILER" == /* && -x "$WANG_GATE_COMPILER" ]] || { echo "need absolute executable reviewed compiler" >&2; exit 2; }
mode="${CWANG-0}"
case "$mode" in
 0) [[ -z "${WANG_TLS_STATIC_ARCHIVE+x}" && -z "${WANG_TLS_UNWIND_ARCHIVE+x}" ]] || { echo "stock0 rejects external TLS archives" >&2; exit 2; };;
 1) : "${WANG_TLS_STATIC_ARCHIVE:?set exact trusted transitional archive absolute path}"; : "${WANG_TLS_UNWIND_ARCHIVE:?set exact trusted transitional libunwind absolute path}";
    [[ "$WANG_TLS_STATIC_ARCHIVE" == /* && -f "$WANG_TLS_STATIC_ARCHIVE" && "$WANG_TLS_UNWIND_ARCHIVE" == /* && -f "$WANG_TLS_UNWIND_ARCHIVE" ]] || exit 2;;
 *) echo "CWANG must be 0 or explicit transitional 1" >&2; exit 2;;
esac
# Optional independent peer preparation is explicit, never a fallback.
prepare_peer="${WANG_GATE_PREPARE_PEER-0}"
case "$prepare_peer" in
 0) : "${WANG_GATE_PEER:?optional independent gate needs exact prebuilt Linux amd64 peer; maintainer may explicitly select WANG_GATE_PREPARE_PEER=1}"
    : "${WANG_GATE_PEER_SHA256:?set exact reviewed prebuilt peer SHA256}"
    [[ "$WANG_GATE_PEER" == /* && -f "$WANG_GATE_PEER" && -x "$WANG_GATE_PEER" && "$WANG_GATE_PEER_SHA256" =~ ^[0-9a-f]{64}$ ]] || exit 2
    [[ "$(shasum -a256 "$WANG_GATE_PEER" | cut -d' ' -f1)" == "$WANG_GATE_PEER_SHA256" ]] || { echo "independent peer hash mismatch" >&2; exit 2; };;
 1) [[ -z "${WANG_GATE_PEER+x}" && -z "${WANG_GATE_PEER_SHA256+x}" ]] || exit 2;;
 *) echo "invalid independent peer preparation mode" >&2; exit 2;;
esac
export CWANG=0 # Pure source acquisition/check never uses a hosted native compiler.
compiler_hash="$(shasum -a256 "$WANG_GATE_COMPILER")"
scratch=$(mktemp -d /tmp/wang-hdfs-https-gate.XXXXXX)
trap 'rm -rf -- "$scratch"' EXIT HUP INT TERM
mkdir "$scratch/app" "$scratch/run" "$scratch/home" "$scratch/git-only"
# User permits external Git solely for exact package custody; no C toolchain in compiler PATH.
git_path="${WANG_GATE_GIT:-$(command -v git)}"
[[ "$git_path" == /* && -x "$git_path" ]] || { echo "configured Git unavailable" >&2; exit 2; }
ln -s "$git_path" "$scratch/git-only/git"
env -i PATH="$scratch/git-only" HOME="$scratch/home" GIT_CONFIG_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0 git --version
shasum -a256 "$git_path"
export WANG_HOME="$scratch/cache" GIT_TERMINAL_PROMPT=0
profile="${WANG_HDFS_NATIVE_PROFILE:-standard}"
case "$profile" in standard) fixture=NativeGate;; batch) fixture=NativeBatchGate;; create) fixture=NativeCreateGate; http_pin=efa2511f6d8a63b89f3a1be14b043e4e487c2206;; stream) fixture=NativeStreamCreateGate; http_pin=efa2511f6d8a63b89f3a1be14b043e4e487c2206;; *) echo "unsupported gate profile" >&2; exit 2;; esac
cp "$script_root/tests/$fixture.wang" "$scratch/app/Main.wang"
cat > "$scratch/app/wang.toml" <<'MANIFEST'
[package]
name = "wang-hdfs-https-gate"
version = "0.1.0"
entry = "Main.wang"
[dependencies]
Hdfs = { git = "https://github.com/neko233-com/wang-hdfs", branch = "main" }
HdfsHttps = { git_package = { origin = "https://github.com/neko233-com/wang-hdfs", branch = "main", subdir = "https" } }
WangHttp = { git = "https://github.com/neko233-com/wang-http", branch = "main" }
WangHttps = { git_package = { origin = "https://github.com/neko233-com/wang-http", branch = "main", subdir = "https" } }
MANIFEST
env -u WANG_TLS_STATIC_ARCHIVE -u WANG_TLS_UNWIND_ARCHIVE python3 -B - "$WANG_GATE_COMPILER" "$scratch/app" "$pin" "$http_pin" <<'PY'
import os,signal,subprocess,sys,tomllib
compiler,app,pin,http_pin=sys.argv[1:]
p=subprocess.Popen([compiler,"get",app,"--install","HdfsHttps","--commit",pin,"--install","WangHttps","--commit",http_pin,"--reachable"],start_new_session=True)
try: code=p.wait(timeout=60)
except subprocess.TimeoutExpired:
 os.killpg(p.pid,signal.SIGKILL);p.wait();raise SystemExit(124)
if code:raise SystemExit(code)
with open(app+"/wang.lock","rb") as f: lock=tomllib.load(f)
Rows={r["name"]:r for r in lock["packages"]}
assert lock["version"]==3 and set(rows)=={"Hdfs","HdfsHttps","WangHttp","WangHttps"}
assert all(rows[k]["commit"]==pin for k in ("Hdfs","HdfsHttps"))
assert all(rows[k]["commit"]==http_pin for k in ("WangHttp","WangHttps"))
assert rows["HdfsHttps"]["subdir"]=="https" and rows["WangHttps"]["subdir"]=="https"
PY
lock_hash="$(shasum -a256 "$scratch/app/wang.lock")"
if [[ "$mode" == 0 ]]; then
 # Installed typed graph checks may invoke Git for custody. Only Git is on PATH.
 env -i CWANG=0 PATH="$scratch/git-only" HOME="$scratch/home" WANG_HOME="$scratch/cache" GIT_CONFIG_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0 "$WANG_GATE_COMPILER" check "$scratch/app"
 env -i CWANG=0 PATH="$scratch/git-only" HOME="$scratch/home" WANG_HOME="$scratch/cache" GIT_CONFIG_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0 "$WANG_GATE_COMPILER" build-bin "$scratch/app" --backend native --no-plugins --target x86_64-unknown-linux-musl -o "$scratch/run/client"
else
 env -u WANG_TLS_STATIC_ARCHIVE -u WANG_TLS_UNWIND_ARCHIVE "$WANG_GATE_COMPILER" check "$scratch/app"
 echo "TRANSITIONAL ONLY: explicit CWANG=1 external archive, not stock acceptance" >&2
 CWANG=1 "$WANG_GATE_COMPILER" build-bin "$scratch/app" --backend native --no-plugins --target x86_64-unknown-linux-musl -o "$scratch/run/client"
fi
[[ "$(shasum -a256 "$scratch/app/wang.lock")" == "$lock_hash" ]] || { echo "source lock changed during gate" >&2; exit 2; }
[[ "$(shasum -a256 "$WANG_GATE_COMPILER")" == "$compiler_hash" ]] || { echo "compiler changed during gate" >&2; exit 2; }
file "$scratch/run/client/wang-hdfs-https-gate"
shasum -a256 "$WANG_GATE_COMPILER" "$scratch/run/client/wang-hdfs-https-gate"
if [[ "$mode" == 1 ]]; then shasum -a256 "$WANG_TLS_STATIC_ARCHIVE" "$WANG_TLS_UNWIND_ARCHIVE"; fi
if [[ "$prepare_peer" == 1 ]]; then
 echo "MAINTAINER ONLY: preparing independent synthetic Go peer (no dependency downloads)" >&2
 GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go build -o "$scratch/run/peer" "$script_root/tests/$fixture.go"
else
 cp "$WANG_GATE_PEER" "$scratch/run/peer"
 [[ "$(shasum -a256 "$scratch/run/peer" | cut -d' ' -f1)" == "$WANG_GATE_PEER_SHA256" ]] || exit 2
fi
shasum -a256 "$scratch/run/peer"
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
 docker --context kiri run --rm -e CWANG="$mode" --pull=never --platform linux/amd64 --network none --memory 256m --cpus 1 --pids-limit 128 --tmpfs /fixture:rw,size=8m,mode=0700 --mount type=bind,src="$scratch/run",dst=/bench,readonly --workdir /fixture ubuntu:24.04 timeout -k 3s 17s sh -c 'cp /bench/nn.der /bench/dn.der . && /bench/peer /bench/client/wang-hdfs-https-gate'
else
 docker --context kiri run --rm -e CWANG="$mode" --pull=never --platform linux/amd64 --network none --memory 256m --cpus 1 --pids-limit 128 --mount type=bind,src="$scratch/run",dst=/bench,readonly --workdir /bench ubuntu:24.04 timeout -k 3s 35s /bench/peer /bench/client/wang-hdfs-https-gate
fi
