import axios from 'axios'
import { normalizeAPIBaseURL, isAPIOrigin } from './api-url.js'
import { ElMessage } from 'element-plus/es/components/message/index'

function responseMessage(data, fallback = '请求失败') {
  return data?.msg || data?.message || data?.error || fallback
}

export function isAuthExpiredError(error) {
  return Boolean(error?.authExpired)
}

function isLoginRequest(config = {}) {
  return String(config.url || '').includes('/admin/login')
}

function shouldNotifyAuthExpired(config = {}) {
  return !isLoginRequest(config) && !config.silentAuthExpired
}

function rejectAuthExpired(message, config, error = authExpiredError(message)) {
  if (shouldNotifyAuthExpired(config)) {
    notifyAuthExpired(message)
  }
  error.authExpired = true
  return Promise.reject(error)
}

function notifyAuthExpired(message = '登录已过期，请重新登录') {
  window.dispatchEvent(new CustomEvent('auth:expired', {
    detail: { message }
  }))
}

function authExpiredError(message) {
  const error = new Error(message)
  error.authExpired = true
  return error
}

// 创建axios实例
const service = axios.create({
  baseURL: '/api',
  timeout: 15000
})

// 在创建路由前配置。相对地址仍沿用原有同源网关规则。
export function configureRequest(apiBaseURL = '/api') {
  service.defaults.baseURL = normalizeAPIBaseURL(apiBaseURL)
}

// 请求拦截器
service.interceptors.request.use(
  config => {
    // 添加token
    const token = localStorage.getItem('token')
    if (token && isAPIOrigin(service.getUri(config), service.defaults.baseURL, window.location.href)) {
      config.headers['X-Token'] = token
    }
    return config
  },
  error => {
    console.error('请求错误:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
service.interceptors.response.use(
  async response => {
    let res = response.data

    if (res instanceof Blob && response.headers['content-type']?.includes('application/json')) {
      const text = await res.text()
      res = text ? JSON.parse(text) : {}
    }

    // 如果返回的状态码不是200,则认为是错误
    if (response.status !== 200) {
      const message = responseMessage(res)
      if (response.status === 401 && !isLoginRequest(response.config)) {
        return rejectAuthExpired(message, response.config)
      }
      ElMessage.error(message)
      return Promise.reject(new Error(message))
    }

    // GoFrame返回格式为 {code: 0, message: "OK", data: {}}
    // 如果有错误码，则认为是业务错误
    if (res.code !== undefined && res.code !== 0) {
      const message = responseMessage(res)
      if (Number(res.code) === 401 && !isLoginRequest(response.config)) {
        return rejectAuthExpired(message, response.config)
      }
      ElMessage.error(message)
      return Promise.reject(Object.assign(new Error(message), { status: Number(res.code) }))
    }

    if (res instanceof Blob && response.config?.downloadResponse) {
      return { blob: res, disposition: response.headers['content-disposition'] || '' }
    }

    // 返回data部分
    return res.data || res
  },
  error => {
    // 主动取消列表等读取请求不是网络故障，不弹出错误提示。
    if (axios.isCancel(error) || error?.code === 'ERR_CANCELED') {
      return Promise.reject(error)
    }
    console.error('响应错误:', error)

    let message = '请求失败'
    if (error.response) {
      switch (error.response.status) {
        case 400:
          message = responseMessage(error.response.data, '请求参数错误')
          break
        case 401:
          message = responseMessage(error.response.data, '未授权,请重新登录')
          if (!isLoginRequest(error.config)) {
            return rejectAuthExpired(message, error.config, error)
          }
          break
        case 403:
          message = responseMessage(error.response.data, '拒绝访问')
          break
        case 404:
          message = responseMessage(error.response.data, '请求的资源不存在')
          break
        case 500:
          message = responseMessage(error.response.data, '服务器错误')
          break
        default:
          message = responseMessage(error.response.data)
      }
    } else if (error.request) {
      message = '网络错误,请检查网络连接'
    }

    ElMessage.error(message)
    return Promise.reject(error)
  }
)

export default service
