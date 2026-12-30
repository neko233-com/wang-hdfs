# wang-hdfs

[English](README.md) | 简体中文 | [API](docs/api/zh-CN/index.html)

Wang 实现的有界只读 WebHDFS 元数据及数据窗口客户端。当前仅允许
显式可信的合成本机 IPv4 回环 HTTP 端点，**不是生产HDFS认证客户端**。

- `DecodeFileStatus` / `DecodeListStatus`：严格 JSON 包装，
  256KiB、深度16、32768 token、每对象128键，精确有符号64位整数。
  拒绝重复解码键、非法UTF8、超范围、浮点指数、错误字段或重复目录项，
  不返回部分结果；普通LISTSTATUS最多256子项，无单文件模式；另见迭代分页。
- `GetFileStatusLocal` / `ListStatusLocal`：仅127.0.0.1:port，
  路径按段编码，拒绝空段、点路径、反斜杠和控制字符；合成
  user.name 不是认证，禁止真实账号凭据；无跳转和自动重试。
- `ReadWindowLocal`：1字节至1MiB窗口，64位偏移及预期总长度。
  NameNode使用OPEN+noredirect=true，严格解析JSON Location。
  校验调用方独立准入DataNode地址、HTTP、路径、op、offset、length、
  user.name及namenoderpcaddress；重复或额外参数（包括delegation）
  拒绝。绝不直接转发Location，按调用方可信参数重建下一个请求。
  双段共用截止时间；仅200二进制且长度精确才返回窗口。
- 调用方负责预期文件一致性、持久化、恢复、校验和。FileId/长度不是
  快照锁，未实现文件写入、Kerberos/SPNEGO、委派令牌、TLS、HA、
  307自动跳转或实际远程HDFS验证。

参见[英文契约及验收命令](README.md)、[PLAN](PLAN.md)。

实际验收：Wang 1.0.10 macOS arm64，严格所有权；纯元数据
VM/Native各4/4，含超过2^53整型精确值及拒绝重复键、越界和目录上限。
独立双端口WebHDFS报文场景VM/Native各15/15，新增异常元数据HTTP200
回执和相邻成功场景各4/4（累计17个不同场景/后端，增量验收）。
精确HTTP依赖冷安装及VM4/4、锁字节不变；最终源码API 29项，
9项审阅双语契约，20项仅结构，确定性生成检查通过。
1TiB仅逻辑偏移，真实窗口4字节；非实际HDFS集群或生产平台验收。

可选[原生HTTPS子包](https/README-CN.md)独立验证NameNode/DataNode
CA及名称，实际Kiri Linux x64静态15/15；根包保留原有有界明文诊断。
没有真实Hadoop/Kerberos/委派令牌或其他原生平台验收。

通用元数据 HTTP 传输仅内部可见，外部导入包对 `metadataFetch` 和
旧名 `MetadataFetch` 均严格编译拒绝，不执行网络。受影响的元数据
VM/Native 各5/5，四个状态及列表实际报文用例各4/4；根 API 32项，
13项审阅契约，19项仅结构，确定性生成检查通过。历史TLS验收不扩大。

### 显式有界迭代目录分页

`BeginListStatusBatch`绑定精确信任端点/路径/简单用户名及本地1–256
项限制，空后缀从首项，可信原始单`pathSuffix`可恢复，编码一次。
官方`DirectoryListing.partialListing.FileStatuses.FileStatus`及非负
int32 `remainingEntries`，严格256KiB JSON、整数词法、UTF8字节
递增，拒绝重复倒退、空而剩余或部分结果。显式不可变Next游标，
完成后禁止再请求。剩余是服务器提示、SeenEntries为恢复以来计数，
非快照总数；NameNode `dfs.ls.limit`管理分页大小，本地上限拒绝
超页，无虚构查询参数。根包仅合成本机，无自动续页、重试、跳转或
真实凭据。严格8/302/51，纯VM/Native各3/3，独立实际报文各8/8；
私有范围反射拒绝，无超大目录或真实Hadoop，HTTPS另验。

可选`HdfsHttps.ListStatusBatchVerified`实际Linux x64 TLS1.3合成10/10，
参见[验收](https/README-CN.md)；根包仍只本机诊断。

- Explicit no-overwrite `CreateFileLocal(nameNode,dataNode,rpc,path,user,body,timeoutMs)`: loopback only, distinct NameNode/DataNode authorities, ASCII unreserved path, 0–896KiB binary body, permission600, existing parent only, no token/doAs. Empty NameNode PUT noredirect, strict seven-field JSON location validation, rebuilt DataNode PUT, optional one bodyless100 then exact empty201 and hdfs RPC/path Location. Invalid result after attempted DataNode dispatch is unknown; no replay/delete/append/overwrite. Actual independent synthetic VM/native19/19 each, pure1/1 each, strict8/314/54, HTTP pin9be501bf. No real Hadoop proof or large streaming. Source reference: [Apache WebHDFS CREATE](https://hadoop.apache.org/docs/current/hadoop-project-dist/hadoop-hdfs/WebHDFS.html#Create_and_Write_to_a_File).
- 显式不覆盖 CREATE（仅回环），已有父目录、ASCII 非保留路径、0–896KiB；双节点独立授权，不转发原跳转或令牌，严格最终状态和位置。尝试 DataNode 发送后异常为不确定，不重试或删除。合成双通道各19/19，非真实集群验证。

## Canonical migration receipt

Current source requires PascalCase aliases `Hdfs`, `HdfsHttps`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 9/9 existing local synthetic VM tests, optional HTTPS local same-candidate graph 11/452/66 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
Existing external private owner/reflection/transport denial probes passed on canonical local graph; no network.
