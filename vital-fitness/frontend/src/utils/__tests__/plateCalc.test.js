import { describe, it, expect } from 'vitest'
import {
  calculateBarbellPlates,
  computeTotalFromPlates,
  buildOneRMPercentages
} from '../plateCalc'

describe('plateCalc helpers', () => {
  it('breaks down 87.5kg on a 20kg barbell accurately per side', () => {
    const res = calculateBarbellPlates(87.5, 20, 'kg')
    expect(res.perSideWeight).toBe(33.75)
    expect(res.actualWeight).toBe(87.5)
    expect(res.remainder).toBe(0)
    // 33.75 = 25 + 5 + 2.5 + 1.25
    expect(res.plates.map(p => `${p.weight}x${p.count}`)).toEqual([
      '25x1',
      '5x1',
      '2.5x1',
      '1.25x1'
    ])
  })

  it('handles weight below bar weight cleanly', () => {
    const res = calculateBarbellPlates(15, 20, 'kg')
    expect(res.plates).toEqual([])
    expect(res.actualWeight).toBe(20)
    expect(res.perSideWeight).toBe(0)
  })

  it('computes total weight from per-side plate counts', () => {
    expect(computeTotalFromPlates({ 20: 2, 5: 1, 2.5: 1 }, 20)).toBe(115)
    expect(computeTotalFromPlates({}, 15)).toBe(15)
  })

  it('builds Epley 1RM and percentage table rounded to 0.5 increments', () => {
    const table = buildOneRMPercentages(80, 8)
    // 80 * (1 + 8/30) = 101.333 -> 101.3
    expect(table.estimated1RM).toBe(101.3)
    expect(table.rows.length).toBeGreaterThanOrEqual(6)
    const row80 = table.rows.find(r => r.pct === 80)
    expect(row80.weight).toBe(81)
  })
})
