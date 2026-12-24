# Vue 后台启动模板

使用 Node.js 22.12+。模板默认安装相邻的 `../web`，在仓库根目录执行：

```bash
cd web
npm ci
npm run build
cd ../web-starter
npm install
npm run dev
```

打开 Vite 输出的地址。`.env.development` 默认指向本机 8000 端口，可用 `.env.development.local` 覆盖 `DEV_API_TARGET`。

内置登录页只加载登录需要的组件。自定义登录页和后台页面会在首次进入前加载完整的 Element Plus 和图标。若业务代码需要访问全局组件或 `$message`，请在对应页面中使用，避免在 `createAdminApp()` 返回后立即读取。

## 在独立项目中使用

在仓库的 `web/` 目录运行 `npm pack`。将生成的 tgz 文件和模板的源码、配置复制到业务前端目录，跳过 `node_modules/`、`dist/` 和本地锁文件。在业务前端目录执行以下命令，将示例文件名换成实际包名。npm 会将依赖路径保存到 `package.json`，请一并保留 tgz 文件。

```bash
npm install ./happyqu-gfcraft-admin-0.1.16.tgz
npm run dev
```

运行 `npm run build` 生成 `dist/`。生产网关需将 `/api/admin/...` 转发到 Go 的 `/admin/...`，并为前端路由配置回退到 `index.html`。上传文件的代理见[前端接入](../docs/frontend.md)。
