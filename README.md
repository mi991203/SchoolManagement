# SchoolManagement

学校、班级、学生 CRUD，Go + gRPC + grpc-gateway + GORM/MySQL。无登录/鉴权；不含前端、缓存或消息队列业务。

## 运行

安装 Go 1.27.3（go.mod 的 language 版本1.27.0）。运行依赖固定在 go.mod/go.sum。

```sh
# 用本地生成的密码设置环境，不要提交 .env 或在日志中打印 DSN。
export MYSQL_ROOT_PASSWORD='<local-root-password>'
export MYSQL_PASSWORD='<local-app-password>'
make db-up
export SCHOOL_DB_DSN='school:<local-app-password>@tcp(127.0.0.1:3306)/school?parseTime=true&loc=UTC'
make migrate-up
make run
```

默认 HTTP :8080、gRPC :9090，通过 SCHOOL_HTTP_ADDR / SCHOOL_GRPC_ADDR 配置。DB_DSN 必需，数据库须先存在。配置说明见 backend/conf/config.example.yaml。容器仅绑定本机3306。服务启动检查迁移版本和校验和，不自动建表。连接池20/5，连接寿命5分钟。通过 SIGTERM/SIGINT 优雅关闭。

## 迁移

`go run ./backend/cmd/migrate` 顺序执行首版 SQL，记录 version/checksum/dirty，专用连接持有 MySQL 命名锁，重复 up 无操作。MySQL DDL 非事务性；失败保留 dirty，停止后续操作，必须人工对照实际表结构修复，禁止直接清除 dirty 掩盖部分完成。

**破坏性回退**：`go run ./backend/cmd/migrate -down` 删除所有业务表及其中数据，只应对隔离开发/测试库执行。生产回退须先备份并实际验证恢复，再在维护窗口操作。后续迁移新增编号，不修改已应用SQL。源文件在 deploy/database/migrations，嵌入迁移器，不依赖运行目录。

## 生成与验证

安装 protoc 36.2（官方 release），然后：

```sh
make tools          # 四个插件均固定版本
make generate       # 固定的 Google API proto 提交；生成 Go、gateway、OpenAPI
make build
make test           # 无DSN时真实MySQL集成测试明确 skip
make verify         # 模块校验、vet、race
# 单独创建一次独立的 school_test 数据库，提供有建/删表权限的用户
export SCHOOL_TEST_DSN='school:<password>@tcp(127.0.0.1:3306)/school_test?parseTime=true&loc=UTC'
make test-integration  # 会销毁该测试库中业务表，仅允许数据库名称以 _test 结尾
```

集成测试使用真实 MySQL，覆盖双入口、约束、转班回滚、筛选分页、物理删除、并发唯一性/父删子建、连接重建后的持久化、迁移 down/up；不能用单元测试替代。Docker daemon 必须可用才能执行 Compose；也可连接独立 MySQL 8.4.11。生成文件已提交，普通构建无需 protoc。升级任何锁定版本后必须重建及业务验收，不承诺自动追新。

[完整 API 文档](docs/api.md)，[可执行15接口示例](scripts/api-example.sh)。Go运行时、RPC、ORM、校验、配置和日志均使用需求锁定版本；MySQL Compose 使用 registry 的真实多架构摘要。soft_delete、Redis、Kafka、Node、前端依赖不在此最小后端运行范围，未引入。

## 代码组织

根目录保留唯一 go.mod/go.sum 和 Makefile；后端代码全部位于 backend。

| 目录 | 职责 |
| --- | --- |
| backend/cmd/server、cmd/migrate | 服务生命周期组装、显式迁移入口 |
| backend/conf | Viper 环境配置入口 |
| backend/api | 实现具体 PB RPC，仅转交 logic |
| backend/logic | 请求校验、业务规则、事务编排、响应转换调用 |
| backend/dao | MySQL 连接、GORM 查询与事务执行、迁移兼容检查 |
| backend/model | 存储实体字段，不依赖传输契约 |
| backend/serializer | 通过明确字段转换为具体 PB 响应，不访问数据库 |
| backend/pb | 根据 protocols/school/v1 生成的协议代码 |
| libs/go/transport | HTTP/gRPC 日志、严格 JSON 与错误映射公共传输能力 |
| deploy/database、deploy/local | SQL 迁移与本地 MySQL Compose |
| third_party/proto/google/api | 固定上游提交的 Google API 协议 |

依赖方向：api → logic → dao/model/serializer；dao → model；serializer → PB。
业务逻辑不直接引用 GORM 或执行 SQL。当前没有服务私有辅助能力、外部服务或前端，暂不创建空的 internal、thirdparty、frontend 包，也不引入 JS 工作区或与本任务无关的 identity/testing 协议。

### 按业务扩展

api、logic、dao、model 均按 `school.go`、`class.go`、`student.go` 划分；`server.go` 只保留服务类型及公共入口辅助。三个 model 只定义各自存储字段，共享 ID/时间字段在 `model/base.go`。

DAO 使用实体 DAO 嵌入 `baseDAO`，后者直接嵌入 `*gorm.DB`。`NewSchoolDAO(tx)` 等构造器绑定实体及当前事务；直接使用 GORM 的 Create、Take、Updates、Delete、Count、Find，不再包装通用 Repository CRUD，也不再通过表名/操作字符串分发业务。实体筛选定义为可组合 scope；调用链通过 GORM Session 隔离查询状态。主键及时间戳由 GORM 回填，时间生成固定为 UTC。

logic 按用例组织业务判定和事务边界，通过 DAO 的原生 GORM 能力操作明确实体；DAO 公共层仅负责 scope、快照事务、死锁/锁等待重试及错误识别。关联查询只在不存在时转成业务错误，其他数据库错误保留到事务重试完成后统一转换。新增业务时按同样方式添加实体、DAO scope、logic 用例及 API 委托文件。
