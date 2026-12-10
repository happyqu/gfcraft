export function storageRef(value) {
  if (value && typeof value === 'object') return String(value.ref || '')
  return typeof value === 'string' && value.includes('://') && !value.startsWith('data:') ? value : ''
}

export function storageURL(value) {
  if (value && typeof value === 'object') return String(value.url || '')
  return typeof value === 'string' && !storageRef(value) ? value : ''
}

export function storageFile(value) {
  return { ref: storageRef(value), url: storageURL(value) }
}

export function storageName(value, fallback = 'file') {
  const ref = storageRef(value)
  if (ref) return decodeURIComponent(ref.split('/').pop() || fallback)
  if (String(value).startsWith('data:')) return fallback
  return decodeURIComponent(storageURL(value).split('/').pop() || fallback)
}

export function sameStorageValue(left, right) {
  return storageRef(left) === storageRef(right) && storageURL(left) === storageURL(right)
}
