Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

function Write-Utf8NoBomFile {
  param(
    [Parameter(Mandatory = $true)]
    [string]$Path,
    [Parameter(Mandatory = $true)]
    [string]$Content
  )

  $directory = Split-Path -Parent $Path
  if ($directory) {
    New-Item -ItemType Directory -Force -Path $directory | Out-Null
  }

  $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
  [System.IO.File]::WriteAllText($Path, $Content, $utf8NoBom)
}

function Write-Utf8BomFile {
  param(
    [Parameter(Mandatory = $true)]
    [string]$Path,
    [Parameter(Mandatory = $true)]
    [string]$Content
  )

  $directory = Split-Path -Parent $Path
  if ($directory) {
    New-Item -ItemType Directory -Force -Path $directory | Out-Null
  }

  $utf8Bom = New-Object System.Text.UTF8Encoding($true)
  [System.IO.File]::WriteAllText($Path, $Content, $utf8Bom)
}

$repoRoot = Split-Path -Parent $PSScriptRoot
$frontendRoot = Join-Path $repoRoot "frontend"
$distRoot = Join-Path $repoRoot "dist"
$packageRoot = Join-Path $distRoot "frontend-portable-win64"
$appRoot = Join-Path $packageRoot "app"
$wwwRoot = Join-Path $appRoot "www"
$configRoot = Join-Path $appRoot "config"
$runtimeRoot = Join-Path $appRoot "runtime"
$scriptsRoot = Join-Path $packageRoot "scripts"
$archivePath = Join-Path $distRoot "project-filesystem-frontend-windows-x64-portable.zip"
$nodeExe = (Get-Command node).Source

if (Test-Path $packageRoot) {
  Remove-Item -Recurse -Force $packageRoot
}

New-Item -ItemType Directory -Force -Path $packageRoot, $appRoot, $wwwRoot, $configRoot, $runtimeRoot, $scriptsRoot | Out-Null

Push-Location $frontendRoot
try {
  $env:VITE_DEFAULT_API_BASE_URL = "/api"
  npm run build
}
finally {
  Remove-Item Env:VITE_DEFAULT_API_BASE_URL -ErrorAction SilentlyContinue
  Pop-Location
}

Copy-Item -Path (Join-Path $frontendRoot "dist\*") -Destination $wwwRoot -Recurse -Force
Copy-Item -Path $nodeExe -Destination (Join-Path $packageRoot "node.exe") -Force
Copy-Item -Path (Join-Path $frontendRoot "tools\portable-server.mjs") -Destination (Join-Path $appRoot "portable-server.mjs") -Force
Copy-Item -Path (Join-Path $frontendRoot "tools\portable-server.cli.mjs") -Destination (Join-Path $appRoot "portable-server.cli.mjs") -Force

Write-Utf8NoBomFile -Path (Join-Path $configRoot "portable-config.json") -Content @'
{
  "listenHost": "127.0.0.1",
  "listenPort": 9430,
  "backendBaseUrl": "http://100.102.191.177:9424",
  "staticDir": "../www"
}
'@

Write-Utf8BomFile -Path (Join-Path $scriptsRoot "start.ps1") -Content @'
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$node = Join-Path $root "node.exe"
$app = Join-Path $root "app"
$config = Join-Path $app "config\portable-config.json"
$runtime = Join-Path $app "runtime"
$pidFile = Join-Path $runtime "portable-server.pid"
$stdout = Join-Path $runtime "portable-server.out.log"
$stderr = Join-Path $runtime "portable-server.err.log"

New-Item -ItemType Directory -Force -Path $runtime | Out-Null

if (Test-Path $pidFile) {
  $existingPid = Get-Content $pidFile -ErrorAction SilentlyContinue
  if ($existingPid) {
    $process = Get-Process -Id $existingPid -ErrorAction SilentlyContinue
    if ($process) {
      Start-Process "http://127.0.0.1:9430"
      Write-Host "便携前端已经运行在 http://127.0.0.1:9430"
      exit 0
    }
  }
}

$proc = Start-Process -FilePath $node `
  -ArgumentList @((Join-Path $app "portable-server.cli.mjs"), $config) `
  -WorkingDirectory $root `
  -RedirectStandardOutput $stdout `
  -RedirectStandardError $stderr `
  -PassThru

$proc.Id | Set-Content -Path $pidFile -Encoding ASCII

$ready = $false
for ($i = 0; $i -lt 30; $i++) {
  Start-Sleep -Milliseconds 300
  try {
    $response = Invoke-WebRequest -UseBasicParsing "http://127.0.0.1:9430" -TimeoutSec 2
    if ($response.StatusCode -eq 200) {
      $ready = $true
      break
    }
  }
  catch {
  }
}

if (-not $ready) {
  throw "便携前端启动失败，请检查 app\\runtime\\portable-server.err.log"
}

Start-Process "http://127.0.0.1:9430"
Write-Host "便携前端已启动：http://127.0.0.1:9430"
'@

Write-Utf8BomFile -Path (Join-Path $scriptsRoot "stop.ps1") -Content @'
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$pidFile = Join-Path $root "app\runtime\portable-server.pid"

if (-not (Test-Path $pidFile)) {
  Write-Host "便携前端当前未运行。"
  exit 0
}

$serverPid = Get-Content $pidFile -ErrorAction SilentlyContinue
if ($serverPid) {
  $process = Get-Process -Id $serverPid -ErrorAction SilentlyContinue
  if ($process) {
    Stop-Process -Id $serverPid -Force
  }
}

Remove-Item $pidFile -Force -ErrorAction SilentlyContinue
Write-Host "便携前端已停止。"
'@

@'
@echo off
powershell -ExecutionPolicy Bypass -File "%~dp0scripts\start.ps1"
'@ | Set-Content -Path (Join-Path $packageRoot "start.bat") -Encoding ASCII

@'
@echo off
powershell -ExecutionPolicy Bypass -File "%~dp0scripts\stop.ps1"
'@ | Set-Content -Path (Join-Path $packageRoot "stop.bat") -Encoding ASCII

Write-Utf8BomFile -Path (Join-Path $packageRoot "README.txt") -Content @'
项目文件系统前端便携包

1. 双击 start.bat
2. 浏览器会自动打开 http://127.0.0.1:9430
3. 连接页默认使用 /api，本地代理会转发到：
   http://100.102.191.177:9424
4. 输入 control/data/collection/admin 四类 Token 后即可使用门户

文件说明：
- start.bat：启动本地前端服务
- stop.bat：停止本地前端服务
- app/config/portable-config.json：可修改后端地址或本地端口
- app/runtime/：运行日志和 pid 文件
'@

if (Test-Path $archivePath) {
  Remove-Item -Force $archivePath
}

Compress-Archive -Path (Join-Path $packageRoot "*") -DestinationPath $archivePath -CompressionLevel Optimal

Write-Host "Portable frontend package created:"
Write-Host $archivePath