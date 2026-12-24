import ElementPlus from 'element-plus'
import * as icons from '@element-plus/icons-vue'

export function installAdminUI(app) {
  for (const [name, icon] of Object.entries(icons)) {
    if (!app.component(name)) app.component(name, icon)
  }
  app.use(ElementPlus)
}
