import { describe, it, expect } from 'vitest'
import {
  WORKOUT_ROUTINES,
  formatClock,
  formatDurationLabel,
  computeSessionStats,
  buildWorkoutReportText
} from '../workoutSession'

describe('workoutSession helpers', () => {
  it('provides built-in split routines', () => {
    expect(WORKOUT_ROUTINES.length).toBeGreaterThanOrEqual(4)
    expect(WORKOUT_ROUTINES.map(r => r.id)).toContain('push')
    expect(WORKOUT_ROUTINES.map(r => r.id)).toContain('pull')
    expect(WORKOUT_ROUTINES.map(r => r.id)).toContain('legs')
  })

  it('formats elapsed clock strings', () => {
    expect(formatClock(0)).toBe('00:00')
    expect(formatClock(65)).toBe('01:05')
    expect(formatClock(3661)).toBe('01:01:01')
    expect(formatClock(-5)).toBe('00:00')
  })

  it('formats duration labels in Chinese', () => {
    expect(formatDurationLabel(45)).toBe('45 秒')
    expect(formatDurationLabel(120)).toBe('2 分钟')
    expect(formatDurationLabel(3600)).toBe('1 小时')
    expect(formatDurationLabel(5400)).toBe('1 小时 30 分钟')
  })

  it('computes valid sets, completed sets, and total volume', () => {
    const stats = computeSessionStats([
      {
        sets: [
          { weight: '60', reps: '10', done: true },
          { weight: '65', reps: '8', done: false },
          { weight: '', reps: '12', done: true }, // bodyweight valid
          { weight: '50', reps: '', done: false } // invalid
        ]
      }
    ])
    expect(stats.validSets).toBe(3)
    expect(stats.doneSets).toBe(2)
    expect(stats.totalVolume).toBe(1120)
  })

  it('builds shareable workout report text with PRs and set details', () => {
    const text = buildWorkoutReportText({
      session_title: '推日 · 胸肩三头',
      workout_date: '2026-12-14T10:00:00Z',
      duration_seconds: 2700,
      exercise_count: 2,
      total_sets: 6,
      total_volume: 3200,
      new_prs: [
        { exercise_name: '杠铃卧推', weight: 80, reps: 8, estimated_1rm: 101.3 }
      ],
      workouts: [
        {
          exercise: { name: '杠铃卧推' },
          weight: 80,
          sets: 3,
          reps: 8,
          set_details: JSON.stringify([{ weight: 70, reps: 10 }, { weight: 80, reps: 8 }])
        }
      ]
    })
    expect(text).toContain('推日 · 胸肩三头')
    expect(text).toContain('45 分钟')
    expect(text).toContain('总容量 3200 kg')
    expect(text).toContain('新个人纪录')
    expect(text).toContain('杠铃卧推：80kg × 8')
    expect(text).toContain('70kg×10 / 80kg×8')
  })
})
