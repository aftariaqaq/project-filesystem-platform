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
$frontendRoot = Join-Path $repoRoot "fs-console-web"
$portableToolsRoot = Join-Path $repoRoot "frontend\tools"
$distRoot = Join-Path $repoRoot "dist"
$packageRoot = Join-Path $distRoot "fs-console-web-portable-win64"
$appRoot = Join-Path $packageRoot "app"
$wwwRoot = Join-Path $appRoot "www"
$configRoot = Join-Path $appRoot "config"
$runtimeRoot = Join-Path $appRoot "runtime"
$scriptsRoot = Join-Path $packageRoot "scripts"
$archivePath = Join-Path $distRoot "fs-console-web-windows-x64-portable.zip"
$nodeExe = (Get-Command node).Source

if (Test-Path $packageRoot) {
  Remove-Item -Recurse -Force $packageRoot
}

New-Item -ItemType Directory -Force -Path $packageRoot, $appRoot, $wwwRoot, $configRoot, $runtimeRoot, $scriptsRoot | Out-Null

Push-Location $frontendRoot
try {
  npm run build
}
finally {
  Pop-Location
}

Copy-Item -Path (Join-Path $frontendRoot "dist\*") -Destination $wwwRoot -Recurse -Force
Copy-Item -Path $nodeExe -Destination (Join-Path $packageRoot "node.exe") -Force
Copy-Item -Path (Join-Path $portableToolsRoot "portable-server.mjs") -Destination (Join-Path $appRoot "portable-server.mjs") -Force
Copy-Item -Path (Join-Path $portableToolsRoot "portable-server.cli.mjs") -Destination (Join-Path $appRoot "portable-server.cli.mjs") -Force

Write-Utf8NoBomFile -Path (Join-Path $configRoot "portable-config.json") -Content @'
{
  "listenHost": "127.0.0.1",
  "listenPort": 9431,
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
      Start-Process "http://127.0.0.1:9431"
      Write-Host "FS Console Web is already running at http://127.0.0.1:9431"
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
    $response = Invoke-WebRequest -UseBasicParsing "http://127.0.0.1:9431" -TimeoutSec 2
    if ($response.StatusCode -eq 200) {
      $ready = $true
      break
    }
  }
  catch {
  }
}

if (-not $ready) {
  throw "FS Console Web failed to start. Check app\\runtime\\portable-server.err.log"
}

Start-Process "http://127.0.0.1:9431"
Write-Host "FS Console Web started at http://127.0.0.1:9431"
'@

Write-Utf8BomFile -Path (Join-Path $scriptsRoot "stop.ps1") -Content @'
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$pidFile = Join-Path $root "app\runtime\portable-server.pid"

if (-not (Test-Path $pidFile)) {
  Write-Host "FS Console Web is not running."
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
Write-Host "FS Console Web stopped."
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
FS Console Web 便携包

1. 双击 start.bat
2. 浏览器会自动打开 http://127.0.0.1:9431
3. 登录页默认建议填写：
   API Base URL = /api
   Control Token = control-token
   Data Token = data-token
   Collection Token = collection-token
   Admin Token = admin-token
4. 本地代理会转发到：
   http://100.102.191.177:9424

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