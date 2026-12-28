import request from '@/common/http/request'

export function getAdminxSchema(schemaUrl) {
  return request({
    url: schemaUrl,
    method: 'get'
  })
}

export function getAdminxList(listUrl, params, signal) {
  return request({
    url: listUrl,
    method: 'get',
    params,
    signal
  })
}

export function getAdminxDetail(baseUrl, id, edit = false) {
  return request({
    url: `${baseUrl}/${id}${edit ? '/edit' : ''}`,
    method: 'get'
  })
}

export function getAdminxOptions(baseUrl, field, params) {
  return request({
    url: `${baseUrl}/options/${field}`,
    method: 'get',
    params
  })
}

export function getAdminxFormValue(baseUrl) {
  return request({
    url: `${baseUrl}/value`,
    method: 'get'
  })
}

export function submitAdminxForm(baseUrl, data) {
  return request({
    url: `${baseUrl}/submit`,
    method: 'post',
    data
  })
}

export function createAdminxRecord(baseUrl, data) {
  return request({
    url: baseUrl,
    method: 'post',
    data
  })
}

export function updateAdminxRecord(baseUrl, id, data) {
  return request({
    url: `${baseUrl}/${id}`,
    method: 'put',
    data: {
      ...data,
      id
    }
  })
}

export function updateAdminxInlineCell(baseUrl, id, data) {
  return request({
    url: `${baseUrl}/${id}/inline`,
    method: 'put',
    data: {
      ...data,
      id
    }
  })
}

export function forceDeleteAdminxRecord(baseUrl, id) {
  return request({ url: `${baseUrl}/${id}/force-delete`, method: 'delete' })
}

export function restoreAdminxRecord(baseUrl, id) {
  return request({ url: `${baseUrl}/${id}/restore`, method: 'put' })
}

export function deleteAdminxRecord(baseUrl, id) {
  return request({
    url: `${baseUrl}/${id}`,
    method: 'delete'
  })
}

export function batchDeleteAdminxRecords(baseUrl, ids) {
  return request({
    url: `${baseUrl}/batch-delete`,
    method: 'post',
    data: { ids }
  })
}

export function runAdminxAction(baseUrl, action, data) {
  return request({
    url: `${baseUrl}/action/${action}`,
    method: 'post',
    data
  })
}

export function exportAdminxRecords(baseUrl, params) {
  return request({
    url: `${baseUrl}/export`,
    method: 'get',
    params,
    responseType: 'blob',
    downloadResponse: true,
    timeout: 0
  })
}
