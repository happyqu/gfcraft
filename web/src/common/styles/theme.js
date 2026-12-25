let loginTheme
let adminTheme
let activeStyle

// 按需导入 CSS 文本，让宿主构建工具解析模块，无需直接访问包目录中的 CSS。
function applyTheme(css) {
  const style = document.createElement('style')
  style.textContent = css
  // 框架样式放在业务样式之前，保留业务侧的覆盖顺序。
  document.head.prepend(style)
  activeStyle?.remove()
  activeStyle = style
}

export function loadLoginTheme() {
  if (adminTheme) return adminTheme
  return loginTheme ||= import('./login-theme.css?inline').then(({ default: css }) => {
    // 后台主题包含登录样式，避免较晚完成的登录请求覆盖后台主题。
    if (!activeStyle) applyTheme(css)
  }).catch(error => {
    loginTheme = undefined
    throw error
  })
}

export function loadAdminTheme() {
  return adminTheme ||= import('./admin-theme.css?inline').then(({ default: css }) => {
    applyTheme(css)
  }).catch(error => {
    adminTheme = undefined
    throw error
  })
}
