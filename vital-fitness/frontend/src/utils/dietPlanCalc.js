/**
 * 饮食方案计算工具
 * Diet plan calculation utilities
 *
 * 纯函数模块，负责所有营养目标计算逻辑。
 * 包括：模板宏量计算、碳循环日目标、碳水渐降周目标、剩余计算、输入验证。
 */

/**
 * 将数值四舍五入到 1 位小数
 * @param {number} value
 * @returns {number}
 */
function round1(value) {
  return Math.round(value * 10) / 10
}

/**
 * 确保值非负
 * @param {number} value
 * @returns {number}
 */
function nonNeg(value) {
  return Math.max(0, value)
}

/**
 * 根据模板和体重计算宏量营养素目标
 *
 * 支持三种模板类型：
 * - ratio-based (均衡饮食): 使用 caloriesPerKg 和比例计算
 * - per-kg (高蛋白增肌, 低碳减脂): 使用 proteinPerKg，剩余热量按比例分配
 * - carb_cycle: 分别计算高碳日和低碳日目标，返回 { high, low }
 * - carb_taper: 计算初始目标
 *
 * @param {import('./dietPlanTemplates').DietPlanTemplate} template - 模板对象
 * @param {number} bodyWeight - 用户体重（公斤）
 * @returns {{ calories: number, protein: number, carbs: number, fat: number } | { high: { calories: number, protein: number, carbs: number, fat: number }, low: { calories: number, protein: number, carbs: number, fat: number } }}
 */
export function calculateMacrosFromTemplate(template, bodyWeight) {
  if (!template || !template.calcConfig || !bodyWeight || bodyWeight <= 0) {
    return { calories: 0, protein: 0, carbs: 0, fat: 0 }
  }

  const { type, calcConfig } = template

  if (type === 'carb_cycle') {
    return calculateCarbCycleMacros(calcConfig, bodyWeight)
  }

  if (type === 'carb_taper') {
    return calculateCarbTaperMacros(calcConfig, bodyWeight)
  }

  // fixed type
  return calculateFixedMacros(calcConfig, bodyWeight)
}

/**
 * 计算固定类型模板的宏量营养素
 *
 * 支持两种计算模式：
 * 1. Ratio-based (均衡饮食): 所有宏量从热量比例推算
 *    - calories = bodyWeight * caloriesPerKg
 *    - protein = calories * proteinRatio / 4
 *    - carbs = calories * carbsRatio / 4
 *    - fat = calories * fatRatio / 9
 *
 * 2. Per-kg based (高蛋白增肌, 低碳减脂): 蛋白质按体重计算，碳水按比例，脂肪填充剩余
 *    - calories = bodyWeight * caloriesPerKg
 *    - protein = bodyWeight * proteinPerKg
 *    - carbs = calories * carbsRatio / 4
 *    - fat = (calories - protein*4 - carbs*4) / 9  (when fatRatio is null)
 *
 * 所有值四舍五入到整数且非负。
 *
 * @param {object} calcConfig
 * @param {number} bodyWeight
 * @returns {{ calories: number, protein: number, carbs: number, fat: number }}
 */
function calculateFixedMacros(calcConfig, bodyWeight) {
  const calories = Math.round(nonNeg(bodyWeight * calcConfig.caloriesPerKg))

  // Ratio-based: 均衡饮食 — all macros derived from calorie ratios
  if (calcConfig.proteinRatio !== undefined && calcConfig.proteinRatio !== null) {
    const protein = Math.round(nonNeg((calories * calcConfig.proteinRatio) / 4))
    const carbs = Math.round(nonNeg((calories * calcConfig.carbsRatio) / 4))
    const fat = Math.round(nonNeg((calories * calcConfig.fatRatio) / 9))
    return { calories, protein, carbs, fat }
  }

  // Per-kg based: 高蛋白增肌, 低碳减脂 — protein from per-kg, then derive remaining
  const protein = Math.round(nonNeg(bodyWeight * calcConfig.proteinPerKg))
  const proteinCalories = protein * 4

  // Carbs from ratio of total calories
  const carbs = Math.round(nonNeg((calories * calcConfig.carbsRatio) / 4))
  const carbsCalories = carbs * 4

  // Fat fills the remaining calories (fatRatio is null)
  const remainingCalories = Math.max(0, calories - proteinCalories - carbsCalories)
  const fat = Math.round(nonNeg(remainingCalories / 9))

  return { calories, protein, carbs, fat }
}

