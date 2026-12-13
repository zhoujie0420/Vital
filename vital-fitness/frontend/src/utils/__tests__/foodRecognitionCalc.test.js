/**
 * Property-based tests for AI food recognition nutrition calculations (Spec Task 8)
 */
import { describe, it, expect } from 'vitest'
import fc from 'fast-check'
import {
  LOW_CONFIDENCE_THRESHOLD,
  convertToSelectedFood,
  sumSelectedNutrition,
  isLowConfidence,
  hasLowConfidence
} from '../foodRecognitionCalc.js'

const nonNegativeNum = fc.double({ min: 0, max: 1000, noNaN: true, noDefaultInfinity: true })
const positiveGrams = fc.double({ min: 0.1, max: 2000, noNaN: true, noDefaultInfinity: true })

describe('foodRecognitionCalc property tests', () => {
  // Property 2: Nutrition calculation correctness
  it('convertToSelectedFood scales per-100g nutrition by grams and rounds to 1 decimal', () => {
    fc.assert(
      fc.property(
        fc.record({
          name: fc.string({ minLength: 1, maxLength: 30 }),
          estimated_grams: positiveGrams,
          calories_per_100g: nonNegativeNum,
          protein_per_100g: nonNegativeNum,
          carbs_per_100g: nonNegativeNum,
          fat_per_100g: nonNegativeNum
        }),
        (food) => {
          const result = convertToSelectedFood(food)
          const g = food.estimated_grams
          expect(result.name).toBe(food.name)
          expect(result.grams).toBe(g)
          expect(result.calories).toBe(parseFloat((food.calories_per_100g * g / 100).toFixed(1)))
          expect(result.protein).toBe(parseFloat((food.protein_per_100g * g / 100).toFixed(1)))
          expect(result.carbs).toBe(parseFloat((food.carbs_per_100g * g / 100).toFixed(1)))
          expect(result.fat).toBe(parseFloat((food.fat_per_100g * g / 100).toFixed(1)))
        }
      ),
      { numRuns: 100 }
    )
  })

  // Property 3: Total nutrition is sum of individual items
  it('sumSelectedNutrition equals exact sum of individual items', () => {
    const itemArb = fc.record({
      calories: nonNegativeNum,
      protein: nonNegativeNum,
      carbs: nonNegativeNum,
      fat: nonNegativeNum
    })
    fc.assert(
      fc.property(fc.array(itemArb, { maxLength: 20 }), (items) => {
        const totals = sumSelectedNutrition(items)
        expect(totals.calories).toBeCloseTo(items.reduce((s, i) => s + i.calories, 0), 8)
        expect(totals.protein).toBeCloseTo(items.reduce((s, i) => s + i.protein, 0), 8)
        expect(totals.carbs).toBeCloseTo(items.reduce((s, i) => s + i.carbs, 0), 8)
        expect(totals.fat).toBeCloseTo(items.reduce((s, i) => s + i.fat, 0), 8)
      }),
      { numRuns: 100 }
    )
  })

  // Property 5: Low confidence detection
  it('flags low confidence if and only if confidence < 0.6', () => {
    const foodArb = fc.record({
      name: fc.string({ minLength: 1, maxLength: 20 }),
      confidence: fc.double({ min: 0, max: 1, noNaN: true, noDefaultInfinity: true })
    })
    fc.assert(
      fc.property(fc.array(foodArb, { minLength: 1, maxLength: 10 }), (foods) => {
        for (const f of foods) {
          expect(isLowConfidence(f)).toBe(f.confidence < LOW_CONFIDENCE_THRESHOLD)
        }
        expect(hasLowConfidence(foods)).toBe(foods.some(f => f.confidence < LOW_CONFIDENCE_THRESHOLD))
      }),
      { numRuns: 100 }
    )
  })
})
