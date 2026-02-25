# Domain Watcher 分阶段任务清单

> 供 AI 或开发者按步骤逐步实现，每步可独立验收

---

## 阶段一：系统设计与 API 规约 ✅

- [x] 编写 `design.md`，包含 ER 图和接口定义
- [x] 初始化 Monorepo 骨架（pnpm + Turborepo）
- [x] 创建 `apps/web` 与 `apps/api` 基础结构

---

## 阶段二：后端实现 (The Engine) ✅

### 2.1 数据层

- [x] 创建 SQLite 表（root_domains、subdomains）
  - 验收：`go run ./cmd/api` 启动后自动建表，`sqlite3 data/domain-watcher.db ".tables"` 能看到两张表
- [x] 实现数据库初始化逻辑（建表或迁移）
  - 验收：重复启动不报错，表已存在则跳过
- [x] 实现 RootDomain 与 Subdomain 数据访问（查询/插入）
  - 验收：有可调用的函数完成 CRUD，单元测试或手动验证

### 2.2 API 实现

- [x] `GET /domains` — 返回主域名列表
  - 验收：`curl http://localhost:7080/domains` 返回 JSON 数组（status 200）
- [x] `GET /domains/:id/records` — 返回指定主域的子记录
  - 验收：`curl http://localhost:7080/domains/1/records` 返回该域名下的子记录 JSON 数组；不存在的 id 返回 404
- [x] `POST /records/:id/ping` — 模拟 Ping，随机返回成功/超时
  - 验收：`curl -X POST http://localhost:7080/records/1/ping` 随机返回 `{"status":"ok","latency":"XXms"}` 或 `{"status":"timeout"}`
- [x] 添加 CORS 中间件支持
  - 验收：响应头包含 `Access-Control-Allow-Origin`，前端跨域请求不报错

### 2.3 数据填充

- [x] 创建 seed 逻辑，录入 example.com 及子记录
  - 验收：启动后 `curl http://localhost:7080/domains` 至少返回 1 条主域名；`curl http://localhost:7080/domains/1/records` 返回 5 条子记录（www/api/mail/drive/calendar）
  - Seed SQL 见 [design.md § 6](./design.md)

---

## 阶段三：前端构建 (The Face) ✅

### 3.1 数据获取

- [x] 配置 `runtimeConfig.public.apiBaseUrl`
  - 验收：`nuxt.config.ts` 中配置正确，组件中可通过 `useRuntimeConfig()` 获取
- [x] 实现 `useDomains()` 获取主域名列表
  - 验收：页面加载后控制台/DevTools Network 可见 `GET /domains` 请求，返回数据
- [x] 实现 `useDomainRecords(id)` 获取子记录
  - 验收：传入 domainId 后发起 `GET /domains/:id/records`，返回子记录数组

### 3.2 界面结构

- [x] 主域名作为大容器卡片标题
  - 验收：页面可见 "example.com" 卡片，标题含域名和注册商
- [x] 子域名作为卡片内列表项
  - 验收：卡片内列出 www、api、mail、drive、calendar 等子记录
- [x] 树形/分组结构清晰可见
  - 验收：肉眼可一眼区分哪些子域名属于哪个主域名

### 3.3 视觉标签

- [x] A 记录 — 蓝色 Badge
- [x] CNAME — 紫色 Badge
- [x] MX — 橙色 Badge
  - 验收：三种类型 badge 颜色明显不同，使用 DaisyUI badge 组件

### 3.4 动态交互

- [x] 每个子记录旁添加「检测」按钮
  - 验收：按钮可点击，有图标或文字标识
- [x] 点击后显示 Loading 动画
  - 验收：点击到结果返回前有 spinner 或 skeleton 动画
- [x] 调用 `POST /records/:id/ping`
  - 验收：DevTools Network 可见 POST 请求
- [x] 成功显示 `✅ Online (24ms)`，失败显示 `❌ Offline`
  - 验收：多次点击可随机出现两种结果

---

## 阶段四：验收与交付 ✅

- [x] 自检：结构清晰度、Badges 颜色、Loading 动画
- [x] `pnpm lint` 全部通过
- [x] 演示截图 1：域名层级结构
- [x] 演示截图 2：彩色 Badges
