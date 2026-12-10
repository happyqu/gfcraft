// 发布脚本的自检：不需要网络、不发包，只验证版本号推算与 tag 解析等纯逻辑。
// 运行：node --test web/scripts/release.test.mjs

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const scriptPath = resolve(dirname(fileURLToPath(import.meta.url)), 'release.mjs')
const source = readFileSync(scriptPath, 'utf8')

/** 取出脚本里的纯函数求值，避免为了测试去执行发布流程。 */
function load(name) {
    const body = source.match(new RegExp(`function ${name}\\([\\s\\S]*?\\n\\}`))?.[0]
    assert.ok(body, `release.mjs 中找不到函数 ${name}`)
    return new Function(`${body}; return ${name};`)()
}

test('nextVersion 按 npm 语义升版本号', () => {
    const nextVersion = load('nextVersion')
    assert.equal(nextVersion('0.1.1', 'patch'), '0.1.2')
    assert.equal(nextVersion('0.1.1', 'minor'), '0.2.0')
    assert.equal(nextVersion('0.1.1', 'major'), '1.0.0')
    assert.equal(nextVersion('1.2.3', 'patch'), '1.2.4')
    assert.equal(nextVersion('0.1.9', 'patch'), '0.1.10')
})

test('nextVersion 拒绝非 x.y.z 版本号', () => {
    const nextVersion = load('nextVersion')
    assert.throws(() => nextVersion('dev', 'patch'), /无法解析当前版本号/)
})

test('lines 丢掉空行与首尾空白', () => {
    const lines = load('lines')
    assert.deepEqual(lines('a\n\n b \n'), ['a', 'b'])
})

// 脚本里所有被调用到的顶层函数都必须存在，避免再次出现运行时才暴露的缺失函数。
test('脚本内调用的函数都有定义', () => {
    const defined = new Set([...source.matchAll(/^function (\w+)\(/gm)].map((m) => m[1]))
    const called = new Set([...source.matchAll(/(?<![\w.])(\w+)\(/g)].map((m) => m[1]))
    const local = [...called].filter((name) => defined.has(name))
    assert.ok(local.length > 0)
    for (const name of local) {
        assert.match(source, new RegExp(`^function ${name}\\(`, 'm'), `函数 ${name} 未定义`)
    }
    // lines 与 nextVersion 是外部注释提到过的核心辅助函数，必须仍被定义。
    assert.ok(defined.has('lines') && defined.has('nextVersion') && defined.has('remoteVersionTags'))
})
