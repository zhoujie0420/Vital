import { describe, it, expect, beforeEach } from 'vitest'
import {
  isRetryableSyncError,
  getPendingWorkoutSessions,
  enqueueOfflineWorkoutSession,
  removePendingWorkoutSession,
  clearPendingWorkoutSessions,
  syncPendingWorkoutSessions
} from '../offlineSync'

describe('offlineSync', () => {
  beforeEach(() => {
    clearPendingWorkoutSessions()
  })

  it('classifies network/5xx errors as retryable and 400/401 as non-retryable', () => {
    expect(isRetryableSyncError({ isNetworkError: true, message: 'request:fail' })).toBe(true)
    expect(isRetryableSyncError({ statusCode: 502, message: 'Bad Gateway' })).toBe(true)
    expect(isRetryableSyncError({ errMsg: 'request:fail timeout' })).toBe(true)
    expect(isRetryableSyncError({ statusCode: 401, message: '登录已过期' })).toBe(false)
    expect(isRetryableSyncError({ statusCode: 400, message: '参数错误' })).toBe(false)
  })

  it('enqueues, reads, and removes pending workout sessions', () => {
    const payload = {
      session_title: '推日胸肩三头',
      workout_date: '2026-12-15T10:00:00Z',
      duration_seconds: 2400,
      items: [
        { exercise_id: 1, set_details: [{ weight: 80, reps: 8 }, { weight: 80, reps: 8 }] }
      ]
    }
    const item = enqueueOfflineWorkoutSession(payload)
    expect(item).toBeTruthy()
    expect(item.exerciseCount).toBe(1)
    expect(item.totalSets).toBe(2)

    const list = getPendingWorkoutSessions()
    expect(list).toHaveLength(1)
    expect(list[0].title).toBe('推日胸肩三头')

    removePendingWorkoutSession(item.localId)
    expect(getPendingWorkoutSessions()).toHaveLength(0)
  })

  it('syncs pending sessions sequentially and stops cleanly on network failure', async () => {
    const mkPayload = (title) => ({
      session_title: title,
      workout_date: '2026-12-15T10:00:00Z',
      duration_seconds: 1800,
      items: [{ exercise_id: 1, set_details: [{ weight: 60, reps: 10 }] }]
    })
    enqueueOfflineWorkoutSession(mkPayload('场次A'))
    enqueueOfflineWorkoutSession(mkPayload('场次B'))
    enqueueOfflineWorkoutSession(mkPayload('场次C'))

    let callCount = 0
    const res = await syncPendingWorkoutSessions(async (payload) => {
      callCount++
      if (payload.session_title === '场次B') {
        const err = new Error('request:fail')
        err.isNetworkError = true
        throw err
      }
      return { code: 200 }
    })

    expect(callCount).toBe(2)
    expect(res.synced).toBe(1)
    expect(res.failed).toBe(1)
    expect(res.remaining).toBe(2)
    expect(getPendingWorkoutSessions().map(x => x.title)).toEqual(['场次B', '场次C'])
  })

  it('clears queue completely when all sessions succeed', async () => {
    enqueueOfflineWorkoutSession({
      session_title: '腿日',
      workout_date: '2026-12-15T10:00:00Z',
      items: [{ exercise_id: 2, set_details: [{ weight: 100, reps: 5 }] }]
    })
    const res = await syncPendingWorkoutSessions(async () => ({ code: 200 }))
    expect(res.synced).toBe(1)
    expect(res.remaining).toBe(0)
    expect(getPendingWorkoutSessions()).toHaveLength(0)
  })
})
