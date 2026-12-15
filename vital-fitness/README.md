# Vital Fitness - 身体状态记录系统

## 项目简介

Vital Fitness 是一个全栈健康管理微信小程序，帮助用户记录和追踪健身训练、饮食营养、体重变化。采用前后端分离架构，支持微信小程序和 H5 双端访问。

## 技术栈

### 前端
- **框架**: Vue 3 + uni-app 3.x（微信小程序 + H5）
- **状态管理**: Pinia
- **构建工具**: Vite 5
- **样式**: SCSS 设计系统（翡翠绿主色调，健康感视觉风格）
- **包管理**: npm

### 后端
- **语言**: Go 1.25
- **Web 框架**: Gin
- **数据库**: MySQL 8.0
- **ORM**: GORM
- **认证**: JWT（golang-jwt/v5）
- **配置**: Viper（YAML + 环境变量）
- **日志**: zap
- **API 文档**: Swagger

### 部署
- **容器化**: Docker + Docker Compose
- **反向代理**: Nginx
- **域名**: api.bodysynclab.fun

## 项目结构

```
vital-fitness/
├── frontend/                   # 前端项目 (uni-app)
│   ├── src/
│   │   ├── pages/              # 页面（17个）
│   │   │   ├── auth/           # 登录、注册
│   │   │   ├── index/          # 首页仪表盘
│   │   │   ├── workout/        # 训练（列表、添加、详情）
│   │   │   ├── diet/           # 饮食（列表、添加、详情）
│   │   │   ├── weight/         # 体重与围度（列表、添加）
│   │   │   ├── statistics/     # 数据统计
│   │   │   └── user/           # 个人中心、资料、设置
│   │   ├── api/                # API 请求层（6 个模块）
│   │   ├── store/              # Pinia 状态管理
│   │   ├── styles/             # 设计系统（SCSS 变量 + Mixins）
│   │   ├── utils/              # 工具函数（请求封装、日期格式化）
│   │   └── static/             # 静态资源（tabbar 图标）
│   ├── package.json
│   ├── Dockerfile
│   └── nginx.conf
├── backend/                    # 后端项目 (Go + Gin)
│   ├── cmd/main.go             # 入口（AutoMigrate 7 张表）
│   ├── internal/
│   │   ├── config/             # 配置管理（Viper）
│   │   ├── router/             # 路由定义
│   │   ├── handler/            # 请求处理器（6 个）
│   │   ├── service/            # 业务逻辑层（6 个）
│   │   ├── dao/                # 数据访问层（5 个）
│   │   ├── model/              # 数据模型（6 个 + 请求/响应结构体）
│   │   ├── middleware/         # JWT 认证、CORS
│   │   └── utils/              # 数据库连接、日志
│   ├── configs/config.yaml
│   ├── go.mod / go.sum
│   └── Dockerfile
├── docker-compose.yml          # MySQL + API + Web
└── deploy.sh
```

## 功能模块

### 用户认证
- 微信小程序一键登录（code2session → 自动注册）+ 已有 Web 账号反向绑定登录
- JWT Token 认证（Bearer 方式）
- 个人资料与个性化目标（昵称、性别、身高、体重、目标体重、每周训练目标、每日饮水目标）
- 隐私合规：一键导出个人数据（JSON）、隐私保护指引与永久注销账号

### 训练记录
- 动作库管理（7 大分类：胸/背/腿/肩/手臂/核心/有氧，预置 56 个标准铁馆动作，支持多选批量添加与「最近练过」）
- 训练日历、6 大肌群恢复状态条、训练模板与按上次训练数据快速开练
- 底部专属「训练数字键盘」（±2.5/±5/同上组/下一格/完成✓）、内置杠铃片配重计算器与 1RM 百分比速查
- 支持超级组（A/B/C）串联、单动作独立备忘（下次自动置顶）、可选 RPE（6–10）强度记录与训练中动作历史档案抽屉
- 组表格显示上次训练数据与实时 PR 高亮；热身组不计入有效训练容量；完成前智能处理未勾选组并支持一键同步更新原模板
- Canvas 训练战报海报生成与分享
- 按日期分组展示、按分类筛选、逐组编辑（含 RPE/组类型）与再练一次

### 饮食记录
- 四餐记录（早餐/午餐/晚餐/加餐）
- 食物库搜索（关键词 + 分类）+ 自定义食物
- 份量选择（快捷克数 + 自定义输入 + 实时营养计算）
- 今日热量概览 + 三大营养素进度条
- 按餐次分区展示（薄荷健康风格）

### 体重与身体测量
- 大号数字输入 + 快捷选择 + 按日期补录
- BMI 自动计算（带状态标签：偏瘦/正常/超重/肥胖）
- 可选体脂率、腰围、胸围、臂围、臀围、大腿围与备注记录，支持一键复用上次围度
- 目标体重设置、带目标参考线的体重趋势折线图与最新身体围度快照

### 数据统计
- 首页仪表盘（Apple Fitness 三环活动卡片 + 30 天连续训练打卡 Streak 热力点阵）
- 肌群有效容量与有效组分布（自动排除热身组，周/月/年切换）
- 单动作重量 / 预估 1RM / 单次容量长期进步折线图（支持 30天/90天/1年/全部）
- 训练次数柱状图（周/月/年切换）
- 体重趋势折线图（含目标体重参考虚线、最新体重与周期涨跌）
- 身体围度与体脂率多指标趋势折线图
- 热量摄入柱状图 + 日均热量

