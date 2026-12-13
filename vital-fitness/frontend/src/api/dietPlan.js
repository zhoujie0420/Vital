import { get, post, put, del } from '../utils/request'

// 获取当前用户的云端饮食规划列表
export const getDietPlans = () => get('/diet-plans/', {}, { silent: true })

// 创建或同步保存饮食规划
export const saveDietPlan = (plan) => post('/diet-plans/', plan, { silent: true })

// 更新饮食规划
export const updateDietPlanApi = (id, plan) => put(`/diet-plans/${encodeURIComponent(id)}`, plan, { silent: true })

// 删除饮食规划
export const deleteDietPlanApi = (id) => del(`/diet-plans/${encodeURIComponent(id)}`, {}, { silent: true })

// 激活饮食规划
export const activateDietPlanApi = (id) => post(`/diet-plans/${encodeURIComponent(id)}/activate`, {}, { silent: true })

// 停用饮食规划
export const deactivateDietPlanApi = (id) => post(`/diet-plans/${encodeURIComponent(id)}/deactivate`, {}, { silent: true })
