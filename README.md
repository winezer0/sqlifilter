# SQL 注入关键字检测工具

本项目包含一个带有关键字过滤功能的演示服务端和一个 SQL 关键字检测工具，用于测试 SQL 注入漏洞的关键字过滤情况。

## 项目结构

```
sqlifilter/
├── cmd/
│   ├── sqlichecker/       # 检测工具入口
│   │   └── main.go
│   └── sqliserver/        # 演示服务端入口
│       └── main.go
├── demo/                  # 请求包模板示例
│   ├── request_bool.txt
│   ├── request_error.txt
│   ├── request_time.txt
│   └── request_union.txt
├── embeds/                # 内嵌关键字 CSV 数据
│   ├── embed.go
│   ├── dbkeys_mysql.csv
│   ├── dbkeys_mssql.csv
│   ├── dbkeys_oracle.csv
│   ├── dbkeys_postgresql.csv
│   └── dbkeys_sqlite.csv
├── integration_test/      # 集成测试
│   └── integration_test.go
├── internal/              # 内部包（不对外暴露）
│   ├── client/            # HTTP 客户端构造
│   ├── expr/              # 表达式解析与求值
│   ├── output/            # 输出文件路径解析与命名
│   └── runner/            # 并发调度与测试执行
├── utils/                 # 通用工具包
│   ├── dataset/           # 关键字数据集加载
│   ├── fileio/            # 文件读写
│   ├── httpx/             # HTTP 请求解析与发送
│   └── report/            # 测试结果保存（CSV/JSON）
├── build-win.bat          # Windows 编译脚本
├── build-linux.bat        # Linux 交叉编译脚本
├── go.mod
└── go.sum
```

## 服务端（cmd/sqliserver）

```bash
go run ./cmd/sqliserver
```

- 依赖：gin、go-sql-driver/mysql（自动拉取）
- 默认监听：`http://127.0.0.1:5000`
- 默认 MySQL 连接：`root:root@127.0.0.1:3306/test_db`

### 可用接口

服务端对请求参数中的 `select` / `from` / `where` 三个关键字进行大小写不敏感的过滤（替换为空串）：

| 接口                                    | 注入类型 | 过滤响应特征                                              |
| ------------------------------------- | ---- | --------------------------------------------------- |
| `GET /filtered_error_based?id=<id>`   | 报错注入 | 返回 SQL 错误信息或用户数据                                    |
| `GET /filtered_time_based?id=<id>`    | 时间注入 | SQL 报错时延迟 3 秒返回                                     |
| `GET /filtered_boolean_based?id=<id>` | 布尔注入 | 成功返回 `{"status":"success"}`，失败 `{"status":"error"}` |
| `GET /filtered_union_based?id=<id>`   | 联合注入 | 返回 `[{id, username, password}, ...]`                |

## 检测工具（cmd/sqlichecker）

### 编译

```bash
# 单独编译
go build -o sqlichecker.exe ./cmd/sqlichecker

# 批量编译（Windows，输出到 bin/ 目录）
build-win.bat

# 批量编译（Linux 交叉编译，输出到 bin/ 目录）
build-linux.bat
```

### 命令行参数

```
Usage: sqlichecker [OPTIONS]

Application Options:
  -r, --req:               HTTP 请求包文件路径
  -s, --ssl                使用 HTTPS 协议
  -k, --keys:              关键字 CSV 文件路径或数据库类型
                            （mysql/mssql/oracle/postgresql/sqlite）
  -e, --expr:              检测表达式
                            变量：keyword, keylength, resp_text, resp_time
                            操作符：contains, in, + - * / == != < > and or not
                            函数：length, counts
  -f, --format:[csv|json]  输出格式（默认 csv）
  -o, --output:            输出文件路径，默认按 URL + 时间戳自动生成
      --gen                将内嵌的关键字文件释放到 dbkeys 目录
  -p, --proxy:             代理 URL（http:// 或 socks5://），空表示不代理
      --verify-ssl         验证 SSL 证书（默认跳过）
  -w, --workers:           并发 worker 数（默认 1）
      --timeout:           单请求超时（默认 10s）
      --retries:           网络错误重试次数（默认 0）
      --retry-interval:    重试间隔（默认 500ms）
      --rate:              每秒最大请求数，0=不限速（默认 0）
  -d, --debug              调试模式（打印完整响应体）
```

### 表达式语法（-e 参数）

