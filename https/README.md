# wang-hdfs-https (optional native TLS child)

English | [简体中文](README-CN.md) | [API (EN)](docs/api/en/index.html) | [API (中文)](docs/api/zh-CN/index.html)

Verified native Linux x64 musl TLS1.3 transport for bounded typed read-only
WebHDFS operations. Root wang-hdfs remains TLS-free and local diagnostic
only. **No production HDFS authentication**: simple user.name is a
caller-chosen synthetic identity, not Kerberos/SPNEGO/delegation credentials.
Do not use real cluster credentials; no actual HDFS cluster acceptance.

- GetFileStatusVerified, ListStatusVerified: explicit independently trusted
  HTTPS Host, numeric IPv4:port dial endpoint, trusted SAN name and one DER CA;
  root exact metadata path/type/list cap. TLS1.3/HTTP1.1 authenticated before
  any HTTP data; no DNS, remote redirect, automatic retry or plaintext fallback.
- ReadWindowVerified: separate NameNode and DataNode host/port, SAN name,
  numeric dial endpoint and DER CA (can be different CAs). Both structural
  policies admitted before any request. NameNode OPEN noredirect=true uses
  verified TLS and root pure plan. Require exact HTTP200 JSON Location,
  canonical HTTPS authority/path/requested offset/count/simple user/RPC
  and five exact decoded query keys. Reject wrong scheme/host/path/operation,
  fragments, duplicate queries or JSON, unknown/delegation parameters and
  307 redirect. **Never forward Location or credentials**: reconstruct
  DataNode URI from caller-approved scope, then independently verify its
  TLS name and CA before sending that request. One shared deadline,
  exact complete 200 application/octet-stream and expected count, ≤1MiB.
  A short final requested window is intentional; body shorter than required
  rejects with no partial data.
- Root typed metadata bound 256KiB and exact signed64 counters; expected
  length and FileId metadata are not snapshot lock/checksum. Caller owns
  immutable file policy, durable output, resume, consent and recovery.
  No writes, no arbitrary paths, no actual HDFS auth/HA/remote integration,
  no VM/WBC/macOS/Windows native secure loader. Unknown attempted transport
  outcome separate; no hidden retry.

## Exact source and opt-in

Caller explicitly chooses both root/child pairs at their same immutable
respective source:

```toml
Hdfs = { git = "https://github.com/neko233-com/wang-hdfs", branch = "main" }
HdfsHttps = { git_package = { origin = "https://github.com/neko233-com/wang-hdfs", branch = "main", subdir = "https" } }
WangHttp = { git = "https://github.com/neko233-com/wang-http", branch = "main" }
WangHttps = { git_package = { origin = "https://github.com/neko233-com/wang-http", branch = "main", subdir = "https" } }
```

Exact reviewed declaring lock HTTP pin
`10438542735efc1cada32c6839fe6da36e35032d`.
Install `wang get . --install HdfsHttps --commit <reviewed HDFS SHA>
--install WangHttps --commit 10438542735efc1cada32c6839fe6da36e35032d --reachable`.
Child must not record self-referential future root lock; consumer owns
v3. Only supported secure native x86_64-unknown-linux-musl using explicitly
reviewed TLS static archive and matching libunwind. No implicit archive
build/download or non-native fallback.

Replay local gate with absolute reviewed WANG_GATE_COMPILER,
WANG_TLS_STATIC_ARCHIVE and WANG_TLS_UNWIND_ARCHIVE:
`https/scripts/RunNativeGate.sh <reviewed full HDFS SHA>`. Exact isolated
public acquisition, strict source, native build, tiny independent Go peer,
two disposable CAs, Kiri cached Ubuntu Linux x64 network-none, 256MiB/one
CPU; cleanup own scratch. No real storage credentials/cluster or changes.

## Actual native receipt

