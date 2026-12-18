param(
    [switch]$Release,
    [switch]$NoInstall,
    [switch]$NoBump,
    [ValidateSet("patch", "minor", "major", "build", "none")]
    [string]$Bump = "patch"
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$utf8 = [System.Text.UTF8Encoding]::new($false)
$yamlPath = Join-Path $root "nsgo.yaml"
$yaml = [System.IO.File]::ReadAllText($yamlPath, $utf8)

$version = ""
if ($yaml -match '(?m)^version:\s*([^\r\n#]+)') {
    $version = $Matches[1].Trim()
} else {
    throw "未在 nsgo.yaml 中找到 version"
}

$buildNum = 0
if ($yaml -match '(?m)^build_number:\s*(\d+)') {
    $buildNum = [int]$Matches[1]
} else {
    throw "未在 nsgo.yaml 中找到 build_number"
}

if (-not $NoBump -and $Bump -ne "none") {
    $buildNum++
    $yaml = [regex]::Replace($yaml, '(?m)^(build_number:\s*)\d+', "`${1}$buildNum")

    if ($Bump -ne "build") {
        if ($version -match '^(\d+)\.(\d+)\.(\d+)$') {
            $maj = [int]$Matches[1]
            $min = [int]$Matches[2]
            $pat = [int]$Matches[3]
            switch ($Bump) {
                "major" { $maj++; $min = 0; $pat = 0 }
                "minor" { $min++; $pat = 0 }
                default { $pat++ }
            }
            $version = "$maj.$min.$pat"
            $yaml = [regex]::Replace($yaml, '(?m)^(version:\s*)[^\r\n#]+', "`${1}$version")
        } else {
            throw "version 格式不是 major.minor.patch：$version"
        }
    }

    [System.IO.File]::WriteAllText($yamlPath, $yaml, $utf8)
    Write-Host ">> 版本已递增为 v$version (build $buildNum)" -ForegroundColor Cyan
} else {
    Write-Host ">> 使用当前版本 v$version (build $buildNum)" -ForegroundColor Cyan
}

$argsList = @("tool", "nsgo", "build", "-target", "android_arm64")
if ($Release) {
    $argsList += "-release"
}

Write-Host ">> 执行: go $($argsList -join ' ')" -ForegroundColor Cyan
& go @argsList
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}

$distDir = Join-Path $root "dist"
$apk = $null
if ($version) {
    $targetDir = Join-Path $distDir "间奏-$version-android_arm64"
    if (Test-Path $targetDir) {
        $apk = Get-ChildItem -Path $targetDir -Filter "*.apk" -File | Sort-Object LastWriteTime -Descending | Select-Object -First 1
    }
}
if (-not $apk) {
    $apk = Get-ChildItem -Path $distDir -Filter "*.apk" -Recurse -File | Sort-Object LastWriteTime -Descending | Select-Object -First 1
}
if (-not $apk) {
    throw "构建已完成，但未在 dist 目录找到 APK 文件"
}

Write-Host ">> APK 已生成: $($apk.FullName)" -ForegroundColor Green

if ($NoInstall) {
    exit 0
}

$adb = Get-Command adb -ErrorAction SilentlyContinue
if (-not $adb) {
    Write-Host ">> 未检测到 adb，直接将该 APK 传到手机点按更新即可（保留数据）。" -ForegroundColor Yellow
    exit 0
}

$devices = & adb devices 2>$null | Where-Object { $_ -match '\tdevice$' }
if ($devices) {
    Write-Host ">> 检测到已连接 Android 设备，正在覆盖安装（保留登录与数据）..." -ForegroundColor Cyan
    & adb install -r -d $apk.FullName
    if ($LASTEXITCODE -ne 0) {
        Write-Host ">> 覆盖安装失败：若旧包为不同签名或调试/正式模式不一致，请先手动卸载旧包一次后再执行本脚本。" -ForegroundColor Red
        exit $LASTEXITCODE
    }
    Write-Host ">> 覆盖安装完成，原有设置、缓存与网易云登录态已保留。" -ForegroundColor Green
} else {
    Write-Host ">> 未检测到在线 Android 设备，直接将该 APK 传到手机点按更新即可（保留数据）。" -ForegroundColor Yellow
}
