/**
 * 游客态示例数据预览（Onboarding Value-First）
 * 让未登录的新用户在首屏直观看到三环进度、周达标点阵、碳循环营养额度与趋势图，
 * 避免面对一片 0 与空白图表跳失。
 */

const DEMO_PREF_KEY = 'vital_guest_demo_disabled_v1'

export function isGuestDemoEnabled() {
  try {
    if (typeof uni !== 'undefined' && typeof uni.getStorageSync === 'function') {
      return uni.getStorageSync(DEMO_PREF_KEY) !== '1'
    }
  } catch (e) {}
  return true
}

export function setGuestDemoEnabled(enabled) {
  try {
    if (typeof uni !== 'undefined' && typeof uni.setStorageSync === 'function') {
      uni.setStorageSync(DEMO_PREF_KEY, enabled ? '' : '1')
    }
  } catch (e) {}
}

function buildDemoRecent30Days(refDate = new Date()) {
  const days = []
  const today = new Date(refDate.getFullYear(), refDate.getMonth(), refDate.getDate())
  const activeOffsets = new Set([0, 2, 4, 6, 7, 9, 11, 13, 14, 16, 18, 20, 22, 24, 26, 28])
  for (let i = 29; i >= 0; i--) {
    const d = new Date(today)
    d.setDate(today.getDate() - i)
    const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
    const workouts = activeOffsets.has(i) ? (i % 6 === 0 ? 2 : 1) : 0
    days.push({ date: key, workouts, active: workouts > 0 })
  }
  return days
}

export function getGuestDemoDashboard(refDate = new Date()) {
  const recent30 = buildDemoRecent30Days(refDate)
  return {
    workout_count: 42,
    exercise_count: 196,
    today_workouts: 1,
    weekly_workouts: 3,
    weekly_workout_goal: 4,
    weekly_streak: 4,
    daily_water_goal: 2200,
    workout_schedule: JSON.stringify({
      '1': { type: 'builtin', id: 'push', title: '推日 · 胸肩三头' },
      '2': { type: 'builtin', id: 'pull', title: '拉日 · 背部二头' },
      '3': { type: 'rest', id: 'rest', title: '主动恢复日' },
      '4': { type: 'builtin', id: 'legs', title: '腿日 · 下肢核心' },
      '5': { type: 'builtin', id: 'push', title: '上肢强化日' },
      '6': { type: 'rest', id: 'rest', title: '休息日' },
      '7': { type: 'rest', id: 'rest', title: '休息日' }
    }),
    target_weight: 68.0,
    latest_weight: 71.4,
    today_calories: 1640,
    today_diet_count: 2,
    current_streak: 2,
    longest_streak: 6,
    active_days_30: recent30.filter(d => d.active).length,
    recent_30_days: recent30
  }
}

export function getGuestDemoTodayDiet() {
  return [
    { id: 'demo_1', meal_type: 'breakfast', total_calories: 560, protein: 38, carbs: 64, fat: 15 },
    { id: 'demo_2', meal_type: 'lunch', total_calories: 1080, protein: 76, carbs: 112, fat: 29 }
  ]
}

export function getGuestDemoTargets() {
  return { calories: 2150, protein: 160, carbs: 240, fat: 60 }
}

export function getGuestDemoWeeklyReport(refDate = new Date()) {
  const d = new Date(refDate)
  const end = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
  const startDate = new Date(d)
  startDate.setDate(d.getDate() - 6)
  const start = `${startDate.getFullYear()}-${String(startDate.getMonth() + 1).padStart(2, '0')}-${String(startDate.getDate()).padStart(2, '0')}`
  return {
    week_start: start,
    week_end: end,
    sessions: 3,
    prev_sessions: 3,
    weekly_goal: 4,
    total_volume: 14850,
    volume_change_pct: 8.4,
    total_sets: 52,
    total_duration: 10200,
    top_muscle: '胸部',
    avg_calories: 1980,
    diet_days: 5,
    water_days: 6,
    latest_weight: 71.4,
    weight_change: -0.4
  }
}

export function getGuestDemoStats() {
  return {
    total_volume: 14850,
    total_sets: 52,
    muscle_distribution: [
      { category: '胸部', volume: 4680, sets: 16, percentage: 31.5 },
      { category: '背部', volume: 4120, sets: 14, percentage: 27.7 },
      { category: '腿部', volume: 3650, sets: 12, percentage: 24.6 },
      { category: '肩部', volume: 1520, sets: 6, percentage: 10.2 },
      { category: '手臂', volume: 880, sets: 4, percentage: 6.0 }
    ],
    weight_trend: [
      { date: '12-10', weight: 72.3 },
      { date: '12-13', weight: 72.0 },
      { date: '12-16', weight: 71.8 },
      { date: '12-19', weight: 71.6 },
      { date: '12-23', weight: 71.4 }
    ],
    target_weight: 68.0
  }
}
