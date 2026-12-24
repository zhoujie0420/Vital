import { describe, it, expect } from 'vitest'
import { estimateWeightGoalETA } from '../statsChart.js'
import { buildWarmupSets } from '../plateCalc.js'

describe('Weight Goal ETA forecast', () => {
  it('computes weeks and ETA date when trending toward target', () => {
    const res = estimateWeightGoalETA({
      currentWeight: 72.0,
      targetWeight: 68.0,
      weeklyDelta: -0.5,
      refDate: new Date('2026-12-24T12:00:00')
    })
    expect(res.status).toBe('on_track')
    expect(res.weeks).toBe(8)
    expect(res.etaDate).toBe('2027年2月18日')
  })

  it('detects reached target and off-track trend', () => {
    expect(estimateWeightGoalETA({ currentWeight: 68.1, targetWeight: 68.0, weeklyDelta: -0.3 }).status).toBe('reached')
    expect(estimateWeightGoalETA({ currentWeight: 72.0, targetWeight: 68.0, weeklyDelta: 0.4 }).status).toBe('off_track')
  })
})

describe('Warm-up set planner', () => {
  it('builds progressive deduplicated warm-up sets below working weight', () => {
    const sets = buildWarmupSets(100, 20, 'kg')
    expect(sets.length).toBeGreaterThanOrEqual(4)
    expect(sets[0].weight).toBe(20)
    expect(sets[sets.length - 1].weight).toBeLessThan(100)
    // strictly increasing
    for (let i = 1; i < sets.length; i++) {
      expect(sets[i].weight).toBeGreaterThan(sets[i - 1].weight)
    }
  })

  it('returns empty list when working weight is at or below bar weight', () => {
    expect(buildWarmupSets(20, 20, 'kg')).toEqual([])
  })
})
