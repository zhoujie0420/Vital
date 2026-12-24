/**
 * 实时训练会话工具函数、训记风组类型、单位换算、日历汇总与防丢草稿持久化
 */

export const DRAFT_STORAGE_KEY = 'vital_active_workout_draft_v1'
const RECENT_EXERCISES_KEY = 'vital_recent_exercises_v1'
export const KG_TO_LBS = 2.20462

export const RPE_OPTIONS = [6, 6.5, 7, 7.5, 8, 8.5, 9, 9.5, 10]

export const SUPERSET_COLORS = {
  A: { bg: 'rgba(175, 82, 222, 0.14)', color: '#AF52DE', border: '#AF52DE' },
  B: { bg: 'rgba(255, 149, 0, 0.14)', color: '#FF9500', border: '#FF9500' },
  C: { bg: 'rgba(0, 199, 190, 0.14)', color: '#00A8C8', border: '#00A8C8' },
  D: { bg: 'rgba(255, 45, 85, 0.14)', color: '#FF2D55', border: '#FF2D55' }
}

export function getSupersetStyle(group) {
  if (!group) return null
  return SUPERSET_COLORS[group] || SUPERSET_COLORS.A
}

export const WORKOUT_SPLIT_CATEGORIES = ['全部', '我的', '二分化', '三分化', '四分化', '五分化', '全身']

export const WORKOUT_ROUTINES = [
  {
    id: 'free',
    split: '自由',
    title: '自由训练',
    subtitle: '随时按需添加动作',
    exerciseNames: []
  },
  // --- 三分化（推拉腿 PPL）---
  {
    id: 'push',
    split: '三分化',
    title: '推日 · 胸肩三头',
    subtitle: '杠铃卧推 / 上斜哑铃 / 推举 / 侧平举 / 绳索下压',
    exerciseNames: ['杠铃卧推', '上斜哑铃卧推', '杠铃推举', '哑铃侧平举', '绳索下压']
  },
  {
    id: 'pull',
    split: '三分化',
    title: '拉日 · 背与二头',
    subtitle: '引体向上 / 高位下拉 / 杠铃划船 / 反向飞鸟 / 哑铃弯举',
    exerciseNames: ['引体向上', '高位下拉', '杠铃划船', '反向蝴蝶机飞鸟', '哑铃弯举']
  },
  {
    id: 'legs',
    split: '三分化',
    title: '腿部与核心',
    subtitle: '杠铃深蹲 / 罗马尼亚硬拉 / 保加利亚蹲 / 腿屈伸 / 平板支撑',
    exerciseNames: ['杠铃深蹲', '罗马尼亚硬拉', '保加利亚分腿蹲', '坐姿腿屈伸', '平板支撑']
  },
  // --- 二分化（上下肢 Upper / Lower）---
  {
    id: 'upper',
    split: '二分化',
    title: '上肢日 · 胸背肩臂',
    subtitle: '卧推 / 高位下拉 / 上斜哑铃 / 绳索划船 / 侧平举 / 二三头',
    exerciseNames: ['杠铃卧推', '高位下拉', '上斜哑铃卧推', '坐姿绳索划船', '哑铃侧平举', '哑铃弯举', '绳索下压']
  },
  {
    id: 'lower',
    split: '二分化',
    title: '下肢日 · 臀腿核心',
    subtitle: '杠铃深蹲 / 罗马尼亚硬拉 / 腿举 / 坐姿腿弯举 / 提踵 / 举腿',
    exerciseNames: ['杠铃深蹲', '罗马尼亚硬拉', '腿举', '坐姿腿弯举', '站姿提踵', '悬垂举腿']
  },
  // --- 四分化（经典 4 天分化）---
  {
    id: 'split4_chest_tri',
    split: '四分化',
    title: '胸与三头',
    subtitle: '卧推 / 上斜哑铃 / 龙门架夹胸 / 双杠臂屈伸 / 绳索下压 / 过头伸',
    exerciseNames: ['杠铃卧推', '上斜哑铃卧推', '龙门架夹胸', '双杠臂屈伸', '绳索下压', '绳索过头臂屈伸']
  },
  {
    id: 'split4_back_bi',
    split: '四分化',
    title: '背与二头',
    subtitle: '引体向上 / 杠铃划船 / 对握下拉 / 坐姿划船 / 杠铃弯举 / 锤式',
    exerciseNames: ['引体向上', '杠铃划船', '对握高位下拉', '坐姿绳索划船', '杠铃弯举', '锤式弯举']
  },
  {
    id: 'split4_legs',
    split: '四分化',
    title: '臀腿轰炸',
    subtitle: '杠铃深蹲 / 罗马尼亚硬拉 / 哈克深蹲 / 坐姿腿弯举 / 臀推 / 提踵',
    exerciseNames: ['杠铃深蹲', '罗马尼亚硬拉', '哈克深蹲', '坐姿腿弯举', '杠铃臀推', '站姿提踵']
  },
  {
    id: 'split4_shoulder_core',
    split: '四分化',
    title: '肩部与核心',
    subtitle: '哑铃推举 / 侧平举 / 绳索侧平举 / 面拉 / 悬垂举腿 / 跪姿卷腹',
    exerciseNames: ['坐姿哑铃推举', '哑铃侧平举', '绳索单臂侧平举', '绳索面拉', '悬垂举腿', '绳索跪姿卷腹']
  },
  // --- 五分化（健美经典 5 天单部位）---
  {
    id: 'bro_chest',
    split: '五分化',
    title: '胸部专攻',
    subtitle: '杠铃卧推 / 上斜哑铃 / 史密斯上斜 / 龙门架夹胸 / 蝴蝶机',
    exerciseNames: ['杠铃卧推', '上斜哑铃卧推', '史密斯上斜卧推', '龙门架夹胸', '蝴蝶机夹胸']
  },
  {
    id: 'bro_back',
    split: '五分化',
    title: '背部专攻',
    subtitle: '引体向上 / 高位下拉 / 杠铃划船 / 绳索划船 / 直臂下压 / 山羊挺身',
    exerciseNames: ['引体向上', '高位下拉', '杠铃划船', '坐姿绳索划船', '直臂下压', '山羊挺身']
  },
  {
    id: 'bro_legs',
    split: '五分化',
    title: '腿部专攻',
    subtitle: '杠铃深蹲 / 哈克深蹲 / 罗马尼亚硬拉 / 腿屈伸 / 腿弯举 / 提踵',
    exerciseNames: ['杠铃深蹲', '哈克深蹲', '罗马尼亚硬拉', '坐姿腿屈伸', '坐姿腿弯举', '站姿提踵']
  },
  {
    id: 'bro_shoulders',
    split: '五分化',
    title: '肩部专攻',
    subtitle: '杠铃推举 / 哑铃推举 / 哑铃侧平举 / 绳索侧平举 / 反向飞鸟 / 面拉',
    exerciseNames: ['杠铃推举', '坐姿哑铃推举', '哑铃侧平举', '绳索单臂侧平举', '反向蝴蝶机飞鸟', '绳索面拉']
  },
  {
    id: 'bro_arms',
    split: '五分化',
    title: '手臂专攻',
    subtitle: '杠铃弯举 / 上斜弯举 / 锤式弯举 / 窄距卧推 / 绳索下压 / 过头伸',
    exerciseNames: ['杠铃弯举', '上斜哑铃弯举', '锤式弯举', '窄距杠铃卧推', '绳索下压', '绳索过头臂屈伸']
  },
  // --- 全身分化（新手 / 高效 3 练）---
  {
    id: 'fullbody_a',
    split: '全身',
    title: '全身 A · 综合基础',
    subtitle: '杠铃深蹲 / 杠铃卧推 / 高位下拉 / 哑铃推举 / 平板支撑',
    exerciseNames: ['杠铃深蹲', '杠铃卧推', '高位下拉', '坐姿哑铃推举', '平板支撑']
  },
  {
    id: 'fullbody_b',
    split: '全身',
    title: '全身 B · 平衡进阶',
    subtitle: '罗马尼亚硬拉 / 上斜哑铃 / 坐姿绳索划船 / 侧平举 / 卷腹',
    exerciseNames: ['罗马尼亚硬拉', '上斜哑铃卧推', '坐姿绳索划船', '哑铃侧平举', '卷腹']
  }
]

