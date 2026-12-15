/**
 * 跨端（H5 + 微信小程序）Vital Fitness 每周健身复盘海报绘制引擎
 */
import { formatDurationLabel } from './workoutSession'
import { formatVolume } from './statsChart'

export const WEEKLY_POSTER_WIDTH = 750
export const WEEKLY_POSTER_HEIGHT = 1120

function fillRoundRect(ctx, x, y, w, h, r, fillStyle) {
  const radius = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.lineTo(x + w - radius, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + radius)
  ctx.lineTo(x + w, y + h - radius)
  ctx.quadraticCurveTo(x + w, y + h, x + w - radius, y + h)
  ctx.lineTo(x + radius, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - radius)
  ctx.lineTo(x, y + radius)
  ctx.quadraticCurveTo(x, y, x + radius, y)
  ctx.closePath()
  if (typeof ctx.setFillStyle === 'function') {
    ctx.setFillStyle(fillStyle)
  } else {
    ctx.fillStyle = fillStyle
  }
  ctx.fill()
}

function setFill(ctx, color) {
  if (typeof ctx.setFillStyle === 'function') ctx.setFillStyle(color)
  else ctx.fillStyle = color
}

function setAlign(ctx, align) {
  if (typeof ctx.setTextAlign === 'function') ctx.setTextAlign(align)
  else ctx.textAlign = align
}

function setFont(ctx, font) {
  ctx.font = font
}

