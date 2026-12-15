import { get, post } from '../utils/request'

export const getDashboard = () => get('/dashboard')
export const getStats = (period) => get('/stats', { period })
export const getExerciseProgress = (exerciseId, period = 'quarter') =>
  get('/stats/exercise-progress', { exercise_id: exerciseId, period })
export const getWeeklyReport = () => get('/stats/weekly-report')
export const getWeeklyCoach = () => post('/stats/weekly-coach', {})
