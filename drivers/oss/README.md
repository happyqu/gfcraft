# 阿里云 OSS 可选驱动

本目录是独立的 Go module，GFCraft 核心不依赖它，也不会自动注册 OSS。
业务既可以使用本扩展，也可以复制驱动实现到自己的业务项目，或者使用自己的存储驱动。
本扩展复用核心的 `storage.Driver` 和可选能力接口。

## 业务接入

新版框架合并发布后，安装对应版本的核心与驱动。驱动模块路径为
`github.com/happyqu/gfcraft/drivers/oss`，按发布的版本或提交引用安装；
例如使用同一已合并提交的 SHA：

```bash
go get github.com/happyqu/gfcraft@<commit>
go get github.com/happyqu/gfcraft/drivers/oss@<commit>
```

```go
package main

import (
    "github.com/happyqu/gfcraft"
    "github.com/happyqu/gfcraft/drivers/oss"
)

func main() {
    oss.Register()
    // 业务模块、登录、Global Actions 等其他注册
    gfcraft.Run()
}
```

只注册一次，导入本包本身不会改变框架的驱动注册表。若需自定义驱动名，
可使用 `storage.Register("myoss", oss.New)`，并将配置中的 driver 设为 myoss。

## 业务配置

将需要的磁盘添加到业务自身的 YAML（示例使用 OSS 磁盘作为后台上传磁盘）：

```yaml
storage:
  default: local
  disks:
    local:
      driver: local
      root: resource/public
    cloud:
      driver: oss
      endpoint: "${ALIYUN_OSS_ENDPOINT}"
      bucket: "${ALIYUN_OSS_BUCKET}"
      accessKeyID: "${ALIYUN_OSS_ACCESS_KEY_ID}"
      accessKeySecret: "${ALIYUN_OSS_ACCESS_KEY_SECRET}"
      securityToken: ""
      prefix: myapp/prod
      publicBaseURL: ""
      signedURLTTL: 15m

adminx:
  upload:
    disk: cloud
```

密钥只在服务端使用，环境变量必须通过配置显式引用；不提供浏览器直传凭据。
未配置公开域名时继续使用私有对象的签名 URL。已有业务升级时保留原来的磁盘名、
bucket 和 prefix，避免改变已存储的 `disk://path` 引用或实际对象位置；
如果原磁盘名为 oss，则继续使用 oss 而不是示例中的 cloud。

## 开发与测试

```bash
cd drivers/oss
go test ./...
```

本地 module 使用 `replace github.com/happyqu/gfcraft => ../..` 与当前源码一起开发。
使用已发布扩展的业务项目由 Go 的正常 module 版本选择解析核心依赖。
根目录的 `go test ./...` 不会自动进入独立 module。
