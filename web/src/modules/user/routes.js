const userRoutes = [
  {
    path: '/user/list',
    name: 'userList',
    component: () => import('@/platform/adminx/views/AdminResource.vue'),
    meta: { title: '用户管理', schemaUrl: '/admin/adminx/user/schema' }
  },
  {
    path: '/user/role',
    name: 'roleManagement',
    component: () => import('@/platform/adminx/views/AdminResource.vue'),
    meta: { title: '角色管理', schemaUrl: '/admin/adminx/role/schema' }
  },
  {
    path: '/user/auth/permission',
    name: 'userAuthPermission',
    component: () => import('@/modules/user/views/UserAuthPermission.vue'),
    meta: { title: '权限分配' }
  },
  {
    path: '/user/auth/log',
    redirect: '/adminx/operation-log'
  },
  {
    path: '/user/auth/setting/basic',
    name: 'userAuthSettingBasic',
    component: () => import('@/modules/user/views/UserAuthSettingBasic.vue'),
    meta: { title: '基础设置' }
  },
  {
    path: '/user/auth/setting/advanced',
    name: 'userAuthSettingAdvanced',
    component: () => import('@/modules/user/views/UserAuthSettingAdvanced.vue'),
    meta: { title: '高级设置' }
  }
]

export default userRoutes
