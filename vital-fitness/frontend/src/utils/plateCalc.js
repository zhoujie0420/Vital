/**
 * 杠铃片配重计算器与 1RM 百分比速查工具
 */

export const PLATE_SPECS_KG = [
  { weight: 25, color: '#E53935', textColor: '#FFFFFF', height: 112 },
  { weight: 20, color: '#1E88E5', textColor: '#FFFFFF', height: 108 },
  { weight: 15, color: '#FBC02D', textColor: '#1C1C1E', height: 98 },
  { weight: 10, color: '#43A047', textColor: '#FFFFFF', height: 88 },
  { weight: 5, color: '#E5E7EB', textColor: '#1C1C1E', height: 74 },
  { weight: 2.5, color: '#374151', textColor: '#FFFFFF', height: 62 },
  { weight: 1.25, color: '#9CA3AF', textColor: '#1C1C1E', height: 52 }
]

export const PLATE_SPECS_LBS = [
  { weight: 45, color: '#1E88E5', textColor: '#FFFFFF', height: 112 },
  { weight: 35, color: '#FBC02D', textColor: '#1C1C1E', height: 100 },
  { weight: 25, color: '#43A047', textColor: '#FFFFFF', height: 90 },
  { weight: 10, color: '#E5E7EB', textColor: '#1C1C1E', height: 74 },
  { weight: 5, color: '#374151', textColor: '#FFFFFF', height: 62 },
  { weight: 2.5, color: '#9CA3AF', textColor: '#1C1C1E', height: 52 }
]

export function getPlateSpecs(unit = 'kg') {
  return unit === 'lbs' ? PLATE_SPECS_LBS : PLATE_SPECS_KG
}

/**
 * 给定总重量与空杆重，贪心计算单边应挂的杠铃片组合
 */
export function calculateBarbellPlates(targetWeight, barWeight = 20, unit = 'kg') {
  const target = Math.max(0, Number(targetWeight) || 0)
  const bar = Math.max(0, Number(barWeight) || 0)
  const specs = getPlateSpecs(unit)

  if (target <= bar) {
    return {
      targetWeight: target,
      barWeight: bar,
      perSideWeight: 0,
      plates: [],
      actualWeight: bar,
      remainder: 0
    }
  }

  // 按单边重量（放大 100 倍避免浮点误差）贪心拆分
  let remainCents = Math.round(((target - bar) / 2) * 100)
  const plates = []
  let loadedSideCents = 0

  for (const spec of specs) {
    const unitCents = Math.round(spec.weight * 100)
    if (unitCents <= 0) continue
    const count = Math.floor(remainCents / unitCents)
    if (count > 0) {
      plates.push({ ...spec, count })
      remainCents -= count * unitCents
      loadedSideCents += count * unitCents
    }
  }

  const perSideWeight = Math.round(loadedSideCents) / 100
  const actualWeight = Math.round((bar + perSideWeight * 2) * 100) / 100
  const remainder = Math.round((target - actualWeight) * 100) / 100

  return {
    targetWeight: target,
    barWeight: bar,
    perSideWeight,
    plates,
    actualWeight,
    remainder
  }
}

/**
 * 反向计算：根据单边挂片数量映射与空杆重计算总重量
 */
export function computeTotalFromPlates(plateCounts, barWeight = 20) {
  const bar = Math.max(0, Number(barWeight) || 0)
  let sideTotal = 0
  for (const [weightKey, count] of Object.entries(plateCounts || {})) {
    const w = parseFloat(weightKey)
    const c = parseInt(count, 10)
    if (!Number.isNaN(w) && w > 0 && !Number.isNaN(c) && c > 0) {
      sideTotal += w * c
    }
  }
  return Math.round((bar + sideTotal * 2) * 100) / 100
}

/**
 * Epley 1RM 估算及常用训练强度百分比速查表
 */
export function buildOneRMPercentages(weight, reps) {
  const w = Number(weight) || 0
  const r = parseInt(reps, 10) || 0
  if (w <= 0 || r <= 0) {
    return { estimated1RM: 0, rows: [] }
  }
  const est1RM = r === 1
    ? Math.round(w * 10) / 10
    : Math.round(w * (1 + r / 30) * 10) / 10

  const tiers = [
    { pct: 100, repsHint: '1 次' },
    { pct: 95, repsHint: '2 次' },
    { pct: 90, repsHint: '3-4 次' },
    { pct: 85, repsHint: '5-6 次' },
    { pct: 80, repsHint: '7-8 次' },
    { pct: 75, repsHint: '9-10 次' },
    { pct: 70, repsHint: '11-12 次' }
  ]

  return {
    estimated1RM: est1RM,
    rows: tiers.map(t => ({
      pct: t.pct,
      repsHint: t.repsHint,
      weight: Math.round((est1RM * t.pct / 100) * 2) / 2 // 取整到 0.5 步进方便配重
    }))
  }
}

/**
 * 热身组递进规划器：根据正式组目标重量生成不疲劳且充分激活的热身序列
 * @param {number} workingWeight
 * @param {number} [barWeight=20]
 * @param {'kg'|'lbs'} [unit='kg']
 * @returns {Array<{ stage: string, pct: number, weight: number, reps: number, hint: string }>}
 */
export function buildWarmupSets(workingWeight, barWeight = 20, unit = 'kg') {
  const target = Number(workingWeight) || 0
  const bar = Number(barWeight) || (unit === 'lbs' ? 45 : 20)
  const step = unit === 'lbs' ? 5 : 2.5
  if (target <= bar) return []

  const roundStep = (val) => Math.max(bar, Math.round(val / step) * step)
  const rawSteps = [
    { stage: 'W1', pct: 0, weight: bar, reps: 10, hint: '空杆激活' },
    { stage: 'W2', pct: 50, weight: roundStep(target * 0.5), reps: 6, hint: '找轨迹' },
    { stage: 'W3', pct: 70, weight: roundStep(target * 0.7), reps: 4, hint: '神经募集' },
    { stage: 'W4', pct: 85, weight: roundStep(target * 0.85), reps: 2, hint: '适应重量' }
  ]
  if (target >= bar * 3) {
    rawSteps.push({ stage: 'W5', pct: 92, weight: roundStep(target * 0.92), reps: 1, hint: '冲刺前激活' })
  }

  const out = []
  const seen = new Set()
  for (const s of rawSteps) {
    if (s.weight >= target) continue
    if (seen.has(s.weight)) continue
    seen.add(s.weight)
    out.push({ ...s, stage: `W${out.length + 1}` })
  }
  return out
}
