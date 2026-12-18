export function groupActions(actions, search) {
  const groups = new Map()
  const query = search.trim().toLowerCase()
  const other = '其他操作'
  for (const action of actions) {
    const title = action.group?.trim() || other
    if (!title.toLowerCase().includes(query) && !action.label.toLowerCase().includes(query)) continue
    if (!groups.has(title)) groups.set(title, [])
    groups.get(title).push(action)
  }
  const result = [...groups].filter(([title]) => title !== other)
  if (groups.has(other)) result.push([other, groups.get(other)])
  return result
}

export function favoriteActions(actions, saved, limit, defaultFilter = () => true) {
  const available = actions.filter(action => !action.pinned)
  if (saved === null) {
    const defaults = available.filter(action => action.favorite)
    return (defaults.length ? defaults : available.filter(defaultFilter)).slice(0, limit)
  }
  const byName = new Map(available.map(action => [action.name, action]))
  return [...new Set(saved)].map(name => byName.get(name)).filter(Boolean).slice(0, limit)
}
