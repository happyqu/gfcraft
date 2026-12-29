const header = /^\[?(\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})?)\]?[ \t]+(?:([\w-]+)\.)?\[?(DEBU(?:G)?|INFO|NOTI(?:CE)?|WARN(?:ING)?|ERRO(?:R)?|CRIT(?:ICAL)?|PANI(?:C)?|FATA(?:L)?|TRAC(?:E)?)\]?[: \t]*/im
const names = { DEBU: 'DEBUG', TRAC: 'TRACE', NOTI: 'NOTICE', ERRO: 'ERROR', CRIT: 'CRITICAL', PANI: 'PANIC', FATA: 'FATAL' }

export const errorLevels = ['ERROR', 'CRITICAL', 'PANIC', 'FATAL']

export function filterByLevel(entries, filter) {
  if (filter === 'all') return entries
  if (filter === 'errors') return entries.filter(entry => errorLevels.includes(entry.level))
  return entries.filter(({ level }) => level === filter || (filter === 'WARN' && level === 'WARNING'))
}

export function searchEntries(entries, keyword) {
  const query = keyword.trim().toLowerCase()
  return query ? entries.filter(entry => entry.raw.toLowerCase().includes(query)) : entries
}

function parseEntry(raw) {
  const match = header.exec(raw)
  const [, time, env, level] = match || []
  const key = level?.toUpperCase()
  return {
    time, env, level: names[key] || key,
    displayTime: time?.slice(0, 19).replace('T', ' '),
    message: raw.slice(match?.[0].length || 0).replace(/\r?\n$/, '')
  }
}

// 页尾可能只剩下半个时间戳或等级，借用相邻页的行首识别日志头。
function entryStarts(content, prefix = '') {
  const source = content + prefix
  return Array.from(source.matchAll(new RegExp(header, 'gim')), m => m.index)
    .filter(index => index < content.length)
}

export function pageEntries(page, history) {
  if (!page?.content) return []
  const starts = entryStarts(page.content, history.at(-1)?.prefix)
  const continuation = starts[0] !== 0
  if (continuation) starts.unshift(0)
  return starts.map((start, i) => {
    const raw = page.content.slice(start, starts[i + 1])
    return {
      ...parseEntry(raw), raw,
      older: i === 0 && continuation && page.start > 0,
      newer: i === starts.length - 1 && !!history.at(-1)?.continuation
    }
  }).reverse()
}

// 文件同名且字节偏移一致，也可能已经轮转。
export function assertSameLog(page, next) {
  if (page.generation !== next.generation) throw new Error('日志文件已更换，请刷新后查看')
}

// 每次只补读一个相邻页，遇到日志头即停止。保留原始换行，避免拆断 JSON 或堆栈。
export async function completeEntry(entry, page, history, read) {
  if (!entry.older && !entry.newer) return entry
  if (!page.generation) throw new Error('无法核对日志文件版本，请升级服务端后刷新')
  const parts = []
  let offset = page.start
  while (entry.older && offset > 0) {
    const previous = await read(offset)
    assertSameLog(page, previous)
    if (previous.end !== offset || previous.start >= offset) throw new Error('日志文件已变化，请刷新')
    const prefix = (parts.at(-1) ?? entry.raw).slice(0, 256)
    const last = entryStarts(previous.content, prefix).at(-1)
    parts.push(previous.content.slice(last ?? 0))
    if (last !== undefined) break
    offset = previous.start
  }
  parts.reverse()
  parts.push(entry.raw)
  offset = page.end
  for (let i = history.length - 1; entry.newer && i >= 0; i--) {
    const next = await read(history[i].end)
    assertSameLog(page, next)
    if (next.start !== offset || next.end !== history[i].end) throw new Error('日志文件已变化，请刷新')
    const boundary = entryStarts(next.content, history[i - 1]?.prefix)[0]
    parts.push(next.content.slice(0, boundary))
    if (boundary !== undefined) break
    offset = next.end
  }
  return parseEntry(parts.join(''))
}

// 忽略前面的 Trace ID 和普通文本，只格式化合法的 JSON 对象或数组。
export function prettyMessage(message) {
  const start = message.search(/\{\s*["}]|\[\s*["\d{\[\]tfn-]/)
  if (start < 0) return null
  const end = message.lastIndexOf(message[start] === '{' ? '}' : ']')
  if (end <= start) return null
  const json = message.slice(start, end + 1)
  try {
    JSON.parse(json)
  } catch {
    return null
  }
  // 只调整字符串外部的空白，保留大整数、重复键和数字精度。
  let depth = 0
  const newline = () => '\n' + '  '.repeat(Math.min(depth, 32))
  const formatted = json.replace(/"(?:\\.|[^"\\])*"|\{\s*\}|\[\s*\]|\s+|[{}[\],:]/g, token => {
    if (token.startsWith('"')) return token
    if (token === '{' || token === '[') {
      depth++
      return token + newline()
    }
    if (token === '}' || token === ']') {
      depth--
      return newline() + token
    }
    if (token === ',') return ',' + newline()
    if (token === ':') return ': '
    return token.trim()
  })
  return message.slice(0, start) + formatted + message.slice(end + 1)
}
