import { describe, it, expect } from 'vitest'
import { parseStrongOrHevyCSV, parseVitalBackupJSON } from '../dataImport.js'

describe('Strong / Hevy CSV importer', () => {
  it('parses Strong CSV format into grouped sessions and sets', () => {
    const csv = [
      'Date,Workout Name,Exercise Name,Set Order,Weight,Reps,RPE',
      '2026-12-20 18:00:00,Push Day,Bench Press,1,80,8,8.5',
      '2026-12-20 18:00:00,Push Day,Bench Press,2,80,8,9',
      '2026-12-20 18:00:00,Push Day,Incline Dumbbell Press,1,28,10,',
      '2026-12-22 19:00:00,Leg Day,Squat,1,100,5,8'
    ].join('\n')

    const res = parseStrongOrHevyCSV(csv)
    expect(res.totalSets).toBe(4)
    expect(res.sessions).toHaveLength(2)
    expect(res.sessions[0].date).toBe('2026-12-20')
    expect(res.sessions[0].title).toBe('Push Day')
    expect(res.sessions[0].exercises).toHaveLength(2)
    expect(res.sessions[0].exercises[0].sets[0]).toEqual({ weight: 80, reps: 8, rpe: 8.5 })
  })

  it('parses Hevy CSV column names cleanly', () => {
    const csv = [
      'title,start_time,exercise_title,weight_kg,reps',
      'Pull Day,2026-12-21T10:00:00Z,Pull Up,0,12'
    ].join('\n')
    const res = parseStrongOrHevyCSV(csv)
    expect(res.sessions).toHaveLength(1)
    expect(res.sessions[0].exercises[0].name).toBe('Pull Up')
    expect(res.sessions[0].exercises[0].sets[0]).toEqual({ weight: 0, reps: 12 })
  })

  it('validates Vital backup JSON summary', () => {
    const ok = parseVitalBackupJSON(JSON.stringify({ workouts: [{}, {}], diet_records: [{}], weight_records: [] }))
    expect(ok.valid).toBe(true)
    expect(ok.workouts).toBe(2)
    expect(ok.diets).toBe(1)
    expect(parseVitalBackupJSON('invalid').valid).toBe(false)
  })
})
