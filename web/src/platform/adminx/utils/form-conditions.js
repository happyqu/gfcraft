// Read literal model keys first (including dotted keys), then walk nested paths.
// Only own properties are accepted; the 'in' check tracks missing Vue reactive keys.
const camelCase = key => key.replace(/_+([a-zA-Z0-9])/g, (_, char) => char.toUpperCase())
const snakeCase = key => key.replace(/[A-Z]/g, char => '_' + char.toLowerCase())

function readKey(model, key) {
  if (model == null || typeof model !== 'object') return { found: false }
  for (const name of new Set([key, camelCase(key), snakeCase(key)])) {
    if (name in model && Object.hasOwn(model, name)) return { found: true, value: model[name] }
  }
  return { found: false }
}

export function readModelField(model, field) {
  if (typeof field !== 'string' || !field.trim()) return undefined
  const name = field.trim()
  const direct = readKey(model, name)
  if (direct.found) return direct.value
  return name.split('.').reduce((value, key) => readKey(value, key).value, model)
}

export function normalizeConditionValue(value) {
  if (value && typeof value === 'object' && !Array.isArray(value)) {
    if (Object.hasOwn(value, 'value')) value = value.value
    else if (Object.hasOwn(value, 'Val')) value = value.Val
  }
  return typeof value === 'boolean' ? Number(value) : value
}

// Do not coerce two identifier strings to Number (leading zeros and large IDs matter).
function equal(actual, expected) {
  const a = normalizeConditionValue(actual)
  const b = normalizeConditionValue(expected)
  if (a === undefined || b === undefined) return false
  if (Array.isArray(a) || Array.isArray(b)) {
    return Array.isArray(a) && Array.isArray(b) &&
      a.length === b.length && a.every((item, index) => equal(item, b[index]))
  }
  if (a === null || b === null) return a === b
  if (typeof a === 'object' || typeof b === 'object') return false
  if (typeof a === 'number' && typeof b === 'string' || typeof b === 'number' && typeof a === 'string') {
    return String(a) === String(b)
  }
  return a === b
}

function numeric(value) {
  if (typeof value !== 'number' && typeof value !== 'string') return undefined
  if (typeof value === 'string' && value.trim() === '') return undefined
  const number = Number(value)
  if (!Number.isFinite(number)) return undefined
  if (typeof value === 'string' && /^[+-]?\d+$/.test(value.trim()) && !Number.isSafeInteger(number)) {
    return BigInt(value.trim())
  }
  return number
}

export function compareCondition(actual, operator, expected) {
  const a = normalizeConditionValue(actual)
  const b = normalizeConditionValue(expected)
  if (a === undefined || b === undefined) return false
  switch (operator) {
    case '=':
    case '==':
    case 'eq':
      return equal(a, b)
    case '!=':
    case '<>':
    case 'ne':
      return !equal(a, b)
    case '>':
    case '>=':
    case '<':
    case '<=': {
      const left = numeric(a)
      const right = numeric(b)
      if (left === undefined || right === undefined) return false
      if (operator === '>') return left > right
      if (operator === '>=') return left >= right
      if (operator === '<') return left < right
      return left <= right
    }
    case 'in':
    case 'notIn':
      return !Array.isArray(a) && Array.isArray(b) &&
        (operator === 'in' ? b.some(item => equal(a, item)) : !b.some(item => equal(a, item)))
    case 'has':
      return Array.isArray(a) && !Array.isArray(b) && a.some(item => equal(item, b))
    default:
      return false
  }
}

export function isVisibleByConditions(conditions, model) {
  return (conditions || []).every(condition =>
    compareCondition(readModelField(model, condition.field), condition.operator, condition.value))
}

export function isFieldVisible(field, model) {
  return isVisibleByConditions(field.visibleWhen, model)
}