Exact Wang1.0.10 compiler
`b0f1664c7dc80e63d75d9bc056843f7ec85a7c25c75868f59c0381fcb2a8baed`,
trusted TLS archive
`9bda5bfc1e5182466f9e6c549024d1f9ea379581528a81cf1ae3f8aca7ab0292`,
libunwind `18ad5e6b1b383da0f07b64e94f68f20021412490d38835e99268569a03c7f449`,
static x64 ELF `16648b0a062a7b0f71a8306a0e6c98bc28ed4cc5984b84f504d9fa9cc4ebe09e`.
Strict consumer 12 modules/394 functions/59 structs. Actual independent
two-listener TLS1.3 Kiri 15/15: status/list, 1TiB logical final 4-byte
range, wrong status/NameNode CA, wrong DataNode CA/name, mismatched
DataNode scope predispatch neither socket, downgrade, wrong authority,
delegation token, escaped duplicate JSON, 307 refusal, truncated and short
body. Each success verifies own SNI/ALPN, exact path/query and absence of
auth/cookie; refused locations no DataNode dial; no HTTP data on trust
failure or hidden replay. Source exact reviewed HTTP archive and production
root/child source snapshot via owned local path graph; 21MiB local scratch
removed, Kiri container auto-removed. Root affected VM/native5/5 pure and
11 selected local wire scenarios each after shared plan refactor. No actual
Hadoop cluster, Kerberos, delegation, production or other native targets.

Generated checked bilingual API: root33 declarations/13 reviewed/20 structural
(two globals omitted); HTTPS child9/3 reviewed supported contracts/6 structural,
both exact locale anchors and deterministic Check. No absolute paths or secret
initializers exported.

Actual public cold same-source graph: HDFS root and HTTPS child both
`762d7ec1b97c84bd36ab85c16375e62e88956b02`; HTTP root and HTTPS child both
`10438542735efc1cada32c6839fe6da36e35032d`. Four exact v3 rows from two
named public origins in isolated owned cache, strict installed consumer
12 modules/394 functions/59 structs, ownership OK, byte-identical lock SHA
`6a3cc08eea67295744a4bdc04c3bfb80572e81df4e1a9f2ac4f9c22e254afd04`.
Installed child source-provenance inventory
`f61d3d9a69471483cc8cd866f58785ec4c161e610fd535797709dab5952f2f02`
matches all nine direct checked source entries (3 reviewed/6 structural),
both locale anchors and deterministic Check. No additional native runtime
execution or archive build; isolated cache removed. The preceding actual
Kiri native proof remains the distinct scoped execution evidence.

### Verified iterative directory batch

`ListStatusBatchVerified(endpoint,name,ca,cursor,timeoutMs)` accepts root
immutable `BeginListStatusBatch` cursor (exact authority/path/user/max cap),
uses independent NameNode trust and shared strict `DirectoryListing` parser.
One GET only; raw suffix encoded once, explicit Next, no DataNode, automatic
continuation/retry/redirect, authentication credentials or snapshot claim.
Actual native Linux x64 Kiri TLS1.3 independent Go NameNode **10/10**: two
actual pages with exact UTF8 reserved suffix, out-of-order, empty-more,
remaining overflow, escaped duplicate JSON, redirect, truncate, wrong
CA/name without HTTP and wrong scope without TCP. Strict12/409/61, compiler
SHA256 `2dcb5f22773f6d4a134db167619eaa9b3b5f58f4fabc22b122f50b03136f3882`,
ELF SHA256 `3302a504cb177d46e2e4c9715b3f86659b049f356c30a3a59f3bbfb30ee2fd6c`,
TLS archive SHA256 `9bda5bfc1e5182466f9e6c549024d1f9ea379581528a81cf1ae3f8aca7ab0292`.
21MiB owned scratch cleaned; no real Hadoop, Kerberos or giant listing.
Use `WANG_HDFS_NATIVE_PROFILE=batch ./scripts/RunNativeGate.sh <pin>` and
explicit reviewed compiler+prebuilt archives, no duplicate build.

Exact public batch source `4627db60c7915516ed4f5a56a22ac8466fe6237b`
root+HTTPS and HTTP1043854 root+HTTPS cold installed four v3 rows,
strict11 modules/324 functions/52 structs; actual VM exact Unicode suffix
and invalid trust no-network preflight. Lock unchanged SHA256
`4783af3bedf257feae6058be9eaeb1ccceffd1c522a153ce23f77763fa7b60a4`.
Installed child API10 entries/4 reviewed matches direct deterministic EN/ZH
Check; provenance SHA256
`4dba31072c5306b2bc9b9bcde07a6543e85a814c772a882d81534314669c7379`.
1.3MiB owned cold scratch removed; actual TLS10/10 separate source proof.

