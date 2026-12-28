# 第一轮：手动投递 → 事件 → 改期 → 完成

> 状态：第一轮进行中（2026-12-29 同步：JWT、事件名自由文本、无改期原因）。
> 上位规则见根目录 [REVIEW.md](../REVIEW.md)。字段见 [round-1-schema.md](round-1-schema.md)，接口见 [round-1-api.md](round-1-api.md)。

## 1. 本轮目标

一个普通用户只用网页就能完成：

注册登录 → 首页待办为空 → 手动新增一条「已投递」记录 → 在详情添加「一面」→ 首页出现待办 → 改期后首页显示新时间、详情保留旧时间 → 标记事件已完成 → 首页待办消失。

然后用第二个账号确认：看不到、也改不了这条投递。

## 2. 本轮范围

**要做**

- 账号：注册、登录、当前用户（JWT，`Authorization: Bearer <token>`）。
- 投递：手动新增、编辑、列表、详情（时间线）。字段：company、job_title、channel、resume_version、applied_on、deadline_on，以及结果字段 outcome。
- 投递事件：添加、改期、完成、取消；一条投递可以有多条事件；事件名 `name` 由用户自己填（一面、二面、HR 面……）。
- 首页待办：待完成的事件、待投递且有截止日期的网申。
- 数据库迁移、全部接口的用户隔离、关键自动化测试。

**本轮不做（先别碰）**

- 招聘信息、投稿、管理员审核发布、管理员页面（第二轮）。
- 投递统计（第三轮）。
- 事件分类（笔试 / 面试 / AI 面等）、按事件类型筛选或统计：`name` 是自由文本，本轮不分类型。
- 服务端退出登录、refresh token：第一版只发一个 8 小时有效的 access token；前端删掉本地 token 即可，过期后重新登录。
- 删除、站内信、推送、爬虫、CSV、附件、AI 提取、找回密码。

## 3. 业务规则（第一轮细化）

### 3.1 当前阶段（待确认）

事件名是自由文本的（`application_events.name`），事件表没有 `kind`、`round_no`；`applications` 也没有 `stage` 列。原来「有笔试事件 → 笔试阶段；有面试事件 → 面试阶段」的推导规则不再适用。

**实现列表接口前要定**：是手动选阶段、加一个粗分类字段，还是只显示 `applied_on` 或最近一条事件名。定了再写对应的接口和代码。

在定之前，本轮确定可用的部分：

- `outcome`（null / offer / rejected / withdrawn）单独表示最终结果。`outcome` 非空即跟踪结束：首页不返回该投递的任何待办。
- `applied_on` 为空 → 还没投（待投递）；有值 → 已投递。
- `next_event`：`status='pending'` 的事件里 `scheduled_at` 最早的一条（kind 无关，事件不分类型）。
- `applied_on` 为空的投递不能添加事件（409），先把投递日期补上。

### 3.2 投递事件

- 事件名 `name` 由用户填写，例如「一面」「技术二面」「HR 面」「笔试」「AI 面」；系统不分类、不限制。
- 状态只有三种：`pending` 待完成 → `done` 已完成 / `cancelled` 已取消。后两者是终态。
- 只有 `pending` 能改期、完成、取消；对终态操作返回 409。
- 改期：只改同一条事件的 `scheduled_at`，状态保持 `pending`，旧时间写入 `event_reschedules`。不新建 event，也不改 event id。
- 一条投递可以有多条事件，`name` 可以重复。
- 事件完成后，可以再添加下一条（一条新的 `pending` 事件）。
- 投递 `outcome` 非空后，不再允许对该投递的事件做添加、改期、完成、取消（409）。

### 3.3 改期必须是一个事务

`POST /api/events/:id/reschedule` 在同一个事务里：

1. 以「event id + 当前登录用户 id」查询并锁定事件（`SELECT ... FOR UPDATE`）。不存在或不是本人 → 404。
2. 事件必须是 `pending`，所属投递 `outcome IS NULL`，否则 409。
3. `new_scheduled_at` 必须与库里当前时间不同，否则 400。
4. `UPDATE application_events SET scheduled_at=新时间, updated_at=当前时间 WHERE id=?`（status 不变）。
5. `INSERT event_reschedules(event_id, old_scheduled_at, new_scheduled_at, created_at)`；`old_scheduled_at` 取第 1 步从库里读出的值，不取客户端传来的旧时间。
6. 两步都成功才 Commit；任何失败都 Rollback —— 时间仍是旧时间，也没有新增历史记录。

