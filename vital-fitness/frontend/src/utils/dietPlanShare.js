/**
 * 饮食方案 1 带 1 搭子转发编码与解析工具（纯函数）
 */

export function buildSharedDietPlanPath(plan) {
  if (!plan) return '/pages/diet/plan'
  const m = plan.macroTargets || {}
  const params = [
    `shareName=${encodeURIComponent(String(plan.name || '饮食方案').slice(0, 24))}`,
    `shareType=${encodeURIComponent(plan.type || 'fixed')}`,
    `shareCal=${Math.round(Number(m.calories) || 0)}`,
    `shareP=${Math.round(Number(m.protein) || 0)}`,
    `shareC=${Math.round(Number(m.carbs) || 0)}`,
    `shareF=${Math.round(Number(m.fat) || 0)}`
  ]
  if (plan.templateId) {
    params.push(`shareTpl=${encodeURIComponent(plan.templateId)}`)
  }
  return `/pages/diet/plan?${params.join('&')}`
}

export function parseSharedDietPlanQuery(query = {}) {
  if (!query || (!query.shareName && !query.shareCal && !query.shareTpl)) {
    return null
  }
  const safeDecode = (v) => {
    if (!v) return ''
    try {
      return decodeURIComponent(String(v))
    } catch (e) {
      return String(v)
    }
  }
  const calories = Math.round(Number(query.shareCal) || 0)
  const protein = Math.round(Number(query.shareP) || 0)
  const carbs = Math.round(Number(query.shareC) || 0)
  const fat = Math.round(Number(query.shareF) || 0)
  const templateId = safeDecode(query.shareTpl)
  if (!templateId && calories <= 0) {
    return null
  }
  return {
    name: safeDecode(query.shareName) || '搭子分享的饮食方案',
    type: safeDecode(query.shareType) || 'fixed',
    templateId: templateId || null,
    calories,
    protein,
    carbs,
    fat
  }
}
