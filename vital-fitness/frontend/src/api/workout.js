import { get, post, put, del } from '../utils/request'

// 获取动作库
export const getExercises = (category) => get('/exercises/', { category })

// 创建自定义动作
export const createExercise = (data) => post('/exercises/', data)

// 删除当前用户的自定义动作
export const deleteExercise = (id) => del(`/exercises/${id}`)

// 创建单条训练记录
export const createWorkout = (data) => post('/workouts/', data)

// 提交一次完整训练会话（多动作 + 训练时长 + 自动计算容量与 PR）
export const createWorkoutSession = (data, opts = {}) => post('/workouts/session', data, opts)

// 获取训练记录列表
export const getWorkouts = (params) => get('/workouts/', params)

// 获取某动作的历史最近记录与个人最佳(PR)
export const getExerciseHistory = (exerciseId) => get('/workouts/history', { exercise_id: exerciseId }, { silent: true })

// 获取单条训练记录
export const getWorkout = (id) => get(`/workouts/${id}`)

// 更新训练记录
export const updateWorkout = (id, data) => put(`/workouts/${id}`, data)

// 删除训练记录
export const deleteWorkout = (id) => del(`/workouts/${id}`)

// 自定义训练模板
export const getWorkoutTemplates = () => get('/workout-templates/', {}, { silent: true })
export const createWorkoutTemplate = (data) => post('/workout-templates/', data)
export const updateWorkoutTemplate = (id, data) => put(`/workout-templates/${id}`, data)
export const deleteWorkoutTemplate = (id) => del(`/workout-templates/${id}`)
