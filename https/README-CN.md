# wang-hdfs-https

[English](README.md) | 简体中文 | [API](docs/api/zh-CN/index.html)

原生Linux x64 musl可选TLS1.3 WebHDFS只读子包。根包保持无TLS，
本地明文诊断接口不变。分别校验NameNode、DataNode独立信任CA、SAN名称、
数字端点和HTTP Host；先准入双方配置，再分别在TLS握手通过后发出HTTP。
规范OPEN noredirect JSON精确范围、路径、用户和RPC参数；拒绝降级、
错误域名、额外令牌、重复JSON/参数、307，不直接转发位置或凭据。
使用调用方可信参数重建DataNode请求，共用截止；每窗≤1MiB，
HTTP200二进制及长度精确，失败无部分数据。只提供合成简单user.name；
非Kerberos/SPNEGO/委派认证、真实HDFS、生产远程业务、写入或快照锁。

实际 Kiri Linux x64静态15/15，独立NameNode/DataNode不同CA及SNI，
状态列表、1TiB逻辑4字节读取、错误CA名称、错误准入配置、降级、
错误地址、令牌、重复JSON、307、截断及短数据。未使用真实账号或
集群，根包VM/Native各5/5及受影响本地11/11。
准确编译器、静态库哈希及复现脚本见[英文契约](README.md)。
公开同源冷安装验收：HDFS根/HTTPS子包同一762d7ec1，HTTP根/HTTPS
子包同一10438542；四条v3锁记录严格检查，锁字节不变。已安装子包
来源验证的9项声明与独立源码一致，双语确定性检查通过。没有重复原生
执行或重编静态库，独立冷缓存已清理。

### 经验证原生HTTPS迭代批次

`ListStatusBatchVerified`接收根包不可变范围游标，独立可信NameNode
端点/名称/DER CA，复用严格DirectoryListing；一次GET，原始后缀
编码一次，显式Next，无DataNode/跳转重试/自动续页、真实认证或
快照。实际Linux x64 TLS1.3独立Go NameNode 10/10：真实双分页
UTF8保留字符、乱序、空而剩余、溢出、转义重复键、跳转、截断、
错CA/名称无HTTP、错范围无TCP。严格12/409/61；21MiB专属目录
清理，无真实Hadoop/Kerberos/超大目录，`batch`配置可复现。

精确公开批次源码4627db6及HTTP1043854根/HTTPS冷安装四条v3，
严格11/324/52、VM精确Unicode后缀及无网络前置拒绝，锁字节不变
SHA256 `4783af3bedf257feae6058be9eaeb1ccceffd1c522a153ce23f77763fa7b60a4`。
安装子包API10/4与直接源码一致，确定性EN/ZH检查；1.3MiB专属缓存
清理，实际TLS10/10独立源码验收。

当前官方目标为 CWANG=0 内置验证提供者，无用户外部TLS库或C工具链。测试驱动默认0，拒绝外部档案变量，独立锁缓存、仅允许Git用于锁定源码校验的PATH与干净HOME构建（无外部C编译器/工具链），实际子进程仅CWANG=0及空PATH；不自动回退。明确选择1及审核档案仅用于历史过渡兼容，不计入官方验收。上述原生TLS实测为历史外部提供者结果，stock0实际回执待独立验证。
默认可选独立验收使用明确哈希的预构建Linux amd64 peer；缺失即报告不可用，不隐式编译。维护者可显式选择WANG_GATE_PREPARE_PEER=1准备独立测试peer，无Go依赖下载。
用户允许外部 Git 处理包获取及锁定源码校验；编译与运行不得依赖外部C工具链或档案。实际子进程仍空PATH。

## stock0 编译器内置提供器实际收据

根和 HTTPS 子包精确 `15b464a8048aa05eff9f8b9b8f13a38a099f7991`，HTTP 根和 HTTPS 子包 `9697fb051a748dc016437ac3d7295254a0d5a1cb`，v3 四行，锁哈希不变。Wang 1.0.10 编译器 SHA256 `f7ccb9242241c86021b59973947b904c161ef6453d13c1d9850f3309998db9c6`，公共核心8b3b3140；干净 HOME、仅 Git 源码托管 PATH、严格 12/447/66 模块/函数/结构、无外部 TLS archive/C 编译器/SDK。实际 Linux amd64 静态 ELF `074e1fa7e8f96ad3a5f6fca139826e5a4cdae138553b29e9d8a6907d1626effc`。**15/15 持有源 1MiB+1 CREATE，合成 NameNode/DataNode TLS 身份，错误信任/主机/范围/token、截断/覆盖/源变动拒绝且不重放**。物理 AArch64 Kiri 上缓存 amd64 guest、1 CPU/256MiB、network-none，合成临时目录及容器已清理。不推断物理 x64 性能、真实集群/云凭证、其他目标或 VM/WBC TLS。独立测试工具不是应用依赖，复现见英文 README。

## Canonical migration receipt

Current source requires PascalCase aliases `Hdfs`, `HdfsHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 9/9 existing local synthetic VM tests, optional HTTPS local same-candidate graph 11/452/66 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
Existing external private owner/reflection/transport denial probes passed on canonical local graph; no network.
