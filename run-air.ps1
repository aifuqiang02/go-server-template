$ErrorActionPreference = "Stop"

$env:GOCACHE = Join-Path $PSScriptRoot ".gocache"

if (-not (Get-Command air -ErrorAction SilentlyContinue)) {
  throw "air 未安装，请先执行: go install github.com/air-verse/air@latest"
}

Set-Location $PSScriptRoot
air -c .air.toml
