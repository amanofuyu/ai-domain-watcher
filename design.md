# Domain Watcher 设计文档

> 系统设计与 API 规约，供 AI 与开发者参考

## 1. ER 图

```
┌─────────────────────────────┐
│        RootDomain           │
├─────────────────────────────┤
│ id              INTEGER PK  │
│ domain_name     TEXT UNIQUE  │  ← 主域名，如 example.com
│ registrar       TEXT         │  ← 注册商
└─────────────────────────────┘
              │
              │ 1
              │
              │ *
┌─────────────────────────────┐
│        Subdomain            │
├─────────────────────────────┤
│ id              INTEGER PK  │
│ prefix          TEXT        │  ← 子域前缀，如 www、api
│ record_type     TEXT        │  ← A / CNAME / MX
│ value           TEXT        │  ← IP 或别名
│ domain_id       INTEGER FK  │  → RootDomain.id
└─────────────────────────────┘
```

**关系**：RootDomain 1 ──* Subdomain（一对多）

---

## 2. 数据表 DDL

```sql
CREATE TABLE root_domains (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    domain_name TEXT NOT NULL UNIQUE,
    registrar TEXT NOT NULL DEFAULT ''
);

CREATE TABLE subdomains (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    prefix TEXT NOT NULL,
    record_type TEXT NOT NULL CHECK (record_type IN ('A', 'CNAME', 'MX')),
    value TEXT NOT NULL,
    domain_id INTEGER NOT NULL REFERENCES root_domains(id) ON DELETE CASCADE
);

CREATE INDEX idx_subdomains_domain_id ON subdomains(domain_id);
```

---

## 3. API 接口定义

### 3.1 GET /domains

获取主域名列表。

**请求**：无 body

**响应**：`200 OK`

```json
[
  {
    "id": 1,
    "domain_name": "example.com",
    "registrar": "GoDaddy"
  }
]
```

---

### 3.2 GET /domains/:id/records

获取指定主域下的所有子记录。

**路径参数**：`id` — RootDomain 的 id

**响应**：`200 OK`

```json
[
  {
    "id": 1,
    "prefix": "www",
    "record_type": "A",
    "value": "192.0.2.1",
    "domain_id": 1
  },
  {
    "id": 2,
    "prefix": "api",
    "record_type": "CNAME",
    "value": "api.example.com",
    "domain_id": 1
  }
]
```

**错误**：`404 Not Found` — 主域不存在

```json
{ "error": "domain not found" }
```

---

### 3.3 POST /records/:id/ping

模拟 Ping 检测（随机返回成功或超时）。

**路径参数**：`id` — Subdomain 的 id

**请求**：无 body

**成功响应**：`200 OK`

```json
{
  "status": "ok",
  "latency": "24ms"
}
```

**失败响应**：`200 OK`（模拟超时，仍返回 200）

```json
{
  "status": "timeout"
}
```

**错误**：`404 Not Found` — 记录不存在

```json
{ "error": "record not found" }
```

---

## 4. 前端类型（TypeScript）

```typescript
// 主域名
interface RootDomain {
  id: number
  domain_name: string
  registrar: string
}

// 子记录
interface Subdomain {
  id: number
  prefix: string
  record_type: 'A' | 'CNAME' | 'MX'
  value: string
  domain_id: number
}

// Ping 成功
interface PingSuccess {
  status: 'ok'
  latency: string  // 如 "24ms"
}

// Ping 失败
interface PingTimeout {
  status: 'timeout'
}

type PingResponse = PingSuccess | PingTimeout
```

---

## 5. CORS

后端需允许前端跨域：`Access-Control-Allow-Origin` 指向前端开发地址（如 `http://localhost:3000`）。

---

## 6. Seed 数据

启动时若表为空，自动插入以下示例数据：

```sql
INSERT INTO root_domains (domain_name, registrar) VALUES ('example.com', 'GoDaddy');

INSERT INTO subdomains (prefix, record_type, value, domain_id) VALUES
  ('www',      'A',     '192.0.2.1',             1),
  ('api',      'CNAME', 'api.example.com',       1),
  ('mail',     'MX',    'mail.example.com',      1),
  ('drive',    'CNAME', 'drive.example.com',     1),
  ('calendar', 'CNAME', 'calendar.example.com',  1);
```

---

## 7. API 验证示例（curl）

```bash
# 获取主域名列表
curl http://localhost:7080/domains
# 预期: [{"id":1,"domain_name":"example.com","registrar":"GoDaddy"}]

# 获取子记录
curl http://localhost:7080/domains/1/records
# 预期: [{"id":1,"prefix":"www","record_type":"A","value":"192.0.2.1","domain_id":1}, ...]

# 不存在的域名
curl http://localhost:7080/domains/999/records
# 预期: {"error":"domain not found"} (404)

# 模拟 Ping
curl -X POST http://localhost:7080/records/1/ping
# 预期: {"status":"ok","latency":"24ms"} 或 {"status":"timeout"}

# 不存在的记录
curl -X POST http://localhost:7080/records/999/ping
# 预期: {"error":"record not found"} (404)
```
