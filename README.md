# sing-box-x

## 安装 Latest（含预发布版）

Linux · amd64 / arm64

```sh
curl -fsSL https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.sh | sh
```

Windows PowerShell · amd64

```powershell
irm https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.ps1 | iex
```

## 生成配置

```sh
sing-box tools config-generate config.toml
sing-box tools config-generate home.toml work.toml
```

`output` 的相对路径以运行命令时的目录为准。

## 版本与升级

```sh
sing-box version                       # 查看版本
sing-box tools upgrade                 # 升级到 Latest
sing-box tools upgrade 1.15.0-beta.6   # 指定版本，可降级
```

[可用版本](https://github.com/yvvw/sing-box-x/releases)
