// Keep page capabilities and user permissions separate. Never mutate the schema
// returned by the server, which may be reused after permissions are refreshed.
export function applyResourcePermissions(schema, hasPerm) {
  if (!schema) return schema
  const allowed = action => hasPerm(schema.permission ? `${schema.permission}:${action}` : action)
  const actions = { ...schema.actions }
  for (const [name, permission] of Object.entries({
    create: 'create', edit: 'update', delete: 'delete', batchDelete: 'delete',
    export: 'export', detail: 'query'
  })) {
    actions[name] = Boolean(actions[name] && allowed(permission))
  }
  return {
    ...schema,
    actions,
    export: { ...schema.export, enabled: Boolean(schema.export?.enabled && actions.export) },
    grid: {
      ...schema.grid,
      columns: (schema.grid?.columns || []).map(column => ({
        ...column, editable: Boolean(column.editable && actions.edit)
      }))
    }
  }
}
