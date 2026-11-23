<h1 align="center">童声同音 · 学前教育管理平台</h1>
<p align="center">科学评估幼儿语音发展，助力每颗童心自信发声 — 基于 Vue3 + GoFrame 构建的学前教育管理平台。</p>
<div align="center">简体中文 | <a href="./README.md">English</a></div>

<br />

### 介绍

童声同音是一款专注于幼儿拼音语音发展评估的学前教育管理平台。前端基于 Vue3 + TypeScript + Element Plus，后端基于 GoFrame v2。平台覆盖学校管理、班级管理、教师管理、幼儿管理、家长管理、学习路径、学习报告等核心业务模块。

### 主要特性

**教育概览**：仪表盘展示关键指标 — 学校数量、班级数量、教师数量、幼儿数量及学习进度统计

**学校与班级管理**：层级化部门结构（国家→省→市→区→社区→学校→年级→班级），可视化树形管理

**教师与幼儿管理**：教师档案自动创建后台管理员账号；幼儿档案自动创建家长账号

**学习路径**：结构化学习单元、关卡和课程，引导幼儿逐步完成语音发展阶段

**学习报告**：逐幼儿诊断报告，包含详细评估数据和学习进度追踪

**许可码管理**：平台访问授权码管理

**RBAC 权限体系**：角色、菜单、按钮、数据权限、字段权限，精细到列级控制

**前后端分离**：前端 Vue3 SPA + 后端 GoFrame RESTful API，可独立部署，也可打包为单体二进制一键部署

### 技术栈

| 层级 | 技术 |
|------|------|
| 前端框架 | Vue 3、TypeScript、Vite |
| UI 组件库 | Element Plus、Tailwind CSS |
| 状态管理 | Pinia |
| 后端框架 | GoFrame v2（Go 1.22+） |
| 数据库 | MySQL 8.0+ / PostgreSQL 14+ |
| 缓存/队列 | Redis |
| 认证 | JWT（支持单点登录） |

### 安装使用

**克隆后本地开发（推荐）**

```bash
# 1. 数据库：导入 mysql_install.sql 或 pgsql_install.sql，配置 server/manifest/config/config.yaml

# 2. 后端 API（默认 :4096；develop 模式下 dist 未构建也可启动）
cd server
go run main.go

# 3. 前端 dev 服务（另开终端，默认 :3006，代理 API）
cd web
pnpm install
pnpm dev
```

浏览器访问前端 dev 地址（如 `http://localhost:3006`）。**不要**在未执行 `pnpm build` 的情况下指望 `:4096` 直接打开完整页面。

**单体部署（前后端同一端口）**

```bash
cd web && pnpm install && pnpm build   # 产物输出到 server/resource/public/dist
cd ../server && go run main.go         # 访问 http://localhost:4096
```

**默认账号**

| 角色 | 账号 | 密码 |
|------|------|------|
| 超级管理员 | admin | 123456 |

### 项目结构

```
tongshengtongyin/
├── server/                    # 后端 GoFrame 项目
│   ├── api/                   # API 接口定义
│   ├── internal/
│   │   ├── cmd/               # 主命令入口
│   │   ├── controller/        # 控制器（请求处理）
│   │   ├── logic/             # 业务逻辑（核心代码在这里）
│   │   ├── model/             # 数据模型（entity/do/input）
│   │   ├── dao/               # 数据访问层（gf gen dao 自动生成）
│   │   └── service/           # 服务接口（gf gen service 自动生成）
│   ├── manifest/config/       # 运行时配置文件
│   ├── resource/              # 静态资源、代码生成模板
│   └── main.go                # 服务启动入口
├── web/                       # 前端 Vue3 项目
│   ├── src/
│   │   ├── api/               # API 请求封装
│   │   ├── views/             # 页面组件（backend/frontend）
│   │   ├── router/            # 路由（静态 + 动态加载）
│   │   ├── store/             # Pinia 状态管理
│   │   └── components/        # 通用组件
│   └── ...
├── mysql_install.sql           # MySQL 初始化脚本
├── pgsql_install.sql           # PostgreSQL 初始化脚本
└── version.json                # 版本信息
```

### 浏览器兼容性

支持 Chrome、Safari、Firefox、Edge 等现代主流浏览器。

### 特别鸣谢

感谢以下开源项目提供的基础支持：

- [GoFrame](https://goframe.org/) - Go 语言 Web 框架
- [Art Design Pro](https://github.com/Daymychen/art-design-pro) - Vue3 后台模板
- [Vue](https://vuejs.org/) / [Element Plus](https://element-plus.org/) / [Vite](https://vitejs.dev/) / [Pinia](https://pinia.vuejs.org/)
- [Tailwind CSS](https://tailwindcss.com/) / [TypeScript](https://www.typescriptlang.org/)

### 开源协议

[MIT](./LICENSE) - 无需授权，免费商用。
