// 发布脚本的自检：不需要网络，也不实际登录或发包。
// 运行：node --test web/scripts/release.test.mjs

import { test } from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const scriptPath = resolve(dirname(fileURLToPath(import.meta.url)), 'release.mjs')
const source = readFileSync(scriptPath, 'utf8')

/** 单独加载要测试的函数，避免执行发布流程。 */
function load(name, bindings = {}) {
    const body = source.match(new RegExp(`function ${name}\\([\\s\\S]*?\\n\\}`))?.[0]
    assert.ok(body, `release.mjs 中找不到函数 ${name}`)
    return new Function(...Object.keys(bindings), `${body}; return ${name};`)(...Object.values(bindings))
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

test('发布时检查目标 registry 的 npm 凭证', async (t) => {
    const registry = 'https://registry.example.test/'
    const pkg = { name: '@happyqu/gfcraft-admin' }
    const whoami = ['whoami', '--registry', registry]
    const config = ['config', 'get', '@happyqu:registry']

    function check(result, verifyLoginError) {
        const calls = []
        const ensureNpmLogin = load('ensureNpmLogin', {
            npmCli: 'npm-cli.js',
            webDir: 'web',
            spawnSync: (command, [cli, ...args]) => {
                assert.equal(command, process.execPath)
                assert.equal(cli, 'npm-cli.js')
                calls.push(args)
                return result
            },
            runNpm: (args, options) => {
                calls.push(args)
                if (args[0] === 'config') return registry
                if (args[0] === 'login') assert.equal(options, undefined)
                if (args[0] === 'whoami' && verifyLoginError) throw verifyLoginError
            },
            console: { log() {} },
        })
        return { calls, ensureNpmLogin }
    }

    await t.test('凭证有效时直接继续', () => {
        const { calls, ensureNpmLogin } = check({ status: 0 })
        assert.equal(ensureNpmLogin(pkg), registry)
        assert.deepEqual(calls, [config, [...whoami, '--json']])
    })

    for (const code of ['ENEEDAUTH', 'E401']) {
        await t.test(`${code} 时启动登录并复查凭证`, () => {
            const { calls, ensureNpmLogin } = check({ status: 1, stdout: JSON.stringify({ error: { code } }) })
            assert.equal(ensureNpmLogin(pkg), registry)
            assert.deepEqual(calls, [config, [...whoami, '--json'], ['login', '--registry', registry], whoami])
        })
    }

    await t.test('登录后凭证仍无效时停止', () => {
        const error = new Error('npm 登录凭证仍无效')
        const { ensureNpmLogin } = check({ status: 1, stdout: '{"error":{"code":"E401"}}' }, error)
        assert.throws(() => ensureNpmLogin(pkg), error)
    })

    await t.test('网络错误时停止', () => {
        const { calls, ensureNpmLogin } = check({ status: 1, stdout: '{"error":{"code":"ENOTFOUND"}}', stderr: 'getaddrinfo ENOTFOUND' })
        assert.throws(() => ensureNpmLogin(pkg), /ENOTFOUND/)
        assert.deepEqual(calls, [config, [...whoami, '--json']])
    })
})

test('发布前只允许目标 registry 明确返回 E404', () => {
    const registry = 'https://registry.example.test/'
    const check = result => load('assertNotPublished', {
        npmCli: 'npm-cli.js',
        webDir: 'web',
        spawnSync: (_, args) => {
            assert.deepEqual(args, ['npm-cli.js', 'view', '@scope/demo@1.2.3', 'version', '--registry', registry, '--json'])
            return result
        },
    })('@scope/demo', '1.2.3', registry)
    check({ status: 1, stdout: '{"error":{"code":"E404"}}' })
    assert.throws(() => check({ status: 0, stdout: '"1.2.3"' }), /已存在于 npm/)
    for (const code of ['E401', 'ENOTFOUND', 'ETIMEDOUT']) {
        assert.throws(() => check({ status: 1, stdout: JSON.stringify({ error: { code } }), stderr: '' }), /检查 npm 版本失败/)
    }
})

test('本地有未推送的目标 tag 时停止发布', () => {
    const check = load('assertTagConsistent', {
        root: 'repo',
        remoteVersionTags: () => new Map(),
        spawnSync: () => ({}),
        run: () => 'v1.2.3',
        lines: load('lines'),
    })
    assert.throws(() => check('1.2.3'), /本地已存在 tag v1.2.3/)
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
