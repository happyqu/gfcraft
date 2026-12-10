function normalizeComponent(component) {
  return component.replace(/^@\//, '').replace(/^\/src\//, '').replace(/\.vue$/, '')
}

// Menu component names are persisted by the backend independently of file moves.
export function resolveMenuView(component, views) {
  if (typeof component !== 'string' || !component) return undefined

  const path = normalizeComponent(component)
  const target = `${path}.vue`
  return views[`/src/${target}`]
}

// 内置页面保留固定标识；业务项目只能扩展自己的页面。
export function mergeMenuViews(frameworkViews, businessViews = {}) {
  return { ...businessViews, ...frameworkViews }
}