### 3.4 首页待办：读取时计算，不建待办表

`GET /api/todos` 每次现查，来源只有两类（都必须属于当前用户）：

| kind | 来源 / 条件 | due_at |
| --- | --- | --- |
| `apply_deadline` | applications：`outcome IS NULL` 且 `applied_on IS NULL` 且 `deadline_on IS NOT NULL` | `deadline_on` 当天结束：北京时间 23:59:59.999 |
| `event` | application_events 关联 applications：`event.status='pending'` 且 `application.outcome IS NULL` | `scheduled_at` |

- 不建、也不更新待办表。改期成功后首页自然读到新时间；完成 / 取消后该行不再是 `pending`，待办自然消失。
- 投递 `outcome` 非空后，该投递的待办全部不再返回。
- `overdue = 查询时刻 > due_at`，由后端算好返回；逾期仍显示，不自动改状态。
- 排序：`due_at ASC, kind, id`。同一条事件只出现一次。
- 新用户注册后没有投递 → 空数组；首页显示空状态和「手动添加投递」入口（「浏览招聘信息」入口第二轮再做）。
- 首页待办点击 `application_id` 进入详情；`event_id` 可用于定位那一条事件。

### 3.5 时间口径

- 数据库里的时间点列都是 `DATETIME(3)`，**存 UTC**。Go 的 MySQL DSN 带 `parseTime=true&loc=UTC`，读写都用 UTC。
- `applied_on`、`deadline_on` 是 `DATE`，是北京日期，原样存，不做时区换算。
- API 的时间点统一返回 RFC3339、带 `+08:00` 偏移（例 `2026-09-22T10:00:00+08:00`）；前端按 `Asia/Shanghai` 展示。
- 「当天结束」只在计算时使用（北京时间当日 23:59:59.999），不存库。
- 前端把 `datetime-local` 的值按北京时间补全为 RFC3339 再提交，不要依赖浏览器本地时区；展示时用 `Intl.DateTimeFormat` 指定 `timeZone: 'Asia/Shanghai'`。
- `created_at`、`updated_at` 用 Go 的 `time.Now().UTC()` 赋值，不依赖数据库 `NOW()`。

### 3.6 权限与校验

- 除 `GET /health`、`POST /api/auth/register`、`POST /api/auth/login` 外都要登录：请求头带 `Authorization: Bearer <token>`；缺失 / 过期 / 签名不对都返回 401。
- JWT 用 HS256；claims：`sub` = 用户 id 的十进制字符串，`iat`、`exp`。有效期来自 `jwt_expire_hours`（第一版 **8 小时**；不做 refresh token，过期后重新登录），密钥来自 `jwt_secret`（`configs/config.yaml`，不进 Git）。解析时限定只接受 HS256。
- 服务端不存 token：没有 `sessions` 表，也没有服务端 logout / refresh token。前端删掉本地 token 即视为退出；access token 过期后重新登录。
- 「我的」数据一律在 SQL 条件里带 `user_id = 当前用户`；别人的投递 / 事件与不存在一样返回 404（不返回 403，不暴露 id 是否存在）。
- 按事件操作时必须 join 到 applications 校验归属，不能只按 event id 查。
- 文本先 trim；company / job_title / name 必填；长度上限见 schema 文档；日期 / 时间格式非法返回 400。
- 密码用 bcrypt 存哈希；任何响应都不返回 password_hash。
- 注册只产生普通用户，`role` 固定 `user`。管理员后续用种子命令创建。
- 写接口只接受 JSON。
- 开发联调走 Vite 代理 `/api` → `http://127.0.0.1:8080`，不需要开 CORS。

## 4. 数据模型与接口

- 表：users、applications、application_events、event_reschedules（4 张）→ [round-1-schema.md](round-1-schema.md)
- 路由、请求 / 响应 → [round-1-api.md](round-1-api.md)

## 5. 建议实现顺序

每一步做完能运行、能验证，再走下一步。

