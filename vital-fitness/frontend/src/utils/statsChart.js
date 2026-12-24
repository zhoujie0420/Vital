/**
 * 数据统计图表与连续打卡辅助工具（兼容 H5 与微信小程序）
 */

const MUSCLE_COLORS = {
  '胸': '#FA114F',
  '胸部': '#FA114F',
  '背': '#007AFF',
  '背部': '#007AFF',
  '腿': '#34C759',
  '腿部': '#34C759',
  '肩': '#FF9500',
  '肩部': '#FF9500',
  '手臂': '#AF52DE',
  '核心': '#00C7BE',
  '其他': '#8E8E93'
}

export const BODY_MEASUREMENT_FIELDS = [
  { key: 'body_fat', label: '体脂率', unit: '%', color: '#FF9500', placeholder: '如 16.5' },
  { key: 'waist', label: '腰围', unit: 'cm', color: '#FA114F', placeholder: '如 78.5' },
  { key: 'chest', label: '胸围', unit: 'cm', color: '#007AFF', placeholder: '如 98.0' },
  { key: 'arm', label: '臂围', unit: 'cm', color: '#AF52DE', placeholder: '如 36.0' },
  { key: 'hip', label: '臀围', unit: 'cm', color: '#34C759', placeholder: '如 95.0' },
  { key: 'thigh', label: '大腿围', unit: 'cm', color: '#00C7BE', placeholder: '如 56.0' }
]

/**
 * 从按时间倒序的体重记录中提取每项围度的最新值及与上次测量的差值
 * @param {Array<Object>} descRecords 按 record_date 倒序排列的记录
 */
export function extractLatestMeasurements(descRecords = []) {
  const result = []
  for (const field of BODY_MEASUREMENT_FIELDS) {
    let latest = null
    let prev = null
    for (const r of descRecords) {
      const val = Number(r?.[field.key] || 0)
      if (val > 0) {
        if (latest === null) {
          latest = val
        } else {
          prev = val
          break
        }
      }
    }
    if (latest !== null) {
      const delta = prev !== null ? Math.round((latest - prev) * 10) / 10 : null
      result.push({
        ...field,
        value: latest,
        delta
      })
    }
  }
  return result
}

/**
 * 安全格式化 YYYY-MM-DD 为 M/D（避免时区偏移）
 */
export function formatShortDate(dateStr) {
  if (!dateStr) return ''
  const clean = String(dateStr).slice(0, 10)
  const parts = clean.split('-')
  if (parts.length === 3) {
    const m = parseInt(parts[1], 10)
    const d = parseInt(parts[2], 10)
    if (!Number.isNaN(m) && !Number.isNaN(d)) return `${m}/${d}`
  }
  const dt = new Date(dateStr)
  if (Number.isNaN(dt.getTime())) return ''
  return `${dt.getMonth() + 1}/${dt.getDate()}`
}

/**
 * 格式化训练容量显示
 */
export function formatVolume(vol) {
  const n = Number(vol || 0)
  if (!Number.isFinite(n) || n <= 0) return '0 kg'
  if (n >= 10000) return `${(Math.round(n / 100) / 10).toFixed(1)}k kg`
  return `${Math.round(n).toLocaleString()} kg`
}

/**
 * 获取肌群语义色
 */
export function getMuscleColor(category) {
  const key = String(category || '').trim()
  return MUSCLE_COLORS[key] || MUSCLE_COLORS[key.replace(/部$/, '')] || MUSCLE_COLORS['其他']
}

/**
 * 计算 30 天热力格子强度等级 (0-3)
 */
export function getStreakLevel(workouts) {
  const n = Number(workouts || 0)
  if (n <= 0) return 0
  if (n === 1) return 1
  if (n === 2) return 2
  return 3
}

/**
 * 生成未登录或空态时的 30 天占位日期数组
 */