/**
 * 计算碳循环模板的高碳日和低碳日宏量营养素
 * @param {object} calcConfig - 包含 high 和 low 配置
 * @param {number} bodyWeight
 * @returns {{ high: { calories: number, protein: number, carbs: number, fat: number }, low: { calories: number, protein: number, carbs: number, fat: number } }}
 */
function calculateCarbCycleMacros(calcConfig, bodyWeight) {
  const calcDay = (dayConfig) => ({
    calories: Math.round(nonNeg(bodyWeight * dayConfig.caloriesPerKg)),
    protein: Math.round(nonNeg(bodyWeight * dayConfig.proteinPerKg)),
    carbs: Math.round(nonNeg(bodyWeight * dayConfig.carbsPerKg)),
    fat: Math.round(nonNeg(bodyWeight * dayConfig.fatPerKg))
  })

  return {
    high: calcDay(calcConfig.high),
    low: calcDay(calcConfig.low)
  }
}

/**
 * 计算碳水渐降模板的初始宏量营养素目标
 * @param {object} calcConfig
 * @param {number} bodyWeight
 * @returns {{ calories: number, protein: number, carbs: number, fat: number }}
 */
function calculateCarbTaperMacros(calcConfig, bodyWeight) {
  const calories = Math.round(nonNeg(bodyWeight * calcConfig.caloriesPerKg))
  const protein = Math.round(nonNeg(bodyWeight * calcConfig.proteinPerKg))
  const carbs = Math.round(nonNeg(bodyWeight * calcConfig.initialCarbsPerKg))
  const fat = Math.round(nonNeg(bodyWeight * calcConfig.fatPerKg))
  return { calories, protein, carbs, fat }
}

/**
 * 统一获取方案当日目标（调度器）
 *
 * 根据 plan.type 分发到对应计算函数：
 * - fixed: 直接返回 plan.macroTargets
 * - carb_cycle: 委托给 getCarbCycleDayTargets（支持联动每周训练排程与当日手动覆盖）
 * - carb_taper: 委托给 getCarbTaperDayTargets
 *
 * @param {import('../store/dietPlan').UserDietPlan} plan - 用户饮食方案
 * @param {Date} [date=new Date()] - 目标日期
 * @param {{ workoutSchedule?: object|string, overrideType?: 'high'|'low'|null }} [options={}]
 * @returns {{ calories: number, protein: number, carbs: number, fat: number }}
 */
export function getTodayTargets(plan, date = new Date(), options = {}) {
  if (!plan) {
    return { calories: 0, protein: 0, carbs: 0, fat: 0 }
  }

  switch (plan.type) {
    case 'fixed':
      return { ...plan.macroTargets }
    case 'carb_cycle':
      return getCarbCycleDayTargets(plan, date, options)
    case 'carb_taper':
      return getCarbTaperDayTargets(plan, date)
    default:
      return { ...plan.macroTargets }
  }
}

/**
 * 解析碳循环当日类型（高碳 / 低碳）及判定来源
 *
 * 优先级：
 * 1. options.overrideType（用户今日手动临时切换）
 * 2. plan.cycleConfig.followWorkoutSchedule && options.workoutSchedule（跟随每周训练排程：训练日=高碳，休息日=低碳）
 * 3. plan.cycleConfig.dayMap[dayOfWeek]（方案静态周映射）
 *
 * @param {object} plan
 * @param {Date} [date=new Date()]
 * @param {{ workoutSchedule?: object|string, overrideType?: 'high'|'low'|null }} [options={}]
 * @returns {{ dayType: 'high'|'low', source: 'override'|'schedule'|'plan' }}
 */
