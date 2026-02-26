# Domain Watcher

域名与 DNS 监控台，为站长和运维人员设计。将平铺的数据库记录转换为树形/分组视图，清晰展示主域名与子域名的层级结构。

![Screenshot](./Screenshot.png)

## 技术栈

- **Monorepo**: Turborepo + pnpm
- **后端**: Go + SQLite
- **前端**: Nuxt 4 + TypeScript + VueUse + Tailwind CSS + DaisyUI

## 快速开始

```bash
# 安装依赖
pnpm install

# 复制环境变量
cp .env.example .env

# 启动开发（需分别启动前后端，或使用 turbo）
pnpm --filter web dev    # 前端 http://localhost:3000
pnpm --filter api dev    # 后端 http://localhost:7080
```

## 文档

- [REQUIREMENTS.md](./REQUIREMENTS.md) — 需求文档
- [design.md](./design.md) — 设计文档（ER 图、API 定义）
- [DEVELOPMENT.md](./DEVELOPMENT.md) — 开发指南
- [TASKS.md](./TASKS.md) — 分阶段任务清单
