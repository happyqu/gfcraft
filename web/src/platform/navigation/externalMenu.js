export const MENU_TYPE_EXTERNAL_BLANK = 3
export const MENU_TYPE_EXTERNAL_IFRAME = 4
export const EXTERNAL_BLANK_INDEX_PREFIX = 'external_blank'

export function isExternalUrl(path) {
  return /^https?:\/\//i.test(String(path || ''))
}

export function isExternalBlankMenu(menu) {
  return Number(menu?.type) === MENU_TYPE_EXTERNAL_BLANK && isExternalUrl(menu?.path)
}

export function isExternalIframeMenu(menu) {
  return Number(menu?.type) === MENU_TYPE_EXTERNAL_IFRAME && isExternalUrl(menu?.path)
}

export function isExternalMenu(menu) {
  return isExternalBlankMenu(menu) || isExternalIframeMenu(menu)
}

export function externalFrameRoutePath(menu) {
  return `/external-frame/${menu?.id}`
}

export function externalBlankMenuIndex(menu) {
  return `${EXTERNAL_BLANK_INDEX_PREFIX}:${encodeURIComponent(menu?.path || '')}`
}

export function parseExternalBlankMenuIndex(index) {
  const prefix = `${EXTERNAL_BLANK_INDEX_PREFIX}:`
  if (!String(index || '').startsWith(prefix)) {
    return ''
  }
  try {
    return decodeURIComponent(String(index).slice(prefix.length))
  } catch {
    return ''
  }
}
