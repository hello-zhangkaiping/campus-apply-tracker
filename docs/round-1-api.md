# 第一轮 API 约定

> 配套 [round-1-plan.md](round-1-plan.md) 与 [round-1-schema.md](round-1-schema.md)。
> 2026-12-29 同步：登录用 JWT；事件名是自由文本；改期不带原因。
> 待确认：`stage`（当前阶段）的取值和是否筛选举见 plan §3.1，本文件先不定义 `stage` 字段和 `stage` 筛选。

## 0. 通用约定

- 前缀 `/api`，请求和响应都是 JSON（UTF-8），字段用 snake_case。
- 除 `GET /health`、`POST /api/auth/register`、`POST /api/auth/login` 外，全部要登录：请求头带 `Authorization: Bearer <token>`。缺失、过期、签名不对都返回 401。
- 开发联调：Vite 代理 `/api` → `http://127.0.0.1:8080`，同源，不开 CORS。后端端口 8080，前端 5173。
- 错误统一格式：

```json
{ "error": { "code": "validation_error", "message": "岗位名称不能为空" } }
```

| HTTP | code | 用途 |
| --- | --- | --- |
| 400 | validation_error | 字段缺失、格式错误、新时间等于旧时间 |
| 401 | Unauthorized | 没带 token / token 过期或无效（与中间件用 `http.StatusText(401)` 一致） |
| 401 | invalid_credentials | 登录时用户名或密码不对 |
| 404 | not_found | 不存在，或不属于当前用户（两种共用 404） |
| 409 | conflict | 状态不允许（终态再改期、未投递就加事件等） |
| 500 | internal_error | 其他错误；不要把 SQL / 堆栈返回给前端 |

- 时间点：请求用带时区的 RFC3339（`2026-09-22T10:00:00+08:00`，也接受 Z）；响应统一 `+08:00`。
- 日期：`YYYY-MM-DD` 或 null。
- 所有文本先 trim；`company`、`job_title`、事件 `name` 必填。

## 1. 注册、登录与 JWT

- 登录用 JWT，算法 **HS256**；claims：`sub` = 用户 id 的十进制字符串，`iat`、`exp`。
- 第一版只有一个 access token，有效期来自配置 `jwt_expire_hours`，定为 **8 小时**；不做 refresh token，过期后前端跳登录页重新登录。
- 签名密钥 `jwt_secret` 只放 `configs/config.yaml`，示例配置写占位符。
- 服务端不存 token，没有 `sessions` 表；没有服务端 logout / refresh token。退出 = 前端删掉本地 token。
- 注册成功后不自动登录，前端随后调用登录接口拿 token。

### POST /api/auth/register

请求：

```json
{ "username": "alice", "password": "password123" }
```

- username：trim 后 3–32 字符、不能含空白；重复 → 409。
- password：8–72 字节。
- 成功：201 `{ "user": { "id": 1, "username": "alice", "role": "user" } }`。不发 token、不设置 Cookie。
- 服务端写死 `role = "user"`，请求里即使带了 role 也不使用。

### POST /api/auth/login

