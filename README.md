# 秋招投递跟踪与管理系统

毕业设计题目：**基于 Go 和 React 的秋招投递跟踪与管理系统设计与实现**。

面向应届生的个人秋招投递管理 Web 应用：招聘信息投稿与审核发布、个人投递建档、笔面试安排、首页待办与投递复盘。

## 技术栈

- 后端：Go + Gin + MySQL 8（`database/sql`，不上 ORM）
- 认证：JWT（HS256，`Authorization: Bearer`）
- 前端：React + TypeScript + Vite
- 表结构：版本化 SQL 迁移

## 进度

- [x] 全项目业务规则（[REVIEW.md](REVIEW.md)）
- [x] 第一轮范围、数据模型、接口约定
- [x] 后端骨架：Gin + `/health` + MySQL 连接
- [x] 第一轮数据库迁移（4 张表）
- [x] 用户模型与用户仓库
- [ ] 注册 / 登录 / JWT 中间件
- [ ] 第一轮：手动投递 → 事件 → 改期 → 完成
- [ ] 第二轮：投稿 → 管理员审核发布 → 加入投递
- [ ] 第三轮：投递统计

## 文档

| 文档 | 内容 |
| --- | --- |
| [REVIEW.md](REVIEW.md) | 全项目业务规则 + 审核约定 |
| [docs/round-1-plan.md](docs/round-1-plan.md) | 第一轮范围、业务规则、验收清单 |
| [docs/round-1-schema.md](docs/round-1-schema.md) | 第一轮数据模型：4 张表 |
| [docs/round-1-api.md](docs/round-1-api.md) | 第一轮接口 |
| [docs/投递链路E-R图.drawio](docs/投递链路E-R图.drawio) | E-R 图源文件 |

> 第一阶段有一处待确认：事件名改为自由文本后，「当前阶段」如何展示/筛选还没有定，见 plan §3.1。

## 目录

```
cmd/          Go 程序入口（cmd/api）
internal/     config、model、repository、service、handler
migrations/   版本化 SQL 迁移
configs/      配置模板（真实 config.yaml 不入库）
docs/         设计文档与图
web/          React 前端（待开始）
scripts/      备用脚本目录
```
