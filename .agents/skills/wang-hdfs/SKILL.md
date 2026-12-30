---
name: wang-hdfs
description: Bounded WebHDFS metadata and explicit loopback NameNode/DataNode read windows in Wang. Use for strict metadata and safe local fixture integration, not production HDFS authentication.
---

Read wang.toml, wang.lock, README.md and src/Lib.wang. Exact HTTP dependency
10438542735efc1cada32c6839fe6da36e35032d. Keep reviewed pins.

- DecodeFileStatus/DecodeListStatus: strict input 256KiB, depth16,
  token32768, keys128, exact signed int64 numerical lexical windows,
  list≤256; failure no partial metadata.
- GetFileStatusLocal and ListStatusLocal: only explicit 127.0.0.1:port,
  lexical HDFS path, synthetic simple user.name. No real credentials,
  Kerberos/delegation/TLS or external service.
- ReadWindowLocal: one bounded 1MiB window, NameNode OPEN+noredirect JSON
  followed by only independently approved DataNode, exact path/op/offset/
  length/user/RPC, no extra query/token or direct forwarding. One absolute
  deadline, exact body count, no retry. Expected length is not file snapshot
  identity/checksum; actual file consistency and durable writes caller-owned.
- Inspect Ok/Error/UnknownOutcome; errors return no partial data.

Run wang check ., wang test tests/Metadata.test.wang --strict -j 1 and
--strict --native -j 1; WANG_GATE_COMPILER=wang python3 -B
integration/RunLocalPeer.py. Owned tiny loopback fixtures only, never large
files: 1TiB is logical offset, four real payload bytes. See exact receipts
in README. Generate bilingual API via tools/GenerateApi.py --wang-root
../wang --wang <reviewed compiler>, then --check.
- Optional native verified TLS child https/README.md, same-source HDFS
  root+child and exact HTTP root+child. Shared pure PrepareMetadataTarget,
  PrepareRead and ValidateDataLocation perform no I/O or authentication.
- Generic metadata HTTP transport is deliberately private; strict external
  refusal: `WANG_GATE_COMPILER=wang python3 -B integration/CheckPrivateTransport.py`.
  Do not expose an arbitrary raw endpoint or target via HDFS.
- `BeginListStatusBatch`/`PrepareListStatusBatchTarget`/
  `DecodeListStatusBatch`/`ListStatusBatchLocal`: immutable scope cursor,
  explicit raw pathSuffix startAfter, cap256 and256KiB, strict forward byte
  order, no auto-pagination or snapshot; NameNode dfs.ls.limit controls
  actual server size. Only synthetic loopback local. `DirectoryBatch.test.wang`
  VM/native and `integration/RunBatchPeer.py`, external private cursor gate.
- `HdfsHttps.ListStatusBatchVerified`: one cursor-bound authenticated
  NameNode TLS request, shared strict progress, no implicit pagination or
  DataNode redirect; synthetic native10/10, batch profile.

- Explicit no-overwrite `CreateFileLocal(nameNode,dataNode,rpc,path,user,body,timeoutMs)`: loopback only, distinct NameNode/DataNode authorities, ASCII unreserved path, 0–896KiB binary body, permission600, existing parent only, no token/doAs. Empty NameNode PUT noredirect, strict seven-field JSON location validation, rebuilt DataNode PUT, optional one bodyless100 then exact empty201 and hdfs RPC/path Location. Invalid result after attempted DataNode dispatch is unknown; no replay/delete/append/overwrite. Actual independent synthetic VM/native19/19 each, pure1/1 each, strict8/314/54, HTTP pin9be501bf. No real Hadoop proof or large streaming. Source reference: [Apache WebHDFS CREATE](https://hadoop.apache.org/docs/current/hadoop-project-dist/hadoop-hdfs/WebHDFS.html#Create_and_Write_to_a_File).
- 显式不覆盖 CREATE（仅回环），已有父目录、ASCII 非保留路径、0–896KiB；双节点独立授权，不转发原跳转或令牌，严格最终状态和位置。尝试 DataNode 发送后异常为不确定，不重试或删除。合成双通道各19/19，非真实集群验证。

<!-- wang-cwang-policy:v2 -->
## Native dependency policy

- Default validation and final acceptance for every official Wang library/feature, including optional TLS, H2, H3 and QUIC, require explicit `CWANG=0` with compiler-shipped verified target providers. No user-installed external archive, native library or C toolchain for official features. Prefer only affected VM/WBC or supported stock native tests.
- Never silently set `CWANG=1` or retry using a hosted toolchain after a stock failure. Unset transitional behavior or a link-only artifact is not proof of stock native execution. Report unsupported targets and actual gaps honestly.
- `CWANG=1` is restricted to an explicitly selected user-supplied foreign C ABI, dynamic library or external provider. Current official adapters that still need a separately supplied archive may have explicitly selected `CWANG=1` transitional compatibility receipts only; this is not final/default acceptance. Keep exact pins and do not broaden runtime/platform claims.
<!-- /wang-cwang-policy:v2 -->

- Exact canonical current source d49da6a85ff277a5a99287ebf27b4c5862675151, HTTP efa2511; CWANG=0 strict retirement19f primary root 9/9 local VM actual and HTTPS local graph 11/452/66 ownership clean. Historical native/cloud/service proofs stay version-scoped.