请求同注册。成功：200

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": { "id": 1, "username": "alice", "role": "user" }
}
```

用户名不存在和密码错误返回同一个 401 `invalid_credentials`，不提示是哪一个。

### GET /api/me

请求头：`Authorization: Bearer <token>`。
成功：200 `{ "user": { "id": 1, "username": "alice", "role": "user" } }`；没有有效 token 返回 401。
任何响应都不包含 password_hash。

## 2. 对象形状

### User

```json
{ "id": 1, "username": "alice", "role": "user" }
```

### EventSummary（事件摘要，用在 next_event）

```json
{
  "id": 5,
  "name": "一面",
  "scheduled_at": "2026-09-22T10:00:00+08:00",
  "status": "pending",
  "note": "线上面试"
}
```

### EventDetail（事件详情，用在详情页的时间线）

在 EventSummary 基础上多：`application_id`、`created_at`、`updated_at`、`reschedules`。

```json
{
  "id": 5,
  "application_id": 12,
  "name": "一面",
  "scheduled_at": "2026-09-22T10:00:00+08:00",
  "status": "pending",
  "note": "线上面试",
  "created_at": "2026-09-21T09:00:00+08:00",
  "updated_at": "2026-09-21T12:00:00+08:00",
  "reschedules": [
    {
      "id": 3,
      "old_scheduled_at": "2026-09-21T14:00:00+08:00",
      "new_scheduled_at": "2026-09-22T10:00:00+08:00",
      "created_at": "2026-09-21T12:00:00+08:00"
    }
  ]
}
```

- `name` 是用户填写的自由文本（「一面」「技术二面」「HR 面」「笔试」…），没有 kind / round_no 字段。
- `status`：`pending` | `done` | `cancelled`。
- `reschedules` 按 `created_at ASC, id ASC`；没有 reason 字段。

### ApplicationSummary（列表项）

```json
{
  "id": 12,
  "company": "示例科技",
  "job_title": "后端开发工程师",
  "channel": "官网",
  "resume_version": "v2",
  "applied_on": "2026-09-20",
  "deadline_on": "2026-09-25",
  "outcome": null,
  "next_event": {
    "id": 5,
    "name": "一面",
    "scheduled_at": "2026-09-22T10:00:00+08:00",
    "status": "pending",
    "note": "线上面试"
  },
  "created_at": "2026-09-20T09:00:00+08:00",
  "updated_at": "2026-09-21T12:00:00+08:00"
}
```

- `outcome`：null | `offer` | `rejected` | `withdrawn`
- `next_event`：`outcome` 为 null 时取 `status='pending'` 的最早一条（时间相同取 id 小的）；没有或已结束则为 null。逾期未处理仍算 next_event。
- 当前阶段 `stage` 暂不定义（见文首待确认）。

### ApplicationDetail

在上面字段基础上多 `events`（该投递的所有事件，含已完成 / 已取消），按 `scheduled_at ASC, id ASC`：

```json
{
  "id": 12,
  "company": "示例科技",
  "job_title": "后端开发工程师",
  "channel": "官网",
  "resume_version": "v2",
  "applied_on": "2026-09-20",
  "deadline_on": "2026-09-25",
  "outcome": null,
  "next_event": { "id": 5, "name": "一面", "scheduled_at": "2026-09-22T10:00:00+08:00", "status": "pending", "note": "线上面试" },
  "created_at": "2026-09-20T09:00:00+08:00",
  "updated_at": "2026-09-21T12:00:00+08:00",
  "events": [ /* EventDetail 数组 */ ]
}
```

### TodoItem

```json
{
  "kind": "event",
  "application_id": 12,
  "event_id": 5,
  "name": "一面",
  "company": "示例科技",
  "job_title": "后端开发工程师",
  "due_at": "2026-09-22T10:00:00+08:00",
  "overdue": false
}
```

- `kind`：`event` | `apply_deadline`
- 事件待办：`event_id` 有值，`name` 是事件名。
- 网申截止：`event_id` 为 null，`name` 为 null；`due_at` = `deadline_on` 当天北京时间 23:59:59.999。
- 排序 `due_at ASC, kind, id`。

## 3. 首页待办

### GET /api/todos

成功：200

```json
{
  "items": [
    {
      "kind": "event",
      "application_id": 12,
      "event_id": 5,
      "name": "一面",
      "company": "示例科技",
      "job_title": "后端开发工程师",
      "due_at": "2026-09-22T10:00:00+08:00",
      "overdue": false
    }
  ]
}
```

- 只返回当前用户的数据；新用户空数组。
- 条件与排序见 plan §3.4：现查，不建待办表；`overdue = now > due_at` 后端算好返回。

## 4. 投递

### GET /api/applications?q=

- `q` 可选：对 company 或 job_title 做包含匹配（trim 后为空 = 不过滤）。
- 成功：200 `{ "items": [ApplicationSummary, ...] }`，按 `updated_at DESC, id DESC`。
- 只返回当前用户的投递。
- 按阶段筛选 `stage` 暂不做：阶段怎么算还没定。

### POST /api/applications

```json
{
  "company": "示例科技",
  "job_title": "后端开发工程师",
  "channel": "官网",
  "resume_version": "v2",
  "applied_on": "2026-09-20",
  "deadline_on": "2026-09-25"
}
```

- 必填：company、job_title；其余可省略（channel / resume_version 默认空串，applied_on / deadline_on 默认 null）。
- `applied_on` 有值即「已投递」；null 即「待投递」。
- 成功：201 返回 ApplicationDetail（events 为空数组）。
- 缺必填 → 400；日期格式非法 → 400。

### GET /api/applications/:id

- 成功：200 ApplicationDetail；不存在或不是本人 → 404。

### PATCH /api/applications/:id

只更新请求体里出现的字段；可改：`company`、`job_title`、`channel`、`resume_version`、`applied_on`、`deadline_on`、`outcome`。

- `applied_on` / `deadline_on` / `outcome` 显式传 `null` 表示清空。`outcome` 只能是 null / `offer` / `rejected` / `withdrawn`。
- 「标记已投递」就是前端 PATCH `{ "applied_on": "今天" }`。
- 成功：200 ApplicationDetail。空 body 或没有可改字段 → 400。
- 404 规则同上。

## 5. 投递事件

### POST /api/applications/:id/events

```json
{
  "name": "一面",
  "scheduled_at": "2026-09-22T10:00:00+08:00",
  "note": "线上面试"
}
```

- 投递必须属于当前用户（否则 404）；`applied_on` 为 null → 409；`outcome` 非 null → 409。
- `name` 必填，trim 后 1–50 字符，用户自己填。
- `scheduled_at` 必填，带时区的 RFC3339；过去时间允许（补录）。
- `note` 可省略，≤500 字符。
- 新事件 `status` 固定为 `pending`。
- 成功：201 返回 EventDetail（reschedules 为空）。

### POST /api/events/:id/reschedule

```json
{ "new_scheduled_at": "2026-09-23T14:00:00+08:00" }
```

- 只能改当前用户投递下的 `pending` 事件；否则 404 / 409。
- `new_scheduled_at` 必填，且必须与当前时间不同（否则 400）；没有 reason 字段。
- 事务步骤见 plan §3.3（锁行 → 校验 → UPDATE → INSERT history → Commit）。
- 成功：200 返回更新后的 EventDetail（reschedules 含全部历史，旧→新）。

### POST /api/events/:id/complete

- 只允许 `pending` → `done`；否则 404 / 409。
- 成功：200 返回 EventDetail。无请求体。

### POST /api/events/:id/cancel

- 只允许 `pending` → `cancelled`；否则 404 / 409。
- 成功：200 返回 EventDetail。无请求体。

## 6. 健康检查

### GET /health（公开）

成功：200 `{ "status": "ok" }`。

## 7. 路由一览

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | /health | 健康检查 |
| POST | /api/auth/register | 注册 |
| POST | /api/auth/login | 登录，返回 JWT |
| GET | /api/me | 当前用户（需 Bearer） |
| GET | /api/todos | 首页待办 |
| GET | /api/applications | 投递列表（q） |
| POST | /api/applications | 新增投递 |
| GET | /api/applications/:id | 投递详情 |
| PATCH | /api/applications/:id | 编辑投递 / 标记已投递 / 登记结果 |
| POST | /api/applications/:id/events | 添加事件 |
| POST | /api/events/:id/reschedule | 改期 |
| POST | /api/events/:id/complete | 完成 |
| POST | /api/events/:id/cancel | 取消 |
