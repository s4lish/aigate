@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\aigate-service.ps1" restart %*
exit /b %ERRORLEVEL%
