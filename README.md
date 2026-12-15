# Vital Fitness - 身体状态记录系统

## 项目简介

Vital Fitness 是一个全栈健康管理微信小程序，帮助用户记录和追踪健身训练、饮食营养、体重变化。采用前后端分离架构，支持微信小程序和 H5 双端访问。

## 技术栈

### 前端
- **框架**: Vue 3 + uni-app 3.x（微信小程序 + H5）
- **状态管理**: Pinia
- **构建工具**: Vite 5
- **样式**: Apple HIG 语义设计系统（Light/Dark 自适应 + Liquid Glass 导航）
- **测试**: Vitest + fast-check（属性测试）

### 后端
- **语言**: Go 1.25
- **Web 框架**: Gin
- **数据库**: MySQL 8.0
- **ORM**: GORM（AutoMigrate 9 张表）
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
├── frontend/                   # 前端项目 (uni-app + Vue 3)
│   ├── src/
│   │   ├── pages/              # 页面
│   │   │   ├── auth/           # 登录、注册
│   │   │   ├── index/          # 首页仪表盘
│   │   │   ├── workout/        # 训练（列表、添加、详情）
│   │   │   ├── diet/           # 饮食（列表、添加、详情、规划）
│   │   │   ├── weight/         # 体重（列表、添加）
│   │   │   ├── statistics/     # 数据统计
│   │   │   └── user/           # 个人中心、资料、设置
│   │   ├── api/                # API 请求层
│   │   ├── store/              # Pinia 状态管理
│   │   ├── styles/             # SCSS 设计系统
│   │   ├── utils/              # 工具函数
│   │   └── static/             # 静态资源
│   ├── package.json
│   └── Dockerfile
├── backend/                    # 后端项目 (Go + Gin)
│   ├── cmd/main.go             # 入口
│   ├── internal/
│   │   ├── config/             # 配置管理
│   │   ├── router/             # 路由定义
│   │   ├── handler/            # 请求处理器（6 个）
│   │   ├── service/            # 业务逻辑层（6 个）
│   │   ├── dao/                # 数据访问层（5 个）
│   │   ├── model/              # 数据模型（6 个）
│   │   ├── middleware/         # JWT 认证、CORS
│   │   └── utils/              # 数据库连接、日志
│   ├── configs/config.yaml.example
│   ├── Makefile
│   └── Dockerfile
├── mysql/init/                 # 数据库初始化 SQL
├── docker-compose.yml
├── deploy.sh                   # 一键部署脚本
└── start.sh                    # 本地启动脚本
```

## 功能模块

### 用户认证
- 微信小程序一键登录（code2session → 自动注册）
- Web 端用户名/邮箱密码注册与登录
- 设置页绑定 Web 登录账号，打通小程序与 Web 双端数据同步
- JWT Token 认证 + 游客浏览体验
- 个人资料与目标体重管理

### 训练记录（实时会话模式）
- 实时训练计时器（暂停/继续）+ 推拉腿快捷分化模板 + 多动作同页记录
- 勾选完成组自动启动组间休息倒计时（-15s / +15s / 跳过）
- 训练完成自动生成战报（时长、总容量、新 PR 检测）并支持一键复制分享
- 动作库搜索与自定义动作（预置 20 个动作）、上次历史自动带入、按日期补录

### 饮食与饮水记录
- 四餐记录（早餐/午餐/晚餐/加餐）+ 按日期补录 + 「复制最近同餐」
- 食物库搜索（预置 48 种常见食物）+ 自定义食物 + AI 拍照识别
- 每日饮水打卡（`+250ml` / `+500ml` 与每日目标进度条）
- 饮食详情展示具体食物清单并联动当前饮食规划动态目标

### 饮食规划
- 5 个系统预设模板（均衡饮食、碳循环、碳水渐降、高蛋白增肌、低碳减脂）
- 基于体重自动计算每日营养目标
- 碳循环 / 碳水渐降等多种方案类型
- Pinia Store + localStorage 离线缓存 + 登录后云端持久化同步

### AI 食物识别
- 支持拍照或相册上传食物图片，调用 DashScope `qwen-vl-plus` 自动识别食物名称、份量与营养成分
- 低置信度项标记“结果仅供参考”，支持按项勾选与克数调整后批量写入饮食记录

### 体重与身体测量
- 大号数字输入 + BMI 自动计算 + 目标体重趋势参考线
- 支持体脂率、腰围、胸围、臂围、臀围、大腿围记录与最新快照对比
- 创建 / 列表 / 删除 + 分页加载 + 下拉刷新

### 数据统计
- 首页仪表盘（Apple Fitness 三环活动卡片 + 30 天连续训练打卡 Streak 热力点阵）
- 肌群有效容量与有效组分布（自动排除热身组）
- 单动作重量 / 预估 1RM / 单次容量长期进步折线图（30天/90天/1年/全部）
- 体重与身体围度趋势折线图（含目标参考虚线）、训练次数与热量摄入柱状图
- 支持周/月/年时间段切换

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

# 微信小程序开发
npm run dev:mp-weixin
# 用微信开发者工具导入 dist/dev/mp-weixin

# H5 开发
npm run dev:h5
```

