# sing-box-x

## Install

Linux - amd64 / arm64

```sh
curl -fsSL https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.sh | sh
```

Windows PowerShell - amd64

```powershell
irm https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.ps1 | iex
```

## Generate configurations

```sh
sing-box tools config-generate config.toml
sing-box tools config-generate home.toml work.toml
```

Relative paths in `output` are resolved from the current working directory.

## Upgrade

```sh
sing-box version
sing-box tools upgrade
sing-box tools upgrade 1.15.0-beta.6
```

[Available versions](https://github.com/yvvw/sing-box-x/releases)
