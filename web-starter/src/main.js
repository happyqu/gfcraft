import { mountAdmin } from '@happyqu/gfcraft-admin'
import '@happyqu/gfcraft-admin/style.css'

mountAdmin('#app', {
  apiBaseURL: import.meta.env.VITE_API_BASE_URL || '/api'
})