### 后端开发

```bash
cd vital-fitness/backend

# 复制配置文件并修改
cp configs/config.yaml.example configs/config.yaml
# 编辑 config.yaml 填入数据库和微信配置

# 运行
make run

# 或直接
go run cmd/main.go
```

### Docker 一键部署

```bash
cd vital-fitness
cp .env.example .env
# 编辑 .env 填入 JWT_SECRET、WX_APP_ID、WX_APP_SECRET、DASHSCOPE_API_KEY 等真实配置
docker compose up -d --build
```

### 服务器部署

```bash
curl -sSL https://raw.githubusercontent.com/zhoujie0420/Vital/main/vital-fitness/deploy.sh | bash
```

## API 接口

### 认证（无需 Token）
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/auth/register | Web 端账号注册（返回 Token） |
| POST | /api/v1/auth/login | Web 端账号/邮箱密码登录 |
| POST | /api/v1/auth/wx-login | 微信登录 |
| POST | /api/v1/auth/logout | 登出 |

### 用户
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/users/profile | 获取个人资料（含 `target_weight`、`has_password`） |
| PUT | /api/v1/users/profile | 更新个人资料与目标体重 |
| POST | /api/v1/users/bind-account | 绑定/修改 Web 登录账号密码（打通小程序与 Web） |

### 训练
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/exercises/ | 获取动作库（系统预置 20 个动作） |
| POST | /api/v1/exercises/ | 创建自定义动作 |
| POST | /api/v1/workouts/ | 创建单动作训练记录（支持 `set_details` 与自重 0kg） |
| POST | /api/v1/workouts/session | 批量保存实时训练会话并生成时长/容量/PR 战报 |
| GET | /api/v1/workouts/ | 获取训练列表（category/page/page_size） |
| GET | /api/v1/workouts/history | 获取某动作最近记录与 PR（`exercise_id`） |
| GET | /api/v1/workouts/:id | 获取训练详情 |
| PUT | /api/v1/workouts/:id | 更新训练记录 |
| DELETE | /api/v1/workouts/:id | 删除训练记录 |

### 饮水打卡
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/water/today | 获取指定日期饮水汇总与明细（可选 `date=YYYY-MM-DD`） |
| POST | /api/v1/water/ | 新增饮水打卡（`amount_ml`） |
| DELETE | /api/v1/water/:id | 删除饮水记录 |

### 饮食与规划
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/foods/ | 搜索食物库（keyword/category，预置 48 种常见食物） |
| POST | /api/v1/foods/ | 创建自定义食物 |
| POST | /api/v1/foods/recognize | AI 拍照识别食物营养 |
| POST | /api/v1/diets/ | 创建饮食记录 |
| GET | /api/v1/diets/ | 获取饮食列表 |
| PUT | /api/v1/diets/:id | 更新饮食记录 |
| DELETE | /api/v1/diets/:id | 删除饮食记录 |
| GET | /api/v1/diet-plans/ | 获取云端饮食规划列表 |
| POST | /api/v1/diet-plans/ | 创建/同步饮食规划 |
| PUT | /api/v1/diet-plans/:id | 更新饮食规划 |
| DELETE | /api/v1/diet-plans/:id | 删除饮食规划 |
| POST | /api/v1/diet-plans/:id/activate | 启用指定饮食规划 |
| POST | /api/v1/diet-plans/:id/deactivate | 停用指定饮食规划 |

### 体重
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/weights/ | 创建体重记录 |
| GET | /api/v1/weights/ | 获取体重列表 |
| DELETE | /api/v1/weights/:id | 删除体重记录 |

### 统计
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/dashboard | 首页仪表盘数据（含 30 天 Streak 与活跃点阵） |
| GET | /api/v1/stats?period=week | 统计数据（含肌群容量、目标体重与围度趋势，week/month/year） |
| GET | /api/v1/stats/exercise-progress?exercise_id=1&period=quarter | 单动作重量与预估 1RM 进步曲线 |

## 设计系统

基于 Apple Human Interface Guidelines 的语义设计系统（`src/App.vue` + `src/styles/variables.scss`）：

- **语义色令牌**: 自动跟随 Light / Dark Mode，保证 WCAG ≥ 4.5:1 对比度
- **品牌色**: Apple System Blue (`--accent-fill` / `--accent-text`) + Apple Health 活动环色系
- **导航架构**: 移动端悬浮 Liquid Glass TabBar + 桌面宽屏（≥900px）macOS 风格左侧边栏
- **字体**: SF Pro + PingFang SC，数字统一启用 `tabular-nums` 等宽对齐
- **图标体系**: 统一线宽矢量图标组件 `AppleIcon.vue`（同时兼容 H5 与微信小程序）

## 许可证

MIT License
