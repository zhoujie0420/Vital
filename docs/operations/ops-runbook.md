# Vital Fitness 线上运维、小程序发版与数据运营手册

> 面向冷启动与日常维护阶段的标准操作程序（SOP），覆盖 **服务发布与巡检**、**微信小程序审核发版** 与 **MySQL 运营数据看板**。

---

## 一、生产架构与自动部署速查

- **线上域名：** `https://api.bodysynclab.fun`（宿主机 Nginx 反向代理 HTTPS → 本机容器端口）
- **本机端口绑定（见 `docker-compose.yml` 与 CI 配置）：**
  - API 服务：`127.0.0.1:8080`（健康检查 `GET /health`）
  - Web 前端：`127.0.0.1:8088`
  - MySQL 8.0：仅监听 `127.0.0.1`，不对外暴露
- **自动部署链路（`.github/workflows/deploy.yml`）：**
  - 推送到 `main` 分支 → 自动跑 `go vet` + `go test` + 前端 `npm test` → 测试通过后 SSH 登录服务器增量构建部署 `api` 与 `web`（约 30–60s），并行归档镜像到 GHCR。
- **服务器目录：** `/opt/vital-fitness/vital-fitness`

### 每日/发版后 1 分钟健康巡检命令

```bash
# 在线上服务器执行
cd /opt/vital-fitness/vital-fitness
docker compose ps
curl -sf http://127.0.0.1:8080/health && echo ""
curl -sfI http://127.0.0.1:8088 | head -n 5
docker compose logs --tail=50 api
```

---

## 二、微信小程序构建与发版 Checklist（CLI 流程）

项目已接入 `miniprogram-ci`（`vital-fitness/frontend/scripts/upload-mp.mjs`，AppID `wxcfe982f21211f9c6`）。

### 发版前必检项
1. 更新 `vital-fitness/frontend/src/utils/changelog.js` 中的 `CURRENT_VERSION` 与 `CHANGELOG` 首条记录。
2. 同步核对 `vital-fitness/frontend/src/manifest.json` 的 `versionName`。
3. **微信合规红线检查：**
   - 确认小程序界面、按钮、弹窗、Changelog 与提审备注中**不包含**易触发算法/深度合成审核的“AI 识别 / 大模型”等表述。
   - 确认未登录游客可正常浏览核心页面（避免被拒审“强制登录”）。
   - 确认所有接口域名均指向已备案 HTTPS 域名 `https://api.bodysynclab.fun`。
4. 本地跑通测试与编译：

```bash
cd vital-fitness/frontend
npm test
npm run build:mp-weixin
MP_DESC="v2.0.x 体验优化与细节改进" npm run upload:mp-weixin
```

5. 登录微信公众平台（`mp.weixin.qq.com`）：
   - 「管理 → 版本管理」将刚上传的版本设为 **体验版**，真机扫码走完 4 条核心路径（游客浏览 → 微信一键登录 → 记 1 组训练 → 记 1 餐饮食 → 记 1 次体重）。
   - 确认无白屏/报错后提交审核；审核通过后点击「发布」并在种子用户群同步更新说明。

---

## 三、冷启动数据运营 SQL 看板（直接可查 MySQL）

以下查询均严格基于当前后端 GORM 真实表结构（`users`、`workouts`、`diet_records`、`diet_plans`、`weight_records`、`exercises`、`foods`），所有表均使用软删除 `deleted_at IS NULL`。

> 在服务器进入 MySQL：
> ```bash
> cd /opt/vital-fitness/vital-fitness
> docker compose exec mysql mysql -u root -p
> ```

### 1. 每日新增注册用户（近 14 天）
```sql
SELECT
  DATE(created_at) AS reg_date,
  COUNT(*) AS new_users,
  SUM(CASE WHEN open_id IS NOT NULL AND open_id <> '' THEN 1 ELSE 0 END) AS wx_users,
  SUM(CASE WHEN open_id IS NULL OR open_id = '' THEN 1 ELSE 0 END) AS web_users
FROM users
WHERE deleted_at IS NULL
  AND created_at >= DATE_SUB(CURDATE(), INTERVAL 14 DAY)
GROUP BY DATE(created_at)
ORDER BY reg_date DESC;
```