// 整周一键套用分化排程方案
export const WORKOUT_SPLIT_PLANS = [
  {
    id: 'fullbody_3',
    name: '新手全身 · 周 3 练',
    badge: '全身',
    desc: '一/三/五全身复合动作，其余休息，最适合入门与忙碌人群',
    days: {
      '1': 'fullbody_a',
      '2': 'rest',
      '3': 'fullbody_b',
      '4': 'rest',
      '5': 'fullbody_a',
      '6': 'rest',
      '7': 'rest'
    }
  },
  {
    id: 'upper_lower_4',
    name: '上下肢二分化 · 周 4 练',
    badge: '二分化',
    desc: '一/四上肢，二/五下肢，周三周末恢复，兼顾增肌与力量效率',
    days: {
      '1': 'upper',
      '2': 'lower',
      '3': 'rest',
      '4': 'upper',
      '5': 'lower',
      '6': 'rest',
      '7': 'rest'
    }
  },
  {
    id: 'ppl_5',
    name: '推拉腿三分化 · 周 5 练',
    badge: '三分化',
    desc: '经典 PPL 循环，推/拉/腿高频率兼顾大肌群恢复',
    days: {
      '1': 'push',
      '2': 'pull',
      '3': 'legs',
      '4': 'rest',
      '5': 'push',
      '6': 'pull',
      '7': 'rest'
    }
  },
  {
    id: 'split_4',
    name: '经典四分化 · 周 4 练',
    badge: '四分化',
    desc: '胸三头 / 背二头 / 臀腿 / 肩核心，单次容量充足易坚持',
    days: {
      '1': 'split4_chest_tri',
      '2': 'split4_back_bi',
      '3': 'rest',
      '4': 'split4_legs',
      '5': 'split4_shoulder_core',
      '6': 'rest',
      '7': 'rest'
    }
  },
  {
    id: 'bro_5',
    name: '健美五分化 · 周 5 练',
    badge: '五分化',
    desc: '胸 / 背 / 腿 / 肩 / 手臂独立单部位深度轰炸，进阶塑形首选',
    days: {
      '1': 'bro_chest',
      '2': 'bro_back',
      '3': 'bro_legs',
      '4': 'rest',
      '5': 'bro_shoulders',
      '6': 'bro_arms',
      '7': 'rest'
    }
  }
]

