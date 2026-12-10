import request from '@/common/http/request'

/**
 * 判断日期或时间范围是否配置了双字段映射（rangeFields）。
 */
export function isDateRangeField(field) {
  return ['date_range', 'datetime_range', 'time_range'].includes(field?.type) &&
    Array.isArray(field?.props?.rangeFields) && field.props.rangeFields.length === 2
}

/**
 * 初始化日期或时间范围的两个目标字段。
 */
export function initDateRangeModel(field, model, ...sources) {
  const [startField, endField] = field.props.rangeFields
  const startVal = sources
    .map(source => source?.[startField])
    .find(value => value !== undefined && value !== null && value !== '')
  const endVal = sources
    .map(source => source?.[endField])
    .find(value => value !== undefined && value !== null && value !== '')
  model[startField] = startVal ?? (Array.isArray(field.default) ? field.default[0] : '') ?? ''
  model[endField] = endVal ?? (Array.isArray(field.default) ? field.default[1] : '') ?? ''
  model[field.field] = model[startField] && model[endField] ? [model[startField], model[endField]] : []
}

/**
 * 递归遍历 model，将 base64 图片上传为文件引用对象。
 */
export async function resolveBase64Images(model, uploadUrl) {
  const resolved = {}
  const uploads = []

  for (const key of Object.keys(model)) {
    const value = model[key]
    if (typeof value === 'string' && value.startsWith('data:image/')) {
      uploads.push(
        (async () => {
          resolved[key] = await uploadImageFromBase64(uploadUrl, value)
        })()
      )
    } else if (Array.isArray(value)) {
      resolved[key] = await resolveBase64InArray(value, uploadUrl)
    } else if (value && typeof value === 'object') {
      resolved[key] = await resolveBase64Images(value, uploadUrl)
    } else {
      resolved[key] = value
    }
  }
  await Promise.all(uploads)
  return resolved
}

async function resolveBase64InArray(arr, uploadUrl) {
  return Promise.all(arr.map(async (item) => {
    if (Array.isArray(item)) {
      return resolveBase64InArray(item, uploadUrl)
    }
    if (item && typeof item === 'object') {
      return resolveBase64Images(item, uploadUrl)
    }
    if (typeof item === 'string' && item.startsWith('data:image/')) {
      return uploadImageFromBase64(uploadUrl, item)
    }
    return item
  }))
}

async function uploadImageFromBase64(uploadUrl, dataUrl) {
  const match = dataUrl.match(/image\/(\w+)/)
  const ext = match?.[1] || 'png'
  const response = await request({
    url: uploadUrl,
    method: 'post',
    data: {
      type: 'image',
      name: `image.${ext}`,
      data: dataUrl
    }
  })
  return { ref: response.ref, url: response.url }
}
