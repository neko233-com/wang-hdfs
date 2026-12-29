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