/**
 * 根据整周分化方案 ID 生成标准每周训练排程映射（1..7）
 */
export function buildScheduleFromSplitPlan(planId) {
  const plan = WORKOUT_SPLIT_PLANS.find(p => p.id === planId)
  if (!plan) return null
  const schedule = {}
  for (const [dayKey, routineId] of Object.entries(plan.days)) {
    if (routineId === 'rest') {
      schedule[dayKey] = { type: 'rest', id: 'rest', title: '休息日 · 主动恢复' }
    } else {
      const r = WORKOUT_ROUTINES.find(item => item.id === routineId)
      if (r) {
        schedule[dayKey] = { type: 'builtin', id: r.id, title: r.title }
      }
    }
  }
  return schedule
}

/**
 * 训记风组类型定义：normal(正式组) / warmup(热身组) / dropset(递减组) / failure(力竭组)
 */
export const SET_TYPE_CYCLE = ['normal', 'warmup', 'dropset', 'failure']

export function normalizeSetType(type) {
  const t = String(type || '').toLowerCase()
  if (t === 'warmup' || t === 'dropset' || t === 'failure') return t
  return 'normal'
}

export function nextSetType(currentType) {
  const idx = SET_TYPE_CYCLE.indexOf(normalizeSetType(currentType))
  return SET_TYPE_CYCLE[(idx + 1) % SET_TYPE_CYCLE.length]
}

/**
 * 获取组号徽章显示（正式组自动连续编号 1,2,3...，热身组显示 W，递减组显示 D，力竭组显示 F）
 */
export function getSetBadge(sets, index) {
  const s = (sets || [])[index]
  const type = normalizeSetType(s?.set_type)
  if (type === 'warmup') return { text: 'W', cls: 'type-warmup', label: '热身组' }
  if (type === 'dropset') return { text: 'D', cls: 'type-dropset', label: '递减组' }
  if (type === 'failure') return { text: 'F', cls: 'type-failure', label: '力竭组' }
  let normalNum = 0
  for (let i = 0; i <= index; i++) {
    if (normalizeSetType(sets[i]?.set_type) === 'normal') normalNum++
  }
  return { text: String(normalNum), cls: 'type-normal', label: '正式组' }
}

/**
 * 重量单位换算（数据库统一存 kg）
 */
export function kgToDisplay(kg, unit = 'kg') {
  const val = parseFloat(kg)
  if (Number.isNaN(val)) return ''
  if (val === 0) return '0'
  if (unit === 'lbs') return String(Math.round(val * KG_TO_LBS * 10) / 10)
  return String(Math.round(val * 10) / 10)
}

export function displayToKg(displayVal, unit = 'kg') {
  const val = parseFloat(displayVal)
  if (Number.isNaN(val) || val < 0) return 0
  if (unit === 'lbs') return Math.round((val / KG_TO_LBS) * 100) / 100
  return Math.round(val * 100) / 100
}

export function formatWeightShort(kg, unit = 'kg') {
  const val = parseFloat(kg)
  if (Number.isNaN(val) || val <= 0) return '自重'
  const d = unit === 'lbs' ? Math.round(val * KG_TO_LBS * 10) / 10 : Math.round(val * 10) / 10
  return `${d}${unit}`
}

/**
 * 格式化计时器 MM:SS 或 HH:MM:SS
 */
