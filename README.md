# wang-hdfs

English | [简体中文](README-CN.md) | [API (EN)](docs/api/en/index.html) | [API (中文)](docs/api/zh-CN/index.html)

Bounded read-only WebHDFS metadata and data-window client in Wang. First
stage intentionally operates only on **trusted synthetic IPv4 loopback
HTTP endpoints**; no public network, real HDFS cluster, TLS or production
authentication.

## Contract

- `DecodeFileStatus(bytes)` and `DecodeListStatus(bytes,maxEntries)` parse
  the documented JSON wrappers. Bounds: 256KiB complete metadata document,
  depth16, 32768 tokens, 128 keys/object, signed int64 number lexemes only.
  Duplicate decoded keys (including escaped aliases), malformed UTF8/JSON,
  overflow, float/exponent numbers, incorrect required fields, duplicate
  list names and cap excess reject with no partial result. File status
  retains exact length, times, block size, replication, permissions, owner,
  group, kind and optional fileId (absent -1), no float conversion.
  Directory listing has explicit cap 1..256 entries; no unbounded pagination.
  The strict list API expects directory children with nonempty path suffixes;
  it does not model LISTSTATUS on an individual file or all optional schema
  fields/symlink targets.
- `GetFileStatusLocal(endpoint,path,user,timeoutMs)`,
  `ListStatusLocal(endpoint,path,user,maxEntries,timeoutMs)` issue exactly
  one GET to configured `127.0.0.1:port`, require HTTP200 and JSON media type.
  Raw slash-leading HDFS path must be lexical, nonempty segments, no dot
  traversal/backslash/control, at most1024 UTF8 bytes, canonical encoded
  path ≤3072; URI-encode each segment separately. Simple `user.name` is a
  synthetic fixture identity, **not authentication**. Never use real
  production username/credentials in this diagnostic API. No automatic
  retries or redirects; errors omit remote raw messages.
- `ReadWindowLocal(nameNode,dataNode,nameNodeRpc,path,user,offset,count,expectedLength,timeoutMs)`
  reads one explicit window, 1..1MiB; signed int64 offset, length, next
  offset. Caller supplies expected total length from its metadata receipt;
  offset at EOF returns empty with no network, short final window is requested
  explicitly. One NameNode request uses `op=OPEN&noredirect=true` and exact
  offset/length/simple user. Require HTTP200 and JSON exactly
  `{"Location":"..."}`. Validate exact separately allowed DataNode endpoint,
  scheme, canonical path, exactly one of each allowed query key (OPEN, offset,
  length, user.name, namenoderpcaddress equal caller expectation); reject
  duplicate or extra keys, token injection, fragments, host/path/operation
  changes or other redirects. **Never forward the Location string**:
  reconstruct the DataNode request from caller-validated values, no
  headers/credentials copied. Only one DataNode hop; same absolute deadline,
  HTTP200 application/octet-stream and exactly expected body length. No
  implicit retry, writes, downloads, file I/O or persistent buffering.
- An expected file length is not a snapshot lock or checksum. App owns
  immutable file policy, path/metadata coordination, checksum, resume and
  on-disk transaction. FileId is optional metadata, not an identity guarantee
  during reads. A 1TiB logical offset uses only four real bytes.
- `UnknownOutcome` preserves attempted-transport uncertainty; no result
  data on refusal. HTTP error bodies/raw redirects are never exposed.
  Local simple-name fixture only; Kerberos/SPNEGO, delegation tokens,
  Secure WebHDFS, 307 Location forwarding, writes, HA, remote cluster
  interoperability and snapshot-consistent directory traversal are explicitly unsupported.
  Explicit bounded batch pagination is separate below.

