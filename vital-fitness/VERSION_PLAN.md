# Vital Fitness 版本规划

## 当前进度（v2.9.0）

### ✅ 已完成

**基础设施、安全与 CI/CD**
- ✅ 数据库设计（10 张表：`users`, `exercises`, `workouts`, `workout_templates`, `weight_records`, `diet_records`, `diet_plans`, `meal_combos`, `foods`, `water_records`；已清理闲置 `mood_records` 模块）
- ✅ 轻量级内存限流中间件（Auth 按 IP 防撞库限流、AI 识别/教练点评按用户频控）+ 前端 401 并发弹窗防重锁
- ✅ Swagger 2.0 接口文档同步（`backend/docs/swagger.json` + `/swagger/index.html`）及与 Gin 路由一致性自动化单测
- ✅ Docker Compose 编排（MySQL 仅绑定 `127.0.0.1` + API + Web），敏感配置统一通过 `.env` / GitHub Secrets 注入（提供 `.env.example`）
- ✅ GitHub Actions 自动测试、服务器增量构建部署 + GHCR 镜像归档
- ✅ 宿主机 Nginx + Let's Encrypt HTTPS 自动续期（`https://api.bodysynclab.fun/`）
- ✅ 微信小程序 CI 一键构建上传（`miniprogram-ci`）
- ✅ 后端配置管理（Viper + 环境变量覆盖 + 启动安全校验告警）、zap 日志、GORM AutoMigrate、幂等预置 56 个标准训练动作 + 48 种常见健身食物

**Apple HIG 视觉与跨端架构（v2.0.0）**
- ✅ Apple 语义色系统（浅色 / 深色模式自动跟随 + WCAG ≥ 4.5:1 对比度校验）
- ✅ Web 端双层材质导航：移动端悬浮 Liquid Glass 底部栏，桌面宽屏（≥900px）自适应 macOS 风格左侧边栏
- ✅ 统一几何线宽矢量图标（`AppleIcon.vue`，兼容 H5 与微信小程序）+ SVG 三环健身进度组件（`ActivityRings.vue`）

**用户认证与双端互通**
- ✅ JWT 中间件（生成 / 解析 / 鉴权）
- ✅ 微信小程序一键登录（code2session → 自动注册）+ Web 端用户名/邮箱密码注册与登录 + 游客自由浏览体验
- ✅ 设置页支持「绑定 Web 登录账号」（`POST /api/v1/users/bind-account`），小程序登录页支持「已有 Web 账号？绑定登录」（`POST /api/v1/auth/wx-bind-login`），实现双端双向互通
- ✅ 用户资料与个性化目标（白名单字段：`target_weight`、`weekly_workout_goal`、`daily_water_goal`）及隐私合规能力（`GET /api/v1/users/export` 一键导出 JSON、`DELETE /api/v1/users/account` 永久注销账号、隐私保护指引弹窗）

**实时训练会话与训记完全体（v2.1.0 - v2.7.0）**
- ✅ Exercise 动作库查询 / 搜索 / 私有自定义创建与删除（`DELETE /api/v1/exercises/:id`；7 大分类预置 56 个标准铁馆动作 + 多租户私有隔离），支持多选批量添加与「最近练过」快捷栏
- ✅ 铁馆弱网离线同步队列（v2.9.0）：断网或 5xx 失败时自动安全暂存本地，恢复联网后在首页与训练页自动/一键补传
- ✅ 全局训练偏好设置（v2.9.0）：支持持久化默认单位（`kg/lbs`）、默认组间休息时长（60–180s）、自动开启休息计时与震动提醒开关
- ✅ 实时训练会话模式（`POST /api/v1/workouts/session`）：全程计时器（暂停/继续）、推拉腿快捷分化模板、多动作同页记录、历史上次数据自动带入、勾选完成自动启动组间休息倒计时（-15s/+15s/跳过）
- ✅ 训记风专属记录体验（v2.7.0）：底部防出汗「训练专用键盘」（替代系统键盘，含 ±2.5/±5/同上组/下一格/完成✓）、单动作独立备忘与「上次备忘置顶」、超级组（A/B/C）编组与交替跳组、可选 RPE（6–10）记录、内置「杠铃片配重计算器 + 1RM 百分比速查」、完成前未勾选组智能弹窗与原模板一键回写同步
- ✅ 训练主页控制台（v2.2.0 - v2.8.0）：周/月训练打卡日历、6 大肌群恢复状态条、每周训练排程（周一至周日绑定模板/休息日，同步驱动首页「今日排程」一键开练卡片）、进行中训练草稿防丢恢复条、云端自定义训练模板（`GET/POST/PUT/DELETE /api/v1/workout-templates`）与历史日志卡片；训练中点击动作名直达半屏「动作历史档案抽屉」
- ✅ 训记风进阶表格（v2.2.0）：「上次」对照列一键复用、组类型标签（正式组/W热身/D递减/F力竭，热身组不计入有效容量）、单手快捷微调、kg/lbs 切换、单动作独立休息计时、动作调序与替换
- ✅ 训练结束自动生成训练战报（总时长、总容量、动作与组数、自动检测打破历史 PR），支持一键复制与跨端 Canvas 高清战报海报导出（完成弹窗与详情页均可保存）
- ✅ 支持按日期补录训练、单次训练逐组明细与自重/计时有氧动作（`有氧` 分类与秒数微调）、实时单组破 PR 高亮徽章、休息结束长震动提醒、PR 摘要栏（最高重量/预估 1RM）