- `CreateFileVerified(nameHost,nameEndpoint,nameTrusted,nameCa,dataHost,dataEndpoint,dataTrusted,dataCa,rpc,path,user,body,timeoutMs)`: explicit no-overwrite existing-parent CREATE only, ASCII-unreserved path, 0–896KiB binary body, permission600; independent verified TLS1.3 trust/dial scope for NameNode/DataNode, exact noredirect location and strict optional 100 then empty 201 hdfs RPC/path. No automatic retry/redirect/delete, token, append, overwrite or real cluster guarantee. Wrong trust sends no HTTP to that node; uncertain DataNode outcome never replays. Actual synthetic native Linux x64 Kiri15/15, strict12/435/65, ELF SHA256 0d0301a4a72ee97114e91b30c70d895373d95e55577f5c813e4113a41b381473. HTTP exact 9be501bf0fae9df267ceb480c91050b86bba401d. Reproduce with `WANG_HDFS_NATIVE_PROFILE=create scripts/RunNativeGate.sh <exact-public-pin>` and reviewed compiler/archive.
- 明确双节点 TLS 验证、小文件不覆盖 CREATE；已有父目录、ASCII 非保留路径、小正文，严格最终回执；无重试、转发、删除、追加或覆盖。独立 Linux x64 原生15/15，非真实集群证明。

Exact fresh v3 cold consumer HDFS root+HTTPS source 519a351dc4630ae8c90790beaffeed9e8d47335f, HTTP root+HTTPS 9be501bf0fae9df267ceb480c91050b86bba401d. Strict11/350/56, VM no-network valid CREATE plan/invalid endpoint refusal; lock SHA256 256abdd5f4f0bc29f37ca132a7ad04371fff7d04f08f01dc274c39df47b3755e unchanged. Installed child API11/5 exact direct entries with deterministic EN/ZH Check; inventory SHA256 fa2389427b127c7c28e3ea2e394f86f3993462a0cebb9420e6ee71dff0747149. Cold cache1.6MiB cleaned. Actual native TLS15/15 separately verified on exact source; not a live HDFS cluster or a cold native network run.

- `CreateFileFromHeldSourceVerified(...,sourcePath,length,timeoutMs)`: one held regular file, exact caller length 1 byte–6GiB, <=64KiB sequential windows, size before network/before each read/after final window, no reopen, replay or overwrite. Caller must maintain immutable content; same-size rewrite is not a snapshot. Independent authenticated NameNode/DataNode, one deadline, optional strict 100 and exact empty201 hdfs RPC/path; unknown partial failure never retries. SourceClosed separately reports local descriptor cleanup; AcceptedBytes is only confirmed final receipt. Native Linux x64 Kiri synthetic15/15, exact1MiB+1 sparse file in disposable 8MiB tmpfs, no real cluster; before-data mutation prevents DataNode dial, after-connect mutation sends empty body after head and reports unknown. Strict12/441/66; ELF SHA256 d45e983b938d8cdcf2a40e95497560ecb18459ed153f1c2b6c8e5c21d16ca40e; HTTP exact9697fb051a748dc016437ac3d7295254a0d5a1cb. `WANG_HDFS_NATIVE_PROFILE=stream scripts/RunNativeGate.sh <exact-public-pin>`. No measured 6GiB throughput or large filesystem allocation, no production auth.
- 单持有文件顺序流式 CREATE（1字节–6GiB、64KiB窗口），不覆盖、不重放；前中后长度确认，同长度改写不保证快照。SourceClosed 独立，精确最终回执才确认字节数。实际 Linux x64 15/15，1MiB+1稀疏合成文件，非真实集群。

Fresh exact v3 four-row consumer HDFS82f2e513d2583a97b26a1ff5c895c853a550765b and HTTP9697fb051a748dc016437ac3d7295254a0d5a1cb root/HTTPS rows, strict12/441/66; VM no-network oversized declared length refusal. Lock unchanged SHA256 3e34d032a9c003b7c32ac91ff99725d0af77ff58d13563b7d7ed6d555e49d86c. Installed child API HDFS13/6 and HTTP22/12 exactly direct entries, deterministic EN/ZH Check; inventories 05b96fc9b543aa23f205a854c42a16be3995a0a0c9286bd4e725539c37997058 and ebbb992ea3626718249a6ad87da0d9e3e3f5eb2d87e6c8514f7f5c94de120842. Cold cache1.5MiB cleaned; actual native15/19 separate exact source proofs, no live service.