Reference: [Apache Hadoop WebHDFS REST API](https://hadoop.apache.org/docs/current/hadoop-project-dist/hadoop-hdfs/WebHDFS.html)
(GETFILESTATUS, LISTSTATUS, OPEN with noredirect).

## Install and verify

Named package dependency in a lock-owning project; select reviewed exact
commits for both root and its declared HTTP dependency:

```toml
Hdfs = { git = "https://github.com/neko233-com/wang-hdfs", branch = "main" }
WangHttp = { git = "https://github.com/neko233-com/wang-http", branch = "main" }
```

HTTP exact pin `10438542735efc1cada32c6839fe6da36e35032d`.
Fresh package checkout if no installed cache:
`wang get . --install WangHttp --commit 10438542735efc1cada32c6839fe6da36e35032d --reachable`.
Do not implicitly advance a consumer or declaring lock.

```sh
wang check .
wang test tests/Metadata.test.wang --strict -j 1
wang test tests/Metadata.test.wang --strict --native -j 1
WANG_GATE_COMPILER=wang python3 -B integration/RunLocalPeer.py
python3 -B tools/GenerateApi.py --wang-root ../wang --wang <compiler>
# append --check for deterministic exact verification
```

Source and docs include no real cluster information or credentials.

## Actual verification

Exact Wang 1.0.10 macOS arm64 compiler SHA-256
`b0f1664c7dc80e63d75d9bc056843f7ec85a7c25c75868f59c0381fcb2a8baed`.
Strict package ownership (8 modules/286 functions/48 structs); VM/native
4/4 pure metadata cases each. Exact integer 9007199254740993 above binary64
integer precision is retained on both lanes; duplicate escaped JSON aliases,
unsafe suffix, numeric overflow/fraction/exponent and list caps reject.

Independent stdlib Python two-listener peer: 15 real scenarios VM/native each
(status, list, one 1TiB logical final range, wrong host/path/op/offset/user/RPC,
token injection, duplicate query and escaped duplicate JSON, 307 refusal,
truncation and short body). Two additional actual malformed metadata
HTTP200 receipts plus the two valid status/list paths passed on both lanes
after a narrow receipt fix (17 unique scenarios each, incremental not full
re-run). All refused location scenarios prove no DataNode connection; none
forwards authorization/cookie or retries. Only four real bytes for large
logical range; owned scratch/output and listeners closed.
Exact isolated public HTTP cold install also passed package and four VM
metadata tests, v3 lock SHA256
`5a1f8cf19588232620af39f7c1fbd9fd2db5fe508ff7a5c5579046fb73564bd2`
byte-identical (before narrow known-HTTP-status receipt fix; dependency
unchanged). Final exact source archive recheck passed.
Generated API checked 29 entry declarations / 9 reviewed bilingual contracts /
20 structural-only, two global initializers omitted; both anchors and
deterministic Check passed. No real HDFS cluster, TLS, Kerberos, Windows/Linux
native execution, writes, throughput or whole-production claim.

Optional [verified native HTTPS child](https/README.md) now shares pure
PrepareMetadataTarget/PrepareRead/ValidateDataLocation and exact root bounds.
Separate explicit NameNode/DataNode CA/name/endpoint, verified TLS1.3 before
HTTP; no Kerberos, delegation credentials, live Hadoop cluster, plaintext
fallback or other native target claim. Actual native Kiri15/15; root
pure VM/native5/5 and affected local11/11 each.

Internal generic metadata transport is private: both `metadataFetch` and
the retired `MetadataFetch` spelling are rejected from a separate importing
package by strict check (no network execution). Exact affected checks: strict
8 modules/289 functions/49 structs; metadata VM/native 5/5 each and four
status/list wire scenarios each. Root API 32 declarations, 13 reviewed,
19 structural-only, deterministic Check. Existing TLS proof remains scoped
to its previously recorded source.

### Explicit bounded iterative directory listing

`BeginListStatusBatch(authority,path,user,startAfter,maxEntries)` binds
exact caller-approved authority/path/simple username and local cap1–256
entries. Optional raw single `pathSuffix` resume, empty starts first;
`PrepareListStatusBatchTarget` percent-encodes suffix once. The official
`LISTSTATUS_BATCH` response is `DirectoryListing.partialListing.FileStatuses.
FileStatus` + `remainingEntries` (nonnegative int32). Strict bounded
256KiB JSON, exact integer lexemes, UTF8 byte lexical forward progress,
no duplicates/backtracking/empty-more or partial results. Return immutable
`Next` cursor explicitly; completed cursor cannot request again.
`remainingEntries` is server hint (mutation may change it), `SeenEntries`
counts since explicit start/resume, not snapshot total. NameNode `dfs.ls.limit`
controls server batch size; local cap rejects oversized batch (no invented
wire limit query). Root `ListStatusBatchLocal` only synthetic loopback,
no automatic next/retry/redirect or real credentials. Official reference:
https://hadoop.apache.org/docs/current/hadoop-project-dist/hadoop-hdfs/WebHDFS.html#Iteratively_List_a_Directory
Actual latest private-field Wang1.0.10 compiler2dcb5f (strict8/302/51),
pure VM/native3/3, independent local wire8/8 each (two actual pages, exact
UTF8 reserved suffix, wrong order/count/overflow/media/remote error/redirect/
truncate); external direct/reflection scope seal denied. No giant listing
or live Hadoop/cluster auth. Native HTTPS batch is separate.

Optional `HdfsHttps.ListStatusBatchVerified` actual native Linux x64 TLS1.3
synthetic10/10; see [verified receipt](https/README.md). Root batch remains
local diagnostic only.

- Explicit no-overwrite `CreateFileLocal(nameNode,dataNode,rpc,path,user,body,timeoutMs)`: loopback only, distinct NameNode/DataNode authorities, ASCII unreserved path, 0–896KiB binary body, permission600, existing parent only, no token/doAs. Empty NameNode PUT noredirect, strict seven-field JSON location validation, rebuilt DataNode PUT, optional one bodyless100 then exact empty201 and hdfs RPC/path Location. Invalid result after attempted DataNode dispatch is unknown; no replay/delete/append/overwrite. Actual independent synthetic VM/native19/19 each, pure1/1 each, strict8/314/54, HTTP pin9be501bf. No real Hadoop proof or large streaming. Source reference: [Apache WebHDFS CREATE](https://hadoop.apache.org/docs/current/hadoop-project-dist/hadoop-hdfs/WebHDFS.html#Create_and_Write_to_a_File).
- 显式不覆盖 CREATE（仅回环），已有父目录、ASCII 非保留路径、0–896KiB；双节点独立授权，不转发原跳转或令牌，严格最终状态和位置。尝试 DataNode 发送后异常为不确定，不重试或删除。合成双通道各19/19，非真实集群验证。

## Canonical migration receipt

Current source requires PascalCase aliases `Hdfs`, `HdfsHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 9/9 existing local synthetic VM tests, optional HTTPS local same-candidate graph 11/452/66 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
Existing external private owner/reflection/transport denial probes passed on canonical local graph; no network.
