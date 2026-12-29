@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\aigate-service.ps1" start %*
exit /b %ERRORLEVEL%
