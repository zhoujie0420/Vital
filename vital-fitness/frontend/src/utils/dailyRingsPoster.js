/**
 * 首页「今日三环摘要」极简 Apple 深色打卡海报 Canvas 绘制引擎（跨 H5 与微信小程序）
 */

export const DAILY_POSTER_WIDTH = 640
export const DAILY_POSTER_HEIGHT = 820

function drawRoundRect(ctx, x, y, w, h, r) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + w - r, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + r)
  ctx.lineTo(x + w, y + h - r)
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  ctx.lineTo(x + r, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - r)
  ctx.lineTo(x, y + r)
  ctx.quadraticCurveTo(x, y, x + r, y)
  ctx.closePath()
}

function drawRing(ctx, cx, cy, radius, lineWidth, pct, trackColor, activeColor) {
  const clamped = Math.max(0.03, Math.min(1, Number(pct) || 0))
  ctx.lineCap = 'round'
  ctx.lineWidth = lineWidth

  ctx.beginPath()
  ctx.strokeStyle = trackColor
  ctx.arc(cx, cy, radius, 0, Math.PI * 2)
  ctx.stroke()

  ctx.beginPath()
  ctx.strokeStyle = activeColor
  ctx.arc(cx, cy, radius, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * clamped)
  ctx.stroke()
}

export function drawDailyRingsPoster(ctx, data = {}, nickname = '') {
  const W = DAILY_POSTER_WIDTH
  const H = DAILY_POSTER_HEIGHT

  // 1. 深色 Apple Fitness 背景
  const grad = ctx.createLinearGradient(0, 0, W, H)
  grad.addColorStop(0, '#0B0F17')
  grad.addColorStop(1, '#121826')
  ctx.fillStyle = grad
  ctx.fillRect(0, 0, W, H)

  // 2. 顶部品牌与日期
  ctx.fillStyle = '#5AC8FA'
  ctx.font = 'bold 20px sans-serif'
  ctx.fillText('VITAL FITNESS · 今日状态', 48, 68)

  ctx.fillStyle = '#FFFFFF'
  ctx.font = 'bold 38px sans-serif'
  ctx.fillText(data.dateLabel || '今日打卡摘要', 48, 122)

  ctx.fillStyle = 'rgba(255,255,255,0.6)'
  ctx.font = '22px sans-serif'
  const sub = nickname ? `${nickname} · 持续记录每一次进步` : '干净克制的个人训练与饮食记录'
  ctx.fillText(sub, 48, 160)

  // 3. 中央三环主视觉卡片
  drawRoundRect(ctx, 40, 196, W - 80, 340, 28)
  ctx.fillStyle = 'rgba(255,255,255,0.06)'
  ctx.fill()

  const cx = 190
  const cy = 366
  const weeklyGoal = Math.max(1, Number(data.weeklyGoal) || 4)
  const weeklyWorkouts = Number(data.weeklyWorkouts) || 0
  const calGoal = Math.max(1, Number(data.calorieGoal) || 2000)
  const todayCal = Number(data.todayCalories) || 0
  const waterGoal = Math.max(1, Number(data.waterGoal) || 2000)
  const waterTotal = Number(data.waterTotal) || 0

  drawRing(ctx, cx, cy, 108, 22, weeklyWorkouts / weeklyGoal, 'rgba(250,17,79,0.22)', '#FA114F')
  drawRing(ctx, cx, cy, 78, 22, todayCal / calGoal, 'rgba(146,232,42,0.22)', '#92E82A')
  drawRing(ctx, cx, cy, 48, 22, waterTotal / waterGoal, 'rgba(0,212,255,0.22)', '#00D4FF')

  // 右侧三环图例数值
  const lx = 344
  const items = [
    { color: '#FA114F', label: '本周训练', val: `${weeklyWorkouts} / ${weeklyGoal} 场` },
    { color: '#92E82A', label: '今日热量', val: `${Math.round(todayCal)} / ${Math.round(calGoal)} kcal` },
    { color: '#00D4FF', label: '今日饮水', val: `${Math.round(waterTotal)} / ${Math.round(waterGoal)} ml` }
  ]
  items.forEach((it, idx) => {
    const y = 266 + idx * 96
    ctx.fillStyle = it.color
    ctx.font = 'bold 20px sans-serif'
    ctx.fillText(it.label, lx, y)
    ctx.fillStyle = '#FFFFFF'
    ctx.font = 'bold 30px sans-serif'
    ctx.fillText(it.val, lx, y + 40)
  })

  // 4. 底部 3 项核心指标卡
  const cards = [
    { label: '连续达标周数', val: `${Number(data.weeklyStreak) || 0} 周` },
    { label: '今日蛋白质', val: `${Math.round(Number(data.todayProtein) || 0)} g` },
    { label: '最新体重', val: data.latestWeight ? `${data.latestWeight} kg` : '--' }
  ]
  const cardW = (W - 80 - 24) / 3
  cards.forEach((c, idx) => {
    const x = 40 + idx * (cardW + 12)
    drawRoundRect(ctx, x, 560, cardW, 128, 22)
    ctx.fillStyle = 'rgba(255,255,255,0.06)'
    ctx.fill()
    ctx.fillStyle = 'rgba(255,255,255,0.58)'
    ctx.font = '20px sans-serif'
    ctx.fillText(c.label, x + 20, 604)
    ctx.fillStyle = '#FFFFFF'
    ctx.font = 'bold 32px sans-serif'
    ctx.fillText(c.val, x + 20, 654)
  })

  // 5. 极简底部署名
  ctx.fillStyle = 'rgba(255,255,255,0.42)'
  ctx.font = '20px sans-serif'
  ctx.fillText('Vital Fitness · 微信搜索直达', 48, H - 54)
}
