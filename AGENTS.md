# sing-box

## Patch Overlay Build

- `.github/workflows/check-and-release.yml` checks upstream hourly. Scheduled runs and manual runs with a blank version skip the newest supported `SagerNet/sing-box` tag if already published here. An explicit version forces a build.
- Before copying `patch/.` into upstream and running `go mod tidy`, CI deletes `patch/experimental/*/go.{mod,sum}`:
  - Keep `patch/experimental/{configgen,upgrade}` compatible with upstream `github.com/sagernet/sing-box` module paths. The local modules support standalone development and testing.
  - `patch/cmd/sing-box/*.go` reference upstream `main` symbols (`commandTools`, `C.Version`) and GoReleaser build tags (`with_tools_config_generate`, `with_tools_upgrade`), so they cannot compile standalone outside the upstream overlay.

## Release Contract

- `tools upgrade [version]` reads GitHub Latest or `v<version>`. Keep `.goreleaser.yaml` archives (`sing-box-<version>-<os>-<arch>.{tar.gz,zip}`) and `checksums.txt` compatible with `patch/experimental/upgrade`.
- `.github/releases.cjs` uses the upstream release link in the workflow body to identify the ten builds to retain. Run `bun test ./.github/releases.test.cjs` when changing release policy.

## Verification

- `upgrade`: `go vet -C patch/experimental/upgrade ./...` and `go test -C patch/experimental/upgrade ./...`
- For `configgen`, match the Go version in `patch/experimental/configgen/go.mod` because upstream linkname symbols can fail on newer Go toolchains. Run `go test -C patch/experimental/configgen -ldflags=-checklinkname=0 ./...` from the repository root.
