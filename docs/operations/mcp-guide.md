# Vital Fitness 个人 MCP Server 接入指南

Vital Fitness 现已原生开放标准 **Streamable HTTP MCP** 接口（JSON-RPC 2.0），你可以将自己的训练记录、118+ 动作库、体测数据与饮食规划安全接入 **Claude Desktop、Cursor、Windsurf、Antigravity** 等支持远程 MCP 的 AI 客户端，让 AI 读取你的真实历史数据，直接帮你搭建训练模板、排好每周分化与碳循环饮食方案——写完后打开微信小程序即可一键开练。

---

## 一、获取个人访问令牌（PAT）

1. 打开 Vital Fitness 微信小程序或 Web 端，登录账号。
2. 进入 **我的 → 训练偏好与系统设置 → 开发者 MCP 接入**。
3. 输入备注名（例如 `Cursor` 或 `Claude`），点击 **生成令牌**。
4. 立即点击 **复制 MCP 配置 JSON**（原始 `vf_live_...` 令牌仅展示一次，服务端仅保存 SHA-256 哈希；随时可在设置页一键吊销）。

---

## 二、客户端配置示例

- **MCP 远程端点（推荐，已通过线上 HTTPS 网关开放）：** `https://api.bodysynclab.fun/api/mcp`
- **鉴权方式：** `Authorization: Bearer vf_live_<你的令牌>`

```json
{
  "mcpServers": {
    "vital-fitness": {
      "url": "https://api.bodysynclab.fun/api/mcp",
      "headers": {
        "Authorization": "Bearer vf_live_请替换为你的令牌"
      }
    }
  }
}
```

> 若你的客户端仅支持 stdio MCP，可通过 `npx -y mcp-remote https://api.bodysynclab.fun/api/mcp --header "Authorization: Bearer vf_live_..."` 桥接。

---

## 三、已开放的 18 项 MCP 工具

### 只读洞察（8 项）
| 工具名 | 用途 |
|---|---|
| `get_profile_and_goals` | 读取身高、体重、目标体重、每周训练目标、饮水目标与当前每周排程 |
| `get_fitness_summary` | 获取近期训练场次、连续打卡、今日热量、当前生效饮食规划、近期体重与最近 25 条训练明细 |
| `get_weekly_report` | 读取本周结构化复盘（训练场次与周目标、总容量环比、主练肌群、日均热量、饮食/饮水打卡天数、体重变化） |
| `list_exercises` | 按肌群分类或关键词检索 118+ 动作库（含用户自定义动作），返回真实 `exercise_id` |
| `search_foods` | 检索 134+ 中式/健身食物库（含自定义食物），获取精准每 100g 热量与蛋碳脂用于 `log_diet` |
| `list_workout_templates` | 查看当前已有的自定义云端训练模板 |
| `list_diet_plans` | 查看已有饮食规划列表及当前启用的方案 |
| `get_diet_records` | 读取近期或指定日期（`YYYY-MM-DD`）的逐餐饮食明细与三大营养素 |

### 搭建计划与日常记录（10 项）
| 工具名 | 用途 |
|---|---|
| `create_workout_template` | 使用真实 `exercise_id` 创建自定义训练模板（含默认组数、组间休息），立即同步到小程序「训练计划」页 |
| `update_workout_template` | 更新已有自定义训练模板的名称、说明与动作编排 |
| `delete_workout_template` | 删除指定 `template_id` 的自定义训练模板 |
| `set_weekly_schedule` | 配置周一至周日（`"1"`..`"7"`）的每周训练排程与每周目标场次，立即同步到「首页」与「训练」页 |
| `create_diet_plan` | 创建均衡 / 碳循环 / 碳水渐降饮食规划，并可选 `activate: true` 立即启用 |
| `create_meal_combo` | 创建云端常用餐组合（含食物明细与碳蛋脂），方便在小程序饮食页一键记一餐 |
| `log_workout` | 直接在对话中记录一场完整训练（支持多动作与逐组重量/次数明细） |
| `log_diet` | 直接在对话中记录早/午/晚/加餐的热量、三大营养素与食物明细 |
| `log_water` | 直接在对话中记录今日或指定日期饮水量（ml） |
| `log_weight` | 直接在对话中记录体重、体脂率或腰围 |

---

## 四、推荐直接复制给 AI 的 3 句实战指令

1. **定制分化训练计划：**
   > “先读一下我的 Vital Fitness 档案和最近训练摘要，再查一下动作库，帮我建一套适合我目前水平的「推拉腿」3 个自定义训练模板，然后排进我周一、周三、周五的每周排程里，其他几天设为休息日。”
2. **定制减脂碳循环 + 三餐套餐：**
   > “根据我最近记录的体重和训练排程，帮我在 Vital Fitness 里创建并启用一套碳循环饮食方案（训练日高碳、休息日低碳），再帮我建 2 套高蛋白工作日午餐/晚餐常用套餐。”
3. **每日随口打卡（体重 + 饮食 + 训练 + 饮水）：**
   > “帮我记一下今天晨起体重 72.4 kg、早餐吃了 2 个水煮蛋和 1 杯美式咖啡、刚喝了 500ml 水，另外把今天平板卧推 80kg 4×8 记进训练记录。”