### Stock official provider acceptance driver

The fixture defaults to explicit `CWANG=0`, rejects even empty external TLS
archive variables, acquires the reviewed source lock separately, and builds
with a PATH containing only approved Git (allowed for package custody), clean
HOME and only the isolated package cache; no C/compiler/download tool on PATH. The actual
Wang child receives only CWANG=0 and empty PATH. No fallback, retry or
archive build is performed; a missing stock provider is a failed/unavailable
acceptance gate, not a reason to switch mode. `CWANG=1` plus explicitly
reviewed archive paths selects historical transitional compatibility only.
Default independent acceptance uses an explicitly reviewed prebuilt Linux
amd64 peer (`WANG_GATE_PEER` absolute path and `WANG_GATE_PEER_SHA256`); if
missing, the optional fixture reports unavailable, never silently compiles.
A maintainer may explicitly select `WANG_GATE_PREPARE_PEER=1` for a separate
synthetic peer preparation run (no Go dependency downloads). Go/openssl/Docker
are independent test-driver tools, not Wang application build/runtime
dependencies; no live cluster.
Historical external-provider results are not stock0 proof; see exact compiler-owned receipt below.

## Actual compiler-owned stock0 receipt

Exact reviewed package graph: `15b464a8048aa05eff9f8b9b8f13a38a099f7991` root and HTTPS child,
HTTP root/HTTPS child `9697fb051a748dc016437ac3d7295254a0d5a1cb`, four v3 rows verified.
Compiler Wang 1.0.10 SHA256 `f7ccb9242241c86021b59973947b904c161ef6453d13c1d9850f3309998db9c6` from public core
`8b3b314023df0a2fff2bd960edaa42ee7736539c`. Fresh isolated source acquisition,
then strict check (12/447/66 modules/functions/structs), clean HOME, Git-only
PATH for exact source custody, no external TLS archive, external C compiler
or SDK. Lock and compiler hashes unchanged. Actual static Linux amd64 target ELF
`074e1fa7e8f96ad3a5f6fca139826e5a4cdae138553b29e9d8a6907d1626effc`; independent offline Go maintainer peer `938a05e2894bd9975d4c6de4d37af14e8a9de7273b3a42dfd38c4be40cba012c`.
**15/15 held-source 1MiB+1 CREATE, exact synthetic NameNode/DataNode TLS identity, wrong trust/host/scope/token, truncate/overwrite/source failure refusals and no replay.** Cached amd64 guest on physical AArch64 Kiri, 1 CPU/256 MiB,
network none; synthetic scratch and container removed.
No physical x64 throughput, live cluster, cloud credentials, other targets
or VM/WBC TLS claim. Reproduce using reviewed absolute compiler and
`CWANG=0 WANG_GATE_PREPARE_PEER=1 WANG_HDFS_NATIVE_PROFILE=stream bash scripts/RunNativeGate.sh 15b464a8048aa05eff9f8b9b8f13a38a099f7991`
from this HTTPS child; independent test tools only, no application dependency.

## Canonical migration receipt

Current source requires PascalCase aliases `Hdfs`, `HdfsHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 9/9 existing local synthetic VM tests, optional HTTPS local same-candidate graph 11/452/66 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
Existing external private owner/reflection/transport denial probes passed on canonical local graph; no network.

## Exact canonical installed receipt

Current immutable public source d49da6a85ff277a5a99287ebf27b4c5862675151, exact application v3 lock c964ae43ba5467399a44db7ad622a59145fe1c81143cd88c7efd6dde4742163d unchanged, strict retirement19f2689 CWANG=0 Git-only PATH with network denied after acquisition: ok: 12 module(s), 453 function(s), 66 struct(s); ownership: ok (single-owner model). No actual live service/new native claim.
Locked direct package API regenerated: {"curated": 6, "entries": 13, "omittedGlobalDeclarations": 0, "structuralOnly": 7}.
