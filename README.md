# sing-box-x

## Install

Linux

```sh
curl -fsSL https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.sh | sh

curl -fsSL https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.sh | sh -s -- "$HOME/bin"
```

Windows PowerShell

```powershell
irm https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.ps1 | iex

& ([scriptblock]::Create((irm https://raw.githubusercontent.com/yvvw/sing-box-x/main/install.ps1))) -InstallDir 'D:\Tools'
```

## Generate configurations

```sh
sing-box tools config-generate home.toml work.toml
```

Relative paths in `output` are resolved from the current working directory.

## Upgrade

```sh
sing-box tools upgrade
sing-box tools upgrade 1.15.0-beta.6
```
