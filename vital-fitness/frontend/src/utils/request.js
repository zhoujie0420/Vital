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

const request = (options) => {
  return new Promise((resolve, reject) => {
    const token = uni.getStorageSync('token')

    uni.request({
      url: BASE_URL + options.url,
      method: options.method || 'GET',
      data: options.data || {},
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
}

export const get = (url, data, opts = {}) => request({ url, method: 'GET', data, ...opts })
export const post = (url, data, opts = {}) => request({ url, method: 'POST', data, ...opts })
export const put = (url, data, opts = {}) => request({ url, method: 'PUT', data, ...opts })
export const del = (url, data, opts = {}) => request({ url, method: 'DELETE', data, ...opts })

export default request
