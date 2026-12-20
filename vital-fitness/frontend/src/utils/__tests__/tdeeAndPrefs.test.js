import { describe, it, expect, beforeEach } from 'vitest'
import { loadWorkoutPrefs, saveWorkoutPrefs, WORKOUT_PREFS_KEY } from '../workoutPrefs'
import { calculateTDEE, buildPRHallOfFame } from '../tdeeCalc'
import { recommendMacroFillers, getSmartPortionPresets } from '../dietPlanCalc'

describe('workoutPrefs', () => {
  beforeEach(() => {
    uni.removeStorageSync(WORKOUT_PREFS_KEY)
  })

  it('returns sensible defaults and sanitizes updates', () => {
    const def = loadWorkoutPrefs()
    expect(def).toEqual({
      unit: 'kg',
      defaultRestSeconds: 90,
      autoStartRest: true,
      restVibrate: true,
      immersiveMode: true,
      restFullscreen: true,
      keepScreenOn: true
    })

    const saved = saveWorkoutPrefs({ unit: 'lbs', defaultRestSeconds: 120, autoStartRest: false })
    expect(saved.unit).toBe('lbs')
    expect(saved.defaultRestSeconds).toBe(120)
    expect(saved.autoStartRest).toBe(false)
    expect(saved.restVibrate).toBe(true)

    const clamped = saveWorkoutPrefs({ unit: 'invalid', defaultRestSeconds: 999 })
    expect(clamped.unit).toBe('kg')
    expect(clamped.defaultRestSeconds).toBe(300)
  })
})

describe('tdeeCalc & PR Hall of Fame', () => {
  it('computes realistic BMR, TDEE, and macros for male cut vs bulk', () => {
    const cut = calculateTDEE({
      gender: 1,
      weightKg: 75,
      heightCm: 178,
      age: 28,
      activityMultiplier: 1.55,
      goalMode: 'cut'
    })
    const bulk = calculateTDEE({
      gender: 1,
      weightKg: 75,
      heightCm: 178,
      age: 28,
      activityMultiplier: 1.55,
      goalMode: 'bulk'
    })
    expect(cut.bmr).toBeGreaterThan(1650)
    expect(cut.tdee).toBeGreaterThan(2500)
    expect(cut.targetCalories).toBeLessThan(cut.tdee)
    expect(bulk.targetCalories).toBeGreaterThan(bulk.tdee)
    expect(cut.proteinPct + cut.carbsPct + cut.fatPct).toBe(100)
    expect(cut.proteinG).toBeGreaterThanOrEqual(140)
  })

  it('builds Big 3 total, bodyweight ratios, and top 6 PR list', () => {
    const trained = [
      { exercise_id: 1, name: '平板杠铃卧推', category: '胸', sessions: 12, max_weight: 90, estimated_1rm: 105 },
      { exercise_id: 2, name: '杠铃深蹲', category: '腿', sessions: 10, max_weight: 120, estimated_1rm: 140 },
      { exercise_id: 3, name: '传统硬拉', category: '背', sessions: 8, max_weight: 150, estimated_1rm: 170 },
      { exercise_id: 4, name: '杠铃推举', category: '肩', sessions: 6, max_weight: 55, estimated_1rm: 64 }
    ]
    const hall = buildPRHallOfFame(trained, 75)
    expect(hall.totalTrackedPRs).toBe(4)
    expect(hall.bigThree.count).toBe(3)
    expect(hall.bigThree.total1RM).toBe(415)
    expect(hall.bigThree.bwRatio).toBeCloseTo(5.53, 1)
    expect(hall.topPRs[0].name).toBe('传统硬拉')
    expect(hall.topPRs[0].bw_ratio).toBeCloseTo(2.27, 1)
  })

  it('recommends actionable macro filler snacks when protein or calories remain', () => {
    const recs = recommendMacroFillers({
      remainingCalories: 480,
      remainingProtein: 36,
      remainingCarbs: 45
    })
    expect(recs.length).toBeGreaterThanOrEqual(2)
    expect(recs.some(r => r.id === 'whey')).toBe(true)
    expect(recs[0].items.length).toBeGreaterThan(0)

    // No recommendations when daily calories are already full
    expect(recommendMacroFillers({ remainingCalories: 40, remainingProtein: 30, remainingCarbs: 20 })).toEqual([])
  })

  it('returns contextual smart portion presets by food name and category', () => {
    const whey = getSmartPortionPresets({ name: '乳清蛋白粉', category: '奶制品' })
    expect(whey[0]).toEqual({ label: '1勺', grams: 30 })

    const egg = getSmartPortionPresets({ name: '全鸡蛋', category: '肉类' })
    expect(egg[0]).toEqual({ label: '1个', grams: 50 })

    const rice = getSmartPortionPresets({ name: '白米饭', category: '主食' })
    expect(rice[1]).toEqual({ label: '1小碗', grams: 150 })

    const drink = getSmartPortionPresets({ name: '冰美式咖啡(无糖)', category: '饮品' })
    expect(drink[1].grams).toBe(250)

    const fallback = getSmartPortionPresets({ name: '鸡胸肉', category: '肉类' })
    expect(fallback.map(i => i.grams)).toContain(150)
  })
})
