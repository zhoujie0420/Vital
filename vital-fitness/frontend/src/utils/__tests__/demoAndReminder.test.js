import { describe, it, expect } from 'vitest'
import {
  getGuestDemoDashboard,
  getGuestDemoTodayDiet,
  getGuestDemoTargets,
  getGuestDemoWeeklyReport,
  getGuestDemoStats
} from '../demoData.js'
import {
  getReminderPrefs,
  saveReminderPrefs,
  requestWorkoutReminderSubscribe
} from '../reminder.js'

describe('Guest demo data preview', () => {
  it('returns realistic dashboard data with 30-day activity array and weekly streak', () => {
    const dash = getGuestDemoDashboard(new Date('2026-12-24T12:00:00'))
    expect(dash.workout_count).toBeGreaterThan(0)
    expect(dash.weekly_streak).toBeGreaterThan(0)
    expect(dash.recent_30_days).toHaveLength(30)
    expect(dash.active_days_30).toBeGreaterThan(0)
    expect(JSON.parse(dash.workout_schedule)['1'].title).toBeTruthy()
  })

  it('returns non-empty demo diet, targets, weekly report, and stats', () => {
    expect(getGuestDemoTodayDiet().length).toBeGreaterThan(0)
    expect(getGuestDemoTargets().calories).toBeGreaterThan(1500)
    expect(getGuestDemoWeeklyReport().total_volume).toBeGreaterThan(0)
    expect(getGuestDemoStats().muscle_distribution.length).toBeGreaterThan(0)
  })
})

describe('Workout reminder helper', () => {
  it('returns defaults and degrades gracefully when template ID is not configured', async () => {
    expect(getReminderPrefs()).toEqual({ enabled: false, time: '18:30' })
    expect(saveReminderPrefs({ enabled: true, time: '19:00' })).toEqual({ enabled: true, time: '19:00' })
    const res = await requestWorkoutReminderSubscribe('')
    expect(res).toEqual({ ok: false, reason: 'template_unconfigured' })
  })
})
