import request from '@/common/http/request'

const globalActionBaseUrl = '/admin/global-action'

export function getGlobalActionSchema() {
  return request({
    url: `${globalActionBaseUrl}/schema`,
    method: 'get'
  })
}

export function runGlobalAction(action, data = {}) {
  return request({
    url: `${globalActionBaseUrl}/action/${action}`,
    method: 'post',
    data
  })
}

