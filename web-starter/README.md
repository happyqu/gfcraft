# Vue 后台启动模板

使用 Node.js 22.12+。复制整个目录到业务项目，保留隐藏文件。在模板目录执行：

```bash
npm install
npm run dev
```

打开 Vite 输出的地址。`.env.development` 默认指向本机 8000 端口，可用 `.env.development.local` 覆盖 `DEV_API_TARGET`。

要联调本仓库的前端源码，在仓库根目录执行：

```bash
cd web
npm ci
npm run build
cd ../web-starter
npm install ../web --install-links --no-save
npm run dev
```

运行 `npm run build` 生成 `dist/`。生产网关需将 `/api/admin/...` 转发到 Go 的 `/admin/...`，并为前端路由配置回退到 `index.html`。上传文件的代理见[前端接入](../docs/frontend.md)。