export function getCarbCycleDayType(plan, date = new Date(), options = {}) {
  if (options?.overrideType === 'high' || options?.overrideType === 'low') {
    return { dayType: options.overrideType, source: 'override' }
  }

  const dayOfWeek = date.getDay() // 0=Sunday..6=Saturday
  const followSchedule = plan?.cycleConfig?.followWorkoutSchedule !== false && Boolean(plan?.cycleConfig?.followWorkoutSchedule)

  if (followSchedule && options?.workoutSchedule) {
    let sched = options.workoutSchedule
    if (typeof sched === 'string') {
      try {
        sched = JSON.parse(sched)
      } catch (e) {
        sched = null
      }
    }
    if (sched && typeof sched === 'object') {
      const schedKey = dayOfWeek === 0 ? '7' : String(dayOfWeek)
      const entry = sched[schedKey]
      if (entry && typeof entry === 'object') {
        const isRest = entry.type === 'rest'
        return { dayType: isRest ? 'low' : 'high', source: 'schedule' }
      }
    }
  }

  const dayType = plan?.cycleConfig?.dayMap?.[dayOfWeek] === 'high' ? 'high' : 'low'
  return { dayType, source: 'plan' }
}

/**
 * 获取碳循环方案当日目标
 *
 * @param {object} plan - 碳循环方案，包含 cycleConfig
 * @param {Date} date - 目标日期
 * @param {{ workoutSchedule?: object|string, overrideType?: 'high'|'low'|null }} [options={}]
 * @returns {{ calories: number, protein: number, carbs: number, fat: number }}
 */
export function getCarbCycleDayTargets(plan, date, options = {}) {
  if (!plan || !plan.cycleConfig) {
    return { calories: 0, protein: 0, carbs: 0, fat: 0 }
  }

  const { dayType } = getCarbCycleDayType(plan, date, options)

  if (dayType === 'high') {
    return { ...plan.cycleConfig.highDayTargets }
  }
  return { ...plan.cycleConfig.lowDayTargets }
}

/**
 * 判断用户当前体重相对饮食方案基准体重是否变化超过阈值（默认 2kg）
 *
 * @param {object|null} plan
 * @param {number} latestWeight
 * @param {number} [thresholdKg=2]
 * @returns {{ shouldPrompt: boolean, deltaKg: number, baseWeight: number }}
 */
export function checkWeightDriftForPlan(plan, latestWeight, thresholdKg = 2) {
  const cur = Number(latestWeight) || 0
  const base = Number(plan?.bodyWeight) || 0
  if (!plan || !plan.templateId || cur <= 0 || base <= 0) {
    return { shouldPrompt: false, deltaKg: 0, baseWeight: base }
  }
  const deltaKg = round1(cur - base)
  return {
    shouldPrompt: Math.abs(deltaKg) >= thresholdKg,
    deltaKg,
    baseWeight: base
  }
}

/**
 * 获取碳水渐降方案当日目标
 *
 * 计算逻辑：
 * 1. weekNumber = floor((date - startedAt) / (7 * 24 * 60 * 60 * 1000)) + 1
 * 2. currentCarbs = max(initialCarbs - (weekNumber - 1) * weeklyReduction, minCarbs || 50)
 * 3. 返回调整后的 macroTargets，碳水替换为 currentCarbs
 *
 * @param {object} plan - 碳水渐降方案，包含 taperConfig 和 macroTargets
 * @param {Date} date - 目标日期
 * @returns {{ calories: number, protein: number, carbs: number, fat: number }}
 */
