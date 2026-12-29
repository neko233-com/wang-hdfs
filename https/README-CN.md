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
