import loginThemeUrl from './login-theme.css?url'
import adminThemeUrl from './admin-theme.css?url'

let loginTheme
let adminTheme

function loadTheme(url) {
  const link = document.createElement('link')
  link.rel = 'stylesheet'
  link.href = url
  const ready = new Promise((resolve, reject) => {
    link.onload = resolve
    link.onerror = () => {
      link.remove()
      reject(new Error(`无法加载后台样式：${url}`))
    }
  })
  // The framework and Element Plus defaults must precede host application styles.
  document.head.prepend(link)
  return { link, ready }
}

export function loadLoginTheme() {
  if (adminTheme) return adminTheme.ready
  if (!loginTheme) {
    loginTheme = loadTheme(loginThemeUrl)
    loginTheme.ready = loginTheme.ready.catch(error => {
      loginTheme = undefined
      throw error
    })
  }
  return loginTheme.ready
}

export function loadAdminTheme() {
  if (!adminTheme) {
    adminTheme = loadTheme(adminThemeUrl)
    adminTheme.ready = adminTheme.ready.then(() => {
      const previousTheme = loginTheme
      if (previousTheme) {
        previousTheme.ready.then(() => {
          previousTheme.link.remove()
          loginTheme = undefined
        }, () => {})
      }
    }).catch(error => {
      adminTheme = undefined
      throw error
    })
  }
  return adminTheme.ready
}
