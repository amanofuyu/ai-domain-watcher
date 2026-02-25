# Domain Watcher 开发文档

> 基于 [REQUIREMENTS.md](./REQUIREMENTS.md) 与项目技术栈约定的开发指南

## 1. 项目概述

Domain Watcher 是为站长和运维人员设计的域名与 DNS 监控工具。核心目标是将**平铺的数据库记录**转换为用户易于理解的**树形/分组**视图，清晰展示主域名与子域名的层级结构。

### 1.1 技术栈

| 层级 | 技术选型 | 说明 |
|------|----------|------|
| 包管理 | pnpm | 禁止使用 npm/yarn 安装依赖或执行脚本 |
| Monorepo | Turborepo | 任务定义在各 package，根目录仅通过 `turbo run <task>` 委托 |
| 后端 | Go + SQLite | 位于 `apps/api`，优先标准库 |
| 前端 | Nuxt 4 + TypeScript + VueUse + Tailwind CSS + DaisyUI | 位于 `apps/web` |

---

## 2. 目录结构

```
domain-watcher/
├── apps/
│   ├── web/                 # Nuxt 4 前端
│   │   ├── app/             # 应用源码（Nuxt 4 推荐结构）
│   │   │   ├── app.vue
│   │   │   ├── app.config.ts
│   │   │   ├── tailwind.css
│   │   │   ├── layouts/
│   │   │   ├── pages/
│   │   │   ├── components/
│   │   │   ├── composables/
│   │   │   ├── types/
│   │   │   └── assets/
│   │   ├── nuxt.config.ts
│   │   └── package.json
│   └── api/                 # Go 后端
│       ├── cmd/             # 入口 main
│       ├── internal/        # handler、service、repo
│       ├── migrations/      # SQL 迁移（可选）
│       ├── go.mod
│       ├── go.sum
│       └── package.json     # Turborepo 任务用
├── packages/                # 共享包（可选）
│   └── shared-types/        # 前后端共享类型
├── .cursor/
├── pnpm-workspace.yaml
├── package.json             # 根 package，仅 turbo 委托
├── turbo.json
├── REQUIREMENTS.md
├── design.md                # ER 图与接口定义
└── DEVELOPMENT.md           # 本文档
```

---

## 3. 环境准备

### 3.1 前置要求

- **Node.js** 18+
- **pnpm** 8+
- **Go** 1.21+
- **SQLite** 3

### 3.2 安装依赖

```bash
# 根目录安装所有 workspace 依赖
pnpm install
```

### 3.3 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `API_PORT` | 后端服务端口 | `7080` |
| `API_BASE_URL` | 前端请求后端 BaseURL | `http://localhost:7080` |
| `SQLITE_PATH` | SQLite 数据库文件路径 | `./data/domain-watcher.db` |

---

## 4. 开发流程

### 4.1 常用命令

```bash
# 根目录执行（通过 turbo 委托）
pnpm dev          # 启动前后端开发服务
pnpm build        # 构建所有应用
pnpm lint         # 执行 lint
```

### 4.2 单独运行

```bash
# 仅启动前端
pnpm --filter web dev

# 仅启动后端
cd apps/api && go run ./cmd/...

# 仅构建前端
pnpm --filter web build
```

### 4.3 新增任务约定

1. 在对应 app/package 的 `package.json` 中添加 script
2. 在根目录 `turbo.json` 的 `tasks` 中注册
3. 根 `package.json` 只保留 `turbo run xxx` 形式的委托

---

## 5. 数据模型与 API

> **权威来源**：[design.md](./design.md) — 包含 ER 图、DDL、API 接口定义、TypeScript 类型、Seed 数据、CORS 说明
>
> 本节仅做摘要，详细定义请查阅 `design.md`。

- **数据模型**：`RootDomain`（主域名）1 ──* `Subdomain`（子记录）
- **API 接口**：`GET /domains`、`GET /domains/:id/records`、`POST /records/:id/ping`
- **API 契约**：以 `apps/api` 为权威；前端通过 `$fetch`/`useFetch` 调用，类型定义在 `apps/web/app/types/`

---

## 6. 后端开发指南（apps/api）

> 详细约定见 [.cursor/rules/backend.mdc](./.cursor/rules/backend.mdc)

- **最简实现**：少依赖、少分层，能标准库就标准库
- **目录**：`cmd/`（入口）、`internal/`（业务）、`migrations/`（可选）
- **数据库**：SQLite，集中管理连接与查询
- **错误处理**：handler 统一返回 `{"error": "message"}` + 对应 HTTP 状态码
- **配置**：端口、SQLite 路径等从环境变量读取，不写死

---

## 7. 前端开发指南（apps/web）

> 详细约定见 [.cursor/rules/frontend.mdc](./.cursor/rules/frontend.mdc)

- **框架**：Nuxt 4，Composition API + `<script setup>` + TypeScript
- **工具库**：VueUse composables 替代手写逻辑
- **样式**：Tailwind CSS + DaisyUI，优先 utility class
- **请求后端**：`$fetch` / `useFetch`，BaseURL 通过 `runtimeConfig` 配置
- **共享状态**：不引入 Pinia，用 provide/inject 封装 composable

---

## 8. 参考文档

- [REQUIREMENTS.md](./REQUIREMENTS.md) — 需求文档
- [design.md](./design.md) — 设计文档（ER 图、API、数据示例）
- [TASKS.md](./TASKS.md) — 分阶段任务清单
- [.cursor/rules/project.mdc](./.cursor/rules/project.mdc) — 项目约定
- [.cursor/rules/backend.mdc](./.cursor/rules/backend.mdc) — 后端约定
- [.cursor/rules/frontend.mdc](./.cursor/rules/frontend.mdc) — 前端约定
