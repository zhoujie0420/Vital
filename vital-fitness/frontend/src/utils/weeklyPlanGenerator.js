/**
 * 智能周度训练计划生成器（纯函数，零外部依赖，微信完全合规）
 * 根据用户的「阶段目标」与「每周可训练天数（2-5天）」，自动匹配最优分化排程、
 * 合理安排恢复间隔与每周训练场次目标，并可直接写入云端 workout_schedule（同时联动碳循环高/低碳日）。
 */

export const PLAN_GOALS = [
  { key: 'cut', label: '减脂塑形', desc: '保肌提代谢，控制单次疲劳' },
  { key: 'bulk', label: '增肌围度', desc: '中高容量分化，重点覆盖大肌群' },
  { key: 'strength', label: '力量进阶', desc: '复合主项优先，充足恢复间隔' }
]

export const PLAN_DAYS_OPTIONS = [2, 3, 4, 5]

const REST = { type: 'rest', id: 'rest', title: '休息日' }

/**
 * 生成推荐的周一至周日排程与说明
 * @param {{ goal?: 'cut'|'bulk'|'strength', daysPerWeek?: number }} options
 * @returns {{ title: string, rationale: string, weeklyGoal: number, schedule: Record<string, { type: string, id: string, title: string }> }}
 */
export function generateWeeklyWorkoutPlan({ goal = 'bulk', daysPerWeek = 3 } = {}) {
  const days = Math.min(5, Math.max(2, Math.round(Number(daysPerWeek) || 3)))
  const goalMeta = PLAN_GOALS.find(g => g.key === goal) || PLAN_GOALS[1]

  if (days === 2) {
    return {
      title: `每周 2 练 · 上下肢高效分化（${goalMeta.label}）`,
      rationale: '每周 2 次覆盖全身大肌群，周二与周五间隔 72 小时充分恢复，最适合忙碌上班族保持进步。',
      weeklyGoal: 2,
      schedule: {
        '1': REST,
        '2': { type: 'builtin', id: 'upper_a', title: '上肢力量' },
        '3': REST,
        '4': REST,
        '5': { type: 'builtin', id: 'lower_a', title: '下肢与核心' },
        '6': REST,
        '7': REST
      }
    }
  }

  if (days === 3) {
    const isStrength = goal === 'strength'
    return {
      title: isStrength ? '每周 3 练 · 经典全身力量分化' : `每周 3 练 · 推拉腿经典三分化（${goalMeta.label}）`,
      rationale: isStrength
        ? '周一/三/五隔天全身刺激，高频打磨卧推/深蹲/硬拉三大项技术与力量。'
        : '推/拉/腿三大模块互不干扰，周一/三/五训练，周二/四/六/日恢复并配合碳循环高低碳切换。',
      weeklyGoal: 3,
      schedule: isStrength
        ? {
            '1': { type: 'builtin', id: 'fullbody_a', title: '全身力量 A' },
            '2': REST,
            '3': { type: 'builtin', id: 'fullbody_b', title: '全身力量 B' },
            '4': REST,
            '5': { type: 'builtin', id: 'fullbody_a', title: '全身力量 A' },
            '6': REST,
            '7': REST
          }
        : {
            '1': { type: 'builtin', id: 'push', title: '推日（胸肩三头）' },
            '2': REST,
            '3': { type: 'builtin', id: 'pull', title: '拉日（背二头）' },
            '4': REST,
            '5': { type: 'builtin', id: 'legs', title: '腿日（下肢核心）' },
            '6': REST,
            '7': REST
          }
    }
  }

  if (days === 4) {
    return {
      title: `每周 4 练 · 上下肢双循环（${goalMeta.label}）`,
      rationale: '每周上下肢各练 2 次，周三与周末安排恢复日，兼顾增肌容量与中枢神经恢复。',
      weeklyGoal: 4,
      schedule: {
        '1': { type: 'builtin', id: 'upper_a', title: '上肢 A（胸背重点）' },
        '2': { type: 'builtin', id: 'lower_a', title: '下肢 A（股四重点）' },
        '3': REST,
        '4': { type: 'builtin', id: 'upper_b', title: '上肢 B（肩臂重点）' },
        '5': { type: 'builtin', id: 'lower_b', title: '下肢 B（臀腿后链）' },
        '6': REST,
        '7': REST
      }
    }
  }

  // 5 days
  return {
    title: `每周 5 练 · 胸背腿肩臂五分化（${goalMeta.label}）`,
    rationale: '每个大肌群享有独立高容量训练日，周四与周日插入双恢复日防止过度训练。',
    weeklyGoal: 5,
    schedule: {
      '1': { type: 'builtin', id: 'bro_chest', title: '胸部专项' },
      '2': { type: 'builtin', id: 'bro_back', title: '背部专项' },
      '3': { type: 'builtin', id: 'bro_legs', title: '腿部专项' },
      '4': REST,
      '5': { type: 'builtin', id: 'bro_shoulders', title: '肩部专项' },
      '6': { type: 'builtin', id: 'bro_arms', title: '手臂与核心' },
      '7': REST
    }
  }
}
