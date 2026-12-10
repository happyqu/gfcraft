const systemRoutes = [
  {
    path: '/system/menu',
    name: 'menuManagement',
    component: () => import('@/modules/system/views/MenuManagement.vue'),
    meta: { title: '菜单管理' }
  },
  {
    path: '/system/permission',
    name: 'permissionManagement',
    component: () => import('@/platform/adminx/views/AdminResource.vue'),
    meta: { title: '权限管理', schemaUrl: '/admin/adminx/permission/schema' }
  },
  {
    path: '/system/config/basic',
    name: 'systemConfigBasic',
    component: () => import('@/modules/system/views/SystemConfigBasic.vue'),
    meta: { title: '基础配置' }
  },
  {
    path: '/system/config/security',
    name: 'systemConfigSecurity',
    component: () => import('@/modules/system/views/SystemConfigSecurity.vue'),
    meta: { title: '安全配置' }
  },
  {
    path: '/system/config/advanced/database',
    name: 'systemConfigAdvancedDatabase',
    component: () => import('@/modules/system/views/SystemConfigAdvancedDatabase.vue'),
    meta: { title: '数据库配置' }
  },
  {
    path: '/system/config/advanced/cache',
    name: 'systemConfigAdvancedCache',
    component: () => import('@/modules/system/views/SystemConfigAdvancedCache.vue'),
    meta: { title: '缓存配置' }
  }
]

export default systemRoutes