**饮食记录、饮水打卡与 AI 识别**
- ✅ DietRecord CRUD + 按日期补录 + 单餐逐项克数编辑与删食 + 「复制最近同餐」+「最近常吃」一键复购 + 云端多端同步「常用套餐（Meal Combo）」（`GET/POST/DELETE /api/v1/meal-combos`）+ 自定义食物删除（`DELETE /api/v1/foods/:id`）
- ✅ 每日饮水打卡（`water_records` 表与 `GET/POST/DELETE /api/v1/water/*` + `+250ml/+500ml` 快捷按钮）
- ✅ AI 食物拍照识别（DashScope `qwen-vl-plus`）：图片魔数与大小校验、Markdown/JSON 解析、置信度提示、按项勾选与克数微调批量添加
- ✅ 饮食规划：5 套公共模板（均衡/碳循环/碳水渐降/高蛋白增肌/低碳减脂）+ 自定义方案 + 云端持久化与多端同步

**体重管理与身体围度追踪（v2.4.0）**
- ✅ WeightRecord 完整 CRUD（创建 / 列表 / 编辑 `PUT /api/v1/weights/:id` / 删除）+ 按日期补录，扩展支持体脂率、腰围、胸围、臂围、臀围、大腿围与备注及服务端范围校验
- ✅ 自动结合个人资料身高计算 BMI 并同步最新体重至 `users.weight`
- ✅ 目标体重设置、差距进度卡片、带目标参考虚线的体重趋势折线图，以及最新身体围度快照与统计页多维度趋势图

**统计与自动化测试（v2.3.0）**
- ✅ 首页仪表盘 + 每周训练目标进度圆环 + 30 天连续训练打卡（Streak）与近 30 天活跃热力点阵（`GET /api/v1/dashboard`）
- ✅ 数据统计升级：每周健身复盘卡片 + 跨端 Canvas 周报海报（`GET /api/v1/stats/weekly-report`）+ AI / 智能每周教练点评（`POST /api/v1/stats/weekly-coach`）、个人最佳 PR 荣誉墙与三大项 1RM 总和/体重倍率、单动作预估 1RM / 最高重量 / 单次容量长期进步折线图（`GET /api/v1/stats/exercise-progress`）、肌群有效容量与有效组分布（自动排除热身组）、平滑体重趋势折线图与热量统计
- ✅ 「我的」主页与健身工具箱（v2.9.0）：个人训练概览数据条、Mifflin-St Jeor TDEE 热量与三大营养素科学计算器（一键设为云端饮食方案）与杠铃片配重 / 1RM 速查工具
- ✅ 前端 Vitest + fast-check 测试（饮食规划计算、Store、AI 食物识别、实时训练会话工具函数、统计图表 SVG 生成与热力工具）
- ✅ 后端 Go 单元测试（配置校验、JWT 中间件、训练组汇总/1RM/PR 检测/容量计算、连续打卡 Streak/肌群容量/动作进步曲线、体重 BMI、饮水日期归一化、饮食规划校验、AI 识别、种子数据完整性）

---

### 📋 后续可选迭代（v2.10+）

- ⏳ 按需探索新方向（如微信小程序订阅消息训练提醒、AI 训练计划周度自动生成、训练组历史详情批量编辑）