export function formatClock(totalSeconds) {
  const sec = Math.max(0, Math.floor(totalSeconds || 0))
  const h = Math.floor(sec / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = sec % 60
  if (h > 0) {
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
  }
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}

/**
 * 格式化中文训练时长描述
 */
export function formatDurationLabel(totalSeconds) {
  const sec = Math.max(0, Math.floor(totalSeconds || 0))
  if (sec < 60) return `${sec} 秒`
  const mins = Math.round(sec / 60)
  if (mins < 60) return `${mins} 分钟`
  const h = Math.floor(mins / 60)
  const rem = mins % 60
  return rem > 0 ? `${h} 小时 ${rem} 分钟` : `${h} 小时`
}

/**
 * 计算单个动作的有效容量（自动排除热身组 warmup）
 * @param {Array<{ weight: string|number, reps: string|number, set_type?: string }>} sets
 * @param {string} unit - 当前输入的单位 ('kg' | 'lbs')，返回值总是 kg
 */
export function computeExerciseVolume(sets, unit = 'kg') {
  let vol = 0
  for (const s of sets || []) {
    if (normalizeSetType(s.set_type) === 'warmup') continue
    const wDisplay = s.weight === '' || s.weight === null || s.weight === undefined ? 0 : parseFloat(s.weight)
    const r = parseInt(s.reps, 10)
    if (!Number.isNaN(wDisplay) && wDisplay >= 0 && !Number.isNaN(r) && r > 0) {
      vol += displayToKg(wDisplay, unit) * r
    }
  }
  return Math.round(vol * 10) / 10
}

/**
 * 计算当前实时训练会话的有效组数、完成组数与总有效容量（自动排除热身组，返回 kg）
 */
export function computeSessionStats(items, unit = 'kg') {
  let validSets = 0
  let doneSets = 0
  let warmupSets = 0
  let totalVolume = 0

  for (const item of items || []) {
    for (const s of item.sets || []) {
      const wDisplay = s.weight === '' || s.weight === null || s.weight === undefined ? 0 : parseFloat(s.weight)
      const r = parseInt(s.reps, 10)
      if (!Number.isNaN(wDisplay) && wDisplay >= 0 && !Number.isNaN(r) && r > 0) {
        validSets++
        if (s.done) doneSets++
        if (normalizeSetType(s.set_type) === 'warmup') {
          warmupSets++
        } else {
          totalVolume += displayToKg(wDisplay, unit) * r
        }
      }
    }
  }

  return {
    validSets,
    doneSets,
    warmupSets,
    totalVolume: Math.round(totalVolume * 10) / 10
  }
}

/**
 * 格式化上次训练单组参考文本（如 "60×10" 或 "自重×15"）
 */
export function formatPreviousSetText(prevSet, unit = 'kg') {
  if (!prevSet || !prevSet.reps) return '—'
  if (!prevSet.weight || prevSet.weight <= 0) return `自重×${prevSet.reps}`
  const w = unit === 'lbs'
    ? Math.round(prevSet.weight * KG_TO_LBS * 10) / 10
    : Math.round(prevSet.weight * 10) / 10
  return `${w}×${prevSet.reps}`
}

/**
 * 判断某动作是否为计时/有氧类动作（按秒或时长记录更直观）
 */
export function isTimedExercise(exercise) {
  if (!exercise) return false
  const cat = String(exercise.category || '').trim()
  if (cat === '有氧') return true
  const name = String(exercise.name || '')
  return /平板支撑|跑步|慢跑|爬坡|单车|跳绳|战绳|划船机|游泳|椭圆机|悬垂/.test(name)
}

/**
 * 实时判断当前单组输入是否打破该动作历史 PR（自动排除热身组）
 */
export function isSetBeatingPR(history, set, unit = 'kg') {
  if (!history || !history.total_sessions || !set) return false
  if (normalizeSetType(set.set_type) === 'warmup') return false
  const reps = parseInt(set.reps, 10)
  const wDisplay = set.weight === '' || set.weight === null || set.weight === undefined ? 0 : parseFloat(set.weight)
  if (!reps || reps <= 0 || Number.isNaN(wDisplay) || wDisplay < 0) return false

  const wKg = displayToKg(wDisplay, unit)
  if (wKg > 0) {
    const est1RM = reps === 1 ? Math.round(wKg * 10) / 10 : Math.round(wKg * (1 + reps / 30) * 10) / 10
    return wKg > Number(history.max_weight || 0) || est1RM > Number(history.estimated_1rm || 0)
  }
  return Number(history.max_weight || 0) === 0 && reps > Number(history.max_reps || 0)
}

/**
 * 汇总某一天所有训练记录（用于训练主页历史卡片 & 详情页战报海报）
 */
export function summarizeWorkoutDay(dateStr, workouts) {
  let totalSets = 0
  let totalReps = 0
  let totalVolume = 0
  let maxDuration = 0
  let sessionTitle = ''

  for (const w of workouts || []) {
    if (!sessionTitle && w.session_title) sessionTitle = w.session_title
    if (w.duration_seconds && w.duration_seconds > maxDuration) {
      maxDuration = w.duration_seconds
    }

    let sets = []
    if (w.set_details) {
      try {
        const parsed = JSON.parse(w.set_details)
        if (Array.isArray(parsed)) sets = parsed
      } catch {}
    }

    if (sets.length > 0) {
      totalSets += sets.length
      for (const s of sets) {
        const reps = parseInt(s.reps, 10) || 0
        const weight = parseFloat(s.weight) || 0
        if (normalizeSetType(s.set_type) === 'warmup') continue
        totalReps += reps
        totalVolume += weight * reps
      }
    } else {
      const sCount = w.sets || 1
      const reps = w.reps || 0
      totalSets += sCount
      totalReps += sCount * reps
      totalVolume += (w.weight || 0) * sCount * reps
    }
  }

  return {
    session_title: sessionTitle || '力量训练',
    workout_date: dateStr,
    duration_seconds: maxDuration,
    exercise_count: (workouts || []).length,
    total_sets: totalSets,
    total_reps: totalReps,
    total_volume: Math.round(totalVolume * 10) / 10,
    new_prs: [],
    workouts: workouts || []
  }
}

/**
 * 构建指定年月的日历格子（周一为一周起点），标记哪些日期有训练记录
 */
export function buildCalendarMonth(year, monthIndex, trainedDateSet) {
  const firstDay = new Date(year, monthIndex, 1)
  const lastDay = new Date(year, monthIndex + 1, 0)
  const startOffset = (firstDay.getDay() + 6) % 7 // 周一=0 .. 周日=6
  const today = new Date()
  const todayKey = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, '0')}-${String(today.getDate()).padStart(2, '0')}`

  const cells = []
  for (let i = 0; i < startOffset; i++) {
    cells.push({ empty: true, key: `pad-${i}` })
  }
  for (let d = 1; d <= lastDay.getDate(); d++) {
    const key = `${year}-${String(monthIndex + 1).padStart(2, '0')}-${String(d).padStart(2, '0')}`
    cells.push({
      empty: false,
      day: d,
      key,
      isToday: key === todayKey,
      isFuture: key > todayKey,
      hasWorkout: trainedDateSet ? trainedDateSet.has(key) : false
    })
  }
  return cells
}

/**
 * 构建包含今天在内的本周 7 天（周一到周日）
 */
export function buildCurrentWeek(trainedDateSet, refDate = new Date()) {
  const d = new Date(refDate.getFullYear(), refDate.getMonth(), refDate.getDate())
  const dayOfWeek = (d.getDay() + 6) % 7 // 周一=0
  const monday = new Date(d)
  monday.setDate(d.getDate() - dayOfWeek)
  const today = new Date()
  const todayKey = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, '0')}-${String(today.getDate()).padStart(2, '0')}`
  const labels = ['一', '二', '三', '四', '五', '六', '日']

  return labels.map((weekday, idx) => {
    const cur = new Date(monday)
    cur.setDate(monday.getDate() + idx)
    const key = `${cur.getFullYear()}-${String(cur.getMonth() + 1).padStart(2, '0')}-${String(cur.getDate()).padStart(2, '0')}`
    return {
      weekday,
      day: cur.getDate(),
      key,
      isToday: key === todayKey,
      isFuture: key > todayKey,
      hasWorkout: trainedDateSet ? trainedDateSet.has(key) : false
    }
  })
}

