/** 一条命令完成发布：检查 npm 登录 → 升版本号 → 打 tag → 发布到 npm → 推送提交与 tag。 */
import { spawnSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const webDir = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const root = resolve(webDir, '..')
const npmCli = process.env.npm_execpath

function run(command, args, { capture = false, cwd = root } = {}) {
  const result = spawnSync(command, args, {
    cwd,
    stdio: capture ? ['ignore', 'pipe', 'pipe'] : 'inherit',
    encoding: 'utf8',
    windowsHide: true,
  })
  if (result.error) throw result.error
  if (result.status !== 0) {
    throw new Error(capture ? result.stderr.trim() || `${command} failed` : `${command} failed`)
  }
  return capture ? result.stdout.trim() : ''
}

function runNpm(args, options) {
  return run(process.execPath, [npmCli, ...args], { cwd: webDir, ...options })
}

function readPackage() {
  return JSON.parse(readFileSync(resolve(webDir, 'package.json'), 'utf8'))
}

function assertCleanWorktree() {
  if (run('git', ['status', '--porcelain', '--untracked-files=all'], { capture: true })) {
    throw new Error('工作区有未提交的修改，请先提交代码，再执行 npm run release。')
  }
}

function ensureNpmLogin(pkg) {
  const scope = pkg.name.startsWith('@') ? pkg.name.split('/')[0] : ''
  const registryKey = `${scope}:registry`
  const scopedRegistry = scope && (pkg.publishConfig?.[registryKey] ||
    runNpm(['config', 'get', registryKey], { capture: true }))
  const registry = scopedRegistry && scopedRegistry !== 'undefined'
    ? scopedRegistry
    : pkg.publishConfig?.registry || runNpm(['config', 'get', 'registry'], { capture: true })
  const whoami = ['whoami', '--registry', registry]
  const result = spawnSync(process.execPath, [npmCli, ...whoami, '--json'], {
    cwd: webDir,
    encoding: 'utf8',
    windowsHide: true,
  })
  if (result.error) throw result.error
  if (result.status === 0) return registry
  if (!/"code"\s*:\s*"(?:ENEEDAUTH|E401)"/.test(result.stdout)) {
    throw new Error(`检查 npm 登录状态失败：${result.stderr.trim() || result.stdout.trim() || result.signal}`)
  }

  console.log('npm 尚未登录或凭证已失效，请按提示完成登录。')
  runNpm(['login', '--registry', registry])
  runNpm(whoami, { capture: true })
  return registry
}

/** 按行拆分命令输出，去掉空行。 */
function lines(text) {
  return text.split('\n').map((line) => line.trim()).filter(Boolean)
}

/** 按 npm 的语义算出升版后的版本号，用于在改动工作区之前做校验。 */
function nextVersion(version, bump) {
  const match = /^(\d+)\.(\d+)\.(\d+)(?:[-+].*)?$/.exec(version)
  if (!match) throw new Error(`无法解析当前版本号：${version}（发布前请先改为 x.y.z 形式）`)
  const [major, minor, patch] = match.slice(1, 4).map(Number)
  if (bump === 'major') return `${major + 1}.0.0`
  if (bump === 'minor') return `${major}.${minor + 1}.0`
  return `${major}.${minor}.${patch + 1}`
}

/** 版本号以 web/package.json 为准，锁文件必须同步，否则发布的包和 tag 会对不上。 */
function assertLockSynced(pkg) {
  const lock = JSON.parse(readFileSync(resolve(webDir, 'package-lock.json'), 'utf8'))
  if (lock.version !== pkg.version || lock.packages[''].version !== pkg.version) {
    throw new Error('web/package-lock.json 版本与 web/package.json 不一致，请先在 web/ 执行 npm install 修正。')
  }
}

/** 远端 v* tag 列表（已 peel 出提交，用于判断 tag 是否已推送）。 */
function remoteVersionTags() {
  const out = run('git', ['ls-remote', '--tags', 'origin', 'refs/tags/v*'], { capture: true })
  const tags = new Map()
  for (const line of out.split('\n').map((item) => item.trim()).filter(Boolean)) {
    const [sha, ref] = line.split('\t')
    const name = ref.replace('refs/tags/', '').replace(/\^\{\}$/, '')
    if (!/^v\d+\.\d+\.\d+/.test(name)) continue
    // annotated tag 的 ^{} 行指向真实提交，优先取它。
    if (ref.endsWith('^{}') || !tags.has(name)) tags.set(name, sha)
  }
  return tags
}

/**
 * GitHub 上的 tag 必须与 npm 版本号一一对应。发布前确认：
 * 目标版本在远端还没有同名 tag，且远端 v* tag 都能在本地找到（否则 GitHub 与 npm 已不同步）。
 */
function assertTagConsistent(version) {
  const tagName = `v${version}`
  const remotes = remoteVersionTags()
  if (remotes.has(tagName)) {
    throw new Error(`GitHub 上已存在 tag ${tagName}，与本次待发布版本 ${version} 冲突，请先核对版本号。`)
  }
  // 拉取远端 tag，避免本地缺失导致后续误判；失败不阻断（可能是离线校验场景）。
  spawnSync('git', ['fetch', '--tags', '--quiet', 'origin'], { cwd: root, encoding: 'utf8', windowsHide: true })
  const local = new Set(lines(run('git', ['tag', '--list', 'v*'], { capture: true })))
  if (local.has(tagName)) {
    throw new Error(`本地已存在 tag ${tagName}，请先核对上次发布状态。`)
  }
  const missing = [...remotes.keys()].filter((name) => !local.has(name))
  if (missing.length) {
    throw new Error(`本地缺少 GitHub 上已有的 tag：${missing.join(', ')}，请先 git pull --tags 对齐后再发布。`)
  }
}

/** 已发布到 npm 的版本不能再发，提前挡掉，避免白升一次版本号。 */
function assertNotPublished(name, version, registry) {
  const spec = `${name}@${version}`
  const result = spawnSync(process.execPath, [npmCli, 'view', spec, 'version', '--registry', registry, '--json'], {
    cwd: webDir,
    encoding: 'utf8',
    windowsHide: true,
  })
  if (result.error) throw result.error
  if (result.status === 0) {
    throw new Error(`${spec} 已存在于 npm，请先核对上次发布状态。`)
  }
  // 只有明确的版本不存在才允许继续，网络或权限异常不能当作未发布。
  if (!/"code"\s*:\s*"E404"/.test(result.stdout)) {
    throw new Error(`检查 npm 版本失败：${result.stderr.trim() || result.stdout.trim() || result.signal}`)
  }
}

let releaseTag
try {
  const args = process.argv.slice(2)
  const bump = args[0] || 'patch'
  if (args.length > 1 || !['patch', 'minor', 'major'].includes(bump)) {
    throw new Error('用法：npm run release [-- patch|minor|major]')
  }
  if (!npmCli) throw new Error('请通过 npm run release 执行。')

  assertCleanWorktree()
  const registry = ensureNpmLogin(readPackage())
  // 登录可能需要等待浏览器确认，继续发布前重新检查工作区。
  assertCleanWorktree()
  const branch = run('git', ['symbolic-ref', '--quiet', '--short', 'HEAD'], { capture: true })
  run('git', ['remote', 'get-url', 'origin'], { capture: true })
  // 先确认能推送且与远程无分叉，避免发布成功后卡在推送或版本提交上。
  run('git', ['push', '--dry-run', 'origin', 'HEAD'])

  const pkg = readPackage()
  assertLockSynced(pkg)
  // 先算出目标版本并在动工作区之前完成所有校验，检查不通过时仓库保持原样。
  const target = nextVersion(pkg.version, bump)
  assertTagConsistent(target)
  assertNotPublished(pkg.name, target, registry)

  // 版本提交的说明里带上上次 tag 之后的改动，方便对照 npm 上的版本。
  const previous = spawnSync('git', ['describe', '--tags', '--match', 'v[0-9]*', '--abbrev=0', 'HEAD'], {
    cwd: root, encoding: 'utf8', windowsHide: true,
  })
  if (previous.error) throw previous.error
  const range = previous.status === 0 ? `${previous.stdout.trim()}..HEAD` : 'HEAD'
  const changes = run('git', ['log', '--format=- %s (%h)', range], { capture: true })
  // npm version 会把 %s 替换成新版本号，并同步提交 package.json 与 package-lock.json。
  const message = `v%s\n\n前端包：${pkg.name}\n\n更新内容：\n\n${changes || '- 维护更新。'}`

  console.log(`发布 ${branch} 的 ${bump} 版本：${pkg.name} ${pkg.version} → ${target}`)
  // 只让 npm 改版本号（同步 package.json 与 package-lock.json）。
  // 不能用 npm version 自带的 --git-tag-version：package.json 位于子目录时，
  // 它会静默跳过提交和打 tag，导致 npm 上的版本没有对应 tag。
  runNpm(['version', bump, '--no-git-tag-version'])

  const next = readPackage()
  assertLockSynced(next)
  if (next.version !== target) {
    throw new Error(`升版本结果 ${next.version} 与预期的 ${target} 不一致，请人工核对。`)
  }

  // 提交信息沿用 npm 的 %s 约定，替换成新版本号。
  const commitMessage = message.replace('%s', next.version)
  run('git', ['add', 'web/package.json', 'web/package-lock.json'])
  run('git', ['commit', '-m', commitMessage, '--only', 'web/package.json', 'web/package-lock.json'])
  run('git', ['tag', '-a', `v${next.version}`, '-m', commitMessage])
  releaseTag = `v${next.version}`

  // prepack 会构建 dist，npm 发出去的就是这份构建产物。
  runNpm(['publish', '--access', 'public'])
  console.log(`已发布 ${next.name}@${next.version}`)

  // 分支与 tag 一起推，失败也不会只留下其中一半。
  run('git', ['push', '--atomic', 'origin', 'HEAD', `refs/tags/${releaseTag}`])

  // 推送后回读远端，确认 GitHub tag 与本地一致（发完 npm 才失败时也在这里看出来）。
  const pushed = remoteVersionTags().get(releaseTag)
  const local = run('git', ['rev-parse', `refs/tags/${releaseTag}^{commit}`], { capture: true })
  if (pushed !== local) {
    throw new Error(`tag ${releaseTag} 推送后与 GitHub 不一致，请检查：git ls-remote --tags origin ${releaseTag}`)
  }
  console.log(`已推送 ${releaseTag} 到 GitHub。npm 与 GitHub 版本一致：${next.version}`)
} catch (error) {
  console.error(error.message)
  if (releaseTag) {
    console.error(`本地已生成 ${releaseTag}。若 npm 发布失败，解决后在 web/ 下执行 npm publish --access public 补发，不要再次升级版本。`)
    console.error(`推送提交与 tag：git push --atomic origin HEAD refs/tags/${releaseTag}`)
  }
  process.exitCode = 1
}