export function buildFallback30Days(now = new Date()) {
  const list = []
  const base = new Date(now.getFullYear(), now.getMonth(), now.getDate())
  for (let i = 29; i >= 0; i--) {
    const d = new Date(base)
    d.setDate(base.getDate() - i)
    const y = d.getFullYear()
    const m = String(d.getMonth() + 1).padStart(2, '0')
    const day = String(d.getDate()).padStart(2, '0')
    list.push({ date: `${y}-${m}-${day}`, workouts: 0, active: false })
  }
  return list
}

function escapeXml(str) {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

function formatTickValue(val) {
  if (!Number.isFinite(val)) return '0'
  if (Math.abs(val) >= 1000) return `${(val / 1000).toFixed(1)}k`
  if (Math.abs(val - Math.round(val)) < 0.05) return String(Math.round(val))
  return val.toFixed(1)
}

/**
 * 计算平滑曲线 SVG path（Catmull-Rom 转三次贝塞尔，并限制过冲）
 */
function buildSmoothPath(coords) {
  if (coords.length === 0) return ''
  if (coords.length === 1) return `M ${coords[0].x.toFixed(1)} ${coords[0].y.toFixed(1)}`
  if (coords.length === 2) {
    return `M ${coords[0].x.toFixed(1)} ${coords[0].y.toFixed(1)} L ${coords[1].x.toFixed(1)} ${coords[1].y.toFixed(1)}`
  }
  let d = `M ${coords[0].x.toFixed(1)} ${coords[0].y.toFixed(1)}`
  for (let i = 0; i < coords.length - 1; i++) {
    const p0 = coords[Math.max(0, i - 1)]
    const p1 = coords[i]
    const p2 = coords[i + 1]
    const p3 = coords[Math.min(coords.length - 1, i + 2)]

    const cp1x = p1.x + (p2.x - p0.x) / 6
    const cp1y = p1.y + (p2.y - p0.y) / 6
    const cp2x = p2.x - (p3.x - p1.x) / 6
    const cp2y = p2.y - (p3.y - p1.y) / 6

    d += ` C ${cp1x.toFixed(1)} ${cp1y.toFixed(1)}, ${cp2x.toFixed(1)} ${cp2y.toFixed(1)}, ${p2.x.toFixed(1)} ${p2.y.toFixed(1)}`
  }
  return d
}

/**
 * 构建跨端折线图 SVG Data URI（使用浅/深色双适应中性网格与语义主色）
 * @param {Array<{label: string, value: number}>} points
 * @param {Object} options
 * @returns {string}
 */
export function buildLineChartSvg(points, options = {}) {
  const valid = (points || []).filter(p => p && Number.isFinite(Number(p.value)))
  if (valid.length === 0) return ''

  const width = options.width || 620
  const height = options.height || 260
  const color = options.color || '#FA114F'
  const unit = options.unit || ''
  const padLeft = 64
  const padRight = 24
  const padTop = 34
  const padBottom = 42
  const plotW = width - padLeft - padRight
  const plotH = height - padTop - padBottom

  const values = valid.map(p => Number(p.value))
  const hasTarget = options.targetLine && Number(options.targetLine.value) > 0
  const targetVal = hasTarget ? Number(options.targetLine.value) : null
  const allVals = hasTarget ? [...values, targetVal] : values
  let minVal = Math.min(...allVals)
  let maxVal = Math.max(...allVals)

  if (maxVal === minVal) {
    const delta = maxVal === 0 ? 10 : Math.max(Math.abs(maxVal) * 0.12, 2)
    minVal = Math.max(0, minVal - delta)
    maxVal = maxVal + delta
  } else {
    const span = maxVal - minVal
    minVal = Math.max(0, minVal - span * 0.14)
    maxVal = maxVal + span * 0.14
  }
  const range = maxVal - minVal || 1
  const midVal = (minVal + maxVal) / 2

  const coords = valid.map((p, idx) => {
    const x = valid.length === 1
      ? padLeft + plotW / 2
      : padLeft + (idx / (valid.length - 1)) * plotW
    const y = padTop + plotH - ((Number(p.value) - minVal) / range) * plotH
    return { x, y, label: p.label || '', value: Number(p.value) }
  })

  const linePath = buildSmoothPath(coords)
  const baselineY = padTop + plotH
  const areaPath = coords.length >= 2
    ? `${linePath} L ${coords[coords.length - 1].x.toFixed(1)} ${baselineY.toFixed(1)} L ${coords[0].x.toFixed(1)} ${baselineY.toFixed(1)} Z`
    : ''

  // Y 轴 3 条水平参考线
  const yTicks = [
    { y: padTop, text: formatTickValue(maxVal) },
    { y: padTop + plotH / 2, text: formatTickValue(midVal) },
    { y: baselineY, text: formatTickValue(minVal) }
  ]

  const gridSvg = yTicks.map(t =>
    `<line x1="${padLeft}" y1="${t.y.toFixed(1)}" x2="${width - padRight}" y2="${t.y.toFixed(1)}" stroke="rgba(142,142,147,0.22)" stroke-width="1" stroke-dasharray="4 4"/>` +
    `<text x="${padLeft - 10}" y="${(t.y + 4).toFixed(1)}" text-anchor="end" fill="#8E8E93" font-size="18" font-family="-apple-system, BlinkMacSystemFont, sans-serif">${escapeXml(t.text)}</text>`
  ).join('')

  // X 轴标签（最多显示 4 个避免重叠）
  const xLabelIndices = new Set()
  if (coords.length <= 4) {
    coords.forEach((_, idx) => xLabelIndices.add(idx))
  } else {
    xLabelIndices.add(0)
    xLabelIndices.add(Math.floor((coords.length - 1) / 3))
    xLabelIndices.add(Math.floor(((coords.length - 1) * 2) / 3))
    xLabelIndices.add(coords.length - 1)
  }

  const xLabelsSvg = Array.from(xLabelIndices).map(idx => {
    const c = coords[idx]
    let anchor = 'middle'
    if (idx === 0 && coords.length > 1) anchor = 'start'
    if (idx === coords.length - 1 && coords.length > 1) anchor = 'end'
    return `<text x="${c.x.toFixed(1)}" y="${(height - 10).toFixed(1)}" text-anchor="${anchor}" fill="#8E8E93" font-size="18" font-family="-apple-system, BlinkMacSystemFont, sans-serif">${escapeXml(c.label)}</text>`
  }).join('')

  // 数据点（点数较多时仅高亮首尾和最高点，减少杂乱）
  let peakIdx = 0
  values.forEach((v, idx) => {
    if (v >= values[peakIdx]) peakIdx = idx
  })
  const lastIdx = coords.length - 1
  const dotsSvg = coords.map((c, idx) => {
    const isLast = idx === lastIdx
    const isPeak = idx === peakIdx
    if (coords.length > 16 && !isLast && !isPeak && idx !== 0) return ''
    if (isLast) {
      return `<circle cx="${c.x.toFixed(1)}" cy="${c.y.toFixed(1)}" r="10" fill="${color}" fill-opacity="0.22"/>` +
        `<circle cx="${c.x.toFixed(1)}" cy="${c.y.toFixed(1)}" r="5.5" fill="${color}" stroke="#FFFFFF" stroke-width="2.5"/>`
    }
    return `<circle cx="${c.x.toFixed(1)}" cy="${c.y.toFixed(1)}" r="4" fill="${color}" stroke="#FFFFFF" stroke-width="2"/>`
  }).join('')

  // 最新值标签（右上/节点上方防裁切）
  const lastPt = coords[lastIdx]
  const labelText = `${formatTickValue(lastPt.value)}${unit ? ' ' + unit : ''}`
  const labelAnchor = lastPt.x > width - 110 ? 'end' : (lastPt.x < padLeft + 60 ? 'start' : 'middle')
  const labelY = lastPt.y < padTop + 26 ? lastPt.y + 26 : lastPt.y - 14
  const lastTagSvg = `<text x="${lastPt.x.toFixed(1)}" y="${labelY.toFixed(1)}" text-anchor="${labelAnchor}" fill="${color}" font-size="19" font-weight="700" font-family="-apple-system, BlinkMacSystemFont, sans-serif">${escapeXml(labelText)}</text>`

  // 目标参考线（如目标体重虚线 + 标签）
  let targetLineSvg = ''
  if (hasTarget) {
    const ty = padTop + plotH - ((targetVal - minVal) / range) * plotH
    const tColor = options.targetLine.color || '#FF9500'
    const tText = options.targetLine.label || `目标 ${formatTickValue(targetVal)}${unit ? ' ' + unit : ''}`
    const tLabelY = ty < padTop + 22 ? ty + 18 : ty - 8
    targetLineSvg =
      `<line x1="${padLeft}" y1="${ty.toFixed(1)}" x2="${width - padRight}" y2="${ty.toFixed(1)}" stroke="${tColor}" stroke-width="2" stroke-dasharray="8 6" stroke-opacity="0.88"/>` +
      `<text x="${padLeft + 8}" y="${tLabelY.toFixed(1)}" text-anchor="start" fill="${tColor}" font-size="17" font-weight="600" font-family="-apple-system, BlinkMacSystemFont, sans-serif">${escapeXml(tText)}</text>`
  }

  const gradId = 'g' + color.replace(/[^a-zA-Z0-9]/g, '')
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}">` +
    `<defs><linearGradient id="${gradId}" x1="0" y1="0" x2="0" y2="1">` +
    `<stop offset="0%" stop-color="${color}" stop-opacity="0.28"/>` +
    `<stop offset="100%" stop-color="${color}" stop-opacity="0.01"/>` +
    `</linearGradient></defs>` +
    gridSvg +
    targetLineSvg +
    (areaPath ? `<path d="${areaPath}" fill="url(#${gradId})"/>` : '') +
    (coords.length >= 2 ? `<path d="${linePath}" fill="none" stroke="${color}" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round"/>` : '') +
    dotsSvg +
    lastTagSvg +
    xLabelsSvg +
    `</svg>`

  return 'data:image/svg+xml;utf8,' + encodeURIComponent(svg)
}

