/**
 * 全局训练偏好配置（本地持久化，跨训练会话生效）
 */

export const WORKOUT_PREFS_KEY = 'vital_workout_prefs_v1'

export const DEFAULT_WORKOUT_PREFS = {
  unit: 'kg', // 'kg' | 'lbs'
  defaultRestSeconds: 90, // 30 - 300
  autoStartRest: true,
  restVibrate: true,
  immersiveMode: true,
  restFullscreen: true,
  keepScreenOn: true
}

export const REST_PRESET_OPTIONS = [60, 90, 120, 150, 180]

export function sanitizeWorkoutPrefs(raw = {}) {
  const unit = raw.unit === 'lbs' ? 'lbs' : 'kg'
  const restNum = parseInt(raw.defaultRestSeconds, 10)
  const defaultRestSeconds = Number.isFinite(restNum)
    ? Math.max(15, Math.min(300, restNum))
    : DEFAULT_WORKOUT_PREFS.defaultRestSeconds
  return {
    unit,
    defaultRestSeconds,
    autoStartRest: raw.autoStartRest === undefined ? DEFAULT_WORKOUT_PREFS.autoStartRest : Boolean(raw.autoStartRest),
    restVibrate: raw.restVibrate === undefined ? DEFAULT_WORKOUT_PREFS.restVibrate : Boolean(raw.restVibrate),
    immersiveMode: raw.immersiveMode === undefined ? DEFAULT_WORKOUT_PREFS.immersiveMode : Boolean(raw.immersiveMode),
    restFullscreen: raw.restFullscreen === undefined ? DEFAULT_WORKOUT_PREFS.restFullscreen : Boolean(raw.restFullscreen),
    keepScreenOn: raw.keepScreenOn === undefined ? DEFAULT_WORKOUT_PREFS.keepScreenOn : Boolean(raw.keepScreenOn)
  }
}

export function loadWorkoutPrefs() {
  try {
    const raw = uni.getStorageSync(WORKOUT_PREFS_KEY)
    if (!raw) return { ...DEFAULT_WORKOUT_PREFS }
    const parsed = typeof raw === 'string' ? JSON.parse(raw) : raw
    return sanitizeWorkoutPrefs(parsed || {})
  } catch (e) {
    return { ...DEFAULT_WORKOUT_PREFS }
  }
}

export function saveWorkoutPrefs(patch = {}) {
  const next = sanitizeWorkoutPrefs({ ...loadWorkoutPrefs(), ...patch })
  try {
    uni.setStorageSync(WORKOUT_PREFS_KEY, JSON.stringify(next))
  } catch (e) {}
  return next
}
