import { getCurrentUserPermissions } from '@/modules/user/api/user'

export function getPermissions() {
  try {
    const userInfo = JSON.parse(localStorage.getItem('userInfo') || '{}')
    return Array.isArray(userInfo.permissions) ? userInfo.permissions : []
  } catch (error) {
    return []
  }
}

export function hasPerm(permission) {
  const permissions = getPermissions()
  return permissions.some(item => permissionMatches(adminPermission(permission), item))
}

export async function refreshPermissions(options = {}) {
  const token = localStorage.getItem('token')
  const response = await getCurrentUserPermissions(options)
  options.signal?.throwIfAborted()
  if (token !== localStorage.getItem('token')) return []
  const permissions = response.permissions || []
  const userInfo = JSON.parse(localStorage.getItem('userInfo') || '{}')
  userInfo.permissions = permissions
  localStorage.setItem('userInfo', JSON.stringify(userInfo))
  return permissions
}

export function permissionMatches(permission, policyPermission) {
  if (permission === policyPermission) {
    return true
  }
  if (policyPermission.endsWith(':*')) {
    const prefix = policyPermission.slice(0, -2)
    return permission === prefix || permission.startsWith(`${prefix}:`)
  }
  return false
}

function adminPermission(permission) {
  if (!permission || permission === '*' || permission.startsWith('admin:')) {
    return permission
  }
  return `admin:${permission}`
}
