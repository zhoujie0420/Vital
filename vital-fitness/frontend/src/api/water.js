import { get, post, del } from '../utils/request'

// 获取指定日期饮水记录（默认今天）
export const getDailyWater = (date = '') => get('/water/today', date ? { date } : {}, { silent: true })

// 饮水打卡 (+250ml / +500ml 等)
export const addWaterRecord = (data) => post('/water/', data)

// 撤销单条饮水打卡
export const deleteWaterRecord = (id) => del(`/water/${id}`)
