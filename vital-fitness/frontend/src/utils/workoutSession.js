/**
 * 实时训练会话工具函数、训记风组类型、单位换算、日历汇总与防丢草稿持久化
 */

export const DRAFT_STORAGE_KEY = 'vital_active_workout_draft_v1'
export const KG_TO_LBS = 2.20462

export const WORKOUT_ROUTINES = [
  {
    id: 'free',
    title: '自由训练',
    subtitle: '随时按需添加动作',
    exerciseNames: []
  },
  {
    id: 'push',
    title: '推日 · 胸肩三头',
    subtitle: '卧推 / 上斜 / 推举 / 侧平举 / 绳索下压',
    exerciseNames: ['杠铃卧推', '上斜哑铃卧推', '杠铃推举', '哑铃侧平举', '绳索下压']
  },
  {
    id: 'pull',
    title: '拉日 · 背与二头',
    subtitle: '引体向上 / 高位下拉 / 杠铃划船 / 哑铃弯举',
    exerciseNames: ['引体向上', '高位下拉', '杠铃划船', '哑铃弯举']
  },
  {
    id: 'legs',
    title: '腿部与核心',
    subtitle: '杠铃深蹲 / 罗马尼亚硬拉 / 箭步蹲 / 平板支撑',
    exerciseNames: ['杠铃深蹲', '罗马尼亚硬拉', '箭步蹲', '平板支撑']
  }
]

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
