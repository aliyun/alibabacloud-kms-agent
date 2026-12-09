# Build Linux and Windows install programs separately
$AgentSrc = Resolve-Path (Join-Path $PSScriptRoot "..")
$BuilderDir = Join-Path $PSScriptRoot "cmd\builder"

Push-Location $BuilderDir

try {
    Write-Host "========================================" -ForegroundColor Cyan
    Write-Host "Building Linux install program..." -ForegroundColor Cyan
    Write-Host "========================================"
    go run main.go -agent-src $AgentSrc -os linux -o install_alibabacloud_kms_agent

    Write-Host ""
    Write-Host "========================================" -ForegroundColor Cyan
    Write-Host "Building Windows install program..." -ForegroundColor Cyan
    Write-Host "========================================"
    go run main.go -agent-src $AgentSrc -os windows -arm64=false -o install_alibabacloud_kms_agent

    Write-Host ""
    Write-Host "========================================" -ForegroundColor Green
    Write-Host "Build completed!" -ForegroundColor Green
    Write-Host "========================================"
    Write-Host ""
    Write-Host "Outputs:" -ForegroundColor Yellow
    $files = Get-ChildItem (Join-Path $PSScriptRoot "install_alibabacloud_kms_agent*")
    foreach ($f in $files) {
        $sizeMB = [int]($f.Length / 1024 / 1024)
        Write-Host ("  " + $f.Name + "  (" + $sizeMB + " MB)")
    }
} finally {
    Pop-Location
}
