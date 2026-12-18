# 文档索引

本仓库仅保留 Windows 中文 Lite 版所需的文档与工程资源：

- [`WeKnora Lite-amd64-installer.exe`](../WeKnora%20Lite-amd64-installer.exe)：Windows 桌面版独立安装包，位于仓库根目录，免源码构建，可直接复制到其他 Windows 电脑安装使用。
- [LITE.md](./LITE.md)：Windows Lite 安装、配置、快速上手、核心功能、API、开发与 FAQ，打包时作为离线 `README.md`。
- [website-docs/](../website-docs/01-getting-started/01-introduction.md)：内嵌到程序中的精简中文手册（快速开始、核心功能、API 参考、开发指南），供内置助手检索。
- `docs.go`、`swagger.json`、`swagger.yaml`、`swag.overrides` 与契约/同步测试：参与后端编译与测试，Swagger 由 `scripts/swagger-gen` 生成。
- 许可证：本项目基于腾讯 WeKnora（MIT 协议）改造，继续遵循根目录 [`LICENSE`](../LICENSE)（MIT）；第三方组件许可见 [`THIRD_PARTY_NOTICES.md`](../THIRD_PARTY_NOTICES.md) 与 [`licenses/`](../licenses)。