export function getCarbTaperDayTargets(plan, date) {
  if (!plan || !plan.taperConfig || !plan.macroTargets) {
    return { calories: 0, protein: 0, carbs: 0, fat: 0 }
  }

  const { taperConfig, macroTargets } = plan
  const startedAt = new Date(plan.startedAt)
  const msPerWeek = 7 * 24 * 60 * 60 * 1000

  const weekNumber = Math.floor((date - startedAt) / msPerWeek) + 1
  const minCarbs = taperConfig.minCarbs || 50
  const currentCarbs = round1(
    Math.max(taperConfig.initialCarbs - (weekNumber - 1) * taperConfig.weeklyReduction, minCarbs)
  )

  return {
    calories: macroTargets.calories,
    protein: macroTargets.protein,
    carbs: currentCarbs,
    fat: macroTargets.fat
  }
}

/**
 * 计算剩余宏量营养素
 *
 * 对每个宏量营养素执行简单减法：targets.X - consumed.X
 *
 * @param {{ calories: number, protein: number, carbs: number, fat: number }} targets - 目标值
 * @param {{ calories: number, protein: number, carbs: number, fat: number }} consumed - 已摄入值
 * @returns {{ calories: number, protein: number, carbs: number, fat: number }}
 */
export function calculateRemaining(targets, consumed) {
  if (!targets || !consumed) {
    return { calories: 0, protein: 0, carbs: 0, fat: 0 }
  }

  return {
    calories: round1(targets.calories - consumed.calories),
    protein: round1(targets.protein - consumed.protein),
    carbs: round1(targets.carbs - consumed.carbs),
    fat: round1(targets.fat - consumed.fat)
  }
}

/**
 * 验证方案输入数据
 *
 * 规则：
 * - calories 必须为正数（> 0）
 * - protein, carbs, fat 必须为非负数（>= 0）
 *
 * @param {{ calories: number, protein: number, carbs: number, fat: number }} data - 输入数据
 * @returns {{ valid: boolean, errors: Record<string, string> }}
 */
export function validatePlanInput(data) {
  const errors = {}

  if (data.calories === undefined || data.calories === null || typeof data.calories !== 'number' || isNaN(data.calories) || data.calories <= 0) {
    errors.calories = '热量目标必须为大于0的数字'
  }

  if (data.protein === undefined || data.protein === null || typeof data.protein !== 'number' || isNaN(data.protein) || data.protein < 0) {
    errors.protein = '蛋白质目标必须为非负数'
  }

  if (data.carbs === undefined || data.carbs === null || typeof data.carbs !== 'number' || isNaN(data.carbs) || data.carbs < 0) {
    errors.carbs = '碳水目标必须为非负数'
  }

  if (data.fat === undefined || data.fat === null || typeof data.fat !== 'number' || isNaN(data.fat) || data.fat < 0) {
    errors.fat = '脂肪目标必须为非负数'
  }

  return {
    valid: Object.keys(errors).length === 0,
    errors
  }
}

/**
 * 验证碳循环配置
 *
 * 规则：dayMap 中必须至少包含一个 'high' 和一个 'low'
 *
 * @param {Record<number, 'high'|'low'>} dayMap - 周配置映射（0=周日..6=周六）
 * @returns {{ valid: boolean, errors: Record<string, string> }}
 */
export function validateCycleConfig(dayMap) {
  const errors = {}

  if (!dayMap || typeof dayMap !== 'object') {
    errors.dayMap = '碳循环配置不能为空'
    return { valid: false, errors }
  }

  const values = Object.values(dayMap)
  const hasHigh = values.includes('high')
  const hasLow = values.includes('low')

  if (!hasHigh) {
    errors.dayMap = '碳循环配置至少需要一个高碳日'
  } else if (!hasLow) {
    errors.dayMap = '碳循环配置至少需要一个低碳日'
  }

  if (!hasHigh && !hasLow) {
    errors.dayMap = '碳循环配置至少需要一个高碳日和一个低碳日'
  }

  return {
    valid: Object.keys(errors).length === 0,
    errors
  }
}

/**
 * 验证碳水渐降配置
 *
 * 规则：
 * - totalWeeks 必须为正整数
 * - weeklyReduction 必须为正数
 *
 * @param {{ totalWeeks: number, weeklyReduction: number }} config - 渐降配置
 * @returns {{ valid: boolean, errors: Record<string, string> }}
 */
