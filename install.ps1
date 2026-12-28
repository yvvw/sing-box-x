param([string]$InstallDir)

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    $arch = $env:PROCESSOR_ARCHITEW6432
    if (!$arch) { $arch = $env:PROCESSOR_ARCHITECTURE }
    if ($env:OS -ne 'Windows_NT' -or $arch -ne 'AMD64') {
        throw "Unsupported platform: $($env:OS) $arch (Windows amd64 required)"
    }

    $releases = 'https://github.com/yvvw/sing-box-x/releases'
    $bin = if ($InstallDir) {
        $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($InstallDir)
    } else {
        Join-Path $env:LOCALAPPDATA 'Programs\sing-box'
    }
    $target = Join-Path $bin 'sing-box.exe'
    $tmp = Join-Path $bin ('.install-' + [guid]::NewGuid())
    $null = New-Item -ItemType Directory -Path $tmp -Force
    try {
        $manifest = Join-Path $tmp 'checksums.txt'
        Invoke-WebRequest -UseBasicParsing -Uri "$releases/latest/download/checksums.txt" -OutFile $manifest
        $pattern = '^([a-fA-F0-9]{64})\s+(sing-box-(\d+\.\d+\.\d+(?:-[a-zA-Z0-9.-]+)?)-windows-amd64\.zip)$'
        $lines = @(Get-Content -LiteralPath $manifest | Where-Object { $_ -match $pattern })
        if ($lines.Count -ne 1 -or $lines[0] -notmatch $pattern) {
            throw 'Expected one Windows amd64 archive in checksums.txt'
        }
        $expected, $file, $version = $Matches[1], $Matches[2], $Matches[3]
        $zip = Join-Path $tmp $file
        Invoke-WebRequest -UseBasicParsing -Uri "$releases/download/v$version/$file" -OutFile $zip
        if ((Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash -ne $expected) {
            throw 'SHA-256 verification failed'
        }
        Expand-Archive -LiteralPath $zip -DestinationPath $tmp -Force
        $exe = Join-Path $tmp ([IO.Path]::GetFileNameWithoutExtension($file) + '\sing-box.exe')
        if ((Get-Item -LiteralPath $exe).Length -eq 0) { throw 'Empty executable' }
        if ([IO.File]::Exists($target)) {
            [IO.File]::Replace($exe, $target, (Join-Path $tmp 'previous.exe'))
        } else {
            [IO.File]::Move($exe, $target)
        }
        $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        if (($userPath -split ';') -notcontains $bin) {
            [Environment]::SetEnvironmentVariable('Path', "$bin;$userPath", 'User')
        }
        if (($env:Path -split ';') -notcontains $bin) { $env:Path = "$bin;$env:Path" }
        Write-Host "Installed sing-box $version at $target"
    } finally {
        Remove-Item -LiteralPath $tmp -Recurse -Force
    }
}
