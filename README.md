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

The [example template](patch/experimental/configgen/testdata/golden/config.template) uses two lists collected automatically from all nodes that pass subscription filters. Remove the old `include_servers` setting from `[direct]`.

- `.Outbound.Domains` combines server hostnames and enabled TLS SNI names.
- `.Outbound.IPCIDRs` contains IPv4 and IPv6 addresses as single-host prefixes (`/32` and `/128`).

Both lists keep the first occurrence of each address. Templates decide how to route these addresses independently of `.Direct`. A direct route for a shared SNI also matches other traffic using that name.

## Upgrade

```sh
sing-box tools upgrade
sing-box tools upgrade 1.15.0-beta.6
```
