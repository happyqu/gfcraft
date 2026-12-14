import test from 'node:test'
import assert from 'node:assert/strict'
import { pageEntries, completeEntry, prettyMessage } from '../src/modules/system/views/logEntries.js'

const prefix = '2026-12-14T10:00:00.123+08:00 [INFO] '

test('从任意一页补齐跨页日志，不包含前后记录', async () => {
  const chunks = [
    prefix + 'previous\n' + prefix + '开始' + '甲'.repeat(40000),
    '乙'.repeat(40000),
    '丙'.repeat(40000) + '\r\nstack\r\n' + prefix + 'next\n'
  ]
  let end = 0
  const pages = chunks.map(content => {
    const start = end
    end += Buffer.byteLength(content)
    return { start, end, content }
  })
  const read = async offset => pages.find(p => p.end === offset)
  const history = []
  for (const page of pages.reverse()) {
    const rows = pageEntries(page, history)
    const entry = rows.find(row => row.older || row.newer)
    const full = await completeEntry(entry, page, history, read)
    assert.equal(full.message, '开始' + '甲'.repeat(40000) + '乙'.repeat(40000) + '丙'.repeat(40000) + '\r\nstack')
    assert.equal(full.displayTime, '2026-12-14 10:00:00')
    history.push({ end: page.end, continuation: rows.at(-1).older })
  }
})

test('普通记录无需补读，文件位置改变时拒绝错误拼接', async () => {
  const page = { start: 22, end: 100, content: 'continued\n' + prefix + 'one\nstack\n' }
  const [regular, partial] = pageEntries(page, [])
  assert.equal((await completeEntry(regular, page, [], assert.fail)).message, 'one\nstack')
  await assert.rejects(completeEntry(partial, page, [], async () => ({ end: 21 })), /已变化/)
})

test('分页切在时间戳或等级内时，前后两页均能定位同一条日志', async () => {
  for (const cut of [8, prefix.indexOf('INFO') + 2]) {
    const left = prefix + 'previous\n' + prefix.slice(0, cut)
    const right = prefix.slice(cut) + 'target\n'
    const older = { start: 0, end: left.length, content: left }
    const newer = { start: left.length, end: left.length + right.length, content: right }
    const history = [{ end: newer.end, continuation: true, prefix: right }]
    const [first, previous] = pageEntries(older, history)
    assert.equal(previous.message, 'previous')
    assert.equal((await completeEntry(first, older, history, async () => newer)).message, 'target')
    const [last] = pageEntries(newer, [])
    assert.equal((await completeEntry(last, newer, [], async () => older)).message, 'target')
  }
})

test('格式化保留追踪 ID、大整数和字符串转义', () => {
  const message = '{abc123} data={"id":12345678901234567890,"items":["a,b","a\\"b"]}'
  const formatted = prettyMessage(message)
  assert.ok(formatted.startsWith('{abc123} data={\n  "id": 12345678901234567890,'))
  assert.ok(formatted.includes('"a\\"b"'))
  assert.equal(prettyMessage('not JSON {broken}'), null)
})