/**
 * 本地草稿持久化（训练中途切页面/回微信防丢，且计时器自动累加后台时间）
 */
function getStorage() {
  if (typeof uni !== 'undefined' && typeof uni.getStorageSync === 'function') {
    return {
      get: (k) => uni.getStorageSync(k),
      set: (k, v) => uni.setStorageSync(k, v),
      remove: (k) => uni.removeStorageSync(k)
    }
  }
  if (typeof localStorage !== 'undefined') {
    return {
      get: (k) => localStorage.getItem(k),
      set: (k, v) => localStorage.setItem(k, v),
      remove: (k) => localStorage.removeItem(k)
    }
  }
  return null
}

export function saveActiveDraft(draft) {
  const storage = getStorage()
  if (!storage || !draft) return
  try {
    storage.set(DRAFT_STORAGE_KEY, JSON.stringify({
      ...draft,
      updatedAt: Date.now()
    }))
  } catch {}
}

export function loadActiveDraft() {
  const storage = getStorage()
  if (!storage) return null
  try {
    const raw = storage.get(DRAFT_STORAGE_KEY)
    if (!raw) return null
    const parsed = typeof raw === 'string' ? JSON.parse(raw) : raw
    if (!parsed || !Array.isArray(parsed.sessionItems)) return null
    // 超过 24 小时的旧草稿自动忽略
    if (parsed.updatedAt && Date.now() - parsed.updatedAt > 24 * 3600 * 1000) {
      clearActiveDraft()
      return null
    }
    return parsed
  } catch {
    return null
  }
}

export function clearActiveDraft() {
  const storage = getStorage()
  if (!storage) return
  try {
    storage.remove(DRAFT_STORAGE_KEY)
  } catch {}
}

