/**
 * 统一请求封装
 */
import { useUserStore } from '../store'

// 条件编译：H5 用相对路径（nginx 代理），小程序直接请求服务器
let BASE_URL = 'https://api.bodysynclab.fun/api/v1'
// #ifdef H5
BASE_URL = '/api/v1'
// #endif

let isShowing401Modal = false

function cleanQueryData(data) {
  if (!data || typeof data !== 'object' || Array.isArray(data)) return data || {}
  const cleaned = {}
  for (const key of Object.keys(data)) {
    const val = data[key]
    if (val !== undefined && val !== null) {
      cleaned[key] = val
    }
  }
  return cleaned
}

const request = (options) => {
  const method = (options.method || 'GET').toUpperCase()
  const maxRetries = typeof options.retries === 'number'
    ? options.retries
    : (method === 'GET' ? 1 : 0)

  const attempt = (retryLeft) => new Promise((resolve, reject) => {
    const token = uni.getStorageSync('token')
    const reqData = method === 'GET' ? cleanQueryData(options.data) : (options.data || {})

    uni.request({
      url: BASE_URL + options.url,
      method,
      data: reqData,
      timeout: options.timeout || 15000,
      header: {
        'Content-Type': 'application/json',
        ...(token ? { 'Authorization': 'Bearer ' + token } : {}),
        ...(options.header || {})
      },
      success: (res) => {
        if (res.statusCode === 401) {
          // token 过期，同步清理 Pinia 和本地登录态，避免强制跳转打断用户浏览
          try {
            useUserStore().logout()
          } catch (e) {
            uni.removeStorageSync('token')
            uni.removeStorageSync('userInfo')
          }
          if (!options.silent && !isShowing401Modal) {
            isShowing401Modal = true
            uni.showModal({
              title: '登录提示',
              content: '登录已过期，是否重新登录？',
              confirmText: '去登录',
              cancelText: '再看看',
              success: (modalRes) => {
                if (modalRes.confirm) {
                  uni.navigateTo({ url: '/pages/auth/login' })
                }
              },
              complete: () => {
                setTimeout(() => { isShowing401Modal = false }, 400)
              }
            })
          }
          const authErr = new Error('登录已过期')
          authErr.statusCode = 401
          reject(authErr)
          return
        }

        if (res.statusCode >= 200 && res.statusCode < 300) {
          resolve(res.data)
        } else {
          // 幂等 GET 遇瞬时 5xx 自动静默重试一次，避免弱网/瞬断直接弹"查询失败"
          if (res.statusCode >= 500 && retryLeft > 0) {
            setTimeout(() => {
              attempt(retryLeft - 1).then(resolve).catch(reject)
            }, 350)
            return
          }
          const msg = (res.data && res.data.message) || '请求失败'
          if (!options.silent) {
            uni.showToast({ title: msg, icon: 'none' })
          }
          const httpErr = new Error(msg)
          httpErr.statusCode = res.statusCode
          reject(httpErr)
        }
      },
      fail: (err) => {
        if (retryLeft > 0) {
          setTimeout(() => {
            attempt(retryLeft - 1).then(resolve).catch(reject)
          }, 350)
          return
        }
        if (!options.silent) {
          uni.showToast({ title: '网络异常，请稍后重试', icon: 'none' })
        }
        const netErr = err instanceof Error ? err : new Error((err && err.errMsg) || '网络异常')
        netErr.isNetworkError = true
        netErr.raw = err
        reject(netErr)
      }
    })
  })

  return attempt(maxRetries)
}

export const get = (url, data, opts = {}) => request({ url, method: 'GET', data, ...opts })
export const post = (url, data, opts = {}) => request({ url, method: 'POST', data, ...opts })
export const put = (url, data, opts = {}) => request({ url, method: 'PUT', data, ...opts })
export const del = (url, data, opts = {}) => request({ url, method: 'DELETE', data, ...opts })

export default request
