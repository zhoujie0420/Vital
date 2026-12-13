# Vital Fitness 版本规划

## 当前进度（v1.2.0）

### ✅ 已完成

**基础设施与安全**
- ✅ 数据库设计（8 张表：`users`, `exercises`, `workouts`, `weight_records`, `mood_records`, `diet_records`, `diet_plans`, `foods`）
- ✅ Docker Compose 编排（MySQL 仅绑定 `127.0.0.1` + API + Web），敏感配置统一通过 `.env` / GitHub Secrets 注入（提供 `.env.example`）
- ✅ GitHub Actions 自动部署同时重建 `api` 与 `web` 镜像
- ✅ 后端配置管理（Viper + 环境变量覆盖 + 启动安全校验告警）
- ✅ 后端启动幂等预置系统数据（20 个标准训练动作 + 48 种常见健身食物）
- ✅ 日志系统（zap）、数据库连接重试、GORM AutoMigrate、CORS 中间件

**用户认证与设置**
- ✅ JWT 中间件（生成 / 解析 / 鉴权）
- ✅ 微信小程序一键登录（code2session → 自动注册 → 签发 token）+ 游客自由浏览体验
- ✅ 用户资料查看 / 更新接口（白名单字段过滤）
- ✅ 前端 token 持久化 + 401 状态同步 + 设置页版本变动日志、清理缓存与退出登录

**训练模块**
- ✅ Exercise 动作库查询 / 创建（6 大分类：胸/背/腿/肩/手臂/核心）
- ✅ Workout 完整 CRUD + 结构化逐组明细（`set_details` JSON）+ 自重动作支持（`weight >= 0`）
- ✅ 动作历史与 PR 接口（`GET /api/v1/workouts/history`：上次训练明细、最高重量、预估 1RM、累计次数）
- ✅ 前端：Hevy/Strong 风格组表格记录、自动带入上次训练数据、PR 摘要栏、组间休息计时器（60s/90s/120s）、备注、逐组明细展示、分页加载与骨架屏

**体重模块**
- ✅ WeightRecord 创建 / 列表 / 删除 + BMI 自动计算
- ✅ 前端：大号数字输入、BMI 实时计算、涨跌趋势标识、分页加载

**饮食记录与 AI 识别**
- ✅ DietRecord CRUD + Food 食物库查询（含 48 种系统预置食物）/ 自定义创建
- ✅ AI 食物拍照识别（DashScope `qwen-vl-plus`）：图片魔数与大小校验、Markdown/JSON 解析、置信度提示、按项勾选与克数微调批量添加
- ✅ 前端：份量选择弹窗、今日热量概览 + 三大营养素进度条、按餐次分区

**饮食规划模块**
- ✅ 5 套公共模板（均衡饮食、碳循环、碳水渐降、高蛋白增肌、低碳减脂）与自定义方案
- ✅ 完整前端页面：`diet/plan.vue`、`diet/plan-edit.vue`、首页 `index/index.vue` 饮食规划进度卡片
- ✅ 后端云端持久化（`diet_plans` 表 + CRUD + 原子激活/停用接口），前端登录后自动双向同步并迁移本地历史方案

**统计模块**
- ✅ 首页仪表盘 + 统计页接口（支持 week/month/year）
- ✅ 前端：深色活动环卡片、训练/热量柱状图、体重趋势条形图

**自动化测试**
- ✅ 前端 Vitest + fast-check 属性测试（饮食规划计算、Store、AI 食物识别营养与置信度计算）
- ✅ 后端 Go 单元测试（配置校验、JWT 鉴权中间件、训练组汇总与 1RM/PR、饮食规划校验、AI 识别图片/解析、种子数据完整性）

---

### 📋 后续可选迭代（v1.3+）

- ⏳ H5 端独立登录方式（如邮箱/手机号密码登录），或按需裁剪 H5 端
- ⏳ 训练计划模板（如推拉腿/三分化）与动作 PR 历史折线图
- ⏳ 目标体重设置与进度线、体重记录编辑接口
- ⏳ 饮水量快捷打卡与训练照片上传（对象存储）
- ⏳ 心情模块决定重新启用或彻底清理
- ⏳ Nginx HTTPS/SSL 自动化配置与 Swagger 文档补全
