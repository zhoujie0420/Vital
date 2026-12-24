/**
 * 单动作「新 PR 纪念卡」Canvas 绘制引擎（Apple 深色琥珀金高光风格，跨 H5 与小程序）
 */

export const PR_POSTER_WIDTH = 640
export const PR_POSTER_HEIGHT = 760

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

export function drawPRPoster(ctx, pr = {}, nickname = '') {
  const W = PR_POSTER_WIDTH
  const H = PR_POSTER_HEIGHT

  // 1. 深色基底 + 顶部琥珀金柔光
  const grad = ctx.createLinearGradient(0, 0, W, H)
  grad.addColorStop(0, '#0D0E12')
  grad.addColorStop(0.55, '#14151C')
  grad.addColorStop(1, '#0B0C10')
  ctx.fillStyle = grad
  ctx.fillRect(0, 0, W, H)

  // 2. 顶部徽章
  drawRoundRect(ctx, 48, 52, 224, 44, 22)
  ctx.fillStyle = 'rgba(255, 184, 0, 0.16)'
  ctx.fill()
  ctx.fillStyle = '#FFB800'
  ctx.font = 'bold 20px sans-serif'
  ctx.fillText('PERSONAL RECORD', 68, 81)

  // 3. 动作名称与肌群
  ctx.fillStyle = '#FFFFFF'
  ctx.font = 'bold 46px sans-serif'
  ctx.fillText(String(pr.exercise_name || '力量突破').slice(0, 14), 48, 162)

  ctx.fillStyle = 'rgba(255,255,255,0.6)'
  ctx.font = '24px sans-serif'
  const metaParts = []
  if (pr.category) metaParts.push(pr.category)
  if (nickname) metaParts.push(nickname)
  ctx.fillText(metaParts.join(' · ') || 'Vital Fitness 力量纪录', 48, 204)

  // 4. 核心 PR 数值大卡片
  drawRoundRect(ctx, 44, 244, W - 88, 250, 28)
  ctx.fillStyle = 'rgba(255, 184, 0, 0.08)'
  ctx.fill()
  ctx.strokeStyle = 'rgba(255, 184, 0, 0.32)'
  ctx.lineWidth = 2
  ctx.stroke()

  ctx.fillStyle = '#FFB800'
  ctx.font = 'bold 22px sans-serif'
  ctx.fillText('预估极限 1RM', 80, 300)

  const est1RM = Number(pr.estimated_1rm || pr.max_weight || 0)
  ctx.fillStyle = '#FFFFFF'
  ctx.font = 'bold 92px sans-serif'
  ctx.fillText(`${est1RM}`, 76, 404)

  ctx.fillStyle = 'rgba(255,255,255,0.72)'
  ctx.font = 'bold 34px sans-serif'
  ctx.fillText('kg', 76 + ctx.measureText(`${est1RM}`).width + 14, 404)

  const subLine = pr.bw_ratio > 0
    ? `达到体重倍率 ${pr.bw_ratio}× BW`
    : '持续渐进超负荷的见证'
  ctx.fillStyle = 'rgba(255,255,255,0.68)'
  ctx.font = '22px sans-serif'
  ctx.fillText(subLine, 80, 456)

  // 5. 底部双指标卡（历史最高重量 / 累计训练次数）
  const leftW = (W - 88 - 16) / 2
  const stats = [
    { label: '历史最高重量', val: pr.max_weight > 0 ? `${pr.max_weight} kg` : '自重' },
    { label: '累计记录次数', val: pr.sessions > 0 ? `${pr.sessions} 次` : '新突破' }
  ]
  stats.forEach((st, idx) => {
    const x = 44 + idx * (leftW + 16)
    drawRoundRect(ctx, x, 520, leftW, 124, 22)
    ctx.fillStyle = 'rgba(255,255,255,0.06)'
    ctx.fill()
    ctx.fillStyle = 'rgba(255,255,255,0.56)'
    ctx.font = '20px sans-serif'
    ctx.fillText(st.label, x + 24, 564)
    ctx.fillStyle = '#FFFFFF'
    ctx.font = 'bold 34px sans-serif'
    ctx.fillText(st.val, x + 24, 616)
  })

  // 6. 极简底部署名
  ctx.fillStyle = 'rgba(255,255,255,0.42)'
  ctx.font = '20px sans-serif'
  ctx.fillText('Vital Fitness · 记录每一次突破', 48, H - 48)
}
