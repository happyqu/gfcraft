# 前端接入

GFCraft 管理后台使用 Vue 3、Element Plus 和 Vite。框架保留独立开发模式，业务项目通过安装前端包扩展，不需要复制框架的页面。

## 构建与安装

在 GFCraft 仓库中执行：

```bash
cd web
npm ci
npm run build
npm pack
```

本项目作为前端库发布，构建产物统一放在 `web/dist`。`npm pack` 会将 `dist`
打包成 tgz，供业务项目本地安装。

```bash
npm install /path/to/happyqu-gfcraft-admin-x.y.z.tgz
```

正式发布时 Go 模块与前端包应使用同一版本。私有 registry 的发布策略另行配置。

## 应用入口

```js
import { mountAdmin } from '@happyqu/gfcraft-admin'
import '@happyqu/gfcraft-admin/style.css'

mountAdmin('#app', {
  base: import.meta.env.BASE_URL,
  routes: [],
  views: import.meta.glob('/src/modules/**/views/**/*.vue'),
})
```

业务项目需要自己的 index.html 和 Vite 配置。保持与框架兼容的 Vue、Vue Router、Pinia、Element Plus 版本；Vite 可配置 resolve.dedupe，避免链接本地包时出现多个运行时实例。

## 自定义页面

业务页面放在业务项目自己的 `src/modules/<module>/views/` 下。后台菜单的 component 字段使用 `modules/<module>/views/<View>`，与 views 中的文件路径对应。框架会按登录用户的菜单加载页面。内置页面不可被同名覆盖。

也可以通过 routes 注册固定业务路由，使用唯一的路由名称，不与系统路由冲突。meta.moduleKey 应与后端业务模块 Key 一致：

```js
mountAdmin('#app', {
  routes: [{
    path: '/example/index',
    name: 'exampleIndex',
    component: () => import('./modules/example/views/Index.vue'),
    meta: { title: '示例', moduleKey: 'example' },
  }],
  views: import.meta.glob('/src/modules/**/views/**/*.vue'),
})
```

dashboard 选项接受自定义 Vue 页面组件或异步加载函数。需要注册额外插件时，可改用 createAdminApp(options)，取得 app、router 和 pinia 后自行挂载。每个页面只创建一个后台实例。

框架导出的通用接口：

- AdminResource、AdminFormResource：配置型后台资源组件。
- request：与框架登录、响应处理一致的 Axios 实例。
- hasPerm、getPermissions、refreshPermissions：后台权限辅助。
- getAdminConfig：读取后台配置。

前端权限用于显示和导航；业务 API 必须由服务端验证权限。

## 代理

默认使用 /api 作为浏览器 API 前缀。开发环境将 /api/admin 请求代理到 Go 服务的 /admin 路由（剥离首个 /api）；生产环境保持相同网关规则。

独立前后端部署时可设置 `mountAdmin('#app', { apiBaseURL: 'https://api.example.com' })`，或由业务入口传入 `import.meta.env.VITE_API_BASE_URL`。直连 Go 的后台路由为 /admin，不要额外加 /api；使用云网关时按网关实际前缀设置。业务自定义页面应使用框架导出的 request。跨域时后端必须配置准确的 `server.cors.allowedOrigins`，不要使用通配符。

上传文件由 nginx 或存储服务提供，不由 Go HTTP 服务静态托管。前后端独立时为存储磁盘配置浏览器可以访问的 HTTPS `publicBaseURL`，或使用 OSS 的签名 URL；不要把相对 /upload 路径指向错误的静态站点。静态托管需要将前端路由回退到 index.html。

## 验证

```bash
npm run test
npm run build
npm pack --dry-run
```

前端源码开发和构建需要 Node.js `^20.19.0` 或 `>=22.12.0`。
