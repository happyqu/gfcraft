import {
  externalBlankMenuIndex,
  externalFrameRoutePath,
  isExternalBlankMenu,
  isExternalIframeMenu
} from './externalMenu.js'

const isRoutePath = path => typeof path === 'string' && path.startsWith('/')

function menuIndex(menu) {
  if (isExternalBlankMenu(menu)) return externalBlankMenuIndex(menu)
  if (isExternalIframeMenu(menu)) return externalFrameRoutePath(menu)
  return isRoutePath(menu?.path) ? menu.path : ''
}

function normalizeTerms(keyword) {
  const terms = String(keyword || '')
    .trim()
    .toLowerCase()
    .split(/\s+/)
    .filter(Boolean)
  return terms
}

function menuMatches(menu, terms, ancestorNames) {
  const searchText = `${ancestorNames.join(' ')} ${menu?.name || ''} ${menu?.path || ''}`.toLowerCase()
  return terms.every(term => searchText.includes(term))
}

function filterMenuNodes(menus, terms, ancestorNames = []) {
  if (!Array.isArray(menus)) return []

  return menus.flatMap((menu) => {
    if (!menu) return []

    const name = String(menu.name || '').trim()
    const titles = name ? [...ancestorNames, name] : ancestorNames
    const matched = menuMatches(menu, terms, titles)
    const children = Array.isArray(menu.children) ? menu.children : []
    const filteredChildren = children.length
      ? (matched ? children : filterMenuNodes(children, terms, titles))
      : []
    if (!matched && !filteredChildren.length) return []

    return [{ ...menu, children: filteredChildren }]
  })
}

export function filterMenuTree(menus, keyword) {
  const terms = normalizeTerms(keyword)
  if (!terms.length) return menus || []
  return filterMenuNodes(menus, terms)
}

export function findMenuParentIndexes(menus, targetIndex, parentIndex = 'menu') {
  if (!Array.isArray(menus) || !targetIndex) return null

  for (const menu of menus) {
    if (!menu) continue

    const children = Array.isArray(menu.children) ? menu.children : []
    const subMenuIndex = `${parentIndex}-${menu.id}`
    if (children.length) {
      const nested = findMenuParentIndexes(children, targetIndex, subMenuIndex)
      if (nested) return [subMenuIndex, ...nested]
      continue
    }
    if (menuIndex(menu) === targetIndex) return []
  }

  return null
}
