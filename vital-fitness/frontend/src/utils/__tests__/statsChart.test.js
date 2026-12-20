import { describe, it, expect } from 'vitest'
import {
  buildLineChartSvg,
  formatShortDate,
  formatVolume,
  getMuscleColor,
  getStreakLevel,
  buildFallback30Days,
  extractLatestMeasurements,
  computeWeightTrendSummary
} from '../statsChart'

describe('statsChart utilities', () => {
  it('formats YYYY-MM-DD safely without timezone drift', () => {
    expect(formatShortDate('2026-12-01')).toBe('12/1')
    expect(formatShortDate('2026-01-09T00:00:00Z')).toBe('1/9')
    expect(formatShortDate('')).toBe('')
  })

  it('formats volume values cleanly', () => {
    expect(formatVolume(0)).toBe('0 kg')
    expect(formatVolume(860.4)).toBe('860 kg')
    expect(formatVolume(12450)).toBe('12.5k kg')
  })

  it('maps muscle categories and streak levels', () => {
    expect(getMuscleColor('胸')).toBe('#FA114F')
    expect(getMuscleColor('胸部')).toBe('#FA114F')
    expect(getMuscleColor('背部')).toBe('#007AFF')
    expect(getMuscleColor('腿部')).toBe('#34C759')
    expect(getMuscleColor('肩部')).toBe('#FF9500')
    expect(getMuscleColor('手臂')).toBe('#AF52DE')
    expect(getMuscleColor('核心')).toBe('#00C7BE')
    expect(getMuscleColor('未知')).toBe('#8E8E93')
    expect(getStreakLevel(0)).toBe(0)
    expect(getStreakLevel(1)).toBe(1)
    expect(getStreakLevel(2)).toBe(2)
    expect(getStreakLevel(5)).toBe(3)
  })

  it('builds 30 fallback days in ascending order ending on given date', () => {
    const days = buildFallback30Days(new Date(2026, 11, 15))
    expect(days).toHaveLength(30)
    expect(days[0].date).toBe('2026-11-16')
    expect(days[29].date).toBe('2026-12-15')
    expect(days.every(d => d.active === false && d.workouts === 0)).toBe(true)
  })

  it('renders valid SVG data URI for empty, single, constant, and multi-point series', () => {
    expect(buildLineChartSvg([])).toBe('')

    const single = buildLineChartSvg([{ label: '12/1', value: 80 }], { unit: 'kg' })
    expect(single.startsWith('data:image/svg+xml;utf8,')).toBe(true)
    const singleSvg = decodeURIComponent(single.replace('data:image/svg+xml;utf8,', ''))
    expect(singleSvg).toContain('80 kg')
    expect(singleSvg).toContain('<circle')

    const flat = buildLineChartSvg([
      { label: '12/1', value: 70 },
      { label: '12/5', value: 70 }
    ])
    const flatSvg = decodeURIComponent(flat.replace('data:image/svg+xml;utf8,', ''))
    expect(flatSvg).not.toContain('NaN')
    expect(flatSvg).toContain('<path')

    const series = buildLineChartSvg([
      { label: '11/20', value: 80 },
      { label: '12/1', value: 93.3 },
      { label: '12/10', value: 101.3 }
    ], { color: '#007AFF', unit: 'kg' })
    const seriesSvg = decodeURIComponent(series.replace('data:image/svg+xml;utf8,', ''))
    expect(seriesSvg).not.toContain('NaN')
    expect(seriesSvg).toContain('#007AFF')
    expect(seriesSvg).toContain('101.3 kg')
  })

  it('renders dashed target reference line inside bounds when targetLine is set', () => {
    const uri = buildLineChartSvg([
      { label: '12/1', value: 72.5 },
      { label: '12/10', value: 71.2 }
    ], {
      color: '#34C759',
      unit: 'kg',
      targetLine: { value: 68, label: '目标 68 kg', color: '#FF9500' }
    })
    const svg = decodeURIComponent(uri.replace('data:image/svg+xml;utf8,', ''))
    expect(svg).not.toContain('NaN')
    expect(svg).toContain('stroke="#FF9500"')
    expect(svg).toContain('目标 68 kg')
  })

  it('extracts latest body measurements and deltas from descending weight records', () => {
    const records = [
      { id: 3, weight: 70.5, body_fat: 16.5, waist: 79.0 },
      { id: 2, weight: 71.0, arm: 36.2 },
      { id: 1, weight: 71.8, body_fat: 17.3, waist: 80.5, arm: 35.8 }
    ]
    const list = extractLatestMeasurements(records)
    const bf = list.find(i => i.key === 'body_fat')
    const waist = list.find(i => i.key === 'waist')
    const arm = list.find(i => i.key === 'arm')
    expect(bf.value).toBe(16.5)
    expect(bf.delta).toBe(-0.8)
    expect(waist.value).toBe(79.0)
    expect(waist.delta).toBe(-1.5)
    expect(arm.value).toBe(36.2)
    expect(arm.delta).toBe(0.4)
  })

  it('computes 7-day moving average and weekly rate for weight records', () => {
    expect(computeWeightTrendSummary([])).toBeNull()
    const summary = computeWeightTrendSummary([
      { weight: 70.0, record_date: '2026-12-20T08:00:00Z' },
      { weight: 70.4, record_date: '2026-12-18T08:00:00Z' },
      { weight: 70.2, record_date: '2026-12-16T08:00:00Z' },
      { weight: 71.0, record_date: '2026-12-12T08:00:00Z' },
      { weight: 71.2, record_date: '2026-12-10T08:00:00Z' }
    ])
    expect(summary.latest).toBe(70)
    expect(summary.avg7).toBe(70.2)
    expect(summary.prevAvg7).toBe(71.1)
    expect(summary.weeklyDelta).toBe(-0.9)
    expect(summary.recentCount).toBe(3)
    expect(summary.minWeight).toBe(70)
    expect(summary.maxWeight).toBe(71.2)
  })
})