export function getDraftElapsedSeconds(draft, nowMs = Date.now()) {
  if (!draft) return 0
  const base = Math.max(0, Math.floor(draft.accumulatedSeconds || 0))
  if (draft.isPaused || !draft.resumedAt) return base
  const delta = Math.max(0, Math.floor((nowMs - draft.resumedAt) / 1000))
  return base + delta
}

/**
 * 生成可一键复制分享的训练战报文本
 */
export function buildWorkoutReportText(summary) {
  if (!summary) return ''
  const dateStr = summary.workout_date ? String(summary.workout_date).slice(0, 10) : ''
  const lines = [
    `🏋️ Vital Fitness 训练战报 · ${summary.session_title || '自由训练'}`,
    `日期：${dateStr}  |  时长：${formatDurationLabel(summary.duration_seconds)}`,
    `汇总：${summary.exercise_count} 个动作 · ${summary.total_sets} 组 · 有效容量 ${summary.total_volume} kg`
  ]

  if (summary.new_prs && summary.new_prs.length > 0) {
    lines.push('')
    lines.push('🏆 新个人纪录 (PR)：')
    for (const pr of summary.new_prs) {
      const detail = pr.weight > 0
        ? `${pr.weight}kg × ${pr.reps}（预估 1RM ${pr.estimated_1rm}kg）`
        : `自重 × ${pr.reps} 次`
      lines.push(`- ${pr.exercise_name}：${detail}`)
    }
  }

  if (summary.workouts && summary.workouts.length > 0) {
    lines.push('')
    lines.push('📋 训练明细：')
    for (const w of summary.workouts) {
      let detail = `${w.weight > 0 ? w.weight + 'kg' : '自重'} × ${w.sets}组 × ${w.reps}次`
      if (w.set_details) {
        try {
          const arr = JSON.parse(w.set_details)
          if (Array.isArray(arr) && arr.length > 0) {
            detail = arr.map(s => {
              const prefix = s.set_type === 'warmup' ? '[W]' : s.set_type === 'dropset' ? '[D]' : s.set_type === 'failure' ? '[F]' : ''
              return `${prefix}${s.weight > 0 ? s.weight + 'kg' : '自重'}×${s.reps}`
            }).join(' / ')
          }
        } catch {}
      }
      lines.push(`- ${w.exercise?.name || '动作'}：${detail}`)
    }
  }

  return lines.join('\n')
}

/**
 * 读写用户最近练过的动作 ID 列表（最多保留 12 个）
 */
export function loadRecentExerciseIds() {
  const storage = getStorage()
  if (!storage) return []
  try {
    const raw = storage.get(RECENT_EXERCISES_KEY)
    if (!raw) return []
    const parsed = typeof raw === 'string' ? JSON.parse(raw) : raw
    return Array.isArray(parsed) ? parsed.filter(id => Number(id) > 0) : []
  } catch {
    return []
  }
}

export function recordRecentExerciseIds(ids) {
  const storage = getStorage()
  if (!storage || !Array.isArray(ids) || ids.length === 0) return
  const prev = loadRecentExerciseIds()
  const merged = []
  const seen = new Set()
  for (const id of [...ids, ...prev]) {
    const n = Number(id)
    if (n > 0 && !seen.has(n)) {
      seen.add(n)
      merged.push(n)
    }
    if (merged.length >= 12) break
  }
  try {
    storage.set(RECENT_EXERCISES_KEY, JSON.stringify(merged))
  } catch {}
}

/**
 * 判断当前训练内容相对于来源自定义模板是否发生结构性改动（动作/顺序/组数/休息时长）
 */
export function hasTemplateChanged(originalTpl, sessionItems) {
  if (!originalTpl || !Array.isArray(originalTpl.exercises) || !Array.isArray(sessionItems)) {
    return false
  }
  const orig = originalTpl.exercises
  if (orig.length !== sessionItems.length) return true
  for (let i = 0; i < orig.length; i++) {
    const o = orig[i]
    const cur = sessionItems[i]
    if (!cur || !cur.exercise) return true
    if (Number(o.exercise_id) !== Number(cur.exercise.id)) return true
    if (Number(o.default_sets || 3) !== Number((cur.sets || []).length)) return true
    if (Number(o.rest_time || 90) !== Number(cur.restTime || 90)) return true
  }
  return false
}

const MUSCLE_RECOVERY_GROUPS = [
  { key: '胸部', short: '胸', color: '#FA114F', recoverHours: 60 },
  { key: '背部', short: '背', color: '#007AFF', recoverHours: 60 },
  { key: '腿部', short: '腿', color: '#AF52DE', recoverHours: 72 },
  { key: '肩部', short: '肩', color: '#FF9500', recoverHours: 48 },
  { key: '手臂', short: '臂', color: '#34C759', recoverHours: 48 },
  { key: '核心', short: '核', color: '#00C7BE', recoverHours: 36 }
]

/**
 * 基于历史训练记录推算 6 大主肌群当前的疲劳/恢复百分比（用于训练主页辅助决策今日分化）
 */