export function validateTaperConfig(config) {
  const errors = {}

  if (!config || typeof config !== 'object') {
    errors.config = '碳水渐降配置不能为空'
    return { valid: false, errors }
  }

  if (
    config.totalWeeks === undefined ||
    config.totalWeeks === null ||
    typeof config.totalWeeks !== 'number' ||
    isNaN(config.totalWeeks) ||
    !Number.isInteger(config.totalWeeks) ||
    config.totalWeeks <= 0
  ) {
    errors.totalWeeks = '总周数必须为正整数'
  }

  if (
    config.weeklyReduction === undefined ||
    config.weeklyReduction === null ||
    typeof config.weeklyReduction !== 'number' ||
    isNaN(config.weeklyReduction) ||
    config.weeklyReduction <= 0
  ) {
    errors.weeklyReduction = '每周递减量必须为正数'
  }

  return {
    valid: Object.keys(errors).length === 0,
    errors
  }
}

/**
 * 根据当日剩余热量与三大营养素缺口，生成 2-3 条可直接「一键记入加餐」的科学补餐方案
 */
export function recommendMacroFillers({
  remainingCalories = 0,
  remainingProtein = 0,
  remainingCarbs = 0
} = {}) {
  const remCal = Math.round(Number(remainingCalories) || 0)
  const remP = Math.round(Number(remainingProtein) || 0)
  const remC = Math.round(Number(remainingCarbs) || 0)

  if (remCal < 80) return []
  if (remP < 12 && remC < 20 && remCal < 180) return []

  const suggestions = []

  // 1. 蛋白质缺口显著：优先推荐高蛋白低脂补给
  if (remP >= 15) {
    const wheyGrams = Math.min(45, Math.max(25, Math.round((remP / 0.78) / 5) * 5))
    const wheyCal = Math.round(wheyGrams * 3.8)
    if (wheyCal <= remCal + 60) {
      const p = Math.round(wheyGrams * 0.78 * 10) / 10
      const c = Math.round(wheyGrams * 0.08 * 10) / 10
      const f = Math.round(wheyGrams * 0.045 * 10) / 10
      suggestions.push({
        id: 'whey',
        title: `乳清蛋白粉 ${wheyGrams}g`,
        tag: '高效补蛋白',
        calories: wheyCal,
        protein: p,
        carbs: c,
        fat: f,
        items: [{ name: '乳清蛋白粉', grams: wheyGrams, calories: wheyCal, protein: p, carbs: c, fat: f }]
      })
    }

    const chickenGrams = Math.min(200, Math.max(100, Math.round((remP / 0.246) / 10) * 10))
    const chickenCal = Math.round(chickenGrams * 1.33)
    if (chickenCal <= remCal + 80) {
      const p = Math.round(chickenGrams * 0.246 * 10) / 10
      const c = Math.round(chickenGrams * 0.005 * 10) / 10
      const f = Math.round(chickenGrams * 0.032 * 10) / 10
      suggestions.push({
        id: 'chicken',
        title: `即食鸡胸肉 ${chickenGrams}g`,
        tag: '高饱腹增肌',
        calories: chickenCal,
        protein: p,
        carbs: c,
        fat: f,
        items: [{ name: '鸡胸肉', grams: chickenGrams, calories: chickenCal, protein: p, carbs: c, fat: f }]
      })
    }
  }

  // 2. 碳水与蛋白双缺口：推荐练后经典碳蛋组合
  if (remC >= 20 && remCal >= 220) {
    suggestions.push({
      id: 'banana_yogurt',
      title: '香蕉 1 根 + 希腊酸奶 180g',
      tag: '练后快补',
      calories: 282,
      protein: 17.5,
      carbs: 34.4,
      fat: 9.4,
      items: [
        { name: '香蕉', grams: 120, calories: 107, protein: 1.3, carbs: 27.4, fat: 0.4 },
        { name: '希腊酸奶', grams: 180, calories: 175, protein: 16.2, carbs: 7.0, fat: 9.0 }
      ]
    })
  } else if (remC >= 25 && remCal >= 110) {
    suggestions.push({
      id: 'sweet_potato',
      title: '烤红薯 150g',
      tag: '优质慢碳',
      calories: 129,
      protein: 2.4,
      carbs: 30.2,
      fat: 0.2,
      items: [
        { name: '红薯', grams: 150, calories: 129, protein: 2.4, carbs: 30.2, fat: 0.2 }
      ]
    })
  }

  if (suggestions.length === 0 && remCal >= 100) {
    suggestions.push({
      id: 'eggs',
      title: '水煮全鸡蛋 2 颗 (100g)',
      tag: '均衡加餐',
      calories: 144,
      protein: 13.3,
      carbs: 1.1,
      fat: 8.8,
      items: [
        { name: '全鸡蛋', grams: 100, calories: 144, protein: 13.3, carbs: 1.1, fat: 8.8 }
      ]
    })
  }

  return suggestions.slice(0, 3)
}

