import request from '@/common/http/request'

let adminConfigPromise = null
let adminConfigCache = null

const defaultAdminConfig = {
  env: '',
  envName: '',
  title: '管理系统',
  logo: '',
  menuSearch: true
}

export function getAdminConfig({ force = false } = {}) {
  if (!force && adminConfigCache) {
    return Promise.resolve(adminConfigCache)
  }

  if (!force && adminConfigPromise) {
    return adminConfigPromise
  }

  adminConfigPromise = request({
    url: '/admin/config',
    method: 'get'
  })
    .then(data => {
      adminConfigCache = {
        ...defaultAdminConfig,
        ...(data || {})
      }
      return adminConfigCache
    })
    .catch(error => {
      adminConfigCache = defaultAdminConfig
      throw error
    })
    .finally(() => {
      adminConfigPromise = null
    })

  return adminConfigPromise
}

export function getCachedAdminConfig() {
  return adminConfigCache || defaultAdminConfig
}
