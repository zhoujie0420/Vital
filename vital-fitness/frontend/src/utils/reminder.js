/**
 * 微信小程序一次性订阅消息提醒工具（训练日提醒预埋）
 * 在小程序后台申请模板后，将模板 ID 填入 WORKOUT_REMINDER_TMPL_ID 即可直接生效；
 * 未配置模板 ID 或在 H5 端时自动优雅降级，不报错、不打断用户操作。
 */

const REMINDER_PREF_KEY = 'vital_reminder_prefs_v1'

// 微信公众平台「一次性订阅消息」模板 ID（配置后小程序端自动弹窗授权）
export const WORKOUT_REMINDER_TMPL_ID = ''

export function getReminderPrefs() {
  const defaults = { enabled: false, time: '18:30' }
  try {
    if (typeof uni !== 'undefined' && typeof uni.getStorageSync === 'function') {
      const raw = uni.getStorageSync(REMINDER_PREF_KEY)
      const parsed = typeof raw === 'string' ? JSON.parse(raw) : raw
      if (parsed && typeof parsed === 'object') {
        return {
          enabled: Boolean(parsed.enabled),
          time: typeof parsed.time === 'string' && parsed.time ? parsed.time : '18:30'
        }
      }
    }
  } catch (e) {}
  return defaults
}

export function saveReminderPrefs(patch = {}) {
  const next = { ...getReminderPrefs(), ...patch }
  try {
    if (typeof uni !== 'undefined' && typeof uni.setStorageSync === 'function') {
      uni.setStorageSync(REMINDER_PREF_KEY, JSON.stringify(next))
    }
  } catch (e) {}
  return next
}

/**
 * 触发微信小程序一次性订阅消息授权
 * @param {string} [tmplId=WORKOUT_REMINDER_TMPL_ID]
 * @returns {Promise<{ ok: boolean, reason: string }>}
 */
export function requestWorkoutReminderSubscribe(tmplId = WORKOUT_REMINDER_TMPL_ID) {
  return new Promise((resolve) => {
    if (!tmplId) {
      resolve({ ok: false, reason: 'template_unconfigured' })
      return
    }
    if (typeof uni === 'undefined' || typeof uni.requestSubscribeMessage !== 'function') {
      resolve({ ok: false, reason: 'unsupported_platform' })
      return
    }
    uni.requestSubscribeMessage({
      tmplIds: [tmplId],
      success: (res) => {
        const accepted = res && res[tmplId] === 'accept'
        resolve({ ok: accepted, reason: accepted ? 'accepted' : 'rejected' })
      },
      fail: () => resolve({ ok: false, reason: 'failed' })
    })
  })
}
