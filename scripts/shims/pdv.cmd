@echo off
setlocal
set "PORT_DETECTIVE_INVOKED_AS=pdv"
"%~dp0port-detective.exe" %*
exit /b %ERRORLEVEL%
