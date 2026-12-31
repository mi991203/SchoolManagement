# 学校管理 API v1

HTTP 地址默认 `http://localhost:8080`；gRPC 默认 `localhost:9090`，服务名 `school.v1.SchoolManagementService`。无账号、登录或鉴权。协议源在 `protocols/school/v1/school.proto`，生成接口说明在 `docs/school/v1/school.swagger.json`。

## 字段与更新

学校：`id,name,code,address,created_at,updated_at`；班级：`id,school_id,grade,name,code,created_at,updated_at`；学生：`id,name,student_no,class_id,school_id,created_at,updated_at`。

ID、total 为十进制**字符串**，不能转换成 JavaScript Number。ID 是正整数的规范十进制表示；时间为 UTC RFC3339。三类对象都有只读 id 和时间。学生 school_id 也只读，由班级确定。

字符串去首尾空白，保留内部空格。name 1–100、code/student_no 1–64、grade 1–32 个 Unicode 字符；address 0–255，默认空字符串。编码/学号区分大小写，保留前导零。学校编码全局唯一；班级编码/学生学号在学校内唯一。

创建只接受该对象可写字段：学校 name/code/address（地址选填）；班级 school_id/grade/name/code；学生 name/student_no/class_id。PATCH 使用字段存在性，省略不变，address:"" 清空；至少提供一个可写字段。未知、只读、驼峰字段和显式 null 拒绝。班级 school_id 只可提供原值；学生只能同校转班。整个更新原子生效。

## 方法

| HTTP | RPC | 成功 |
| --- | --- | --- |
| POST /api/v1/schools | CreateSchool | 201 School |
| GET /api/v1/schools/{id} | GetSchool | 200 School |
| GET /api/v1/schools | ListSchools | 200 分页 |
| PATCH /api/v1/schools/{id} | UpdateSchool | 200 School |
| DELETE /api/v1/schools/{id} | DeleteSchool | 204 空正文 |
| POST /api/v1/classes | CreateClass | 201 Class |
| GET /api/v1/classes/{id} | GetClass | 200 Class |
| GET /api/v1/classes | ListClasses | 200 分页 |
| PATCH /api/v1/classes/{id} | UpdateClass | 200 Class |
| DELETE /api/v1/classes/{id} | DeleteClass | 204 空正文 |
| POST /api/v1/students | CreateStudent | 201 Student |
| GET /api/v1/students/{id} | GetStudent | 200 Student |
| GET /api/v1/students | ListStudents | 200 分页 |
| PATCH /api/v1/students/{id} | UpdateStudent | 200 Student |
| DELETE /api/v1/students/{id} | DeleteStudent | 204 空正文 |

列表参数：所有列表可用 page（默认1）、page_size（默认20，上限100），必须为正整数。学校支持 name 字面包含搜索；班级支持 school_id、grade 精确筛选；学生支持 school_id、class_id、student_no 精确筛选及 name 字面包含搜索。筛选 AND 组合，空白忽略，%/_/反斜杠按字面处理，区分大小写。合法不存在筛选返回空。重复/未知参数拒绝。

按 created_at DESC,id DESC；单次响应 count/items 同一数据库快照，跨请求分页不保证快照。示例响应：

```json
{"items":[{"id":"1","name":"第一学校","code":"S001","address":"","created_at":"2026-12-31T00:00:00Z","updated_at":"2026-12-31T00:00:00Z"}],"total":"1","page":1,"page_size":20}
```

无匹配为 `{"items":[],"total":"0","page":1,"page_size":20}`；超出末页仍保留 total。普通资源响应即 items 中相同结构。学生示例：

```json
{"id":"3","name":"张三","student_no":"0001","class_id":"2","school_id":"1","created_at":"2026-12-31T00:00:00Z","updated_at":"2026-12-31T00:00:00Z"}
```

班级示例：

```json
{"id":"2","school_id":"1","grade":"一年级","name":"一班","code":"C001","created_at":"2026-12-31T00:00:00Z","updated_at":"2026-12-31T00:00:00Z"}
```

## 全流程可执行示例

启动服务后运行 `sh scripts/api-example.sh`，使用 curl 和 Python3，覆盖全部15个接口，最后按层级删除本次数据。脚本用唯一编码，需独占操作自己创建的数据。

## 错误

HTTP 错误结构如下；gRPC 使用标准 status，附 ErrorInfo（domain=school.v1、reason）和校验字段的 BadRequest.FieldViolation。网关 JSON/查询解析错误 reason=VALIDATION_FAILED。

```json
{"error":{"reason":"VALIDATION_FAILED","message":"VALIDATION_FAILED","fields":[{"field":"name","message":"VALIDATION_FAILED"}]}}
```

| 原因 | gRPC | HTTP |
| --- | --- | --- |
| VALIDATION_FAILED / INVALID_PAGINATION | INVALID_ARGUMENT | 400 |
| SCHOOL_NOT_FOUND / CLASS_NOT_FOUND / STUDENT_NOT_FOUND / PARENT_NOT_FOUND | NOT_FOUND | 404 |
| SCHOOL_CODE_CONFLICT / CLASS_CODE_CONFLICT / STUDENT_NO_CONFLICT | ALREADY_EXISTS | 409 |
| SCHOOL_NOT_EMPTY / CLASS_NOT_EMPTY / CROSS_SCHOOL_TRANSFER / CLASS_SCHOOL_IMMUTABLE | FAILED_PRECONDITION | 409 |
| INTERNAL_ERROR | INTERNAL | 500 |

非空父级不能删除。删除为物理删除；重复删除404，唯一键释放。内部错误不输出 SQL、驱动错误或凭据。取消/超时使用标准 gRPC 状态映射。不提供跨校转学、乐观并发版本、创建幂等键；同字段合法并发更新后提交覆盖。包含搜索/大 offset 在大数据量下存在扫描成本。