export function computeMuscleRecovery(workouts, now = new Date()) {
  const nowMs = now instanceof Date ? now.getTime() : Date.now()
  const latestByCat = {}

  for (const w of workouts || []) {
    const rawCat = String(w?.exercise?.category || '').trim()
    const matched = MUSCLE_RECOVERY_GROUPS.find(g => g.key === rawCat || g.short === rawCat)
    if (!matched || !w.workout_date) continue
    const ts = new Date(w.workout_date).getTime()
    if (Number.isNaN(ts) || ts > nowMs + 86400000) continue
    if (!latestByCat[matched.key] || ts > latestByCat[matched.key]) {
      latestByCat[matched.key] = ts
    }
  }

  return MUSCLE_RECOVERY_GROUPS.map(g => {
    const lastTs = latestByCat[g.key]
    if (!lastTs) {
      return {
        ...g,
        percent: 100,
        status: 'ready',
        statusText: '可开练',
        agoText: '近期未练'
      }
    }
    const hours = Math.max(0, (nowMs - lastTs) / 3600000)
    const ratio = Math.min(1, hours / g.recoverHours)
    const percent = Math.max(15, Math.min(100, Math.round(15 + ratio * 85)))
    const days = Math.floor(hours / 24)
    const agoText = hours < 24 ? `${Math.max(1, Math.round(hours))}h 前` : `${days} 天前`

    let status = 'ready'
    let statusText = '已恢复'
    if (percent < 50) {
      status = 'fatigued'
      statusText = '疲劳中'
    } else if (percent < 90) {
      status = 'recovering'
      statusText = '恢复中'
    }

    return {
      ...g,
      percent,
      status,
      statusText,
      agoText
    }
  })
}

export const SCHEDULE_WEEKDAYS = [
  { key: '1', short: '一', label: '周一' },
  { key: '2', short: '二', label: '周二' },
  { key: '3', short: '三', label: '周三' },
  { key: '4', short: '四', label: '周四' },
  { key: '5', short: '五', label: '周五' },
  { key: '6', short: '六', label: '周六' },
  { key: '7', short: '日', label: '周日' }
]

/**
 * 解析服务端保存的每周训练排程 JSON（"1".."7" -> { type: 'builtin'|'custom'|'rest', id, title }）
 */
export function parseWorkoutSchedule(raw) {
  if (!raw) return {}
  if (typeof raw === 'object' && !Array.isArray(raw)) return raw
  try {
    const parsed = JSON.parse(String(raw))
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed) ? parsed : {}
  } catch {
    return {}
  }
}

/**
 * 获取指定日期（默认今天）的排程计划项，无排程返回 null
 */
export function getTodaySchedulePlan(scheduleOrRaw, refDate = new Date()) {
  const map = parseWorkoutSchedule(scheduleOrRaw)
  const day = refDate.getDay() // 0=Sun..6=Sat
  const key = day === 0 ? '7' : String(day)
  const item = map[key]
  if (!item || !item.type) return null
  return {
    dayKey: key,
    ...item
  }
}

/**
 * 定位沉浸训练模式中「下一组待完成训练」
 * 优先从 preferredEIdx 开始找本动作下一未完成组，若当前动作已全部完成则顺延到后续未完成动作，最后回绕检查前面动作
 */
export function findNextPendingSet(sessionItems = [], preferredEIdx = 0) {
  if (!Array.isArray(sessionItems) || sessionItems.length === 0) {
    return null
  }
  const n = sessionItems.length
  const start = Math.max(0, Math.min(n - 1, Number(preferredEIdx) || 0))

  const searchOrder = []
  for (let i = start; i < n; i++) searchOrder.push(i)
  for (let i = 0; i < start; i++) searchOrder.push(i)

  for (const eIdx of searchOrder) {
    const item = sessionItems[eIdx]
    const sets = item?.sets || []
    for (let sIdx = 0; sIdx < sets.length; sIdx++) {
      if (!sets[sIdx].done) {
        return {
          eIdx,
          sIdx,
          item,
          set: sets[sIdx],
          setNumber: sIdx + 1,
          totalSets: sets.length,
          allDone: false
        }
      }
    }
  }

  // 所有组都已完成
  const lastIdx = Math.max(0, Math.min(n - 1, start))
  const lastItem = sessionItems[lastIdx]
  return {
    eIdx: lastIdx,
    sIdx: Math.max(0, (lastItem?.sets?.length || 1) - 1),
    item: lastItem,
    set: lastItem?.sets?.[Math.max(0, (lastItem?.sets?.length || 1) - 1)] || null,
    setNumber: lastItem?.sets?.length || 0,
    totalSets: lastItem?.sets?.length || 0,
    allDone: true
  }
}

