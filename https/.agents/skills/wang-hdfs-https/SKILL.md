---
name: wang-hdfs-https
description: Verified optional native Linux x64 TLS1.3 read-only WebHDFS metadata and two-hop windows with independently trusted node scopes. Not HDFS authentication or cluster execution.
---

Read HTTPS/root manifests, declaring root lock and README. Exact same-source
HDFS root+child and HTTP root+child 10438542735efc1cada32c6839fe6da36e35032d
in application-owned v3 lock. No implicit upgrade or self-lock child.

GetFileStatusVerified/ListStatusVerified: independent trusted name, numeric
endpoint/port, Host, DER CA; root strict metadata. ReadWindowVerified:
independent NameNode/DataNode trust, preflight both, noredirect JSON exact
scheme/authority/path/op/user/RPC/window, no tokens/unknown query, no direct
forward. Rebuild exact DataNode URI, verify its own TLS before HTTP, shared
deadline, exact body length and bounded window≤1MiB. Caller owns expected
length/checksum/persistence, not snapshot identity or automatic retry.

Native Linux x64 musl only with trusted exact archive/unwind; no DNS,
plaintext fallback, VM/WBC, other native runtime, Kerberos/SPNEGO,
delegation credentials, writes, real cluster or production assurance.
Use only synthetic simple username and ephemeral TLS peers. Verify via
scripts/RunNativeGate.sh exact full HDFS source with reviewed compiler/
archive/unwind environment. No archive rebuild or public network beyond
explicit reviewed package acquisition. Previous exact receipt README;
1TiB logical offset four real payload bytes.

- `ListStatusBatchVerified`: immutable root `BeginListStatusBatch` cursor,
  one trusted NameNode HTTPS GET, exact raw suffix progress and local cap;
  NameNode dfs.ls.limit controls server batch, remaining hint no snapshot.
  Explicit Next, no DataNode/redirect/retry. Actual native Linux x64
  synthetic10/10, latest compiler with private fields; `WANG_HDFS_NATIVE_PROFILE=batch`
  exact gate. No real credentials or giant listing.

- `CreateFileVerified(nameHost,nameEndpoint,nameTrusted,nameCa,dataHost,dataEndpoint,dataTrusted,dataCa,rpc,path,user,body,timeoutMs)`: explicit no-overwrite existing-parent CREATE only, ASCII-unreserved path, 0–896KiB binary body, permission600; independent verified TLS1.3 trust/dial scope for NameNode/DataNode, exact noredirect location and strict optional 100 then empty 201 hdfs RPC/path. No automatic retry/redirect/delete, token, append, overwrite or real cluster guarantee. Wrong trust sends no HTTP to that node; uncertain DataNode outcome never replays. Actual synthetic native Linux x64 Kiri15/15, strict12/435/65, ELF SHA256 0d0301a4a72ee97114e91b30c70d895373d95e55577f5c813e4113a41b381473. HTTP exact 9be501bf0fae9df267ceb480c91050b86bba401d. Reproduce with `WANG_HDFS_NATIVE_PROFILE=create scripts/RunNativeGate.sh <exact-public-pin>` and reviewed compiler/archive.
- 明确双节点 TLS 验证、小文件不覆盖 CREATE；已有父目录、ASCII 非保留路径、小正文，严格最终回执；无重试、转发、删除、追加或覆盖。独立 Linux x64 原生15/15，非真实集群证明。

Exact fresh v3 cold consumer HDFS root+HTTPS source 519a351dc4630ae8c90790beaffeed9e8d47335f, HTTP root+HTTPS 9be501bf0fae9df267ceb480c91050b86bba401d. Strict11/350/56, VM no-network valid CREATE plan/invalid endpoint refusal; lock SHA256 256abdd5f4f0bc29f37ca132a7ad04371fff7d04f08f01dc274c39df47b3755e unchanged. Installed child API11/5 exact direct entries with deterministic EN/ZH Check; inventory SHA256 fa2389427b127c7c28e3ea2e394f86f3993462a0cebb9420e6ee71dff0747149. Cold cache1.6MiB cleaned. Actual native TLS15/15 separately verified on exact source; not a live HDFS cluster or a cold native network run.

