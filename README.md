# sing-box-x

基于 [sing-box](https://github.com/SagerNet/sing-box) 的自定义构建，包含 `tools generate` 和 `tools upgrade`。

## 一键安装

脚本自动识别架构，下载本仓库的 Latest 版本，并在安装前校验 SHA-256。Latest 可能是 alpha、beta 或 rc。安装到当前用户目录，无需管理员权限。重复执行会覆盖该目录中的同名程序。

### Linux · amd64 / arm64

```sh
curl -fsSL https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.sh | sh
```

程序安装到 `~/.local/bin/sing-box`。如果终端找不到 `sing-box`，请执行 `export PATH="$HOME/.local/bin:$PATH"`，并将这行命令加入 Shell 启动文件。

### Windows · amd64

在 PowerShell 中运行以下命令。覆盖安装前请先退出正在运行的 sing-box。

```powershell
irm https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.ps1 | iex
```

程序安装到 `%LOCALAPPDATA%\Programs\sing-box`，脚本会将该目录加入当前会话和用户 PATH。

## 验证与升级

```sh
sing-box version
sing-box tools upgrade
```

默认升级不会降级。可用 `sing-box tools upgrade 1.15.0-beta.6` 指定版本，包括降级。版本号可带 `v` 前缀，请从[最近保留的 10 个版本](https://github.com/yvvw/sing-box-x/releases)中选择。