### 2. 日活写数据用户（DAU - 按真实记录行为口径，近 14 天）
```sql
WITH daily_actions AS (
  SELECT user_id, DATE(created_at) AS act_date FROM workouts WHERE deleted_at IS NULL
  UNION ALL
  SELECT user_id, DATE(created_at) AS act_date FROM diet_records WHERE deleted_at IS NULL
  UNION ALL
  SELECT user_id, DATE(created_at) AS act_date FROM weight_records WHERE deleted_at IS NULL
  UNION ALL
  SELECT user_id, DATE(created_at) AS act_date FROM diet_plans WHERE deleted_at IS NULL
)
SELECT
  act_date,
  COUNT(DISTINCT user_id) AS active_recording_users,
  COUNT(*) AS total_write_actions
FROM daily_actions
WHERE act_date >= DATE_SUB(CURDATE(), INTERVAL 14 DAY)
GROUP BY act_date
ORDER BY act_date DESC;
```

### 3. 48 小时首日激活率（按注册周队列，仅看已满 48h 的成熟队列）
```sql
WITH first_action AS (
  SELECT user_id, MIN(created_at) AS first_act_at
  FROM (
    SELECT user_id, created_at FROM workouts WHERE deleted_at IS NULL
    UNION ALL
    SELECT user_id, created_at FROM diet_records WHERE deleted_at IS NULL
    UNION ALL
    SELECT user_id, created_at FROM weight_records WHERE deleted_at IS NULL
    UNION ALL
    SELECT user_id, created_at FROM diet_plans WHERE deleted_at IS NULL
  ) t
  GROUP BY user_id
)
SELECT
  YEARWEEK(u.created_at, 1) AS cohort_week,
  COUNT(*) AS signups,
  SUM(CASE WHEN fa.first_act_at IS NOT NULL
            AND fa.first_act_at <= DATE_ADD(u.created_at, INTERVAL 48 HOUR)
           THEN 1 ELSE 0 END) AS activated_48h,
  ROUND(
    100.0 * SUM(CASE WHEN fa.first_act_at IS NOT NULL
                      AND fa.first_act_at <= DATE_ADD(u.created_at, INTERVAL 48 HOUR)
                     THEN 1 ELSE 0 END) / COUNT(*),
    1
  ) AS activation_rate_pct
FROM users u
LEFT JOIN first_action fa ON fa.user_id = u.id
WHERE u.deleted_at IS NULL
  AND u.created_at <= DATE_SUB(NOW(), INTERVAL 48 HOUR)
GROUP BY YEARWEEK(u.created_at, 1)
ORDER BY cohort_week DESC;
```

### 4. 功能模块渗透率（看用户最常用训练、饮食还是体重）
```sql
SELECT
  (SELECT COUNT(*) FROM users WHERE deleted_at IS NULL) AS total_users,
  (SELECT COUNT(DISTINCT user_id) FROM workouts WHERE deleted_at IS NULL) AS workout_users,
  (SELECT COUNT(DISTINCT user_id) FROM diet_records WHERE deleted_at IS NULL) AS diet_users,
  (SELECT COUNT(DISTINCT user_id) FROM diet_plans WHERE deleted_at IS NULL AND is_active = 1) AS active_plan_users,
  (SELECT COUNT(DISTINCT user_id) FROM weight_records WHERE deleted_at IS NULL) AS weight_users;
```

### 5. 用户最常自定义的食物 & 动作（直接指导预置库扩充与选题）
```sql
-- Top 20 用户自定义食物（高频项应直接升级为系统预置）
SELECT name, category, COUNT(*) AS custom_cnt
FROM foods
WHERE deleted_at IS NULL AND is_custom = 1
GROUP BY name, category
ORDER BY custom_cnt DESC
LIMIT 20;

-- Top 15 最常练的动作（指导小红书干货选题与模板设计）
SELECT e.name, e.category, COUNT(w.id) AS workout_logs
FROM workouts w
JOIN exercises e ON e.id = w.exercise_id
WHERE w.deleted_at IS NULL
GROUP BY e.id, e.name, e.category
ORDER BY workout_logs DESC
LIMIT 15;
```

---

## 四、每周运营复盘例会清单（每周日晚 20 分钟）

1. **看数据：** 跑一遍上面 5 条 SQL，加上微信小程序后台（WeData）的「访问人数 / 访问来源（搜一搜、转发、扫码）/ 留存趋势」，填进周报。
2. **看内容：** 盘点本周发出的小红书/即刻/视频号帖子，记下 Top 2（高收藏/高评论）和 Bottom 2，提炼下周标题与选题调整。
3. **看反馈：** 从微信群和评论区整理 Top 3 痛点或高频缺失食物/动作，决定下周是否发一个小版本补齐。
4. **更新沉淀：** 若验证出稳定规律或定位微调，及时更新 `.agents/product-marketing.md` 的 `Learnings` 与 `Changelog`。