- `CreateFileFromHeldSourceVerified(...,sourcePath,length,timeoutMs)`: one held regular file, exact caller length 1 byte–6GiB, <=64KiB sequential windows, size before network/before each read/after final window, no reopen, replay or overwrite. Caller must maintain immutable content; same-size rewrite is not a snapshot. Independent authenticated NameNode/DataNode, one deadline, optional strict 100 and exact empty201 hdfs RPC/path; unknown partial failure never retries. SourceClosed separately reports local descriptor cleanup; AcceptedBytes is only confirmed final receipt. Native Linux x64 Kiri synthetic15/15, exact1MiB+1 sparse file in disposable 8MiB tmpfs, no real cluster; before-data mutation prevents DataNode dial, after-connect mutation sends empty body after head and reports unknown. Strict12/441/66; ELF SHA256 d45e983b938d8cdcf2a40e95497560ecb18459ed153f1c2b6c8e5c21d16ca40e; HTTP exact9697fb051a748dc016437ac3d7295254a0d5a1cb. `WANG_HDFS_NATIVE_PROFILE=stream scripts/RunNativeGate.sh <exact-public-pin>`. No measured 6GiB throughput or large filesystem allocation, no production auth.
- 单持有文件顺序流式 CREATE（1字节–6GiB、64KiB窗口），不覆盖、不重放；前中后长度确认，同长度改写不保证快照。SourceClosed 独立，精确最终回执才确认字节数。实际 Linux x64 15/15，1MiB+1稀疏合成文件，非真实集群。

Fresh exact v3 four-row consumer HDFS82f2e513d2583a97b26a1ff5c895c853a550765b and HTTP9697fb051a748dc016437ac3d7295254a0d5a1cb root/HTTPS rows, strict12/441/66; VM no-network oversized declared length refusal. Lock unchanged SHA256 3e34d032a9c003b7c32ac91ff99725d0af77ff58d13563b7d7ed6d555e49d86c. Installed child API HDFS13/6 and HTTP22/12 exactly direct entries, deterministic EN/ZH Check; inventories 05b96fc9b543aa23f205a854c42a16be3995a0a0c9286bd4e725539c37997058 and ebbb992ea3626718249a6ad87da0d9e3e3f5eb2d87e6c8514f7f5c94de120842. Cold cache1.5MiB cleaned; actual native15/19 separate exact source proofs, no live service.

<!-- wang-cwang-policy:v2 -->
## Native dependency policy

- Default validation and final acceptance for every official Wang library/feature, including optional TLS, H2, H3 and QUIC, require explicit `CWANG=0` with compiler-shipped verified target providers. No user-installed external archive, native library or C toolchain for official features. Prefer only affected VM/WBC or supported stock native tests.
- Never silently set `CWANG=1` or retry using a hosted toolchain after a stock failure. Unset transitional behavior or a link-only artifact is not proof of stock native execution. Report unsupported targets and actual gaps honestly.
- `CWANG=1` is restricted to an explicitly selected user-supplied foreign C ABI, dynamic library or external provider. Current official adapters that still need a separately supplied archive may have explicitly selected `CWANG=1` transitional compatibility receipts only; this is not final/default acceptance. Keep exact pins and do not broaden runtime/platform claims.
- This official optional native adapter must ultimately work in stock `CWANG=0` with compiler-owned target providers. Its current external-archive `CWANG=1` gate, if any, is transitional only; do not claim stock native, VM/WBC TLS or unstaged platforms until actually verified.
<!-- /wang-cwang-policy:v2 -->

- Owner permits external Git solely for package source acquisition/custody. Typed stock0 gate PATH contains only approved Git, clean HOME/isolated exact source cache; no C/compiler/provider/downloader tool, actual child PATH empty. No fallback or custody weakening.

- Exact actual official stock0 Linux amd64 guest receipt: 15/15 held-source 1MiB+1 CREATE, exact synthetic NameNode/DataNode TLS identity, wrong trust/host/scope/token, truncate/overwrite/source failure refusals and no replay; root/child `15b464a8048aa05eff9f8b9b8f13a38a099f7991`, HTTP `9697fb051a748dc016437ac3d7295254a0d5a1cb`, compiler `f7ccb9242241c86021b59973947b904c161ef6453d13c1d9850f3309998db9c6`, four locked v3 rows unchanged, clean HOME Git-only PATH/no external archives. Physical AArch64 Kiri; synthetic independent peer only, no real cluster or other platforms. See README.

- Exact canonical current source d49da6a85ff277a5a99287ebf27b4c5862675151, HTTP efa2511; CWANG=0 strict retirement19f primary root 9/9 local VM actual and HTTPS local graph 11/452/66 ownership clean. Historical native/cloud/service proofs stay version-scoped.
