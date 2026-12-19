param(
    [switch]$Release,
    [switch]$Install,
    [switch]$SkipBuild,
    [switch]$AllowDowngrade,
    [string]$Serial = "",
    [ValidateSet("none", "build", "patch", "minor", "major")]
    [string]$Bump = "none"
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$utf8 = [System.Text.UTF8Encoding]::new($false)
$yamlPath = Join-Path $root "nsgo.yaml"
$yaml = [System.IO.File]::ReadAllText($yamlPath, $utf8)

$appName = "间奏"
if ($yaml -match '(?m)^name:\s*([^\r\n#]+)') {
    $appName = $Matches[1].Trim()
}

$packageId = ""
if ($yaml -match '(?m)^id:\s*([^\r\n#]+)') {
    $packageId = $Matches[1].Trim()
} else {
    throw "未在 nsgo.yaml 中找到 id（包名）"
}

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

if ($Bump -ne "none") {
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
    Write-Host ">> 构建模式（不改版本）: v$version (build $buildNum)" -ForegroundColor Cyan
}

$distDir = Join-Path $root "dist"
$targetDir = Join-Path $distDir "$appName-$version-android_arm64"

if (-not $SkipBuild) {
    $buildStart = Get-Date
    $argsList = @("tool", "nsgo", "build", "-target", "android_arm64")
    if ($Release) {
        $argsList += "-release"
    }

    Write-Host ">> 执行: go $($argsList -join ' ')" -ForegroundColor Cyan
    & go @argsList
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }

    if (-not (Test-Path $targetDir)) {
        throw "构建已完成，但未找到本次版本的产物目录：$targetDir（已禁止回退查找旧 APK）"
    }

    $freshApks = @(Get-ChildItem -Path $targetDir -Filter "*.apk" -File |
        Where-Object { $_.LastWriteTime -ge $buildStart.AddSeconds(-2) } |
        Sort-Object LastWriteTime -Descending)

    if ($freshApks.Count -eq 0) {
        throw "目标目录 $targetDir 中未找到本次新生成的 APK（已禁止使用旧包）"
    }
    $apk = $freshApks[0]
    Write-Host ">> 本次产物已确认: $($apk.FullName)" -ForegroundColor Green
} else {
    if ($Bump -ne "none") {
        throw "-SkipBuild 不能与 -Bump 同时使用，请直接安装已构建版本。"
    }
    if (-not (Test-Path $targetDir)) {
        throw "未找到当前版本 v$version 的产物目录：$targetDir"
    }
    $existingApks = @(Get-ChildItem -Path $targetDir -Filter "*.apk" -File | Sort-Object LastWriteTime -Descending)
    if ($existingApks.Count -eq 0) {
        throw "目录 $targetDir 中没有可安装的 APK。"
    }
    $apk = $existingApks[0]
    Write-Host ">> 跳过构建，使用当前版本产物: $($apk.FullName)" -ForegroundColor Cyan
}

function Get-ApkCertSha256([string]$ApkPath) {
    $apksigner = Get-Command apksigner -ErrorAction SilentlyContinue
    if ($apksigner) {
        $out = & apksigner verify --print-certs $ApkPath 2>$null
        if ($LASTEXITCODE -eq 0) {
            foreach ($line in $out) {
                if ($line -match 'SHA-256 digest:\s*([0-9a-fA-F]+)') {
                    return $Matches[1].ToLowerInvariant()
                }
            }
        }
    }
    return ""
}

