/**
 * 版本变更日志
 * Changelog data
 *
 * 新增版本时请在数组首位添加记录，保持时间倒序。
 * type 取值：feature(新增) / improvement(优化) / fix(修复) / security(安全)
 */

export const CURRENT_VERSION = '2.12.0'

export const CHANGELOG = [
  {
    version: '2.12.0',
    date: '2026-12-16',
    title: '全分化训练体系与主页自定义模板编辑器',
    changes: [
      { type: 'feature', text: '内置训练模板全面扩充至 16 套：覆盖新手全身（A/B）、上下肢二分化、推拉腿三分化、经典四分化与健美五分化（胸/背/腿/肩/手臂），训练主页与开练页均支持按分化筛选' },
      { type: 'feature', text: '「每周训练排程」新增「一键套用分化」功能，可一键写入整周全身/二/三/四/五分化计划，套用后仍可随时微调任意单日' },
      { type: 'feature', text: '训练主页新增「+ 新建模板」入口与可视化模板编辑器：支持直接从 118+ 动作库自由多选加动作、配置每个动作默认组数/组间休息与排序，并支持将任意内置分化一键「复制微调」为专属云端模板' }
    ]
  },
  {
    version: '2.11.0',
    date: '2026-12-16',
    title: '118+ 全量动作库、动作教学与视频示范、彻底根治查询失败',
    changes: [
      { type: 'feature', text: '系统标准训练动作库由 56 个大幅扩充至 118 个，覆盖胸/背/腿/肩/手臂/核心/有氧 7 大部位与杠铃/哑铃/龙门架/史密斯/固定器械/自重/有氧器械，支持按肌群与器械搜索' },
      { type: 'feature', text: '训练中新增「动作教学与视频示范」弹窗：内置动态发力节拍器（如 3-1-1-0 离心/停顿/向心实时跟练）、主练与协同肌群标注、标准 3–4 步动作指南、呼吸要点与常见避坑，支持页内播放直链 MP4 示范视频及一键直达真人高清教学' },
      { type: 'fix', text: '全面加固后端查询与连接池稳定性：修复 GORM Count/Find 共享语句污染、兼容历史 NULL user_id 数据、缩短 MySQL 空闲连接回收周期防断连 EOF，并补齐服务端错误日志' },
      { type: 'fix', text: '前端请求层自动清理微信小程序 undefined 空参数并为 GET 查询增加瞬时 5xx/弱网静默重试，同时修复训练日志快速切换部位筛选时的并发竞态问题' }
    ]
  },
  {
    version: '2.10.0',
    date: '2026-12-15',
    title: '沉浸式训练舱：深色专注模式、全屏组间倒计时环与吸顶实时 HUD',
    changes: [
      { type: 'feature', text: '全新「沉浸专注训练舱」模式：深色护眼铁馆氛围、横滑动作步骤胶囊、当前组巨型数值操作台（防出汗 ±2.5kg / ±1次大步进 + 一键完成本组），顶部可随时一键切换「专注 / 全景」' },
      { type: 'feature', text: '全新「全屏沉浸式组间休息倒计时环」：动态氛围光环（蓝→橙→绿）+ 巨型倒计时 + 「下一组预告」卡片 + 最后 3 秒轻震倒数与结束强震提醒，支持一键收起为底部进度条' },
      { type: 'improvement', text: '训练页顶部升级为吸顶磨砂 HUD 状态舱（呼吸计时灯 + 实时总进度条）；全景列表模式默认折叠动作管理栏至 ··· 按钮并高亮当前待练组，大幅降低训练时视觉干扰' },
      { type: 'feature', text: '支持训练中自动保持屏幕常亮（小程序端生效），设置页「训练偏好」新增沉浸模式、全屏休息环与屏幕常亮开关' },
      { type: 'fix', text: '修复训练主页滑动时内容与 iPhone 状态栏/微信胶囊重叠的问题、修复训练模板横向滚动右侧截断，以及修复训练日志按部位筛选时触发 SQL 歧义报错的问题' }
    ]
  },
  {
    version: '2.9.0',
    date: '2026-12-15',
    title: '铁馆弱网容灾、PR 荣誉墙、训练偏好与 TDEE 工具箱',
    changes: [
      { type: 'security', text: '动作库支持多租户隔离（系统预置公共动作 + 用户私有自定义动作）与删除自定义动作（DELETE /api/v1/exercises/:id），彻底隔离用户私有数据' },
      { type: 'feature', text: '新增铁馆断网离线同步队列：完成训练遭遇弱网/断网时自动安全暂存本地，联网后在首页或训练页自动静默上传或一键补传' },
      { type: 'feature', text: '统计页新增「个人最佳 PR 荣誉墙 & 三大项推估 1RM 总和」（含相对体重倍率 ×BW），点击任意 PR 卡直达该动作进步曲线' },
      { type: 'feature', text: '「我的」页面升级：新增个人训练概览数据条与「健身工具箱」，内置「TDEE 热量与营养计算器」（一键应用为云端饮食方案）和「杠铃片配重 & 1RM 速查」' },
      { type: 'feature', text: '设置页新增「训练偏好」持久化配置：默认重量单位（kg/lbs）、默认组间休息时长（60–180s）、完成自动启动休息与震动提醒开关' },
      { type: 'improvement', text: '饮食记录页新增今日剩余热量额度与三大营养素进度条，并修复个人资料保存身高体重后本地状态未即时同步的问题' }
    ]
  },
  {
    version: '2.8.0',
    date: '2026-12-15',
    title: '安全稳固与智能闭环：限流保护、体重围度编辑、云端套餐、周训练排程与 AI 周报点评',
    changes: [
      { type: 'security', text: '后端新增轻量内存限流中间件：登录/注册/绑定接口按 IP 限流防撞库，AI 识别与 AI 教练点评按用户频控防刷' },
      { type: 'fix', text: '修复 Token 过期时页面并发请求叠加弹出多个「登录已过期」弹窗的问题' },
      { type: 'feature', text: '体重与身体围度列表新增完整「编辑」能力（PUT /api/v1/weights/:id），可修改体重、体脂率、各围度与备注并自动重算 BMI' },
      { type: 'feature', text: '饮食「常用套餐（Meal Combo）」升级为云端同步（meal_combos 表），小程序与 Web 端数据完全一致' },
      { type: 'feature', text: '训练主页新增「每周训练排程（周一至周日）」分配模板或休息日，首页摘要同步展示「今日排程」一键开练卡片' },
      { type: 'feature', text: '统计页本周复盘新增「AI / 智能教练点评」（POST /api/v1/stats/weekly-coach），结合本周容量、饮食与体重变化给出下周 3 条可执行建议' }
    ]
  },
  {
    version: '2.7.1',
    date: '2026-12-15',
    title: '全端 UI 视觉精修：修复横向标签折行、底部安全留白与深色模式细节',
    changes: [
      { type: 'fix', text: '全面修复训练日志筛选、训练动作选择器与饮食分类等横向标签条文字折行挤扁问题（同步加固全站 10 处横向滚动条）' },
      { type: 'fix', text: '提升全部 5 个 Tab 页面底部安全留白，彻底解决悬浮 Liquid Glass 导航栏遮挡空状态按钮与底部卡片的问题' },
      { type: 'fix', text: '修复动作历史抽屉在 0 记录时「历史最重」误显示为「自重」的问题（现统一显示 --）' },
      { type: 'improvement', text: '精修实时训练卡片工具栏配色与超级组内嵌圆角指示条，去掉训练主页重复的顶部「快速开练」入口，并优化深色模式备忘标签对比度与 5kg 配重圆点描边' }
    ]
  },
  {
    version: '2.7.0',
    date: '2026-12-15',
    title: '训记完全体：专属训练数字键盘、多选动作库、超级组、RPE、配重计算器与肌群恢复',
    changes: [
      { type: 'feature', text: '新增底部「训练专用键盘」替代系统键盘：大号防出汗数字键 + 快捷步进（±2.5/±5/±10s）、同上组、复制/删组与「下一格 / 完成本组 ✓」，单手高效录入' },
      { type: 'feature', text: '动作选择器升级为「多选批量添加」+「最近练过」快捷栏，系统预置标准动作库由 20 个扩充至 56 个（覆盖杠铃/哑铃/龙门架/固定器械/有氧）' },
      { type: 'feature', text: '新增「单动作独立备忘」且下次练同一动作自动置顶上次备忘；支持「超级组（A/B/C）」编组与交替跳组（整轮完成后再启动组间休息）' },
      { type: 'feature', text: '支持可选「RPE 强度（6–10）」逐组记录与详情编辑，并内置「杠铃片配重计算器」（彩色单边挂片示意图 + 反向点片求和 + 1RM 百分比速查）' },
      { type: 'feature', text: '完成训练前自动识别未勾选组并提供智能保存选项；从自定义模板开练有改动时支持战报页一键「同步更新原模板」' },
      { type: 'feature', text: '训练中点击动作名直达半屏「动作历史档案抽屉」（近 5 次明细 + 迷你 1RM 走势图）；训练主页新增「肌群恢复状态条」辅助决定今日分化' }
    ]
  },
  {
    version: '2.6.0',
    date: '2026-12-15',
    title: '深度打磨与每周复盘：饮食详情编辑、常用套餐、实时 PR、个性化目标与数据合规',
    changes: [
      { type: 'fix', text: '修复饮食详情页凌晨 00:00–08:00 跨时区日期过滤偏差，补全「+ 添加」携带当前日期，并新增单餐逐项克数修改与删食编辑弹窗' },
      { type: 'feature', text: '饮食记录新增「最近常吃」一键复购、「常用套餐（Meal Combo）」本地保存/一键套用，以及自定义食物删除管理' },
      { type: 'feature', text: '实时训练升级：完成组实时点亮「PR」破纪录徽章与祝贺提示，休息结束升级长震动提醒，新增「有氧」分类与计时类动作（时长秒 / ±10s 微调）' },
      { type: 'feature', text: '个性化目标升级：个人资料统一管理目标体重、每周训练目标（1–14 场）与每日饮水目标（支持按体重 35ml/kg 一键推荐），首页训练圆环升级为周目标进度' },
      { type: 'feature', text: '统计页新增「本周健身复盘」卡片（本周 vs 上周容量环比、目标进度、主练肌群、饮食/饮水打卡与体重变化）及跨端 Canvas 周报海报导出' },
      { type: 'security', text: '小程序登录页支持「已有 Web 账号？绑定登录」双向账号互通；设置页补全「导出个人数据（JSON）」「隐私保护指引」与二次确认「永久注销账号」' }
    ]
  },
  {
    version: '2.5.0',
    date: '2026-12-15',
    title: '全流程体验精修：场次口径统一、逐组编辑、快速建档与饮食日期切换',
    changes: [
      { type: 'fix', text: '统一训练场次统计口径：首页三环、30 天热力图与统计柱状图按完整训练会话（Session）统计，不再因单场多动作重复计数' },
      { type: 'feature', text: '训练详情页升级为完整「逐组编辑」（支持单组改重量/次数/W/D/F组类型与增删组），新增「再练一次」一键复用历史训练' },
      { type: 'feature', text: '新增自定义训练模板编辑（改名、改组数、动作调序与删减），并自动统计模板使用次数（use_count）按常用度排序' },
      { type: 'feature', text: '饮食记录新增顶部日期切换栏与饮水「撤销上次」按钮，首页摘要同步展示今日饮水快捷打卡条' },
      { type: 'feature', text: '首页新增新用户 3 步快速建档引导（身体数据 → 阶段目标 → 自动记录体重/BMI 并激活匹配饮食方案）' },
      { type: 'fix', text: '修复统计页肌群完整分类配色、周/月/年分段控件样式，修复 Web 桌面端（≥900px）macOS 风格左侧边栏展示' }
    ]
  },
  {
    version: '2.4.1',
    date: '2026-12-15',
    title: '闲置模块清理与 Swagger 接口文档同步',
    changes: [
      { type: 'improvement', text: '彻底清理已停用的心情模块前后端代码、路由注释与初始化表结构，精简代码库维护负担' },
      { type: 'improvement', text: '补齐并同步完整 Swagger 2.0 接口文档（覆盖全部 39 个在线接口）并增加路由一致性自动化校验测试' }
    ]
  },
  {
    version: '2.4.0',
    date: '2026-12-15',
    title: '身体围度追踪与体重目标趋势线',
    changes: [
      { type: 'feature', text: '体重记录扩展支持体脂率、腰围、胸围、臂围、臀围、大腿围与备注录入，并支持一键「复用上次围度」' },
      { type: 'feature', text: '体重列表页新增带目标参考线的体重趋势折线图与「身体围度与体脂」最新快照卡片（自动对比上次变化）' },
      { type: 'feature', text: '统计页体重趋势折线图接入个人目标体重参考虚线，并新增「身体围度与体脂」多指标切换趋势图' }
    ]
  },
  {
    version: '2.3.0',
    date: '2026-12-15',
    title: '力量进步曲线、肌群容量分布与 30 天连续打卡',
    changes: [
      { type: 'feature', text: '统计页新增「单动作进步曲线」，支持在已练动作间切换并按 30天/90天/1年/全部查看预估 1RM、最高重量与单次容量折线图及区间变化' },
      { type: 'feature', text: '统计页新增「肌群容量分布」，自动排除热身组后按胸/背/腿/肩/手臂/核心统计有效训练容量、有效组数与堆叠占比' },
      { type: 'feature', text: '首页摘要新增「30 天连续训练打卡（Streak）」卡片，展示当前连胜天数、历史最长连胜与近 30 天活跃热力点阵' },
      { type: 'improvement', text: '体重趋势升级为平滑折线图并修复最新体重汇总取值问题，同时补充周期涨跌差值提示' }
    ]
  },
  {
    version: '2.2.0',
    date: '2026-12-14',
    title: '训记风训练控制台、进阶表格与高清战报海报',
    changes: [
      { type: 'feature', text: '训练主页升级为控制台视图：新增周/月训练打卡日历、进行中训练防丢恢复条、云端自定义训练模板与含时长/有效容量/组数的历史日志卡片' },
      { type: 'feature', text: '训练记录表格新增「上次」对照列（点击一键填入上次重量与次数）、组类型标签（正式组/W热身/D递减/F力竭，热身组自动不计入有效容量）' },
      { type: 'feature', text: '新增单手防出汗快捷微调条（-5/-2.5/+2.5/+5、次数 ±1、复制/删组）、kg/lbs 一键切换、单动作独立休息计时、动作调序与替换' },
      { type: 'feature', text: '支持把任意训练一键存为云端自定义模板，并新增跨端 Canvas 高清训练战报海报（训练完成弹窗与历史详情页均可保存分享）' }
    ]
  },
  {
    version: '2.1.0',
    date: '2026-12-14',
    title: '实时训练会话模式、饮水打卡与日常体验补齐',
    changes: [
      { type: 'feature', text: '训练记录升级为实时训练会话模式：全程计时器（暂停/继续）、推拉腿快捷分化模板、多动作同页记录与完成自动启动组间休息倒计时（-15s/+15s/跳过）' },
      { type: 'feature', text: '训练结束自动生成训练战报（总时长、总容量、动作与组数、自动检测新 PR），支持一键复制分享' },
      { type: 'feature', text: '支持设置页绑定 Web 登录账号，打通微信小程序与 Web 端数据同步' },
      { type: 'feature', text: '饮食页新增今日饮水打卡（+250ml/+500ml）、饮食添加支持拍照识别与「复制最近同餐」、饮食详情展示具体食物清单并同步饮食规划动态目标' },
      { type: 'improvement', text: '训练、饮食、体重记录全面支持按日期补录；体重记录自动结合个人身高计算 BMI、同步资料体重，并新增目标体重追踪与记录删除' }
    ]
  },
  {
    version: '2.0.1',
    date: '2026-12-14',
    title: '体验与合规细节优化',
    changes: [
      { type: 'improvement', text: '优化首页与饮食记录页文案展示，精简日常录入入口' }
    ]
  },
  {
    version: '2.0.0',
    date: '2026-12-14',
    title: 'Apple HIG 视觉与交互全面重塑',
    changes: [
      { type: 'feature', text: '全面升级 Apple 语义色系统，原生支持浅色/深色模式自动跟随与 WCAG 4.5:1+ 对比度' },
      { type: 'feature', text: 'Web 端采用双层材质架构：移动端悬浮 Liquid Glass 底部导航栏，桌面宽屏（≥900px）自适应 macOS 风格左侧边栏' },
      { type: 'feature', text: '首页重做为 Apple Health「摘要」视图，内置真实 SVG 三环健身进度组件与 Inset Grouped 健康分类' },
      { type: 'improvement', text: '全面替换为统一线宽几何矢量图标，重构 Apple 风格登录/注册页，尊重减少动态效果与减少透明度无障碍设置' }
    ]
  },
  {
    version: '1.2.0',
    date: '2026-12-13',
    title: 'Web 端上线、训练深化与云端饮食规划',
    changes: [
      { type: 'feature', text: 'Web 端支持用户名/邮箱密码注册与登录，补齐浏览器端完整使用闭环' },
      { type: 'fix', text: '修复多组训练重复生成多条记录的问题，支持单次记录保存逐组明细与自重动作（0kg）' },
      { type: 'feature', text: '训练记录页新增历史上次数据自动带入、个人最佳（最高重量/预估1RM）展示与组间休息计时器' },
      { type: 'feature', text: '饮食规划支持后端云端持久化与多端同步（自动迁移本地历史方案）' },
      { type: 'feature', text: '后端启动幂等预置 48 种常见健身食物与 20 个标准训练动作' },
      { type: 'security', text: '清理 Docker Compose 硬编码密钥，限制 MySQL 仅本机监听，完善部署构建与自动化测试' },
      { type: 'fix', text: '修复设置页退出登录状态同步与缓存清理逻辑' }
    ]
  },
  {
    version: '1.1.0',
    date: '2026-05-06',
    title: '游客浏览体验',
    changes: [
      { type: 'improvement', text: '未登录用户可自由浏览首页、训练、饮食、体重、统计等功能' },
      { type: 'improvement', text: '仅在保存记录等写操作时才引导登录，不再强制登录' },
      { type: 'feature', text: '设置中新增版本变动查看入口' }
    ]
  },
  {
    version: '1.0.0',
    date: '2026-05-05',
    title: '饮食录入优化',
    changes: [
      { type: 'feature', text: '饮食记录支持快捷填充食物与份量' },
      { type: 'improvement', text: '支持按项勾选、调整份量后批量添加' },
      { type: 'improvement', text: '部署流程强制 --no-cache 确保每次部署最新代码' }
    ]
  },
  {
    version: '0.9.0',
    date: '2026-04-28',
    title: 'UI 改版与饮食规划',
    changes: [
      { type: 'feature', text: '全新 UI 设计系统：翡翠绿主色 + 暖灰中性色' },
      { type: 'feature', text: '饮食规划：5 套公共模板（均衡/碳循环/碳水渐降/高蛋白/低碳）' },
      { type: 'feature', text: '支持自定义方案，localStorage 持久化与单一激活约束' },
      { type: 'improvement', text: '训练记录改为 Hevy/Strong 风格组表格' }
    ]
  },
  {
    version: '0.8.0',
    date: '2026-04-26',
    title: '安全与工程化',
    changes: [
      { type: 'security', text: '移除 phpMyAdmin，避免数据库暴露' },
      { type: 'improvement', text: '后端补全 CRUD 接口，增加分页与参数校验' },
      { type: 'fix', text: 'Go 模块代理切换至 goproxy.cn，修复国内构建超时' }
    ]
  },
  {
    version: '0.7.0',
    date: '2026-04-06',
    title: '技术栈升级',
    changes: [
      { type: 'improvement', text: '升级到 uni-app 3.x + Vue 3 Composition API' },
      { type: 'improvement', text: '状态管理迁移到 Pinia' },
      { type: 'feature', text: '首页仪表盘 + 统计页 + 用户资料全部对接真实 API' }
    ]
  },
  {
    version: '0.6.0',
    date: '2026-04-05',
    title: '饮食记录模块',
    changes: [
      { type: 'feature', text: '食物库 + 饮食 CRUD 接口与前端对接' },
      { type: 'feature', text: 'TabBar 新增饮食入口' },
      { type: 'improvement', text: '份量选择弹窗支持快捷克数与实时营养计算' }
    ]
  },
  {
    version: '0.5.0',
    date: '2026-04-05',
    title: '体重与心情模块',
    changes: [
      { type: 'feature', text: '体重记录创建/列表/删除，自动计算 BMI' },
      { type: 'feature', text: '心情记录创建与列表展示' }
    ]
  },
  {
    version: '0.4.0',
    date: '2026-04-05',
    title: '训练记录模块',
    changes: [
      { type: 'feature', text: '动作库与训练记录完整 CRUD' },
      { type: 'improvement', text: '训练列表支持分页加载与骨架屏' },
      { type: 'fix', text: '训练记录去掉 Feeling 必填校验' }
    ]
  }
]

/**
 * 类型显示配置
 */
export const TYPE_LABELS = {
  feature: { text: '新增', color: 'feature' },
  improvement: { text: '优化', color: 'improvement' },
  fix: { text: '修复', color: 'fix' },
  security: { text: '安全', color: 'security' }
}

export default {
  CURRENT_VERSION,
  CHANGELOG,
  TYPE_LABELS
}
