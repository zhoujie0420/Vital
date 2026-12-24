import { describe, it, expect } from 'vitest'
import { buildSharedDietPlanPath, parseSharedDietPlanQuery } from '../dietPlanShare.js'
import { generateWeeklyWorkoutPlan } from '../weeklyPlanGenerator.js'

describe('1-to-1 shared diet plan encoding & parsing', () => {
  it('round-trips a shared diet plan path into parsed metadata', () => {
    const plan = {
      name: '减脂碳循环',
      type: 'carb_cycle',
      templateId: 'tpl_carb_cycle',
      macroTargets: { calories: 2050, protein: 165, carbs: 210, fat: 55 }
    }
    const path = buildSharedDietPlanPath(plan)
    expect(path.startsWith('/pages/diet/plan?')).toBe(true)

    const queryStr = path.split('?')[1]
    const query = Object.fromEntries(new URLSearchParams(queryStr).entries())
    const parsed = parseSharedDietPlanQuery(query)
    expect(parsed).toEqual({
      name: '减脂碳循环',
      type: 'carb_cycle',
      templateId: 'tpl_carb_cycle',
      calories: 2050,
      protein: 165,
      carbs: 210,
      fat: 55
    })
  })

  it('returns null when query has no shared plan params', () => {
    expect(parseSharedDietPlanQuery({})).toBeNull()
  })
})

describe('Smart weekly workout plan generator', () => {
  it.each([2, 3, 4, 5])('generates a 7-day schedule matching %d training days/week', (days) => {
    const result = generateWeeklyWorkoutPlan({ goal: 'bulk', daysPerWeek: days })
    expect(result.weeklyGoal).toBe(days)
    expect(Object.keys(result.schedule)).toHaveLength(7)
    const trainingDays = Object.values(result.schedule).filter(d => d.type !== 'rest').length
    expect(trainingDays).toBe(days)
  })

  it('chooses fullbody strength split for 3-day strength goal', () => {
    const result = generateWeeklyWorkoutPlan({ goal: 'strength', daysPerWeek: 3 })
    expect(result.schedule['1'].id).toBe('fullbody_a')
  })
})
