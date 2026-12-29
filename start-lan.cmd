@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\aigate-service.ps1" start -Listen 0.0.0.0:8080 %*
exit /b %ERRORLEVEL%
