# 版本核验（2026-12-31）

初始仓库只有 README，没有旧锁文件；本次创建 go.mod/go.sum 和 Makefile，未静默替换指定版本。

| 组件 | 实际锁定 | 核验来源 |
| --- | --- | --- |
| Go | language 1.27.0 / toolchain go1.27.3 | go.dev 官方归档；实际 `go version go1.27.3 linux/arm64` |
| gRPC | google.golang.org/grpc v1.84.0 | proxy.golang.org .info / go.sum |
| protobuf | google.golang.org/protobuf v1.36.12 | 同上 |
| gateway | github.com/grpc-ecosystem/grpc-gateway/v2 v2.32.0 | 同上 |
| GORM | gorm.io/gorm v1.31.2 | 同上 |
| MySQL GORM driver | gorm.io/driver/mysql v1.6.0 | 同上 |
| 底层 SQL driver（间接选型） | github.com/go-sql-driver/mysql v1.8.1 | GORM 依赖解析及 go.sum；不是需求表中的 GORM MySQL driver 版本 |
| validator | github.com/go-playground/validator/v10 v10.30.5 | 同上 |
| Viper | github.com/spf13/viper v1.21.0 | 同上 |
| Logrus | github.com/sirupsen/logrus v1.10.2 | 同上 |
| protoc | 36.2 | protocolbuffers/protobuf 官方 GitHub release；`libprotoc 36.2` |
| Go生成器 | protoc-gen-go v1.36.12 / protoc-gen-go-grpc 1.6.2 | 版本输出，Makefile 固定 |
| gateway/OpenAPI生成器 | v2.32.0 | `go version -m`，Makefile 固定 |
| Google API定义 | 9415ba048aa587b1b2df2b96fc00aa009c831597 | googleapis/googleapis 固定提交；scripts/generate.sh |
| MySQL | 8.4.11 | Docker Hub Registry v2 manifest；Compose 固定摘要 |

MySQL 多架构索引摘要：`sha256:0f51e63e537a1f176423fa03ef559aabe6fa4372a53160a44bc7e75da7d15364`。
ARM64 manifest：`sha256:4452d4257b94692c09df0f6011a3275744746001150f3cdbdc9278bacfa385bb`。
AMD64 manifest：`sha256:6f3a50835c54d61ffdcf78d71381ba268c27804cd96755231d2fd6f180f822f0`。

soft_delete、Redis/Kafka、前端/Node工具不参与本次运行，不为登记版本引入无用依赖；未声称验证其可用性。版本变更须重新构建和业务验收。