### 饮食规划（开发中）
- 5 个系统预设模板：均衡饮食、碳循环、碳水渐降、高蛋白增肌、低碳减脂
- 三种方案类型：固定比例（fixed）、碳循环（carb_cycle）、碳水渐降（carb_taper）
- 基于体重自动计算每日营养目标（热量、蛋白质、碳水、脂肪）
- 碳循环：按星期区分高碳日（训练日）和低碳日（休息日）
- 碳水渐降：按周递减碳水摄入，最低 50g 保底
- 自定义模板创建和管理
- 首页饮食进度模块（剩余热量、营养素进度条、快捷记录）
- 数据通过 localStorage 持久化，后续迁移后端 API

## 快速开始

### 环境要求
- Node.js 18+
- Go 1.25+
- MySQL 8.0+
- Docker 20.0+（可选）

### 前端开发

```bash
cd vital-fitness/frontend
npm install

# 微信小程序开发（用微信开发者工具导入 dist/dev/mp-weixin）
npm run dev:mp-weixin

# H5 开发
npm run dev:h5
```

### 后端开发

```bash
cd vital-fitness/backend
# 修改 configs/config.yaml 中的数据库配置
go run cmd/main.go
```

### Docker 部署

```bash
cd vital-fitness
docker-compose up -d
```

## API 接口

### 认证（无需 Token）
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/auth/register | Web 注册 |
| POST | /api/v1/auth/login | Web 登录 |
| POST | /api/v1/auth/wx-login | 微信一键登录 |
| POST | /api/v1/auth/wx-bind-login | 微信反向绑定已有 Web 账号并登录 |
| POST | /api/v1/auth/logout | 登出 |

### 用户
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/users/profile | 获取个人资料 |
| PUT | /api/v1/users/profile | 更新个人资料与每周训练/每日饮水目标 |
| POST | /api/v1/users/bind-account | 微信用户绑定 Web 账号 |
| GET | /api/v1/users/export | 导出当前用户全部个人数据（JSON） |
| DELETE | /api/v1/users/account | 永久注销账号并清除全部云端数据 |

### 训练
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/exercises/ | 获取动作库 |
| POST | /api/v1/exercises/ | 创建动作 |
| POST | /api/v1/workouts/ | 创建训练记录 |
| GET | /api/v1/workouts/ | 获取训练列表（支持 category/page/page_size） |
| GET | /api/v1/workouts/:id | 获取训练详情 |
| PUT | /api/v1/workouts/:id | 更新训练记录 |
| DELETE | /api/v1/workouts/:id | 删除训练记录 |
| GET | /api/v1/workout-templates/ | 获取当前用户的训练模板 |
| POST | /api/v1/workout-templates/ | 创建训练模板 |
| PUT | /api/v1/workout-templates/:id | 更新训练模板 |
| DELETE | /api/v1/workout-templates/:id | 删除训练模板 |

### 饮食
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/foods/ | 搜索食物库（keyword/category） |
| POST | /api/v1/foods/ | 创建自定义食物 |
| DELETE | /api/v1/foods/:id | 删除自定义食物 |
| POST | /api/v1/diets/ | 创建饮食记录 |
| GET | /api/v1/diets/ | 获取饮食列表 |
| PUT | /api/v1/diets/:id | 更新饮食记录 |
| DELETE | /api/v1/diets/:id | 删除饮食记录 |

### 体重
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/weights/ | 创建体重记录 |
| GET | /api/v1/weights/ | 获取体重列表 |
| PUT | /api/v1/weights/:id | 更新体重与身体围度记录 |
| DELETE | /api/v1/weights/:id | 删除体重记录 |

### 云端饮食常用套餐
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/meal-combos/ | 获取当前用户的云端常用套餐 |
| POST | /api/v1/meal-combos/ | 保存常用套餐 |
| DELETE | /api/v1/meal-combos/:id | 删除常用套餐 |

### 统计
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/dashboard | 首页仪表盘数据（含 30 天 Streak 与活跃点阵） |
| GET | /api/v1/stats?period=week | 统计图表数据（含肌群容量分布与已练动作，week/month/year） |
| GET | /api/v1/stats/exercise-progress?exercise_id=1&period=quarter | 单动作重量与预估 1RM 进步曲线（month/quarter/year/all） |
| GET | /api/v1/stats/weekly-report | 每周健身复盘报告（本周 vs 上周） |
| POST | /api/v1/stats/weekly-coach | AI / 智能每周健身复盘教练点评 |

## 设计系统

项目使用统一的 SCSS 设计系统（`src/styles/variables.scss`）：

- **主色**: 翡翠绿 `#10B981`（健康、活力）
- **强调色**: 暖橙 `#F97316`（能量、动力）
- **背景**: 暖白 `#FAFAF9`
- **字体**: SF Pro + PingFang SC
- **动画**: fadeInUp 交错入场、骨架屏 shimmer、弹性缓动 `cubic-bezier(0.16, 1, 0.3, 1)`
- **组件 Mixins**: card、primary-button、segment-control、input-field、empty-state、skeleton-shimmer 等

## 许可证

MIT License
