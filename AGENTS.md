# wang-hdfs Agent guidance

Read [.agents/skills/wang-hdfs/SKILL.md](.agents/skills/wang-hdfs/SKILL.md).
Canonical Wang const/var, PascalCase, @Test. Reuse exact reviewed HTTP
dependency. Local targeted checks, no Actions, real cluster or large fixture.
No real credentials, remote plaintext, arbitrary Location follow, user file
mutation or silent dependency repin.

<!-- wang-cwang-policy:v2 -->
## Native dependency policy

- Default validation and final acceptance for every official Wang library/feature, including optional TLS, H2, H3 and QUIC, require explicit `CWANG=0` with compiler-shipped verified target providers. No user-installed external archive, native library or C toolchain for official features. Prefer only affected VM/WBC or supported stock native tests.
- Never silently set `CWANG=1` or retry using a hosted toolchain after a stock failure. Unset transitional behavior or a link-only artifact is not proof of stock native execution. Report unsupported targets and actual gaps honestly.
- `CWANG=1` is restricted to an explicitly selected user-supplied foreign C ABI, dynamic library or external provider. Current official adapters that still need a separately supplied archive may have explicitly selected `CWANG=1` transitional compatibility receipts only; this is not final/default acceptance. Keep exact pins and do not broaden runtime/platform claims.
<!-- /wang-cwang-policy:v2 -->

- Use canonical code-visible aliases `Hdfs`, `HdfsHttps`, `WangHttp`, `WangHttps`; preserve exact Git origins/subdirectories/locked commits. No retired aliases.