export function drawWeeklyReportPoster(ctx, report, nickname = '') {
  const W = WEEKLY_POSTER_WIDTH
  const H = WEEKLY_POSTER_HEIGHT
  const r = report || {}

  // 1. 深色渐变背景
  const bgGrad = ctx.createLinearGradient(0, 0, 0, H)
  bgGrad.addColorStop(0, '#0C1224')
  bgGrad.addColorStop(0.55, '#121826')
  bgGrad.addColorStop(1, '#090B10')
  setFill(ctx, bgGrad)
  ctx.fillRect(0, 0, W, H)

  // 顶部氛围卡片
  fillRoundRect(ctx, 48, 48, W - 96, 236, 32, 'rgba(52, 199, 89, 0.12)')

  // 2. 品牌顶栏
  setAlign(ctx, 'left')
  setFill(ctx, '#30D158')
  setFont(ctx, '600 24px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText('VITAL FITNESS · 每周健身复盘', 84, 108)

  const rangeStr = r.week_start && r.week_end
    ? `${String(r.week_start).slice(5)} ~ ${String(r.week_end).slice(5)}`
    : '本周汇总'
  setAlign(ctx, 'right')
  setFill(ctx, 'rgba(255,255,255,0.68)')
  setFont(ctx, '500 24px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText(rangeStr, W - 84, 108)

  // 3. 主标题与目标进度条
  const sessions = Number(r.sessions || 0)
  const goal = Math.max(1, Number(r.weekly_goal || 4))
  const goalDone = sessions >= goal

  setAlign(ctx, 'left')
  setFill(ctx, '#FFFFFF')
  setFont(ctx, '700 50px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText(`本周训练 ${sessions} / ${goal} 场`, 84, 184)

  // 达标状态胶囊
  const badgeText = goalDone ? '周目标已达成' : `距目标还差 ${goal - sessions} 场`
  const badgeBg = goalDone ? 'rgba(48, 209, 88, 0.24)' : 'rgba(64, 156, 255, 0.22)'
  const badgeColor = goalDone ? '#30D158' : '#64D2FF'
  fillRoundRect(ctx, 84, 208, 224, 44, 22, badgeBg)
  setFill(ctx, badgeColor)
  setFont(ctx, '600 22px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText(badgeText, 106, 238)

  if (nickname) {
    setAlign(ctx, 'right')
    setFill(ctx, 'rgba(255,255,255,0.52)')
    setFont(ctx, '500 22px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(`@${String(nickname).slice(0, 12)}`, W - 84, 238)
  }

  // 4. 目标进度条
  const barX = 48
  const barY = 312
  const barW = W - 96
  fillRoundRect(ctx, barX, barY, barW, 18, 9, 'rgba(255,255,255,0.08)')
  const pct = Math.max(0.04, Math.min(sessions / goal, 1))
  fillRoundRect(ctx, barX, barY, Math.round(barW * pct), 18, 9, goalDone ? '#30D158' : '#FA114F')

  // 5. 四宫格核心数据卡片 (2×2)
  const volChange = Number(r.volume_change_pct || 0)
  const volDeltaText = r.prev_volume > 0
    ? `较上周 ${volChange > 0 ? '+' : ''}${volChange}%`
    : (sessions > 0 ? '开启新一周训练' : '本周尚未开练')

  const sessionDelta = sessions - Number(r.prev_sessions || 0)
  const durationText = formatDurationLabel(Number(r.total_duration_seconds || 0))

  const cards = [
    {
      label: '本周有效容量',
      val: formatVolume(r.total_volume || 0),
      sub: volDeltaText,
      color: '#409CFF'
    },
    {
      label: '训练组数与时长',
      val: `${r.total_sets || 0} 组`,
      sub: `累计 ${durationText} · 较上周 ${sessionDelta >= 0 ? '+' : ''}${sessionDelta} 场`,
      color: '#FA114F'
    },
    {
      label: '主练肌群',
      val: r.top_muscle || '均衡训练',
      sub: sessions > 0 ? '按有效容量统计' : '等待首次训练',
      color: '#BF5AF2'
    },
    {
      label: '饮食与饮水打卡',
      val: r.avg_calories > 0 ? `${Math.round(r.avg_calories)} kcal` : '未记录',
      sub: `饮食 ${r.diet_days || 0} 天 · 饮水 ${r.water_days || 0} 天`,
      color: '#FF9F0A'
    }
  ]

  const cardW = (W - 96 - 24) / 2
  const cardH = 196
  const startY = 362

  cards.forEach((c, idx) => {
    const col = idx % 2
    const row = Math.floor(idx / 2)
    const x = 48 + col * (cardW + 24)
    const y = startY + row * (cardH + 22)
    fillRoundRect(ctx, x, y, cardW, cardH, 26, 'rgba(255,255,255,0.06)')

    setAlign(ctx, 'left')
    setFill(ctx, 'rgba(255,255,255,0.56)')
    setFont(ctx, '500 22px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(c.label, x + 28, y + 48)

    setFill(ctx, c.color)
    setFont(ctx, '700 40px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(String(c.val).slice(0, 12), x + 28, y + 114)

    setFill(ctx, 'rgba(255,255,255,0.54)')
    setFont(ctx, '400 20px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(String(c.sub).slice(0, 22), x + 28, y + 162)
  })

  // 6. 体重与身体趋势底部条
  const bodyY = startY + cardH * 2 + 54
  fillRoundRect(ctx, 48, bodyY, W - 96, 152, 26, 'rgba(0, 199, 190, 0.12)')

  setAlign(ctx, 'left')
  setFill(ctx, '#64D2FF')
  setFont(ctx, '600 22px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText('身体状态', 78, bodyY + 48)

  const latestW = Number(r.latest_weight || 0)
  const wChange = Number(r.weight_change || 0)
  const weightMain = latestW > 0 ? `${latestW} kg` : '本周暂未记录体重'
  const weightSub = latestW > 0
    ? (wChange === 0 ? '较上周体重持平' : `较上周 ${wChange > 0 ? '+' : ''}${wChange} kg`)
    : '定期记录体重，见证身材曲线变化'

  setFill(ctx, '#FFFFFF')
  setFont(ctx, '700 38px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText(weightMain, 78, bodyY + 104)

  setAlign(ctx, 'right')
  setFill(ctx, 'rgba(255,255,255,0.72)')
  setFont(ctx, '500 22px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText(weightSub, W - 78, bodyY + 100)

  // 7. 底部签名
  setAlign(ctx, 'center')
  setFill(ctx, 'rgba(255,255,255,0.38)')
  setFont(ctx, '500 20px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText('Recorded with Vital Fitness · api.bodysynclab.fun', W / 2, H - 46)
}
