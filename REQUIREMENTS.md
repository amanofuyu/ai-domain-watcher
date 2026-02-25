# Domain Watcher 需求文档

> 作业 3：全栈实战 - 域名与 DNS 监控台

## 1. 项目背景

为站长和运维人员设计的域名与 DNS 监控工具。核心挑战在于如何将**平铺的数据库记录**，转换为用户易于理解的**树形/分组**视图，清晰展示主域名与子域名的层级结构。

### 1.1 技术栈

| 层级 | 作业参考 | 本项目实际 |
|------|----------|------------|
| 后端 | Flask + SQLite + SQLAlchemy | Go + SQLite |
| 前端 | Vue.js / HTML5 + CSS Grid | Nuxt 4 + TypeScript + Tailwind CSS + DaisyUI |
| 工具 | Kiro (Spec Mode) | Turborepo + pnpm |

---

## 2. 核心任务

### 阶段一：系统设计与 API 规约 (The Spec)

#### 2.1.1 设计文档

- 启动 Spec 模式，编写/更新 `design.md`
- 包含 ER 图和接口定义

#### 2.1.2 双模型架构

| 模型 | 字段 | 说明 |
|------|------|------|
| **RootDomain** (主域名) | `id` | 主键 |
| | `domain_name` | 主域名，如 `example.com` |
| | `registrar` | 注册商 |
| **Subdomain** (子记录) | `id` | 主键 |
| | `prefix` | 子域前缀，如 `www`、`api` |
| | `record_type` | 记录类型：A / CNAME / MX |
| | `value` | IP 地址或别名 |
| | `domain_id` | 外键，关联 RootDomain |

#### 2.1.3 关系定义

- **One-to-Many**：一个主域名 (RootDomain) 对应多个子记录 (Subdomain)
- 主域名为根，子域名为叶

#### 2.1.4 API 接口规划

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/domains` | 返回主域名列表 |
| GET | `/domains/<id>/records` | 获取指定主域下的所有子记录 |
| POST | `/records/<id>/ping` | 模拟 Ping 检测，返回延迟或超时 |

---

### 阶段二：后端实现 (The Engine)

#### 2.2.1 数据模型

- 构建 RootDomain 与 Subdomain 数据模型
- **唯一性约束**：`domain_name` 字段需保证唯一

#### 2.2.2 模拟 Ping 接口

- 实现 `POST /records/<id>/ping`
- **随机返回**：
  - 成功：带延迟毫秒数，如 `"20ms"`
  - 失败：`"Timeout"` 或类似状态

#### 2.2.3 数据填充

- 录入指定主域名及其子记录
- 子记录示例：`mail`、`drive`、`calendar` 等

---

### 阶段三：前端构建与 UI 优化 (The Face)

#### 2.3.1 界面结构

- **树形/卡片组结构**：
  - 主域名作为**大容器卡片**的标题
  - 子域名作为**卡片内的列表项**

#### 2.3.2 视觉标签 (Badges)

使用不同颜色的 **Pill Badges（胶囊标签）** 区分记录类型：

| 记录类型 | 背景色 |
|----------|--------|
| A 记录 | 蓝色 |
| CNAME | 紫色 |
| MX | 橙色 |

#### 2.3.3 动态交互

- 在每个子记录旁添加**「检测」按钮**（图标）
- 点击后流程：
  1. 显示 **Loading 动画**
  2. 调用 Ping 接口
  3. 更新显示为：
     - `✅ Online (24ms)` — 成功
     - `❌ Offline` — 失败/超时

---

## 3. 交付物清单

| 序号 | 交付物 | 说明 |
|------|--------|------|
| 1 | 源码包 | 完整前后端代码 |
| 2 | Design Doc | `design.md`，包含 ER 图和接口定义 |
| 3 | 演示截图 1 | 展示域名层级结构的 UI 截图 |
| 4 | 演示截图 2 | 展示不同类型记录（彩色 Badges）的截图 |

---

## 4. 评分/自检标准

- [ ] **结构清晰度**：能否一眼看出哪些子域名属于哪个主域名？
- [ ] **UI 细节**：Record Type 的标签颜色是否区分明显？
- [ ] **交互反馈**：点击 Ping 按钮时，是否有过渡动画（Loading）？

---

## 5. 附录：数据示例

### 主域名示例

| domain_name | registrar |
|-------------|-----------|
| example.com | GoDaddy |

### 子记录示例

| prefix | record_type | value |
|--------|-------------|-------|
| www | A | 192.0.2.1 |
| api | CNAME | api.example.com |
| mail | MX | mail.example.com |
| drive | CNAME | drive.example.com |
| calendar | CNAME | calendar.example.com |
