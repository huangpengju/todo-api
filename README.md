# Todo API

基于 [go-zero](https://go-zero.dev/) 的个人待办事项 REST API 服务，使用 `.api` 文件定义接口，通过 goctl 生成代码，并采用项目级模板实现统一响应格式。

## 功能

- 创建待办
- 查询待办列表（支持按状态筛选）
- 获取待办详情
- 更新待办
- 删除待办

数据当前存储在内存中（`internal/model/TodoStore`），适合学习与接口联调。

## 技术栈

- Go 1.24+
- go-zero v1.10.1
- goctl 1.10.1

## 项目结构

```
todo/
├── todo.api                 # API 定义（单一数据源）
├── todo.go                  # 程序入口
├── etc/
│   └── todo-api.yaml        # 服务配置（端口等）
├── .goctl/                  # 项目级 goctl 模板
│   └── api/
│       └── handler.tpl      # 自定义 handler 生成模板（统一响应）
├── docs/                    # goctl 生成的接口文档
├── internal/
│   ├── config/              # 配置结构
│   ├── errx/                # 业务错误码
│   ├── handler/             # HTTP 处理器（goctl 生成）
│   # logic/                 # 业务逻辑
│   ├── model/               # 内存存储
│   ├── response/            # 统一响应封装
│   ├── svc/                 # 依赖注入（ServiceContext）
│   └── types/               # 请求/响应类型（goctl 生成）
└── README.md
```

## 快速开始

### 环境要求

- 已安装 [Go](https://go.dev/dl/)
- 已安装 goctl：

```powershell
go install github.com/zeromicro/go-zero/tools/goctl@latest
```

### 安装依赖

```powershell
cd todo
go mod download
```

### 启动服务

```powershell
go run todo.go -f etc/todo-api.yaml
```

默认监听 `http://0.0.0.0:8888`。

## 统一响应格式

所有接口 HTTP 状态码均为 `200`，通过 JSON 中的 `code` 区分成功与失败：

**成功示例：**

```json
{
  "code": 0,
  "msg": "ok",
  "data": {
    "id": 1
  }
}
```

**失败示例：**

```json
{
  "code": 400,
  "msg": "title 不能为空"
}
```

| code | 含义       |
|------|------------|
| 0    | 成功       |
| 400  | 请求参数错误 |
| 404  | 资源不存在   |
| 500  | 服务器内部错误 |

## API 接口

基础路径：`/api/v1`

### 1. 创建待办

- **POST** `/api/v1/todos`
- **Content-Type:** `application/json`

请求体：

```json
{
  "title": "学习 go-zero",
  "description": "完成 todo 项目",
  "status": 0
}
```

| 字段        | 类型   | 必填 | 说明                          |
|-------------|--------|------|-------------------------------|
| title       | string | 是   | 标题                          |
| description | string | 否   | 描述                          |
| status      | int    | 否   | 0=待办，1=已完成，默认 0       |

响应 `data`：

```json
{ "id": 1 }
```

### 2. 查询待办列表

- **GET** `/api/v1/todos`
- **Query（可选）：** `status=0` 或 `status=1`

响应 `data`：

```json
{
  "list": [
    {
      "id": 1,
      "title": "学习 go-zero",
      "description": "完成 todo 项目",
      "status": 0,
      "created_at": 1716451200,
      "updated_at": 1716451200
    }
  ],
  "total": 1
}
```

### 3. 获取待办详情

- **GET** `/api/v1/todos/:id`

响应 `data`：单个 `Todo` 对象。

### 4. 更新待办

- **PUT** `/api/v1/todos/:id`
- **Content-Type:** `application/json`

请求体（至少传一个字段）：

```json
{
  "title": "新标题",
  "description": "新描述",
  "status": 1
}
```

成功时 `data` 为 `null`。

### 5. 删除待办

- **DELETE** `/api/v1/todos/:id`

成功时 `data` 为 `null`。

## 修改 API 并重新生成代码

修改 `todo.api` 后，使用项目模板重新生成：

```powershell
goctl api go -api todo.api -dir . --home .goctl
```

说明：

- `--home .goctl` 使用本项目下的自定义模板，生成的 handler 会自动调用 `response.Ok` / `response.Fail`
- `internal/logic/` 中已编写的业务代码一般会保留
- `internal/handler/` 会被重新生成

### 项目模板说明

模板目录：`todo/.goctl/api/`

核心文件 `handler.tpl` 已将默认的 `httpx.OkJsonCtx` / `httpx.ErrorCtx` 替换为统一响应封装。首次初始化模板：

```powershell
mkdir .goctl
xcopy /E /I %USERPROFILE%\.goctl\api .goctl\api
```

若本机没有 `%USERPROFILE%\.goctl`，先执行 `goctl template init`。

## 生成接口文档

**Swagger（推荐）：**

```powershell
goctl api swagger --api todo.api --dir ./docs --filename todo-swagger
```

将 `docs/todo-swagger.json` 粘贴到 [Swagger Editor](https://editor.swagger.io/) 在线查看。

**Markdown：**

```powershell
goctl api doc --dir . -o ./docs
```

## 调试

在父目录 `go-zero-demo/.vscode/launch.json` 中配置：

```json
{
  "name": "Debug: todo",
  "type": "go",
  "request": "launch",
  "mode": "auto",
  "program": "${workspaceFolder}/todo",
  "cwd": "${workspaceFolder}/todo",
  "args": ["-f", "etc/todo-api.yaml"]
}
```

调试前需安装 Delve：

```powershell
go install github.com/go-delve/delve/cmd/dlv@latest
```

## 常见问题

**1. Postman 收不到响应**

检查 `internal/svc/servicecontext.go` 是否初始化了 `TodoStore`，以及 handler 是否使用了 `response.Ok` / `response.Fail`。

**2. JSON 字段绑定失败**

确认 struct tag 是 `json:"field"`，不要拼成 `josn`。

**3. goctl 生成后 handler 又变回 httpx 默认写法**

重新生成时务必带上 `--home .goctl`。

## 参考

- [go-zero 官方文档](https://go-zero.dev/)
- [goctl 模板自定义](https://go-zero.dev/zh-cn/reference/customization/template/)