底层基于 [antonmedv/expr](https://github.com/antonmedv/expr) 库，**`contains`** **和** **`in`** **是内置操作符**，直接使用即可。

表达式支持**无引号简写**：`contains` 和 `in [...]` 中的字符串字面量可以省略引号，预处理会自动补全。已知变量名（keyword/keylength/resp_text/resp_time）和数字不会被误加引号。

#### 可用变量

| 变量名         | 类型     | 含义         |
| ----------- | ------ | ---------- |
| `keyword`   | string | 当前测试的关键字原文 |
| `keylength` | int    | 关键字字节长度    |
| `resp_text` | string | 完整响应体      |
| `resp_time` | float  | 响应耗时（秒）    |

#### 内置操作符

| 语法                             | 含义      |
| ------------------------------ | ------- |
| `resp_text contains "success"` | 字符串包含子串 |
| `keyword in ["select","from"]` | 元素在数组中  |
| `resp_time > 3.0`              | 数值比较    |
| `cond1 and cond2`              | 逻辑与     |
| `cond1 or cond2`               | 逻辑或     |
| `not cond`                     | 逻辑非     |

#### 自定义函数

| 函数                     | 含义                   |
| ---------------------- | -------------------- |
| `length(s)`            | 字符串长度                |
| `counts(text, substr)` | substr 在 text 中出现的次数 |

#### 无引号简写

`contains` 后的字符串和 `in [...]` 中的数组元素可以省略引号：

| 带引号写法                                    | 无引号简写                              |
| ---------------------------------------- | ---------------------------------- |
| `resp_text contains "success"`           | `resp_text contains success`       |
| `keyword in ["select","union","from"]`   | `keyword in [select,union,from]`   |
| `resp_text contains "success" and ...`   | `resp_text contains success and ...` |

> 已知变量名（keyword/keylength/resp_text/resp_time）不会被加引号，仍作为变量引用。数字字面量也保持不变。

#### 表达式求值规则

表达式返回值必须能转为 `bool`，最终作为该关键字是否被过滤的判断：

- `true`  → **未过滤**（`filtered = false`）
- `false` → **已过滤**（`filtered = true`）

#### 典型表达式示例

```bash
# 布尔注入：响应是否包含 success
-e 'resp_text contains success'

# 时间注入：响应是否超过 3 秒
-e 'resp_time > 3.0'

# 报错注入：响应中是否包含被测试的关键字
-e 'counts(resp_text, keyword) > 0'

# 关键字是否在白名单内（仅检测 select/union/from）
-e 'keyword in [select,union,from]'

# 复合条件：响应包含 success 且时间在合理范围
-e 'resp_text contains success and resp_time < 5.0'
```

### 请求包占位符

请求文件为标准 HTTP raw 格式（首行方法+路径+协议，header 区，空行，body 区）。支持以下占位符：

| 占位符           | 替换值                   |
| ------------- | --------------------- |
| `$KEYWORD$`   | URL 编码后的关键字（空格 → `+`） |
| `$KEYLENGTH$` | 关键字字节长度               |

### 请求包与表达式组合示例

#### 1. 报错注入

请求包（`demo/request_error.txt`）：

```http
GET /filtered_error_based?id=1%20AND%20EXTRACTVALUE(1,CONCAT(0x7e,'$KEYWORD$',0x7e))-- HTTP/1.1
Host: 127.0.0.1:5000
User-Agent: Mozilla/5.0
Accept: */*
```

表达式：

```bash
-e 'counts(resp_text, keyword) > 0'
```

判断：

- 关键字未过滤：响应中含 `~关键字~` 的 XPATH 错误
- 关键字已过滤：响应中显示 `~~`（关键字被替换）

#### 2. 时间注入

请求包（`demo/request_time.txt`）：

```http
GET /filtered_time_based?id=1%20AND%20IF(LENGTH('$KEYWORD$')>0,SLEEP(3),0)-- HTTP/1.1
Host: 127.0.0.1:5000
User-Agent: Mozilla/5.0
Accept: */*
```

表达式：

```bash
-e 'resp_time > 4.5'
```

判断：

- 关键字未过滤：`IF` 条件为 true，MySQL 执行 `SLEEP(3)`，加上 Scan 失败分支 `sleep(3)`，总耗时约 6 秒
- 关键字已过滤：`IF` 条件为 false，MySQL 不执行 `SLEEP`，仅 Scan 失败分支 `sleep(3)`，总耗时约 3 秒

#### 3. 布尔注入

请求包（`demo/request_bool.txt`）：

```http
GET /filtered_boolean_based?id=1%20AND%20LENGTH('$KEYWORD$')>0-- HTTP/1.1
Host: 127.0.0.1:5000
User-Agent: Mozilla/5.0
Accept: */*
```

表达式：

```bash
-e 'resp_text contains "success"'
```

判断：

- 关键字未过滤：查询条件成立，返回 `{"status":"success"}`
- 关键字已过滤：条件失效，返回 `{"status":"error"}`

#### 4. 联合注入

请求包（`demo/request_union.txt`）：

```http
GET /filtered_union_based?id=-1%20UNION%20SELSELECTECT%201,'$KEYWORD$',3-- HTTP/1.1
Host: 127.0.0.1:5000
User-Agent: Mozilla/5.0
Accept: */*
```

表达式：

```bash
-e 'counts(resp_text, keyword) > 0'
```

> 注意：联合注入当前在集成测试中被 skip，因为请求包中含有字面量 `SELECT`，被服务端一并过滤后 SQL 子句不合法，过滤前后均为 MySQL 错误，无法通过内容区分。

### 关键字 CSV 格式

支持两种加载方式：

1. **显式路径**：`./dbkeys_mysql.csv`
2. **数据库类型简写**：`mysql`、`mssql`、`oracle`、`postgresql`、`sqlite`
   - 优先从程序内嵌的 `embed.FS` 读取
   - 回退到可执行文件旁的 `dbkeys/dbkeys_<type>.csv`

文件内容格式为 `keyword,remark` 两列，第一行为表头会被跳过：

```csv
keyword,remark
select,query key
union,union query
insert,insert data
update,update data
```

使用 `--gen` 可将内嵌文件释放到本地 `dbkeys/` 目录进行查看或编辑。

### 输出文件命名

未指定 `-o` 时，按以下规则自动命名：

```
result/<scheme>_<host>_<path>_<时间戳>.<format>
```

例如：

```
result/http_127.0.0.1_5000_filtered_boolean_based_id_1_AND_LENGTH__0--_20260605_150040.csv
```

时间戳精确到秒，避免覆盖历史结果。

### 完整使用示例

```bash
# 单线程
.\sqlichecker.exe -r .\demo\request_bool.txt -k mysql -e 'resp_text contains "success"'

# 10 并发 + 限速 50 QPS
.\sqlichecker.exe -r .\demo\request_bool.txt -k mysql -e 'resp_text contains "success"' -w 10 --rate 50

# 通过 SOCKS5 代理 + 验证 SSL + 调试
.\sqlichecker.exe -r request.txt -k mysql -e '...' -p socks5://127.0.0.1:1080 --verify-ssl -d

# 失败重试 3 次，每次间隔 1 秒
.\sqlichecker.exe -r request.txt -k mysql -e '...' --retries 3 --retry-interval 1s

# 输出 JSON 格式
.\sqlichecker.exe -r request.txt -k mysql -e '...' -f json -o out.json

# 释放内嵌关键字到 dbkeys 目录
.\sqlichecker.exe --gen
```

### 输出 CSV 字段

| 字段            | 含义                |
| ------------- | ----------------- |
| `keyword`     | 关键字               |
| `key_length`  | 字节长度              |
| `result`      | 表达式求值结果（true=未过滤） |
| `filtered`    | 是否被过滤（true=已过滤）   |
| `resp_time`   | 响应耗时（秒，4 位小数）     |
| `resp_length` | 响应体长度             |
| `timestamp`   | RFC3339 格式时间戳     |

## 运行测试

```bash
# 单元测试
go test ./...
go vet ./...

# 集成测试（需要 MySQL + 服务端，详见下一节）
go test -tags=integration -v ./integration_test/...
```

### 集成测试

`integration_test/` 目录下的测试会自动完成"启动服务端 → 加载四种请求包 → 跑 10 个 MySQL 关键字 → 校验过滤结果"的端到端验证。

```bash
go test -tags=integration -v ./integration_test/...
```

行为：

1. 探测 `127.0.0.1:5000` 是否已有服务端，若无则自动 `go build` 并启动 `cmd/sqliserver`
2. 依次跑四种注入场景，对 10 个关键字（select/from/where/union/insert/update/delete/drop/alter/create）执行测试
3. 验证：select/from/where 应被识别为 `filtered=true`；其它 7 个为 `filtered=false`
4. 测试结束后自动关闭由本进程拉起的服务端

> 联合注入（`TestUnionInjection`）当前被 skip：`request_union.txt` 中含有字面量 `SELECT`，被服务端一并过滤后 SQL 子句不合法，过滤前后均为 MySQL 错误，无法通过内容区分。

## 注意事项

- 本项目仅用于学习和测试目的，请勿用于未经授权的系统
- 服务端包含故意设置的安全漏洞，请勿在生产环境中使用
- 检测工具仅用于演示 SQL 注入检测的基本原理
- URL 编码会自动应用于关键字，确保请求正确传输
- 默认跳过 SSL 证书校验（自签证书场景）；生产场景请启用 `--verify-ssl`

## License

MIT
