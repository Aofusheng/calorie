# 🍽 卡路里向导平台

全栈饮食营养分析管理平台，支持 **PC 端** 和 **移动端** 双端访问。包含饮食记录、营养分析、智能推荐、健康预警、后台数据管理等功能。

---

## 技术栈

| 层级 | 技术 | 端口 |
|------|------|------|
| **后端** | Go 1.22 + Gin + GORM + JWT | `:8080` |
| **数据库** | MySQL 5.7 | `:3306` |
| **PC 端** | Vue 3 + Element Plus + ECharts + Vite | `:5173` |
| **移动端** | Vue 3 + Vant UI + Vite | `:5174` |

---

## 项目结构

```
├── backend/                           # Go 后端
│   ├── cmd/server/main.go             # 入口 + 路由注册
│   ├── internal/
│   │   ├── config/config.go           # 数据库连接配置
│   │   ├── models/                    # GORM 模型
│   │   ├── handlers/                  # HTTP 控制器
│   │   ├── services/                  # 业务逻辑层
│   │   └── middleware/auth.go         # JWT 中间件
│   ├── database/
│   │   ├── init.sql                   # 建表 + 种子数据
│   │   ├── seed_foods.sql             # 1725 种食物数据
│   │   ├── seed_meal_foods.sql        # 501 种推荐食材
│   │   └── categorize_foods.sql       # 食物分类脚本
│   └── go.mod
│
├── frontend/                          # PC 端（Element Plus）
│   ├── src/
│   │   ├── api/index.ts               # Axios API 封装
│   │   ├── router/index.ts            # 路由
│   │   ├── config/icons.ts            # 图标配置
│   │   ├── views/
│   │   │   ├── Login.vue              # 登录/注册
│   │   │   ├── user/UserCenter.vue    # 用户中心
│   │   │   ├── diet/DietRecord.vue    # 饮食记录
│   │   │   ├── analysis/AnalysisDashboard.vue  # 营养分析
│   │   │   ├── recommend/RecommendView.vue     # 智能推荐
│   │   │   ├── alert/AlertView.vue             # 健康预警
│   │   │   └── admin/AdminView.vue             # 后台管理
│   │   ├── App.vue                    # 主布局
│   │   └── main.ts
│   ├── package.json
│   └── vite.config.ts
│
├── app/                               # 移动端（Vant UI）
│   ├── src/
│   │   ├── api/index.ts               # API 封装
│   │   ├── router/index.ts            # 路由
│   │   ├── config/icons.ts            # 图标配置
│   │   ├── views/
│   │   │   ├── Login.vue              # 登录/注册
│   │   │   ├── Diet.vue               # 首页-饮食记录
│   │   │   ├── Analysis.vue           # 营养分析
│   │   │   ├── Recommend.vue          # 智能推荐
│   │   │   ├── Alert.vue              # 健康预警
│   │   │   └── User.vue               # 用户中心
│   │   ├── App.vue                    # 底部 Tab 导航
│   │   └── main.ts
│   ├── package.json
│   └── vite.config.ts
│
├── 需求文档.md                        # 功能需求文档（V1.0）
└── README.md
```

---

## 功能模块

### 用户端

| 模块 | 功能 | PC 端 | 移动端 |
|------|------|-------|--------|
| **用户中心** | 健康档案（BMR/BMI 计算）、目标设定（含活动水平）、健康标签 | ✅ | ✅ |
| **饮食记录** | 食物库搜索（1725 种）、餐次记录、每餐营养小计 | ✅ | ✅ |
| **营养分析** | 实时概览、三餐供能分布、宏量营养素比、饮食评分、7 天趋势折线图 | ✅ | ✅ |
| **智能推荐** | 个性化食谱生成（按目标热量缩放）、食物替换建议、采购清单 | ✅ | ✅ |
| **健康预警** | 钠/脂肪/碳水/蛋白质超阈值预警（基于个人目标） | ✅ | ✅ |

### 后台管理

| 模块 | 功能 |
|------|------|
| **食物库管理** | 食物 CRUD、按分类筛选、搜索、分页 |
| **分类管理** | 分类树 CRUD（大类→子类）、安全删除校验 |
| **数据统计** | 注册人数、食物总数、分类数 |

---

## API 接口

### 认证
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/auth/login` | 登录（自动注册） |
| POST | `/api/auth/register` | 注册 |

### 用户中心
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/user/profile` | 获取健康档案 |
| PUT | `/api/user/profile` | 保存健康档案 |
| GET | `/api/user/goal` | 获取饮食目标 |
| PUT | `/api/user/goal` | 设定目标（含活动水平） |
| GET | `/api/user/health-tags` | 健康标签列表 |
| POST | `/api/user/health-tags` | 添加标签 |
| DELETE | `/api/user/health-tags/:id` | 删除标签 |

### 饮食记录
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/diet/records` | 创建记录 |
| GET | `/api/diet/records?date=` | 查询某日记录 |
| DELETE | `/api/diet/records/:id` | 删除记录 |
| GET | `/api/diet/foods?search=` | 搜索食物库 |

### 营养分析
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/analysis/daily?date=` | 每日营养汇总 |
| GET | `/api/analysis/meal-energy?date=` | 三餐供能分布 |
| GET | `/api/analysis/macro-ratio?date=` | 宏量营养素比 |
| GET | `/api/analysis/trend?start=&end=` | 历史趋势 |

