<#
.SYNOPSIS
    Builds jv1080-cli.exe and jv1080-gui.exe with the commit hash and the
    build date/time embedded into the binaries (issue #35).

.DESCRIPTION
    Runs `go build` with -ldflags -X so that internal/version.Commit and
    internal/version.BuildTime are stamped into both executables:

      -X go-jv-1080/internal/version.Commit=<git short sha>[-dirty]
      -X go-jv-1080/internal/version.BuildTime=<UTC build time, RFC 3339>

    `jv1080-cli -version` prints the values and the GUI shows them in the
    upper left corner. A plain `go build` without ldflags still embeds the
    commit via the VCS build info of the go tool (internal/version falls
    back to it); only the build time is then unknown.

.PARAMETER OutDir
    Directory for the executables (default: the repository root).
#>
param(
    [string]$OutDir = (Split-Path -Parent $PSScriptRoot)
)
$ErrorActionPreference = "Stop"
Set-Location (Split-Path -Parent $PSScriptRoot)

$commit = (git rev-parse --short HEAD).Trim()
if (git status --porcelain) { $commit += "-dirty" }
$buildTime = (Get-Date).ToUniversalTime().ToString("yyyy-MM-dd'T'HH:mm:ss'Z'")
$ldflags = "-X go-jv-1080/internal/version.Commit=$commit -X go-jv-1080/internal/version.BuildTime=$buildTime"

go build -ldflags $ldflags -o (Join-Path $OutDir "jv1080-cli.exe") ./cmd/jv1080-cli
go build -ldflags $ldflags -o (Join-Path $OutDir "jv1080-gui.exe") ./cmd/jv1080-gui

Write-Host "built jv1080-cli.exe and jv1080-gui.exe (commit=$commit buildTime=$buildTime)"