/**
 * 根据食物名称与分类返回更符合国人日常习惯的快捷份量（如 1个鸡蛋50g / 1勺蛋白粉30g / 1小碗米饭150g）
 * @param {{ name?: string, category?: string }} food
 * @returns {Array<{ label: string, grams: number }>}
 */
export function getSmartPortionPresets(food = {}) {
  const name = String(food?.name || '')
  const cat = String(food?.category || '')

  if (/蛋白粉|酪蛋白/.test(name)) {
    return [
      { label: '1勺', grams: 30 },
      { label: '1.5勺', grams: 45 },
      { label: '2勺', grams: 60 },
      { label: '100g', grams: 100 }
    ]
  }
  if (/鸡蛋|卤蛋|茶叶蛋/.test(name)) {
    return [
      { label: '1个', grams: 50 },
      { label: '2个', grams: 100 },
      { label: '3个', grams: 150 },
      { label: '4个', grams: 200 }
    ]
  }
  if (/橄榄油|花生酱|奇亚籽|巴旦木|核桃|腰果|开心果|黑巧克力/.test(name)) {
    return [
      { label: '1勺', grams: 15 },
      { label: '1小把', grams: 25 },
      { label: '50g', grams: 50 },
      { label: '100g', grams: 100 }
    ]
  }
  if (cat === '饮品' || /牛奶|豆浆|燕麦奶|椰子水|咖啡|茶|可乐|酸奶/.test(name)) {
    return [
      { label: '半杯', grams: 150 },
      { label: '1盒/杯', grams: 250 },
      { label: '大杯', grams: 350 },
      { label: '1瓶', grams: 500 }
    ]
  }
  if (/面包|吐司|贝果|馒头|包子|饭团|三明治|蛋白棒/.test(name)) {
    return [
      { label: '1片/个', grams: 60 },
      { label: '1份', grams: 100 },
      { label: '2个', grams: 150 },
      { label: '200g', grams: 200 }
    ]
  }
  if (cat === '轻食外卖') {
    return [
      { label: '半份', grams: 180 },
      { label: '1小份', grams: 280 },
      { label: '1标准份', grams: 380 },
      { label: '大份', grams: 500 }
    ]
  }
  if (cat === '主食') {
    return [
      { label: '半碗', grams: 100 },
      { label: '1小碗', grams: 150 },
      { label: '1大碗', grams: 220 },
      { label: '300g', grams: 300 }
    ]
  }
  if (cat === '水果') {
    return [
      { label: '小份', grams: 80 },
      { label: '1个', grams: 150 },
      { label: '200g', grams: 200 },
      { label: '300g', grams: 300 }
    ]
  }
  return [
    { label: '50g', grams: 50 },
    { label: '100g', grams: 100 },
    { label: '150g', grams: 150 },
    { label: '200g', grams: 200 },
    { label: '300g', grams: 300 }
  ]
}
