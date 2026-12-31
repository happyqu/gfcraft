// API 地址只接受同源绝对路径或 HTTP(S) URL，不接受协议相对地址。
export function normalizeAPIBaseURL(value = '/api') {
  const base = String(value).trim()
  if (/[\\?#\u0000-\u0020\u007f]/.test(base)) {
    throw new Error('Invalid apiBaseURL: unexpected URL characters')
  }
  if (base.startsWith('/') && !base.startsWith('//')) {
    return base
  }
  if (/^https?:\/\//i.test(base)) {
    const url = new URL(base)
    if (!url.username && !url.password && !url.search && !url.hash) return url.href
  }
  throw new Error('Invalid apiBaseURL: expected an absolute path or HTTP(S) URL')
}

export function isAPIOrigin(requestURL, apiBaseURL, pageURL) {
  try {
    const target = new URL(requestURL, pageURL)
    const api = new URL(apiBaseURL, pageURL)
    return target.origin === api.origin && /^https?:$/.test(target.protocol)
  } catch {
    return false
  }
}
