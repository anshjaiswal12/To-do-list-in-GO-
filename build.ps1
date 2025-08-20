# Build script for Todo Manager
Write-Host "Building Todo Manager..." -ForegroundColor Green

Write-Host "`nBuilding CLI version..." -ForegroundColor Yellow
go build -o todo-manager-cli.exe -tags=cli .

Write-Host "`nBuilding GUI version (requires CGO and OpenGL support)..." -ForegroundColor Yellow
Write-Host "Note: GUI build may fail on some Windows systems due to OpenGL constraints" -ForegroundColor Red
go build -o todo-manager-gui.exe -tags=gui .

Write-Host "`nBuild complete!" -ForegroundColor Green
Write-Host "`nAvailable executables:" -ForegroundColor Cyan

if (Test-Path "todo-manager-cli.exe") {
    Write-Host "- todo-manager-cli.exe (CLI only)" -ForegroundColor White
}
if (Test-Path "todo-manager-gui.exe") {
    Write-Host "- todo-manager-gui.exe (GUI enabled)" -ForegroundColor White
}

Write-Host "`nUsage:" -ForegroundColor Cyan
Write-Host "  todo-manager-cli.exe          - CLI mode" -ForegroundColor White
Write-Host "  todo-manager-gui.exe          - CLI mode (default)" -ForegroundColor White
Write-Host "  todo-manager-gui.exe --gui    - GUI mode" -ForegroundColor White

Write-Host "`nPress any key to continue..."
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
