import { describe, it, expect, beforeEach } from 'vitest'
import {
  WORKOUT_ROUTINES,
  WORKOUT_SPLIT_PLANS,
  buildScheduleFromSplitPlan,
  nextSetType,
  getSetBadge,
  kgToDisplay,
  displayToKg,
  formatClock,
  formatDurationLabel,
  computeExerciseVolume,
  computeSessionStats,
  formatPreviousSetText,
  isTimedExercise,
  isSetBeatingPR,
  computeMuscleRecovery,
  hasTemplateChanged,
  recordRecentExerciseIds,
  loadRecentExerciseIds,
  parseWorkoutSchedule,
  getTodaySchedulePlan,
  findNextPendingSet,
  computeOverloadSuggestion,
  summarizeWorkoutDay,
  buildCalendarMonth,
  buildCurrentWeek,
  saveActiveDraft,
  loadActiveDraft,
  clearActiveDraft,
  getDraftElapsedSeconds,
  buildWorkoutReportText
} from '../workoutSession'

describe('workoutSession helpers (v2.2 训记风)', () => {
  beforeEach(() => {
    clearActiveDraft()
  })

  it('provides built-in split routines', () => {
    expect(WORKOUT_ROUTINES.length).toBeGreaterThanOrEqual(4)
    expect(WORKOUT_ROUTINES.map(r => r.id)).toContain('push')
    expect(WORKOUT_ROUTINES.map(r => r.id)).toContain('pull')
    expect(WORKOUT_ROUTINES.map(r => r.id)).toContain('legs')
  })

  it('cycles set types and numbers working sets while skipping warmup/dropset/failure', () => {
    expect(nextSetType('normal')).toBe('warmup')
    expect(nextSetType('warmup')).toBe('dropset')
    expect(nextSetType('dropset')).toBe('failure')
    expect(nextSetType('failure')).toBe('normal')

    const sets = [
      { set_type: 'warmup' },
      { set_type: 'normal' },
      { set_type: 'normal' },
      { set_type: 'dropset' },
      { set_type: 'failure' }
    ]
    expect(getSetBadge(sets, 0).text).toBe('W')
    expect(getSetBadge(sets, 1).text).toBe('1')
    expect(getSetBadge(sets, 2).text).toBe('2')
    expect(getSetBadge(sets, 3).text).toBe('D')
    expect(getSetBadge(sets, 4).text).toBe('F')
  })

  it('converts between kg and lbs accurately', () => {
    expect(kgToDisplay(100, 'kg')).toBe('100')
    expect(kgToDisplay(100, 'lbs')).toBe('220.5')
    expect(displayToKg(220.462, 'lbs')).toBe(100)
    expect(displayToKg(62.5, 'kg')).toBe(62.5)
  })

  it('formats elapsed clock and duration labels', () => {
    expect(formatClock(0)).toBe('00:00')
    expect(formatClock(65)).toBe('01:05')
    expect(formatClock(3661)).toBe('01:01:01')
    expect(formatDurationLabel(45)).toBe('45 秒')
    expect(formatDurationLabel(120)).toBe('2 分钟')
    expect(formatDurationLabel(5400)).toBe('1 小时 30 分钟')
  })

  it('excludes warmup sets from effective volume while tracking total valid and done sets', () => {
    const sets = [
      { weight: '40', reps: '12', set_type: 'warmup', done: true },
      { weight: '60', reps: '10', set_type: 'normal', done: true },
      { weight: '65', reps: '8', set_type: 'failure', done: false },
      { weight: '', reps: '12', set_type: 'normal', done: true },
      { weight: '50', reps: '', set_type: 'normal', done: false }
    ]
    expect(computeExerciseVolume(sets, 'kg')).toBe(1120)
    const stats = computeSessionStats([{ sets }], 'kg')
    expect(stats.validSets).toBe(4)
    expect(stats.doneSets).toBe(3)
    expect(stats.warmupSets).toBe(1)
    expect(stats.totalVolume).toBe(1120)
  })

  it('formats previous set text and summarizes daily workouts', () => {
    expect(formatPreviousSetText({ weight: 60, reps: 10 }, 'kg')).toBe('60×10')
    expect(formatPreviousSetText({ weight: 0, reps: 15 }, 'kg')).toBe('自重×15')
    expect(formatPreviousSetText(null, 'kg')).toBe('—')

    const summary = summarizeWorkoutDay('2026-12-14', [
      {
        session_title: '推日',
        duration_seconds: 2400,
        weight: 80,
        sets: 3,
        reps: 8,
        set_details: JSON.stringify([
          { weight: 40, reps: 12, set_type: 'warmup' },
          { weight: 80, reps: 8, set_type: 'normal' },
          { weight: 80, reps: 8, set_type: 'normal' }
        ])
      }
    ])
    expect(summary.session_title).toBe('推日')
    expect(summary.duration_seconds).toBe(2400)
    expect(summary.total_sets).toBe(3)
    expect(summary.total_volume).toBe(1280) // warmup excluded
  })

  it('builds weekly and monthly calendar cells with trained flags', () => {
    const trained = new Set(['2026-12-14'])
    const monthCells = buildCalendarMonth(2026, 11, trained)
    const day14 = monthCells.find(c => !c.empty && c.key === '2026-12-14')
    expect(day14).toBeTruthy()
    expect(day14.hasWorkout).toBe(true)

    const weekCells = buildCurrentWeek(trained, new Date('2026-12-14T10:00:00'))
    expect(weekCells.length).toBe(7)
    expect(weekCells[0].weekday).toBe('一')
    expect(weekCells[0].hasWorkout).toBe(true)
  })

  it('persists active draft and computes live elapsed seconds', () => {
    const start = Date.now() - 15000
    saveActiveDraft({
      sessionTitle: '推日',
      sessionItems: [{ uid: '1' }],
      accumulatedSeconds: 30,
      resumedAt: start,
      isPaused: false
    })
    const loaded = loadActiveDraft()
    expect(loaded).toBeTruthy()
    expect(loaded.sessionTitle).toBe('推日')
    const elapsed = getDraftElapsedSeconds(loaded, start + 15000)
    expect(elapsed).toBe(45)

    clearActiveDraft()
    expect(loadActiveDraft()).toBeNull()
  })

  it('builds shareable workout report text with PRs and set type tags', () => {
    const text = buildWorkoutReportText({
      session_title: '推日 · 胸肩三头',
      workout_date: '2026-12-14T10:00:00Z',
      duration_seconds: 2700,
      exercise_count: 1,
      total_sets: 3,
      total_volume: 1340,
      new_prs: [
        { exercise_name: '杠铃卧推', weight: 80, reps: 8, estimated_1rm: 101.3 }
      ],
      workouts: [
        {
          exercise: { name: '杠铃卧推' },
          weight: 80,
          sets: 3,
          reps: 8,
          set_details: JSON.stringify([
            { weight: 40, reps: 12, set_type: 'warmup' },
            { weight: 70, reps: 10 },
            { weight: 80, reps: 8 }
          ])
        }
      ]
    })
    expect(text).toContain('推日 · 胸肩三头')
    expect(text).toContain('有效容量 1340 kg')
    expect(text).toContain('[W]40kg×12 / 70kg×10 / 80kg×8')
  })

  it('detects timed and cardio exercises by category or name', () => {
    expect(isTimedExercise({ name: '跑步机', category: '有氧' })).toBe(true)
    expect(isTimedExercise({ name: '平板支撑', category: '核心' })).toBe(true)
    expect(isTimedExercise({ name: '跳绳', category: '全身' })).toBe(true)
    expect(isTimedExercise({ name: '杠铃卧推', category: '胸部' })).toBe(false)
    expect(isTimedExercise(null)).toBe(false)
  })

  it('detects live PR sets while excluding warmups and converting lbs', () => {
    const history = { total_sessions: 3, max_weight: 80, estimated_1rm: 100, max_reps: 12 }
    // Warmup excluded even if heavier
    expect(isSetBeatingPR(history, { weight: '100', reps: '5', set_type: 'warmup' }, 'kg')).toBe(false)
    // Beats max weight
    expect(isSetBeatingPR(history, { weight: '82.5', reps: '5', set_type: 'normal' }, 'kg')).toBe(true)
    // Beats estimated 1RM (75 * (1 + 12/30) = 105 > 100)
    expect(isSetBeatingPR(history, { weight: '75', reps: '12', set_type: 'normal' }, 'kg')).toBe(true)
    // Does not beat either (70 * (1 + 10/30) = 93.3)
    expect(isSetBeatingPR(history, { weight: '70', reps: '10', set_type: 'normal' }, 'kg')).toBe(false)
    // Lbs conversion: 185 lbs ≈ 83.9 kg > 80 kg
    expect(isSetBeatingPR(history, { weight: '185', reps: '5', set_type: 'normal' }, 'lbs')).toBe(true)
    // First-time exercise (total_sessions = 0) does not trigger PR badge
    expect(isSetBeatingPR({ total_sessions: 0, max_weight: 0, estimated_1rm: 0, max_reps: 0 }, { weight: '60', reps: '10', set_type: 'normal' }, 'kg')).toBe(false)
    // Bodyweight exercise rep PR
    const bwHistory = { total_sessions: 2, max_weight: 0, estimated_1rm: 0, max_reps: 15 }
    expect(isSetBeatingPR(bwHistory, { weight: '0', reps: '16', set_type: 'normal' }, 'kg')).toBe(true)
    expect(isSetBeatingPR(bwHistory, { weight: '', reps: '15', set_type: 'normal' }, 'kg')).toBe(false)
  })

  it('computes muscle recovery percentages from recent workouts', () => {
    const now = new Date('2026-12-15T16:00:00Z')
    const recovery = computeMuscleRecovery([
      { exercise: { category: '胸部' }, workout_date: '2026-12-15T10:00:00Z' }, // 6h ago -> fatigued
      { exercise: { category: '背部' }, workout_date: '2026-12-11T10:00:00Z' }  // 4d ago -> ready 100%
    ], now)
    expect(recovery.length).toBe(6)
    const chest = recovery.find(r => r.key === '胸部')
    const back = recovery.find(r => r.key === '背部')
    const legs = recovery.find(r => r.key === '腿部')
    expect(chest.status).toBe('fatigued')
    expect(chest.percent).toBeLessThan(50)
    expect(back.percent).toBe(100)
    expect(back.status).toBe('ready')
    expect(legs.percent).toBe(100)
    expect(legs.agoText).toBe('近期未练')
  })

  it('detects template structural changes and records recent exercise IDs', () => {
    const tpl = {
      id: 1,
      exercises: [
        { exercise_id: 1, default_sets: 3, rest_time: 90 },
        { exercise_id: 2, default_sets: 3, rest_time: 90 }
      ]
    }
    const unchanged = [
      { exercise: { id: 1 }, restTime: 90, sets: [{}, {}, {}] },
      { exercise: { id: 2 }, restTime: 90, sets: [{}, {}, {}] }
    ]
    const modifiedSets = [
      { exercise: { id: 1 }, restTime: 90, sets: [{}, {}, {}, {}] },
      { exercise: { id: 2 }, restTime: 90, sets: [{}, {}, {}] }
    ]
    expect(hasTemplateChanged(tpl, unchanged)).toBe(false)
    expect(hasTemplateChanged(tpl, modifiedSets)).toBe(true)

    recordRecentExerciseIds([5, 1, 5, 9])
    expect(loadRecentExerciseIds().slice(0, 3)).toEqual([5, 1, 9])
  })

  it('parses weekly workout schedule and resolves today plan accurately', () => {
    const raw = JSON.stringify({
      '2': { type: 'builtin', id: 'push', title: '推日 · 胸肩三头' },
      '7': { type: 'rest', id: 'rest', title: '休息日' }
    })
    const map = parseWorkoutSchedule(raw)
    expect(map['2'].id).toBe('push')
    // 2026-12-15 is Tuesday (key '2')
    const tue = getTodaySchedulePlan(raw, new Date('2026-12-15T10:00:00'))
    expect(tue.title).toBe('推日 · 胸肩三头')
    // 2026-12-20 is Sunday (key '7')
    const sun = getTodaySchedulePlan(raw, new Date('2026-12-20T10:00:00'))
    expect(sun.type).toBe('rest')
    // 2026-12-16 is Wednesday (unassigned)
    expect(getTodaySchedulePlan(raw, new Date('2026-12-16T10:00:00'))).toBeNull()
  })

  it('locates next pending set across exercises for immersive focus mode', () => {
    const items = [
      { exercise: { name: '卧推' }, sets: [{ done: true }, { done: true }] },
      { exercise: { name: '上斜哑铃' }, sets: [{ done: true }, { done: false }] },
      { exercise: { name: '夹胸' }, sets: [{ done: false }] }
    ]
    const n1 = findNextPendingSet(items, 0)
    expect(n1.eIdx).toBe(1)
    expect(n1.sIdx).toBe(1)
    expect(n1.setNumber).toBe(2)
    expect(n1.allDone).toBe(false)

    items[1].sets[1].done = true
    items[2].sets[0].done = true
    const done = findNextPendingSet(items, 2)
    expect(done.allDone).toBe(true)
  })

  it('provides multi-split routines (2/3/4/5/fullbody) and generates valid 7-day split schedules', () => {
    const splits = new Set(WORKOUT_ROUTINES.filter(r => r.id !== 'free').map(r => r.split))
    expect(splits.has('二分化')).toBe(true)
    expect(splits.has('三分化')).toBe(true)
    expect(splits.has('四分化')).toBe(true)
    expect(splits.has('五分化')).toBe(true)
    expect(splits.has('全身')).toBe(true)
    expect(WORKOUT_SPLIT_PLANS.length).toBeGreaterThanOrEqual(5)

    for (const sp of WORKOUT_SPLIT_PLANS) {
      const sched = buildScheduleFromSplitPlan(sp.id)
      expect(Object.keys(sched)).toHaveLength(7)
      const trainingDays = Object.values(sched).filter(d => d.type === 'builtin')
      expect(trainingDays.length).toBeGreaterThanOrEqual(3)
    }
  })

  it('computes progressive overload suggestions for weighted, bodyweight, and timed lifts', () => {
    // Reps >= 10 -> bump weight +2.5kg and drop reps by 2
    const bumpW = computeOverloadSuggestion({
      last_sets: [
        { weight: 40, reps: 12, set_type: 'warmup' },
        { weight: 80, reps: 10, set_type: 'normal' }
      ]
    }, 'kg', false)
    expect(bumpW.mode).toBe('weight')
    expect(bumpW.targetWeight).toBe('82.5')
    expect(bumpW.targetReps).toBe('8')

    // Reps < 10 -> bump reps +1 at same weight
    const bumpR = computeOverloadSuggestion({
      last_sets: [{ weight: 80, reps: 8, set_type: 'normal' }]
    }, 'kg', false)
    expect(bumpR.mode).toBe('reps')
    expect(bumpR.targetWeight).toBe('80')
    expect(bumpR.targetReps).toBe('9')

    // Timed -> +10s
    const timed = computeOverloadSuggestion({
      last_sets: [{ weight: 0, reps: 60, set_type: 'normal' }]
    }, 'kg', true)
    expect(timed.mode).toBe('duration')
    expect(timed.targetReps).toBe('70')
  })
})