/**
 * 基于双渐进超负荷原则（Double Progression）根据上次正式组表现生成今日训练建议
 * - 负重动作：上次最佳正式组 ≥ 10 次 -> 建议加重（+2.5kg / +5lbs）并回调 2 次；< 10 次 -> 建议保持重量 +1 次
 * - 自重动作：建议多完成 1–2 次
 * - 计时动作：建议延长 10 秒
 */
export function computeOverloadSuggestion(history, unit = 'kg', isTimed = false) {
  if (!history || !Array.isArray(history.last_sets) || history.last_sets.length === 0) {
    return null
  }
  const working = history.last_sets.filter(s => normalizeSetType(s?.set_type) !== 'warmup' && Number(s?.reps) > 0)
  const pool = working.length > 0 ? working : history.last_sets.filter(s => Number(s?.reps) > 0)
  if (pool.length === 0) return null

  // 取上次最重（同等重量取最多次数）的代表性正式组
  let ref = pool[0]
  for (const s of pool.slice(1)) {
    const sw = Number(s.weight) || 0
    const rw = Number(ref.weight) || 0
    if (sw > rw || (sw === rw && (Number(s.reps) || 0) > (Number(ref.reps) || 0))) {
      ref = s
    }
  }

  const refKg = Number(ref.weight) || 0
  const refReps = parseInt(ref.reps, 10) || 0
  if (refReps <= 0) return null

  if (isTimed) {
    const nextSec = refReps + 10
    return {
      mode: 'duration',
      targetWeight: refKg > 0 ? kgToDisplay(refKg, unit) : '0',
      targetReps: String(nextSec),
      label: `建议延长至 ${nextSec}秒 (+10s)`,
      reason: `上次 ${refReps}秒`
    }
  }

  if (refKg <= 0) {
    const nextReps = refReps + (refReps >= 15 ? 2 : 1)
    return {
      mode: 'reps',
      targetWeight: '0',
      targetReps: String(nextReps),
      label: `建议自重 × ${nextReps}次 (+${nextReps - refReps})`,
      reason: `上次自重 × ${refReps}`
    }
  }

  const refDisplay = parseFloat(kgToDisplay(refKg, unit)) || 0
  const step = unit === 'lbs' ? 5 : 2.5
  if (refReps >= 10) {
    const nextW = Math.round((refDisplay + step) * 10) / 10
    const nextR = Math.max(6, refReps - 2)
    return {
      mode: 'weight',
      targetWeight: String(nextW),
      targetReps: String(nextR),
      label: `建议加重 ${nextW}${unit} × ${nextR}次`,
      reason: `上次 ${refDisplay}${unit}×${refReps} 已达标`
    }
  }

  const nextR = refReps + 1
  return {
    mode: 'reps',
    targetWeight: String(refDisplay),
    targetReps: String(nextR),
    label: `建议冲刺 ${refDisplay}${unit} × ${nextR}次`,
    reason: `上次 ${refDisplay}${unit}×${refReps}`
  }
}

/**
 * 从动作名称或器械字段推断主要器械类型（用于铁馆高峰期同肌群换器械推荐）
 */
export function inferEquipmentType(exercise = {}) {
  const text = `${exercise?.name || ''} ${exercise?.equipment || ''}`
  if (/史密斯/.test(text)) return '史密斯'
  if (/杠铃|卧推架|深蹲架|硬拉/.test(text)) return '杠铃'
  if (/哑铃|壶铃/.test(text)) return '哑铃'
  if (/绳索|龙门架|滑轮|高位下拉|面拉/.test(text)) return '绳索'
  if (/器械|坐姿推胸|哈克|腿举|倒蹬|蝴蝶机|倒立蹬|腿屈伸|腿弯举/.test(text)) return '固定器械'
  if (/俯卧撑|引体|双杠|平板支撑|卷腹|悬垂|自重|波比/.test(text)) return '自重'
  return '其他'
}

/**
 * 铁馆高峰期「同肌群换器械」智能替补推荐
 * 优先推荐：同目标肌群 + 不同器械的动作，其次补充同肌群其他动作，排除当前动作本身。
 */
export function recommendAlternativeExercises(currentExercise, allExercises = [], limit = 8) {
  if (!currentExercise || !Array.isArray(allExercises) || allExercises.length === 0) {
    return []
  }
  const curId = currentExercise.id
  const curCat = currentExercise.category || ''
  const curEquip = inferEquipmentType(currentExercise)

  const sameCatDiffEquip = []
  const sameCatSameEquip = []

  for (const ex of allExercises) {
    if (!ex || ex.id === curId) continue
    if (curCat && ex.category !== curCat) continue
    const eq = inferEquipmentType(ex)
    const enriched = { ...ex, _equipLabel: eq }
    if (eq !== curEquip) {
      sameCatDiffEquip.push(enriched)
    } else {
      sameCatSameEquip.push(enriched)
    }
  }

  return [...sameCatDiffEquip, ...sameCatSameEquip].slice(0, limit)
}