function Verify-ApkMetadata([string]$ApkPath, [string]$ExpectedPkg, [string]$ExpectedVer, [int]$ExpectedCode) {
    $aapt2 = Get-Command aapt2 -ErrorAction SilentlyContinue
    if ($aapt2) {
        $badging = & aapt2 dump badging $ApkPath 2>$null
        if ($LASTEXITCODE -eq 0) {
            $pkgLine = ($badging | Where-Object { $_ -like "package:*" } | Select-Object -First 1)
            if ($pkgLine -match "name='([^']+)'") {
                $actualPkg = $Matches[1]
                if ($actualPkg -ne $ExpectedPkg) {
                    throw "APK 包名不符：期望 $ExpectedPkg，实际 $actualPkg"
                }
            }
            if ($pkgLine -match "versionName='([^']+)'") {
                $actualVer = $Matches[1]
                if ($actualVer -ne $ExpectedVer) {
                    throw "APK 版本名不符：期望 $ExpectedVer，实际 $actualVer"
                }
            }
            if ($pkgLine -match "versionCode='(\d+)'") {
                $actualCode = [int]$Matches[1]
                if ($actualCode -ne $ExpectedCode) {
                    throw "APK 构建号不符：期望 $ExpectedCode，实际 $actualCode"
                }
            }
            Write-Host ">> APK 元数据校验通过：$ExpectedPkg v$ExpectedVer ($ExpectedCode)" -ForegroundColor Green
            return
        }
    }
    Write-Host ">> 未检测到 aapt2，跳过 APK 包名/版本静态解包校验。" -ForegroundColor Yellow
}

Verify-ApkMetadata -ApkPath $apk.FullName -ExpectedPkg $packageId -ExpectedVer $version -ExpectedCode $buildNum

if (-not $Install) {
    Write-Host ">> 未指定 -Install，仅完成构建。需要覆盖安装请显式传入 -Install。" -ForegroundColor Yellow
    exit 0
}

$adb = Get-Command adb -ErrorAction SilentlyContinue
if (-not $adb) {
    throw "指定了 -Install，但未检测到 adb。"
}

$targetSerial = $Serial.Trim()
if (-not $targetSerial -and $env:ANDROID_SERIAL) {
    $targetSerial = $env:ANDROID_SERIAL.Trim()
}

$devices = @(& adb devices 2>$null | Where-Object { $_ -match '\tdevice$' } | ForEach-Object { ($_ -split '\s+')[0] })
if (-not $targetSerial) {
    if ($devices.Count -eq 0) {
        throw "指定了 -Install，但未检测到在线 Android 设备。"
    }
    if ($devices.Count -gt 1) {
        throw "检测到多台在线 Android 设备（$($devices -join ', ')），请传入 -Serial <设备号> 或设置 ANDROID_SERIAL。"
    }
    $targetSerial = $devices[0]
} elseif ($devices -notcontains $targetSerial) {
    throw "指定的设备 $targetSerial 未在线。当前在线设备：$($devices -join ', ')"
}

Write-Host ">> 目标设备: $targetSerial" -ForegroundColor Cyan

$apkSha256 = Get-ApkCertSha256 -ApkPath $apk.FullName
$installedDump = & adb -s $targetSerial shell dumpsys package $packageId 2>$null
if ($LASTEXITCODE -eq 0 -and ($installedDump -match 'Package \[')) {
    if ($apkSha256) {
        $deviceMatch = ($installedDump | Where-Object { $_ -match '([0-9a-fA-F]{64})' } | Select-Object -First 1)
        if ($deviceMatch -and ($deviceMatch -match '([0-9a-fA-F]{64})')) {
            $deviceSha256 = $Matches[1].ToLowerInvariant()
            if ($deviceSha256 -ne $apkSha256) {
                throw "签名不符，已停止安装！设备已装签名=$deviceSha256，本次 APK 签名=$apkSha256"
            }
            Write-Host ">> 签名校验一致，准备覆盖安装（保留数据）..." -ForegroundColor Green
        }
    }
}

$installArgs = @("-s", $targetSerial, "install", "-r")
if ($AllowDowngrade) {
    $installArgs += "-d"
}
$installArgs += $apk.FullName

Write-Host ">> 执行: adb $($installArgs -join ' ')" -ForegroundColor Cyan
& adb @installArgs
if ($LASTEXITCODE -ne 0) {
    throw "覆盖安装失败（exit=$LASTEXITCODE）。请查看上方 adb 输出定位具体原因。"
}
Write-Host ">> 覆盖安装完成：$packageId v$version (build $buildNum)" -ForegroundColor Green
