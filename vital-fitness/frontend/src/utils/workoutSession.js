/**
 * 实时训练会话工具函数与分化模板
 */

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
 * 格式化计时器 MM:SS 或 HH:MM:SS
 * @param {number} totalSeconds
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
 * @param {number} totalSeconds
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
 * 计算当前实时训练会话的有效组数、完成组数与总训练容量
 * @param {Array<{ sets: Array<{ weight: string|number, reps: string|number, done?: boolean }> }>} items
 */
export function computeSessionStats(items) {
  let validSets = 0
  let doneSets = 0
  let totalVolume = 0

  for (const item of items || []) {
    for (const s of item.sets || []) {
      const w = s.weight === '' || s.weight === null || s.weight === undefined ? 0 : parseFloat(s.weight)
      const r = parseInt(s.reps, 10)
      if (!Number.isNaN(w) && w >= 0 && !Number.isNaN(r) && r > 0) {
        validSets++
        totalVolume += w * r
        if (s.done) doneSets++
      }
    }
  }

  return {
    validSets,
    doneSets,
    totalVolume: Math.round(totalVolume * 10) / 10
  }
}

/**
 * 生成可一键复制分享的训练战报文本
 * @param {object} summary - 后端返回的 WorkoutSessionSummary
 */
export function buildWorkoutReportText(summary) {
  if (!summary) return ''
  const dateStr = summary.workout_date ? String(summary.workout_date).slice(0, 10) : ''
  const lines = [
    `🏋️ Vital Fitness 训练战报 · ${summary.session_title || '自由训练'}`,
    `日期：${dateStr}  |  时长：${formatDurationLabel(summary.duration_seconds)}`,
    `汇总：${summary.exercise_count} 个动作 · ${summary.total_sets} 组 · 总容量 ${summary.total_volume} kg`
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
            detail = arr.map(s => `${s.weight > 0 ? s.weight + 'kg' : '自重'}×${s.reps}`).join(' / ')
          }
        } catch {}
      }
      lines.push(`- ${w.exercise?.name || '动作'}：${detail}`)
    }
  }

  return lines.join('\n')
}
