# WeKnora Lite（Windows 中文版）

WeKnora Lite 是可在单台 Windows 电脑上离线运行的知识库问答工具：本地 SQLite 存储、本地文件存储、内存任务队列，无需 Docker、Redis 或 PostgreSQL，下载解压即可启动。界面仅提供简体中文，并附带精简的中文使用手册。

## 功能特性

- **知识库问答**：文档、FAQ、Wiki 三类知识库，支持 PDF、Word、PPT、Excel、Markdown、TXT 等格式。
- **混合检索**：SQLite FTS5 全文检索 + sqlite-vec 向量检索，回答带原文引用。
- **智能体与 Wiki**：多步问答智能体、自动生成相互链接的 Wiki 页面。
- **模型接入**：本地 Ollama 与 OpenAI 兼容接口（阿里云 DashScope、DeepSeek 等）。
- **零外部依赖**：默认 SQLite + 本地文件存储 + 内存队列，首次启动自动生成并持久化安全密钥。

## 快速开始

### Windows 桌面版（推荐，免构建）

仓库根目录已附带独立安装包 [WeKnora Lite-amd64-installer.exe](<./WeKnora Lite-amd64-installer.exe>)，无需源码构建，可直接复制到其他 Windows 电脑安装：

1. 双击运行仓库根目录的 `WeKnora Lite-amd64-installer.exe`，按中文向导完成安装（需要管理员权限）。
2. 双击桌面快捷方式 **WeKnora Lite** 启动。
3. 在「设置 → 模型」配置 Ollama 本地模型或 OpenAI 兼容模型，创建知识库并上传文档即可问答。

桌面版不需要安装 Go、Node.js、Docker、Redis 等开发或服务环境；数据默认保存在 `%APPDATA%\WeKnora Lite\data`，上传文件保存在 `%USERPROFILE%\.weknora\data\files`。

### 绿色版

1. 解压 `WeKnora-lite_<版本>_windows_amd64.zip` 到可写目录（如 `D:\WeKnoraLite`）。
2. 双击 `start.bat` 运行（或执行 `WeKnora-lite.exe`）。
3. 浏览器打开 `http://127.0.0.1:8080`。
4. 在「设置 → 模型」配置 Ollama 本地模型或 OpenAI 兼容模型，创建知识库并上传文档即可问答。

当前仓库的绿色压缩包位于 `dist\WeKnora-lite_0.9.1_windows_amd64.zip`，也可通过 `scripts\win\package.ps1` 重新生成。

更详细的安装、配置、快速上手、核心功能、API、开发与常见问题说明见 [docs/LITE.md](./docs/LITE.md)。

## 配置

无需任何配置文件即可启动，程序内置 Lite 默认配置（SQLite、本地存储、内存队列、关闭图数据库与沙箱等）。如需自定义，将 `.env.lite.example` 复制为程序同目录下的 `.env.lite` 后修改；环境变量优先于配置文件，程序不会读取 `.env`。

- 默认数据目录：`data\`（数据库 `data\weknora.db`、上传文件 `data\files`、自动生成的密钥 `.lite-secrets`）。
- `JWT_SECRET` 与 `SYSTEM_AES_KEY` 留空时自动生成并持久化到 `.lite-secrets`，请勿删除；迁移数据时请一并迁移。

## 源码构建（Windows）

环境要求：Windows 10/11 64 位、Go 1.26+、Node.js 22+、MinGW-w64（CGO 编译 SQLite，需确保 `gcc` 在 PATH 中）。

```powershell
# 构建前端与可执行文件（输出 dist\win\WeKnora-lite.exe）
powershell -ExecutionPolicy Bypass -File scripts\win\build.ps1

# 跳过前端，仅重新编译 Go 程序
powershell -ExecutionPolicy Bypass -File scripts\win\build.ps1 -SkipFrontend

# 本地运行
powershell -ExecutionPolicy Bypass -File scripts\win\run.ps1 -SkipBuild

# 打包 zip 与 SHA256 校验文件
powershell -ExecutionPolicy Bypass -File scripts\win\package.ps1

# 对打包产物做启动冒烟验证
powershell -ExecutionPolicy Bypass -File scripts\win\verify.ps1 -SkipBuild
```

桌面版使用 Wails：在 `cmd\desktop` 目录执行 `wails build -tags "desktop,sqlite_fts5,production" -platform windows/amd64 -nsis`。

## 项目结构

| 路径 | 说明 |
| --- | --- |
| `WeKnora Lite-amd64-installer.exe` | Windows 桌面版独立安装包（免构建，可直接运行） |
| `cmd/server` | 服务端主程序（默认 Lite 版） |
| `cmd/desktop` | Windows 桌面版（Wails） |
| `internal/` | 后端业务代码 |
| `frontend/` | 前端页面（Vue 3 + Vite，仅简体中文） |
| `config/` | 服务配置与提示词模板 |
| `migrations/` | 数据库迁移脚本（内嵌到二进制） |
| `scripts/win/` | Windows 构建、打包、运行与验证脚本 |
| `website-docs/` | 内嵌的中文使用手册（供内置助手检索） |
| `docs/` | `LITE.md` 使用手册、`README.md` 文档索引与 Swagger 资源 |

## 文档

- [使用手册（packaged README）](./docs/LITE.md)
- [文档索引](./docs/README.md)
- 内嵌中文手册：[`website-docs/`](./website-docs/01-getting-started/01-introduction.md)

## 许可证

本项目基于腾讯 WeKnora（MIT 协议）进行 Windows 简体中文 Lite 版改造，并继续遵循 [MIT 许可证](./LICENSE) 发布。

- 原始 WeKnora 的版权声明与 MIT 许可条款完整保留在 [LICENSE](./LICENSE) 中；使用、复制、修改、合并、发布、分发、再许可或销售本软件时，须保留上述版权声明与许可声明。
- 软件按“现状”提供，不附带任何明示或暗示的担保；具体条款以 [LICENSE](./LICENSE) 为准。
- 第三方组件仍适用其各自许可证，详见 [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md) 与 [`licenses/`](./licenses)；发行包中随附 `LICENSE`、`THIRD_PARTY_NOTICES.md` 及 `licenses/` 目录。
