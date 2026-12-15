/**
 * 跨端（H5 + 微信小程序）训记 × Apple Fitness 风格训练战报海报绘制引擎
 */
import { formatDurationLabel, normalizeSetType } from './workoutSession'

export const POSTER_WIDTH = 750
export const POSTER_HEIGHT = 1160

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

function setFont(ctx, font) {
  ctx.font = font
}

function setAlign(ctx, align) {
  if (typeof ctx.setTextAlign === 'function') ctx.setTextAlign(align)
  else ctx.textAlign = align
}

function formatWorkoutLine(w) {
  const name = w?.exercise?.name || '力量动作'
  let detail = `${w.weight > 0 ? w.weight + 'kg' : '自重'} × ${w.sets || 1}组 × ${w.reps || 0}次`
  if (w.set_details) {
    try {
      const arr = JSON.parse(w.set_details)
      if (Array.isArray(arr) && arr.length > 0) {
        const preview = arr.slice(0, 4).map(s => {
          const t = normalizeSetType(s.set_type)
          const tag = t === 'warmup' ? 'W ' : t === 'dropset' ? 'D ' : t === 'failure' ? 'F ' : ''
          return `${tag}${s.weight > 0 ? s.weight + 'kg' : '自重'}×${s.reps}`
        })
        detail = preview.join('  /  ') + (arr.length > 4 ? `  +${arr.length - 4}组` : '')
      }
    } catch {}
  }
  return { name, detail }
}

/**
 * 在任意 2D Canvas Context 上绘制 750×1160 训练战报海报
 */
export function drawWorkoutPoster(ctx, summary) {
  const W = POSTER_WIDTH
  const H = POSTER_HEIGHT

  // 1. 深邃夜空渐变底色
  const bgGrad = ctx.createLinearGradient(0, 0, 0, H)
  bgGrad.addColorStop(0, '#0B1020')
  bgGrad.addColorStop(0.5, '#111622')
  bgGrad.addColorStop(1, '#090B10')
  setFill(ctx, bgGrad)
  ctx.fillRect(0, 0, W, H)

  // 顶部蓝青氛围光晕
  fillRoundRect(ctx, 48, 48, W - 96, 220, 32, 'rgba(0, 122, 255, 0.14)')

  // 2. 品牌顶栏
  setAlign(ctx, 'left')
  setFill(ctx, '#409CFF')
  setFont(ctx, '600 24px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText('VITAL FITNESS · 训练战报', 84, 108)

  const dateStr = summary?.workout_date ? String(summary.workout_date).slice(0, 10) : ''
  setAlign(ctx, 'right')
  setFill(ctx, 'rgba(255,255,255,0.62)')
  setFont(ctx, '500 24px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText(dateStr, W - 84, 108)

  // 3. 训练主标题
  setAlign(ctx, 'left')
  setFill(ctx, '#FFFFFF')
  setFont(ctx, '700 50px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  const title = (summary?.session_title || '自由训练').slice(0, 14)
  ctx.fillText(title, 84, 184)

  setFill(ctx, 'rgba(255,255,255,0.58)')
  setFont(ctx, '400 24px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText('渐进超负荷 · 每一组都算数', 84, 232)

  // 4. 四个核心指标卡片 (2×2 Grid)
  const kpis = [
    { label: '训练时长', val: formatDurationLabel(summary?.duration_seconds || 0), color: '#409CFF' },
    { label: '有效容量 (kg)', val: String(Math.round(summary?.total_volume || 0)), color: '#30D158' },
    { label: '完成组数', val: `${summary?.total_sets || 0} 组`, color: '#FF9F0A' },
    { label: '训练动作', val: `${summary?.exercise_count || 0} 个`, color: '#64D2FF' }
  ]

  const cardW = (W - 96 - 24) / 2
  const cardH = 148
  const startY = 300
  kpis.forEach((k, idx) => {
    const col = idx % 2
    const row = Math.floor(idx / 2)
    const x = 48 + col * (cardW + 24)
    const y = startY + row * (cardH + 20)
    fillRoundRect(ctx, x, y, cardW, cardH, 24, 'rgba(255,255,255,0.06)')

    setAlign(ctx, 'left')
    setFill(ctx, 'rgba(255,255,255,0.56)')
    setFont(ctx, '500 22px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(k.label, x + 28, y + 48)

    setFill(ctx, k.color)
    setFont(ctx, '700 44px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(k.val, x + 28, y + 114)
  })

  let curY = startY + cardH * 2 + 52

  // 5. 新 PR 勋章区块（若有）
  const prs = summary?.new_prs || []
  if (prs.length > 0) {
    const prBoxH = 54 + Math.min(prs.length, 2) * 42
    fillRoundRect(ctx, 48, curY, W - 96, prBoxH, 22, 'rgba(255, 159, 10, 0.14)')
    setAlign(ctx, 'left')
    setFill(ctx, '#FFD60A')
    setFont(ctx, '700 24px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(`NEW PR · 打破 ${prs.length} 项个人纪录`, 76, curY + 40)

    prs.slice(0, 2).forEach((pr, idx) => {
      const txt = pr.weight > 0
        ? `${pr.exercise_name}  ${pr.weight}kg × ${pr.reps}  (1RM ${pr.estimated_1rm}kg)`
        : `${pr.exercise_name}  自重 × ${pr.reps}次`
      setFill(ctx, '#FFFFFF')
      setFont(ctx, '500 22px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
      ctx.fillText(txt.slice(0, 36), 76, curY + 80 + idx * 40)
    })
    curY += prBoxH + 24
  }

  // 6. 训练动作明细卡片
  const workouts = summary?.workouts || []
  const maxShow = prs.length > 0 ? 4 : 6
  const visible = workouts.slice(0, maxShow)
  const listH = Math.max(120, 68 + visible.length * 64 + (workouts.length > maxShow ? 30 : 0))
  fillRoundRect(ctx, 48, curY, W - 96, listH, 24, 'rgba(255,255,255,0.05)')

  setAlign(ctx, 'left')
  setFill(ctx, 'rgba(255,255,255,0.55)')
  setFont(ctx, '600 22px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText('训练内容明细', 76, curY + 42)

  visible.forEach((w, idx) => {
    const rowY = curY + 86 + idx * 62
    const { name, detail } = formatWorkoutLine(w)
    setFill(ctx, '#FFFFFF')
    setFont(ctx, '600 25px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(name.slice(0, 14), 76, rowY)

    setFill(ctx, 'rgba(255,255,255,0.58)')
    setFont(ctx, '400 20px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(detail.slice(0, 44), 76, rowY + 28)
  })

  if (workouts.length > maxShow) {
    setFill(ctx, '#409CFF')
    setFont(ctx, '500 20px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
    ctx.fillText(`还有 ${workouts.length - maxShow} 个动作已完成`, 76, curY + listH - 22)
  }

  // 7. 底部品牌签名
  setAlign(ctx, 'center')
  setFill(ctx, 'rgba(255,255,255,0.38)')
  setFont(ctx, '500 20px -apple-system, BlinkMacSystemFont, PingFang SC, sans-serif')
  ctx.fillText('Recorded with Vital Fitness · api.bodysynclab.fun', W / 2, H - 44)
}