/**
 * 基于体重记录（任意顺序）计算最近 7 日均值、上一 7 日均值与周均变化率，平滑日常水分波动
 * @param {Array<{ weight: number, record_date: string }>} records
 */
export function computeWeightTrendSummary(records = []) {
  const valid = (records || [])
    .map(r => {
      const w = Number(r?.weight)
      const t = new Date(r?.record_date || 0).getTime()
      return Number.isFinite(w) && w > 0 && Number.isFinite(t) && t > 0 ? { weight: w, ts: t } : null
    })
    .filter(Boolean)
    .sort((a, b) => b.ts - a.ts)

  if (valid.length === 0) return null

  const latestTs = valid[0].ts
  const DAY_MS = 24 * 60 * 60 * 1000
  const recent7 = valid.filter(r => latestTs - r.ts < 7 * DAY_MS)
  const prev7 = valid.filter(r => latestTs - r.ts >= 7 * DAY_MS && latestTs - r.ts < 14 * DAY_MS)

  const avg = (arr) => Math.round((arr.reduce((s, r) => s + r.weight, 0) / arr.length) * 10) / 10
  const avg7 = avg(recent7)
  const prevAvg7 = prev7.length > 0 ? avg(prev7) : null

  let weeklyDelta = null
  if (prevAvg7 !== null) {
    weeklyDelta = Math.round((avg7 - prevAvg7) * 10) / 10
  } else if (valid.length >= 2) {
    const oldest = valid[valid.length - 1]
    const spanDays = Math.max(1, (latestTs - oldest.ts) / DAY_MS)
    if (spanDays >= 2) {
      weeklyDelta = Math.round(((valid[0].weight - oldest.weight) / spanDays) * 7 * 10) / 10
    }
  }

  return {
    latest: Math.round(valid[0].weight * 10) / 10,
    avg7,
    prevAvg7,
    recentCount: recent7.length,
    weeklyDelta,
    minWeight: Math.round(Math.min(...valid.map(r => r.weight)) * 10) / 10,
    maxWeight: Math.round(Math.max(...valid.map(r => r.weight)) * 10) / 10
  }
}

