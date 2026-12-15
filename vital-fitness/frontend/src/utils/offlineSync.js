/**
 * 铁馆弱网 / 断网离线训练同步队列
 * 当训练完成提交遭遇断网、超时或 5xx 异常时，安全暂存至本地并在网络恢复后自动/手动补传
 */

export const OFFLINE_WORKOUT_QUEUE_KEY = 'vital_offline_workout_queue_v1'
const MAX_QUEUE_SIZE = 20

/**
 * 判断错误是否适合进入离线重试队列
 * 仅对网络故障、超时或 5xx 服务端异常暂存；401 登录过期与 4xx 参数校验错误不入队
 */
export function isRetryableSyncError(err) {
  if (!err) return true
  if (err.isNetworkError) return true
  const code = Number(err.statusCode || 0)
  if (code === 401 || (code >= 400 && code < 500)) return false
  if (code >= 500) return true
  const msg = String(err.message || err.errMsg || '').toLowerCase()
  if (msg.includes('登录已过期')) return false
  if (
    msg.includes('fail') ||
    msg.includes('timeout') ||
    msg.includes('network') ||
    msg.includes('abort') ||
    msg.includes('网络')
  ) {
    return true
  }
  return false
}

export function getPendingWorkoutSessions() {
  try {
    const raw = uni.getStorageSync(OFFLINE_WORKOUT_QUEUE_KEY)
    if (!raw) return []
    const parsed = typeof raw === 'string' ? JSON.parse(raw) : raw
    if (!Array.isArray(parsed)) return []
    return parsed.filter(item => item && item.localId && item.payload && Array.isArray(item.payload.items))
  } catch (e) {
    return []
  }
}

function saveQueue(list) {
  try {
    if (!list || list.length === 0) {
      uni.removeStorageSync(OFFLINE_WORKOUT_QUEUE_KEY)
    } else {
      uni.setStorageSync(OFFLINE_WORKOUT_QUEUE_KEY, JSON.stringify(list.slice(-MAX_QUEUE_SIZE)))
    }
  } catch (e) {}
}

export function enqueueOfflineWorkoutSession(payload, meta = {}) {
  if (!payload || !Array.isArray(payload.items) || payload.items.length === 0) {
    return null
  }
  const totalSets = payload.items.reduce((sum, it) => sum + ((it.set_details || []).length), 0)
  const item = {
    localId: `off_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`,
    createdAt: Date.now(),
    title: meta.title || payload.session_title || '自由训练',
    workoutDate: payload.workout_date || new Date().toISOString(),
    exerciseCount: payload.items.length,
    totalSets,
    durationSeconds: Number(payload.duration_seconds) || 0,
    payload
  }
  const queue = getPendingWorkoutSessions()
  queue.push(item)
  saveQueue(queue)
  return item
}

export function removePendingWorkoutSession(localId) {
  const queue = getPendingWorkoutSessions().filter(it => it.localId !== localId)
  saveQueue(queue)
  return queue
}

export function clearPendingWorkoutSessions() {
  saveQueue([])
}

/**
 * 顺序同步所有待上传的离线训练会话
 * @param {(payload: Object) => Promise<any>} submitFn 实际提交函数
 */
export async function syncPendingWorkoutSessions(submitFn) {
  const queue = getPendingWorkoutSessions()
  if (queue.length === 0) {
    return { synced: 0, failed: 0, remaining: 0, syncedIds: [] }
  }

  let synced = 0
  let failed = 0
  const syncedIds = []
  const remainingList = []

  for (let i = 0; i < queue.length; i++) {
    const item = queue[i]
    try {
      await submitFn(item.payload)
      synced++
      syncedIds.push(item.localId)
    } catch (err) {
      failed++
      remainingList.push(item)
      // 遇到登录过期或网络不可用时立即中止后续条目，保留顺序等待下次重试
      if (Number(err?.statusCode) === 401 || isRetryableSyncError(err)) {
        for (let j = i + 1; j < queue.length; j++) {
          remainingList.push(queue[j])
        }
        break
      }
    }
  }

  saveQueue(remainingList)
  return {
    synced,
    failed,
    remaining: remainingList.length,
    syncedIds
  }
}
