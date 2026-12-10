const SPECIAL_REGIONS = new Set(['香港特别行政区', '澳门特别行政区'])

// 表单值始终按省、市、区三个字段读写。
export function normalizeAreaValues(values) {
  const [province = '', city = '', district = ''] = values.map(value => value ?? '')
  return [province, city, district]
}

export function buildAreaOptions(data) {
  const toOptions = parentCode => Object.entries(data[parentCode] || {}).map(([code, name]) => {
    let children = toOptions(code)
    if (parentCode === '86' && SPECIAL_REGIONS.has(name)) {
      children = [{ value: name, label: name, children }]
    }
    return { value: name, label: name, ...(children.length ? { children } : {}) }
  })
  return toOptions('86')
}