### 智能推荐
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/recommend/generate-daily` | 生成明日食谱 |
| POST | `/api/recommend/food-swaps?date=` | 食物替换分析 |
| POST | `/api/recommend/shopping-list` | 生成采购清单 |
| POST | `/api/recommend/check-alerts?date=` | 检查健康预警 |
| GET | `/api/recommend/alerts?date=` | 获取预警列表 |
| GET | `/api/recommend/list` | 历史推荐列表 |

### 后台管理
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/admin/foods` | 食物库列表（分页/搜索/分类筛选） |
| POST | `/api/admin/foods` | 添加食物 |
| PUT | `/api/admin/foods/:id` | 编辑食物 |
| DELETE | `/api/admin/foods/:id` | 删除食物 |
| GET | `/api/admin/categories` | 分类树 |
| GET | `/api/admin/categories/flat` | 分类扁平列表 |
| POST | `/api/admin/categories` | 添加分类 |
| PUT | `/api/admin/categories/:id` | 编辑分类 |
| DELETE | `/api/admin/categories/:id` | 删除分类 |
| GET | `/api/admin/stats` | 数据统计 |

---

## 快速部署

### 前置条件

- Go 1.21+
- Node.js 18+
- MySQL 5.7
- npm 或 pnpm

### 1. 数据库初始化

```bash
# 创建数据库
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS nutrition_analysis DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 导入表结构 + 种子数据
mysql -u root -p nutrition_analysis < backend/database/init.sql

# 导入 1725 种食物数据
mysql -u root -p nutrition_analysis < backend/database/seed_foods.sql

# 导入食物分类
mysql -u root -p nutrition_analysis < backend/database/categorize_foods.sql

# 导入推荐食材（501 种日常食材）
mysql -u root -p nutrition_analysis < backend/database/seed_meal_foods.sql
```

### 2. 编译部署后端

```bash
cd backend

# 配置数据库连接（环境变量）
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=nutrition_analysis
export DB_HOST=127.0.0.1
export DB_PORT=3306
export SERVER_PORT=8080
export JWT_SECRET=your-jwt-secret-key

# 国内网络需要设置 Go 代理
go env -w GO111MODULE=on
go env -w GOPROXY=https://goproxy.cn,direct

# 下载依赖
go mod tidy

# 编译为二进制文件
go build -o server ./cmd/server/

# 直接运行
./server

# 或注册为系统服务（Linux systemd）
# 创建服务文件 /etc/systemd/system/nutrition-api.service:
# [Unit]
# Description=Nutrition Analysis Backend
# After=network.target
#
# [Service]
# Type=simple
# User=www-data
# WorkingDirectory=/path/to/backend
# Environment="DB_USER=root"
# Environment="DB_PASSWORD=your_password"
# Environment="DB_NAME=nutrition_analysis"
# ExecStart=/path/to/backend/server
# Restart=always
#
# [Install]
# WantedBy=multi-user.target

# 后端运行在 http://0.0.0.0:8080
```

### 3. 编译部署 PC 端

```bash
cd frontend

# 安装依赖
npm install

# 构建生产环境静态文件
npm run build

# 构建产物在 frontend/dist/ 目录
# 用 Nginx 部署，配置示例:

# server {
#     listen 80;
#     server_name your-domain.com;
#
#     # PC 端页面
#     location / {
#         root /path/to/frontend/dist;
#         index index.html;
#         try_files $uri $uri/ /index.html;
#     }
#
#     # API 反向代理到 Go 后端
#     location /api/ {
#         proxy_pass http://127.0.0.1:8080;
#         proxy_set_header Host $host;
#         proxy_set_header X-Real-IP $remote_addr;
#         proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
#     }
# }
```

### 4. 编译部署移动端

```bash
cd app

# 安装依赖
npm install

# 构建生产环境静态文件
npm run build

# 构建产物在 app/dist/ 目录
# 用 Nginx 部署，配置示例:

# server {
#     listen 80;
#     server_name m.your-domain.com;
#
#     # 移动端页面
#     location / {
#         root /path/to/app/dist;
#         index index.html;
#         try_files $uri $uri/ /index.html;
#     }
#
#     # API 反向代理到 Go 后端
#     location /api/ {
#         proxy_pass http://127.0.0.1:8080;
#         proxy_set_header Host $host;
#         proxy_set_header X-Real-IP $remote_addr;
#         proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
#     }
# }
```

### 5. 完整部署架构

```
用户浏览器
    │
    ├── http://your-domain.com    → Nginx → frontend/dist/ (PC端)
    │
    ├── http://m.your-domain.com  → Nginx → app/dist/ (移动端)
    │
    └── /api/*                    → Nginx proxy → Go 后端 :8080
                                                      │
                                                      └── MySQL :3306
```

### 5. 访问系统

| 端 | 地址 |
|----|------|
| **PC 端** | `http://localhost:5173` |
| **移动端** | `http://localhost:5174` |

首次使用需用户注册后使用。登录 `admin` 账号拥有后台管理权限。

---

## 数据来源

- **食物营养成分数据**：1725 种食物，来源自网络收集
- **推荐食材库**：从 1725 种中筛选 501 种常见日常食材
- **风险阈值**：钠 2000mg/天，脂肪/碳水/蛋白质按用户个人目标设定

---

## 开发说明

- 前端通过 Vite Proxy 转发 `/api` 请求到后端 `:8080`，无需单独配置跨域
- Go 后端使用 `goproxy.cn` 国内镜像代理（已在 go env 中配置）
- 移动端和 PC 端共用同一套后端 API
