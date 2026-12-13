/**
 * AI 食物识别营养计算与置信度工具函数
 */

export const LOW_CONFIDENCE_THRESHOLD = 0.6

/**
 * 将 AI 识别出的食物项转换为已选食物记录项（按克数折算并保留 1 位小数）
 * @param {object} recognizedFood
 * @returns {{ name: string, grams: number, calories: number, protein: number, carbs: number, fat: number }}
 */
export function convertToSelectedFood(recognizedFood) {
  const grams = parseFloat(recognizedFood.estimated_grams) || 0
  const ratio = grams / 100
  return {
    name: recognizedFood.name,
    grams,
    calories: parseFloat(((recognizedFood.calories_per_100g || 0) * ratio).toFixed(1)),
    protein: parseFloat(((recognizedFood.protein_per_100g || 0) * ratio).toFixed(1)),
    carbs: parseFloat(((recognizedFood.carbs_per_100g || 0) * ratio).toFixed(1)),
    fat: parseFloat(((recognizedFood.fat_per_100g || 0) * ratio).toFixed(1))
  }
}

/**
 * 汇总已选食物列表的总营养素
 * @param {Array<{ calories: number, protein: number, carbs: number, fat: number }>} selectedFoods
 */
export function sumSelectedNutrition(selectedFoods) {
  return selectedFoods.reduce(
    (acc, item) => ({
      calories: acc.calories + (Number(item.calories) || 0),
      protein: acc.protein + (Number(item.protein) || 0),
      carbs: acc.carbs + (Number(item.carbs) || 0),
      fat: acc.fat + (Number(item.fat) || 0)
    }),
    { calories: 0, protein: 0, carbs: 0, fat: 0 }
  )
}

/**
 * 判断单个识别项是否为低置信度
 * @param {{ confidence?: number }} food
 * @returns {boolean}
 */
export function isLowConfidence(food) {
  return typeof food?.confidence === 'number' && food.confidence < LOW_CONFIDENCE_THRESHOLD
}

/**
 * 判断识别列表中是否存在低置信度项（用于触发“结果仅供参考”提示）
 * @param {Array<{ confidence?: number }>} foods
 * @returns {boolean}
 */
export function hasLowConfidence(foods) {
  return Array.isArray(foods) && foods.some(isLowConfidence)
}
