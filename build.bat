@echo off
echo Building Todo Manager...

echo.
echo Building CLI version...
go build -o todo-manager-cli.exe -tags=cli .

echo.
echo Building GUI version (requires CGO and OpenGL support)...
echo Note: GUI build may fail on some Windows systems due to OpenGL constraints
go build -o todo-manager-gui.exe -tags=gui .

echo.
echo Build complete!
echo.
echo Available executables:
if exist todo-manager-cli.exe echo - todo-manager-cli.exe (CLI only)
if exist todo-manager-gui.exe echo - todo-manager-gui.exe (GUI enabled)
echo.
echo Usage:
echo   todo-manager-cli.exe          - CLI mode
echo   todo-manager-gui.exe          - CLI mode (default)
echo   todo-manager-gui.exe --gui    - GUI mode
echo.
pause
