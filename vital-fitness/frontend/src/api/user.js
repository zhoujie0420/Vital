import { post, get, put, del } from '../utils/request'

// 账号注册（Web 端）
export const register = (data) => post('/auth/register', data)

// 账号密码登录（Web 端）
export const login = (data) => post('/auth/login', data)

// 微信登录
export const wxLogin = (code) => post('/auth/wx-login', { code })

// 小程序内登录已有 Web 账号并绑定当前微信
export const wxBindLogin = (data) => post('/auth/wx-bind-login', data)

// 用户登出
export const logout = () => post('/auth/logout')

// 获取用户资料
export const getProfile = () => get('/users/profile')

// 更新用户资料
export const updateProfile = (data) => put('/users/profile', data)

// 绑定/修改 Web 登录账号密码（打通小程序与 Web 双端数据）
export const bindAccount = (data) => post('/users/bind-account', data)

// 导出当前用户全部个人数据（JSON）
export const exportMyData = () => get('/users/export')

// 注销当前账号并清理关联数据
export const deleteMyAccount = () => del('/users/account')

// 个人访问令牌（MCP 外部客户端接入）
export const listMcpTokens = () => get('/mcp-tokens/')
export const createMcpToken = (data) => post('/mcp-tokens/', data)
export const revokeMcpToken = (id) => del(`/mcp-tokens/${id}`)
