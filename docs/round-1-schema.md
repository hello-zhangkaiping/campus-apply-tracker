# 第一轮数据模型（ER 草图）

> 与 [0001_init.up.sql](../migrations/0001_init.up.sql) 同步（2026-12-29）：4 张表、JWT 不建会话表、事件名是自由文本、改期不记原因。
> 配套 [round-1-plan.md](round-1-plan.md)。本文与迁移 SQL 不一致时，以 SQL 为准并回头改本文。

第一轮只建 4 张表：`users`、`applications`、`application_events`、`event_reschedules`。
招聘公告、投稿审核、统计相关的表等到第二轮再通过新迁移加入，现在不建空表。

```mermaid
erDiagram
    users ||--o{ applications : "拥有"
    applications ||--o{ application_events : "包含"
    application_events ||--o{ event_reschedules : "产生"

    users {
        bigint id PK
        varchar username UK
        varchar password_hash
        varchar role
    }
    applications {
        bigint id PK
        bigint user_id FK
        varchar job_title
        varchar channel
        date applied_on
        varchar outcome
        varchar company
        varchar resume_version
        datetime created_at
        datetime updated_at
        date deadline_on
    }
    application_events {
        bigint id PK
        bigint application_id FK
        varchar name
        datetime scheduled_at
        varchar status
        varchar note
        datetime created_at
        datetime updated_at
    }
    event_reschedules {
        bigint id PK
        bigint event_id FK
        datetime old_scheduled_at
        datetime new_scheduled_at
        datetime created_at
    }
```

## 1. users

| 列 | 定义 | 说明 |
| --- | --- | --- |
| id | BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY | |
| username | VARCHAR(50) NOT NULL UNIQUE | 登录名 |
| password_hash | VARCHAR(100) NOT NULL | bcrypt 哈希，不存明文 |
| role | VARCHAR(16) NOT NULL DEFAULT 'user' | `user` / `admin`；注册只能得到 `user` |

当前没有 `created_at`、`updated_at` 列。没有 `sessions` 表：登录用 JWT，服务端不存 token。

## 2. applications（个人投递）

| 列 | 定义 | 说明 |
| --- | --- | --- |
| id | BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY | |
| user_id | BIGINT UNSIGNED NOT NULL | FK → users(id)，约束名 `fk_applications_user` |
| job_title | VARCHAR(100) NOT NULL | 岗位名称 |
| channel | VARCHAR(50) NOT NULL DEFAULT '' | 投递渠道（官网 / 内推 / 招聘平台…） |
| applied_on | DATE NULL | 投递日期；NULL = 还没投 → 待投递 |
| outcome | VARCHAR(16) NULL | NULL = 跟踪中；`offer` / `rejected` / `withdrawn` |
| company | VARCHAR(100) NOT NULL | 公司 |
| resume_version | VARCHAR(100) NOT NULL DEFAULT '' | 简历版本，如 v2 |
| created_at | DATETIME(3) NOT NULL | UTC，Go 赋值 |
| updated_at | DATETIME(3) NOT NULL | UTC，Go 赋值 |
| deadline_on | DATE NULL | 网申截止日期；可空（「招满即止」） |

**没有 `stage` 列**。事件改成自由文本 `name` 后，原来按事件类型推导「笔试 / 面试」阶段的规则已不适用；当前阶段怎么展示还没定，见 plan §3.1 的「待确认」。

`next_event` 是查询算出来的：`outcome IS NULL` 时，该投递下 `status='pending'` 且 `scheduled_at` 最早的一条；没有则 null。

## 3. application_events（投递事件）

| 列 | 定义 | 说明 |
| --- | --- | --- |
| id | BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY | |
| application_id | BIGINT UNSIGNED NOT NULL | FK → applications(id)，约束名 `fk_application_events_application` |
| name | VARCHAR(50) NOT NULL | 用户自己填：一面、技术二面、HR 面、笔试、AI 面… |
| scheduled_at | DATETIME(3) NOT NULL | UTC；当前安排的时间 |
| status | VARCHAR(16) NOT NULL DEFAULT 'pending' | `pending` 待完成 / `done` 已完成 / `cancelled` 已取消 |
| note | VARCHAR(500) NOT NULL DEFAULT '' | 备注（地点、会议链接、注意事项） |
| created_at | DATETIME(3) NOT NULL | UTC |
| updated_at | DATETIME(3) NOT NULL | UTC |

- 没有 `kind`、`round_no` 列：事件不分笔试 / 面试，也不存数字轮次，名称全部在 `name` 里。
- 改期**原地改** `scheduled_at`，`status` 保持 `pending`，不新增事件行。
- 多轮面试就是多条 `application_events` 记录，例如 `name='一面'`、`name='二面'`。

## 4. event_reschedules（改期历史）

| 列 | 定义 | 说明 |
| --- | --- | --- |
| id | BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY | |
| event_id | BIGINT UNSIGNED NOT NULL | FK → application_events(id)，约束名 `fk_event_reschedules_event` |
| created_at | DATETIME(3) NOT NULL | UTC |
| old_scheduled_at | DATETIME(3) NOT NULL | 改期前的时间 |
| new_scheduled_at | DATETIME(3) NOT NULL | 改期后的时间 |

- 每一次改期插一行；详情页的「改期历史」按 `created_at ASC, id ASC` 读出来。
- `old_scheduled_at` 必须由后端从数据库当前值填入，不接收客户端传来的旧时间。
- 没有 `reason` 列（已决定不记录改期原因）。

## 5. 通用约定

- 引擎 InnoDB，字符集 `utf8mb4`。
- 枚举值（role / outcome / status）在 Go 层校验。
- 时间点一律 UTC（见 plan §3.5）；`DATE` 列就是北京日期。
- 目前迁移里只声明了主键、`username` 唯一约束和外键；InnoDB 会为外键列自动建索引。
- 本轮不实现删除接口；子表外键没有写 `ON DELETE CASCADE`，删除相关也不在本轮范围。

## 6. 留到后面（现在不要加）

- 第二轮：招聘公告 / 投稿审核相关表；`applications` 新增 `source_job_id`，以及唯一约束 `UNIQUE(user_id, source_job_id)`（同一用户对同一公告只有一条投递；MySQL 允许多个 NULL）。
- 第三轮：统计口径待定；「进入面试数」不能再用 `kind` 判断（事件没有类型了）。
- 第一轮的 4 张表已经够用；别提前把第二、三轮的字段加进来。
