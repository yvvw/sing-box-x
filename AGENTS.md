# sing-box

## Patch Overlay Build

- `patch/` is copied onto an upstream `SagerNet/sing-box` checkout in `.github/workflows/build-sing-box.yml` (triggered manually via `workflow_dispatch`).
- Before copying `patch/.` into upstream and running `go mod tidy`, CI deletes `patch/experimental/*/go.{mod,sum}`:
  - Keep `patch/experimental/{configgen,upgrade}` compatible with upstream `github.com/sagernet/sing-box` module paths. The local modules support standalone development and testing.
  - `patch/cmd/sing-box/*.go` reference upstream `main` symbols (`commandTools`, `C.Version`) and GoReleaser build tags (`with_tools_generate`, `with_tools_upgrade`), so they cannot compile standalone outside the upstream overlay.

## Release Contract

- `patch/experimental/upgrade` depends on the rolling release tag (`sing-box`), archive naming (`sing-box-<version>-<os>-<arch>.{tar.gz,zip}`), and `checksums.txt` defined in `.goreleaser.yaml` and `.github/workflows/build-sing-box.yml`. Keep these in sync.

## Verification

- `upgrade`: `go vet -C patch/experimental/upgrade ./...` and `go test -C patch/experimental/upgrade ./...`
- For `configgen`, match the Go version in `patch/experimental/configgen/go.mod` because upstream linkname symbols can fail on newer Go toolchains. Run `go test -C patch/experimental/configgen -ldflags=-checklinkname=0 ./...` from the repository root.
