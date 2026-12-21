param(
    [switch]$Race,
    [switch]$Verbose,
    [switch]$SkipTypecheck,
    [switch]$Build
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

Write-Host ">> [1/4] 校验 ui_source_dev.go 嵌入覆盖率" -ForegroundColor Cyan
$embedFile = Join-Path $root "ui_source_dev.go"
$embedContent = Get-Content -Path $embedFile -Raw -Encoding UTF8
$embedLine = ($embedContent -split "`r?`n" | Where-Object { $_ -match '^//go:embed\s+' } | Select-Object -First 1)
if (-not $embedLine) {
    throw "未在 ui_source_dev.go 中找到 //go:embed 指令"
}
$patterns = ($embedLine -replace '^//go:embed\s+', '').Trim() -split '\s+'
$regexes = $patterns | ForEach-Object {
    '^' + ([regex]::Escape($_) -replace '\\\*', '[^/]*' -replace '\\\?', '[^/]') + '$'
}
$uiFiles = Get-ChildItem -Path (Join-Path $root "nativeui") -Recurse -File | Where-Object { $_.Extension -in ".ts", ".tsx" }
$missing = @()
foreach ($f in $uiFiles) {
    $rel = $f.FullName.Substring($root.Length + 1).Replace('\', '/')
    $matched = $false
    foreach ($rx in $regexes) {
        if ($rel -match $rx) {
            $matched = $true
            break
        }
    }
    if (-not $matched) {
        $missing += $rel
    }
}
if ($missing.Count -gt 0) {
    throw "以下前端文件未被 ui_source_dev.go 的 //go:embed 覆盖: $($missing -join ', ')"
}
Write-Host "   OK: $($uiFiles.Count) 个前端文件均已覆盖" -ForegroundColor Green

Write-Host ">> [2/4] 执行 go vet ./..." -ForegroundColor Cyan
& go vet ./...
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}
Write-Host "   OK: go vet 通过" -ForegroundColor Green

$testArgs = @("test")
if ($Race) {
    $testArgs += "-race"
}
if ($Verbose) {
    $testArgs += "-v"
}
$testArgs += "./..."
Write-Host ">> [3/4] 执行 go $($testArgs -join ' ')" -ForegroundColor Cyan
& go @testArgs
if ($LASTEXITCODE -ne 0) {
    exit $LASTEXITCODE
}
Write-Host "   OK: 全部测试通过" -ForegroundColor Green

if (-not $SkipTypecheck) {
    $tsc = Get-Command tsc -ErrorAction SilentlyContinue
    if ($tsc) {
        Write-Host ">> [4/4] 执行 tsc --noEmit" -ForegroundColor Cyan
        & tsc --noEmit
        if ($LASTEXITCODE -ne 0) {
            exit $LASTEXITCODE
        }
        Write-Host "   OK: TypeScript 类型检查通过" -ForegroundColor Green
    } else {
        Write-Host ">> [4/4] 跳过 tsc（未检测到全局 tsc，如需启用请安装 TypeScript）" -ForegroundColor Yellow
    }
} else {
    Write-Host ">> [4/4] 已跳过 TypeScript 检查（-SkipTypecheck）" -ForegroundColor Yellow
}

if ($Build) {
    Write-Host ">> 附加步骤: 执行 go build ./..." -ForegroundColor Cyan
    & go build ./...
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }
    Write-Host "   OK: go build 通过" -ForegroundColor Green
}

Write-Host "`n全部校验通过。" -ForegroundColor Green
