@echo off
setlocal
set "ROOT=%~dp0"

if not exist "%ROOT%env\Scripts\python.exe" (
    py -3.13 -m venv "%ROOT%env"
)

"%ROOT%env\Scripts\python.exe" -m pip install --upgrade pip
"%ROOT%env\Scripts\python.exe" -m pip install --upgrade pyinstaller
"%ROOT%env\Scripts\python.exe" -m PyInstaller --noconfirm --clean "%ROOT%windows_launcher.spec"

if errorlevel 1 (
    echo La compilacion fallo.
    exit /b 1
)

copy /y "%ROOT%README.windows.md" "%ROOT%dist\LEEME.txt" >nul
copy /y "%ROOT%LICENSE" "%ROOT%dist\LICENSE.txt" >nul
powershell.exe -NoProfile -ExecutionPolicy Bypass -Command ^
"$ErrorActionPreference='Stop'; $files=@('%ROOT%dist\Twitch-Kick-Miner.exe','%ROOT%dist\LEEME.txt','%ROOT%dist\LICENSE.txt'); Compress-Archive -Path $files -DestinationPath '%ROOT%dist\Twitch-Kick-Miner-Portable.zip' -CompressionLevel Optimal -Force"

echo Compilacion completada.
endlocal