1. 后端骨架：Go module 放仓库根、Gin、`GET /health`、读 `configs/config.yaml`、连接 MySQL 并 Ping 成功。
2. 迁移：`0001_init` 建 4 张表；空库能执行，再跑一次不会重复建表。后续结构变化用新编号迁移文件。
3. 账号：register / login / me + JWT 中间件 + bcrypt。
4. 投递：新增、详情、列表、编辑；next_event；阶段展示待定。
5. 事件：添加、改期（事务）、完成、取消。
6. 待办：`GET /api/todos`（含 overdue）。
7. 自动化测试（见 §6），用真实 MySQL 测试库跑。
8. 前端：登录/注册 → 首页 → 我的投递列表 → 新增/编辑表单 → 投递详情（时间线 + 弹窗）。Vite 代理 `/api`。
9. 按 §6 手走一遍 → commit → 交给 DSH 审这一轮 diff。

## 6. 第一轮验收清单

### 主流程（逐条过）

- [ ] 空数据库执行全部迁移成功；没有手工改表。
- [ ] 注册并登录 A；首页待办为空，有「手动添加投递」。
- [ ] A 手动新增投递：填公司、岗位、渠道、投递日期（今天）、简历版本，保存成功；列表能显示该记录（applied_on 有值）。
- [ ] 进入详情，添加「一面」，时间 T1（将来）；详情出现该事件，状态「待完成」。
- [ ] A 的首页出现一条事件待办：公司 + 岗位 + 一面 + T1；「我的投递」列表的下一场安排是 T1。
- [ ] 把一面改期到 T2（T2≠T1）：
  - [ ] 详情当前时间是 T2，改期历史里有 T1 → T2；
  - [ ] 首页同一条待办显示 T2，不是两条；
  - [ ] 列表下一场安排是 T2。
- [ ] 刷新页面，以上状态都还在（已经落库）。
- [ ] 标记该事件已完成：详情状态「已完成」；首页那条待办消失；列表不再显示这一场。
- [ ] 查库：该事件在 application_events 里只有 1 行且 `scheduled_at = T2`；event_reschedules 里 1 行，old = T1、new = T2。
- [ ] 未登录（不带 token）请求任一业务接口 → 401。
- [ ] 用账号 B：首页看不到 A 的待办，列表看不到 A 的投递；拿 A 的投递 id / 事件 id 调详情、编辑、添加事件、改期、完成、取消 → 全部 404，且 A 的数据不变。

### 失败场景（至少手工或测试覆盖）

- [ ] 缺公司 / 岗位 → 400，不写库。
- [ ] 新时间等于旧时间 → 400，不新增改期历史。
- [ ] 新时间格式非法 → 400，不新增改期历史。
- [ ] 把已完成 / 已取消的事件改期 → 409，时间与历史都不变。
- [ ] 对 `applied_on` 为空的投递添加事件 → 409。
- [ ] 对 `outcome` 非空的投递添加或改期 → 409。
- [ ] 改期的 UPDATE 与 INSERT 在同一事务：让 INSERT 失败时时间仍是旧值（测试或审查确认）。
- [ ] 重复点「完成」：第二次得到 409（或幂等 200），数据一致，待办不会变成别的状态。

### 建议的自动化测试（`go test ./...`，真实 MySQL 测试库）

- `TestTodosEmptyForNewUser`
- `TestAddEventShowsTodo`
- `TestRescheduleUpdatesTodoAndKeepsHistory`
- `TestCompleteRemovesTodo`
- `TestOtherUserCannotAccessApplicationOrEvent`
- `TestRescheduleRejectsNonPending`
- `TestRescheduleIsAtomic`（可选：强制历史 INSERT 失败）

## 7. 交给 DSH 审核时的说法

> 先读 REVIEW.md、docs/round-1-plan.md、docs/round-1-schema.md、docs/round-1-api.md，然后只读审核本次 git diff。本轮验收条件是：新增已投递记录 → 添加一面 → 首页出现待办 → 改期后首页显示新时间、详情保留原时间 → 完成后待办消失，第二个账号不能读写。
> 重点检查：越权与跨用户隔离、改期事务与失败回滚、待办查询与事件状态、时间与时区、迁移能否从空库执行、重复请求。每条先给文件行号、触发条件、影响、最小修复建议，并说明是运行验证还是静态阅读。

## 8. 开工时记住的几条

- 只为 §1 的流程写代码；第二轮、第三轮的事不做。
- 一次只交付一条能运行的小流程，commit 小一点，方便审 diff。
- 迁移一旦提交就不要再改，后续改表新建一个迁移文件。
