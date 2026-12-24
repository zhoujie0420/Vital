import { describe, it, expect } from 'vitest'
import { inferEquipmentType, recommendAlternativeExercises } from '../workoutSession.js'
import { evaluateDeloadNeed } from '../statsChart.js'

describe('Same-muscle equipment swap recommender', () => {
  const library = [
    { id: 1, name: '杠铃平板卧推', category: '胸部' },
    { id: 2, name: '杠铃上斜卧推', category: '胸部' },
    { id: 3, name: '哑铃平板卧推', category: '胸部' },
    { id: 4, name: '龙门架绳索夹胸', category: '胸部' },
    { id: 5, name: '坐姿推胸器械', category: '胸部' },
    { id: 6, name: '杠铃深蹲', category: '腿部' }
  ]

  it('infers equipment types accurately', () => {
    expect(inferEquipmentType(library[0])).toBe('杠铃')
    expect(inferEquipmentType(library[2])).toBe('哑铃')
    expect(inferEquipmentType(library[3])).toBe('绳索')
    expect(inferEquipmentType(library[4])).toBe('固定器械')
  })

  it('prioritizes same muscle category with different equipment over same equipment', () => {
    const alts = recommendAlternativeExercises(library[0], library, 8)
    expect(alts.some(a => a.id === 1)).toBe(false)
    expect(alts.some(a => a.id === 6)).toBe(false)
    // First 3 should be dumbbell, cable, machine (different equipment from barbell)
    expect(alts.slice(0, 3).map(a => a.id)).toEqual([3, 4, 5])
    // Same-equipment barbell incline comes after
    expect(alts[3].id).toBe(2)
  })
})

describe('Deload Radar evaluator', () => {
  it('suggests deload after 4+ consecutive weekly streaks with high sets', () => {
    const res = evaluateDeloadNeed({ weeklyStreak: 4, weeklyReport: { total_sets: 42, volume_change_pct: 5 } })
    expect(res.shouldSuggest).toBe(true)
    expect(res.tips.length).toBeGreaterThanOrEqual(2)
  })

  it('suggests recovery watch on sharp volume spike', () => {
    const res = evaluateDeloadNeed({ weeklyStreak: 1, weeklyReport: { total_sets: 52, volume_change_pct: 32 } })
    expect(res.shouldSuggest).toBe(true)
  })

  it('stays quiet under normal moderate load', () => {
    const res = evaluateDeloadNeed({ weeklyStreak: 2, weeklyReport: { total_sets: 28, volume_change_pct: 8 } })
    expect(res.shouldSuggest).toBe(false)
  })
})
