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
