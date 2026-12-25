/**
 * 训练历史数据迁移与导入解析工具（纯函数）
 * 支持 Strong / Hevy 导出的标准 CSV 格式，以及 Vital Fitness 导出的 JSON 备份摘要校验。
 */

function parseCSVLine(line) {
  const result = []
  let cur = ''
  let inQuotes = false
  for (let i = 0; i < line.length; i++) {
    const ch = line[i]
    if (ch === '"') {
      if (inQuotes && line[i + 1] === '"') {
        cur += '"'
        i++
      } else {
        inQuotes = !inQuotes
      }
    } else if ((ch === ',' || ch === ';') && !inQuotes) {
      result.push(cur.trim())
      cur = ''
    } else {
      cur += ch
    }
  }
  result.push(cur.trim())
  return result
}

/**
 * 解析 Strong / Hevy CSV 导出文本为按场次分组的训练列表
 * 兼容 Strong 列名（Date, Workout Name, Exercise Name, Weight, Reps, RPE）
 * 与 Hevy 列名（start_time, title, exercise_title, weight_kg, reps, rpe）
 *
 * @param {string} csvText
 * @returns {{ sessions: Array<{ date: string, title: string, exercises: Array<{ name: string, sets: Array<{ weight: number, reps: number, rpe?: number }> }> }>, totalSets: number }}
 */
export function parseStrongOrHevyCSV(csvText) {
  const raw = String(csvText || '').trim()
  if (!raw) return { sessions: [], totalSets: 0 }

  const lines = raw.split(/\r?\n/).filter(l => l.trim().length > 0)
  if (lines.length < 2) return { sessions: [], totalSets: 0 }

  const headers = parseCSVLine(lines[0]).map(h => h.toLowerCase().replace(/^"|"$/g, '').trim())
  const findCol = (candidates) => headers.findIndex(h => candidates.some(c => h === c || h.includes(c)))

  const idxDate = findCol(['date', 'start_time'])
  const idxTitle = findCol(['workout name', 'title'])
  const idxEx = findCol(['exercise name', 'exercise_title'])
  const idxWeight = findCol(['weight_kg', 'weight'])
  const idxReps = findCol(['reps'])
  const idxRpe = findCol(['rpe'])

  if (idxEx < 0 || idxReps < 0) {
    return { sessions: [], totalSets: 0 }
  }

  const sessionMap = new Map()
  let totalSets = 0

  for (let i = 1; i < lines.length; i++) {
    const cols = parseCSVLine(lines[i])
    const exName = (cols[idxEx] || '').trim()
    const reps = parseInt(cols[idxReps], 10) || 0
    if (!exName || reps <= 0) continue

    const rawDate = idxDate >= 0 ? (cols[idxDate] || '') : ''
    const dateMatch = rawDate.match(/(\d{4}-\d{2}-\d{2})/)
    const dateKey = dateMatch ? dateMatch[1] : new Date().toISOString().slice(0, 10)
    const title = (idxTitle >= 0 ? cols[idxTitle] : '') || '导入训练'
    const weight = idxWeight >= 0 ? Math.max(0, parseFloat(cols[idxWeight]) || 0) : 0
    const rpe = idxRpe >= 0 ? (parseFloat(cols[idxRpe]) || 0) : 0

    const sessKey = `${dateKey}__${title}`
    if (!sessionMap.has(sessKey)) {
      sessionMap.set(sessKey, { date: dateKey, title, exMap: new Map() })
    }
    const sess = sessionMap.get(sessKey)
    if (!sess.exMap.has(exName)) {
      sess.exMap.set(exName, [])
    }
    const setObj = { weight: Math.round(weight * 10) / 10, reps }
    if (rpe >= 5 && rpe <= 10) setObj.rpe = rpe
    sess.exMap.get(exName).push(setObj)
    totalSets++
  }

  const sessions = Array.from(sessionMap.values()).map(s => ({
    date: s.date,
    title: s.title,
    exercises: Array.from(s.exMap.entries()).map(([name, sets]) => ({ name, sets }))
  }))

  return { sessions, totalSets }
}

/**
 * 校验 Vital Fitness 导出的 JSON 备份文件并提取统计摘要
 */
export function parseVitalBackupJSON(jsonText) {
  try {
    const parsed = typeof jsonText === 'string' ? JSON.parse(jsonText) : jsonText
    if (!parsed || typeof parsed !== 'object') return { valid: false, error: '无效的 JSON 格式' }
    const workouts = Array.isArray(parsed.workouts) ? parsed.workouts.length : 0
    const diets = Array.isArray(parsed.diet_records) ? parsed.diet_records.length : 0
    const weights = Array.isArray(parsed.weight_records) ? parsed.weight_records.length : 0
    if (workouts === 0 && diets === 0 && weights === 0) {
      return { valid: false, error: '未检测到可导入的训练、饮食或体重记录' }
    }
    return { valid: true, workouts, diets, weights, raw: parsed }
  } catch (e) {
    return { valid: false, error: 'JSON 解析失败' }
  }
}