/**
 * 根据当前体重（或 7 日均值）、目标体重与周均变化趋势，预估达成目标所需周数与日期（Goal ETA）
 * @param {{ currentWeight: number, targetWeight: number, weeklyDelta: number|null, refDate?: Date }} params
 * @returns {{ status: 'reached'|'on_track'|'off_track'|'insufficient', weeks: number, etaDate: string, text: string }}
 */
export function estimateWeightGoalETA({ currentWeight, targetWeight, weeklyDelta, refDate = new Date() } = {}) {
  const cur = Number(currentWeight) || 0
  const target = Number(targetWeight) || 0
  if (cur <= 0 || target <= 0) {
    return { status: 'insufficient', weeks: 0, etaDate: '', text: '' }
  }

  const diff = Math.round((target - cur) * 10) / 10
  if (Math.abs(diff) <= 0.2) {
    return { status: 'reached', weeks: 0, etaDate: '', text: '已达成目标体重，继续保持当前节律' }
  }

  if (weeklyDelta === null || weeklyDelta === undefined || Math.abs(Number(weeklyDelta)) < 0.05) {
    return { status: 'insufficient', weeks: 0, etaDate: '', text: '连续记录 1 周以上后将自动预估达标时间' }
  }

  const rate = Number(weeklyDelta)
  // 方向是否一致（减脂需 rate < 0，增重需 rate > 0）
  if (diff * rate <= 0) {
    return {
      status: 'off_track',
      weeks: 0,
      etaDate: '',
      text: diff < 0 ? '近期周均呈上升趋势，可微调热量缺口' : '近期周均呈下降趋势，可适当增加碳水与热量'
    }
  }

  const weeks = Math.min(104, Math.max(1, Math.ceil(Math.abs(diff) / Math.abs(rate))))
  const eta = new Date(refDate)
  eta.setDate(eta.getDate() + weeks * 7)
  const etaDate = `${eta.getFullYear()}年${eta.getMonth() + 1}月${eta.getDate()}日`
  return {
    status: 'on_track',
    weeks,
    etaDate,
    text: `按当前周均 ${rate > 0 ? '+' : ''}${rate}kg 趋势，预计约 ${weeks} 周后达成（${etaDate}）`
  }
}

