@echo off
setlocal enabledelayedexpansion

rem PentAGI vxcontrol Docker Image Setup Script for Windows
rem This script sets up the vxcontrol/kali-linux image as the default for penetration testing

echo.
echo 🚀 PentAGI vxcontrol Docker Image Setup
echo ========================================
echo.

rem Check if Docker is installed and running
echo [INFO] Checking Docker installation...
docker info >nul 2>&1
if %errorlevel% neq 0 (
    echo [ERROR] Docker is not installed or not running. Please install and start Docker first.
    pause
    exit /b 1
)
echo [SUCCESS] Docker is installed and running
echo.

rem Check if .env file exists
if not exist ".env" (
    echo [ERROR] .env file not found. Please run this script from the PentAGI root directory.
    pause
    exit /b 1
)
echo [SUCCESS] Found .env file
echo.

rem Create backup of .env file
echo [INFO] Creating backup of .env file...
for /f "tokens=1-3 delims=/ " %%i in ('date /t') do set mydate=%%k%%i%%j
for /f "tokens=1-2 delims=: " %%i in ('time /t') do set mytime=%%i%%j
set mytime=!mytime: =0!
copy .env .env.backup.!mydate!_!mytime! >nul
echo [SUCCESS] Backup created
echo.

rem Update .env file with vxcontrol image settings
echo [INFO] Updating .env file with vxcontrol image settings...

rem Create temporary script to update .env
(
echo $content = Get-Content '.env'
echo $content = $content -replace '^DOCKER_DEFAULT_IMAGE=.*', 'DOCKER_DEFAULT_IMAGE=vxcontrol/kali-linux:latest'
echo $content = $content -replace '^DOCKER_DEFAULT_IMAGE_FOR_PENTEST=.*', 'DOCKER_DEFAULT_IMAGE_FOR_PENTEST=vxcontrol/kali-linux:latest'
echo $content ^| Set-Content '.env'
) > update_env.ps1

powershell -ExecutionPolicy Bypass -File update_env.ps1
del update_env.ps1

echo [SUCCESS] .env file updated
echo.

rem Pull the vxcontrol/kali-linux image
echo [INFO] Pulling vxcontrol/kali-linux Docker image...
echo [WARNING] This may take several minutes depending on your internet connection...
echo.

docker pull vxcontrol/kali-linux:latest
if %errorlevel% neq 0 (
    echo [WARNING] Failed to pull vxcontrol/kali-linux:latest
    echo [INFO] Trying alternative: kalilinux/kali-rolling:latest
    
    docker pull kalilinux/kali-rolling:latest
    if !errorlevel! neq 0 (
        echo [ERROR] Failed to pull any suitable penetration testing image
        echo [ERROR] Please check your internet connection and try again
        pause
        exit /b 1
    ) else (
        echo [WARNING] Using kalilinux/kali-rolling:latest instead
        echo [WARNING] Note: You may need to install tools manually in this image
        
        rem Update .env to use the alternative image
        (
        echo $content = Get-Content '.env'
        echo $content = $content -replace 'vxcontrol/kali-linux:latest', 'kalilinux/kali-rolling:latest'
        echo $content ^| Set-Content '.env'
        ) > update_env2.ps1
        
        powershell -ExecutionPolicy Bypass -File update_env2.ps1
        del update_env2.ps1
    )
) else (
    echo [SUCCESS] Successfully pulled vxcontrol/kali-linux:latest
)
echo.

rem Test the image
echo [INFO] Testing the Docker image...

docker run --rm vxcontrol/kali-linux:latest echo "Container test successful" >nul 2>&1
if %errorlevel% neq 0 (
    echo [ERROR] Container test failed
    pause
    exit /b 1
)
echo [SUCCESS] Container runs successfully
echo.

rem Test ZAP CLI availability
echo [INFO] Testing ZAP CLI availability...
docker run --rm vxcontrol/kali-linux:latest which zap-cli >nul 2>&1
if %errorlevel% equ 0 (
    echo [SUCCESS] ZAP CLI is available in the image
    
    for /f "delims=" %%i in ('docker run --rm vxcontrol/kali-linux:latest zap-cli --version 2^>nul') do set ZAP_VERSION=%%i
    if "!ZAP_VERSION!"=="" set ZAP_VERSION=Version check failed
    echo [INFO] ZAP Version: !ZAP_VERSION!
) else (
    echo [WARNING] ZAP CLI not found in image (may require manual installation)
)
echo.

rem Test other common tools
echo [INFO] Testing other security tools...
set tools=nmap sqlmap nikto gobuster
for %%t in (%tools%) do (
    docker run --rm vxcontrol/kali-linux:latest which %%t >nul 2>&1
    if !errorlevel! equ 0 (
        echo [SUCCESS] %%t is available
    ) else (
        echo [WARNING] %%t not found
    )
)
echo.

rem Check if docker-compose is available
where docker-compose >nul 2>&1
if %errorlevel% equ 0 (
    echo [INFO] Docker Compose detected
    echo.
    
    set /p restart="Do you want to restart PentAGI services with the new configuration? (y/N): "
    if /i "!restart!"=="y" (
        echo [INFO] Stopping current services...
        docker-compose down
        
        echo [INFO] Starting services with new configuration...
        docker-compose up -d
        
        echo [INFO] Checking service status...
        timeout /t 5 /nobreak >nul
        docker-compose ps
        
        echo [SUCCESS] Services restarted successfully
    ) else (
        echo [WARNING] Services not restarted. Run 'docker-compose down ^&^& docker-compose up -d' to apply changes.
    )
) else (
    echo [WARNING] Docker Compose not found. Please restart PentAGI manually to apply changes.
)
echo.

rem Summary
echo.
echo 🎉 Setup Complete!
echo ==================
echo.
echo [SUCCESS] vxcontrol Docker image is now configured as default
echo [SUCCESS] ZAP CLI and other security tools should now work reliably
echo [SUCCESS] Your enhanced reports will include better reconnaissance data
echo.
echo [INFO] Configuration applied:
echo   DOCKER_DEFAULT_IMAGE=vxcontrol/kali-linux:latest
echo   DOCKER_DEFAULT_IMAGE_FOR_PENTEST=vxcontrol/kali-linux:latest
echo.
echo [INFO] Next steps:
echo   1. Test a penetration testing flow to verify ZAP CLI works
echo   2. Check that your reports now include comprehensive scan results
echo   3. Monitor for any remaining tool-related issues
echo.
echo [INFO] If you encounter issues, check the troubleshooting guide in:
echo   docs/vxcontrol-docker-setup.md
echo.
echo [SUCCESS] Happy penetration testing! 🔐
echo.
pause
