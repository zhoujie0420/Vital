/**
 * 科学 TDEE（每日总能量消耗）& 营养素目标计算 + 个人最佳 PR 荣誉墙汇总
 */

export const ACTIVITY_LEVELS = [
  { key: 'sedentary', label: '久坐少动', desc: '办公室为主，很少运动', multiplier: 1.2 },
  { key: 'light', label: '轻度训练', desc: '每周训练 1–2 次', multiplier: 1.375 },
  { key: 'moderate', label: '中度训练', desc: '每周训练 3–5 次', multiplier: 1.55 },
  { key: 'active', label: '高强度训练', desc: '每周训练 6–7 次', multiplier: 1.725 }
]

export const GOAL_MODES = [
  { key: 'cut', label: '科学减脂', desc: '热量缺口 -15%，高蛋白保肌', calFactor: 0.85, proteinPerKg: 2.0, fatRatio: 0.25 },
  { key: 'maintain', label: '维持塑形', desc: '收支平衡，体成分优化', calFactor: 1.0, proteinPerKg: 1.8, fatRatio: 0.26 },
  { key: 'bulk', label: '干净增肌', desc: '温和盈余 +12%，稳步长肌', calFactor: 1.12, proteinPerKg: 1.8, fatRatio: 0.25 }
]

/**
 * 基于 Mifflin-St Jeor 公式计算 BMR、TDEE 及每日三大营养素克数与占比
 * @param {{ gender?: number, weightKg: number, heightCm: number, age: number, activityMultiplier?: number, goalMode?: string }} input
 */
export function calculateTDEE(input = {}) {
  const weight = Number(input.weightKg) || 0
  const height = Number(input.heightCm) || 0
  const age = Math.max(12, Math.min(90, Number(input.age) || 26))
  const gender = Number(input.gender) || 0 // 1=男, 2=女, 0=通用中间值
  const multiplier = Number(input.activityMultiplier) || 1.55
  const goal = GOAL_MODES.find(g => g.key === input.goalMode) || GOAL_MODES[1]

  if (weight <= 0 || height <= 0) {
    return null
  }

  // Mifflin-St Jeor: 男 +5，女 -161，保密取中位 -78
  const offset = gender === 1 ? 5 : (gender === 2 ? -161 : -78)
  const bmr = Math.max(800, Math.round(10 * weight + 6.25 * height - 5 * age + offset))
  const tdee = Math.round(bmr * multiplier)
  const targetCalories = Math.max(1100, Math.round((tdee * goal.calFactor) / 10) * 10)

  // 蛋白质优先按体重克数，封顶 40% 总热量
  const rawProteinG = Math.round(weight * goal.proteinPerKg)
  const maxProteinG = Math.round((targetCalories * 0.4) / 4)
  const proteinG = Math.max(60, Math.min(rawProteinG, maxProteinG))

  const fatG = Math.max(30, Math.round((targetCalories * goal.fatRatio) / 9))
  const remainingCal = Math.max(120, targetCalories - proteinG * 4 - fatG * 9)
  const carbsG = Math.round(remainingCal / 4)

  const totalMacroCal = proteinG * 4 + carbsG * 4 + fatG * 9
  const proteinPct = Math.round(((proteinG * 4) / totalMacroCal) * 100)
  const fatPct = Math.round(((fatG * 9) / totalMacroCal) * 100)
  const carbsPct = Math.max(5, 100 - proteinPct - fatPct)

  return {
    bmr,
    tdee,
    targetCalories,
    goalKey: goal.key,
    goalLabel: goal.label,
    proteinG,
    carbsG,
    fatG,
    proteinPct,
    carbsPct,
    fatPct
  }
}

/**
 * 从已训练动作列表中提取个人最佳 PR 荣誉墙与三大项（卧推 / 深蹲 / 硬拉）预估 1RM 总和
 * @param {Array} trainedExercises GET /stats 返回的 trained_exercises
 * @param {number} bodyWeightKg 最新体重（用于计算相对体重倍率 ×BW）
 */
export function buildPRHallOfFame(trainedExercises = [], bodyWeightKg = 0) {
  const bw = Number(bodyWeightKg) || 0
  const valid = (trainedExercises || [])
    .filter(ex => ex && (Number(ex.estimated_1rm) > 0 || Number(ex.max_weight) > 0))
    .map(ex => {
      const e1rm = Math.round((Number(ex.estimated_1rm) || Number(ex.max_weight) || 0) * 10) / 10
      const maxW = Math.round((Number(ex.max_weight) || 0) * 10) / 10
      const bwRatio = bw >= 30 && e1rm > 0 ? Math.round((e1rm / bw) * 100) / 100 : 0
      return {
        exercise_id: ex.exercise_id,
        name: ex.name,
        category: ex.category || '其他',
        sessions: Number(ex.sessions) || 0,
        max_weight: maxW,
        estimated_1rm: e1rm,
        bw_ratio: bwRatio
      }
    })
    .sort((a, b) => b.estimated_1rm - a.estimated_1rm || b.max_weight - a.max_weight)

  const pickBigLift = (keywords) => {
    const matches = valid.filter(ex => keywords.some(k => ex.name.includes(k)))
    return matches.length > 0 ? matches[0] : null
  }

  const bench = pickBigLift(['平板杠铃卧推', '杠铃卧推', '卧推'])
  const squat = pickBigLift(['杠铃深蹲', '颈后深蹲', '深蹲'])
  const deadlift = pickBigLift(['传统硬拉', '相扑硬拉', '杠铃硬拉', '硬拉'])

  const bigThreeList = [
    { key: 'bench', label: '卧推', item: bench },
    { key: 'squat', label: '深蹲', item: squat },
    { key: 'deadlift', label: '硬拉', item: deadlift }
  ]
  const bigThreeTotal = Math.round(
    bigThreeList.reduce((sum, entry) => sum + (entry.item ? entry.item.estimated_1rm : 0), 0) * 10
  ) / 10
  const bigThreeCount = bigThreeList.filter(e => e.item).length
  const bigThreeBwRatio = bw >= 30 && bigThreeTotal > 0 ? Math.round((bigThreeTotal / bw) * 100) / 100 : 0

  return {
    totalTrackedPRs: valid.length,
    topPRs: valid.slice(0, 6),
    bigThree: {
      items: bigThreeList,
      count: bigThreeCount,
      total1RM: bigThreeTotal,
      bwRatio: bigThreeBwRatio
    }
  }
}