/**
 * 减载周智能提醒（Deload Radar）
 * 根据连续高强度达标周数、本周容量增幅与总组数，温和提醒是否安排 1 周减载恢复。
 * @param {{ weeklyReport?: object|null, weeklyStreak?: number }} params
 * @returns {{ shouldSuggest: boolean, title: string, reason: string, tips: string[] }}
 */
export function evaluateDeloadNeed({ weeklyReport = null, weeklyStreak = 0 } = {}) {
  const streak = Number(weeklyStreak) || 0
  const sets = Number(weeklyReport?.total_sets) || 0
  const volChange = Number(weeklyReport?.volume_change_pct) || 0

  if (streak >= 4 && sets >= 30) {
    return {
      shouldSuggest: true,
      title: '建议下周安排 1 次减载周（Deload）',
      reason: `你已连续 ${streak} 周达成训练目标（本周 ${sets} 组），中枢神经与关节疲劳逐步累积。`,
      tips: [
        '保持原有训练频率与动作模式，总组数减半（例如 4 组改为 2 组）',
        '工作重量降至平时的 70%–75%，离力竭保留 3–4 次余量',
        '蛋白质保持正常摄入，利用这 1 周让肌肉与肌腱超量恢复'
      ]
    }
  }

  if (volChange >= 25 && sets >= 45) {
    return {
      shouldSuggest: true,
      title: '本周容量跳升较快，注意恢复节奏',
      reason: `本周有效训练容量环比上涨 ${volChange}%（累计 ${sets} 组），短期负荷增幅偏高。`,
      tips: [
        '若下周感觉热身组偏沉或睡眠变差，可主动安排 1 周减载',
        '优先保证大肌群间隔 48–72 小时恢复与充足睡眠'
      ]
    }
  }

  return { shouldSuggest: false, title: '', reason: '', tips: [] }
}
