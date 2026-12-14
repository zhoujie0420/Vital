import { post, get, put } from '../utils/request'

// 账号注册（Web 端）
export const register = (data) => post('/auth/register', data)

// 账号密码登录（Web 端）
export const login = (data) => post('/auth/login', data)

// 微信登录
export const wxLogin = (code) => post('/auth/wx-login', { code })

// 用户登出
export const logout = () => post('/auth/logout')

// 获取用户资料
export const getProfile = () => get('/users/profile')

// 更新用户资料
export const updateProfile = (data) => put('/users/profile', data)

// 绑定/修改 Web 登录账号密码（打通小程序与 Web 双端数据）
export const bindAccount = (data) => post('/users/bind-account', data)
