<#
.SYNOPSIS
    Installs Yumi Agent as a Windows scheduled task that auto-starts on boot.
.DESCRIPTION
    Prompts for server URL and token, copies the agent binary to
    C:\yumi-agent\, and creates a scheduled task to run it at system startup.
.NOTES
    Run this script as Administrator (scheduled task creation requires it).
#>

$ErrorActionPreference = "Stop"

# Check admin
if (-NOT ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole] "Administrator")) {
    Write-Host "ERROR: This script must be run as Administrator." -ForegroundColor Red
    Write-Host "Right-click PowerShell → Run as Administrator, then re-run this script."
    pause
    exit 1
}

Write-Host "============================================================" -ForegroundColor Cyan
Write-Host "  Yumi Agent — Windows Installer" -ForegroundColor Cyan
Write-Host "============================================================" -ForegroundColor Cyan
Write-Host ""

# --- Collect settings ---
$serverUrl = Read-Host "Yumi server WebSocket URL (e.g. ws://dash.pawn.eu.org/ws/agent)"
if ([string]::IsNullOrWhiteSpace($serverUrl)) {
    Write-Host "ERROR: Server URL is required." -ForegroundColor Red
    pause; exit 1
}

$token = Read-Host "Full token (from Dashboard > Tokens)"
if ([string]::IsNullOrWhiteSpace($token)) {
    Write-Host "ERROR: Token is required." -ForegroundColor Red
    pause; exit 1
}

$interval = Read-Host "Metrics push interval in seconds (default 5)"
if ([string]::IsNullOrWhiteSpace($interval)) { $interval = "5" }

# --- Paths ---
$installDir = "C:\yumi-agent"
$binaryName = "yumi-agent.exe"
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$sourceBinary = Join-Path $scriptDir $binaryName

Write-Host ""
Write-Host "--- Installing ---" -ForegroundColor Yellow

# Create install directory
if (-not (Test-Path $installDir)) {
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
}
Write-Host "Install directory: $installDir"

# Copy binary
if (-not (Test-Path $sourceBinary)) {
    Write-Host "ERROR: $binaryName not found at $sourceBinary" -ForegroundColor Red
    Write-Host "Build the agent first, or place the binary next to this script."
    pause; exit 1
}
Copy-Item -Path $sourceBinary -Destination (Join-Path $installDir $binaryName) -Force
Write-Host "Copied $binaryName to $installDir"

# Create run script
$batPath = Join-Path $installDir "run.bat"
@"
@echo off
set YUMI_SERVER_URLS=$serverUrl
set YUMI_TOKEN=$token
set YUMI_AGENT_NAME=%COMPUTERNAME%
set YUMI_INTERVAL=$interval
cd /d "$installDir"
start /min "$installDir\$binaryName"
"@ | Out-File -FilePath $batPath -Encoding ASCII
Write-Host "Created run script: $batPath"

# Remove old scheduled task if it exists
$taskName = "YumiAgent"
$existing = Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
if ($existing) {
    Unregister-ScheduledTask -TaskName $taskName -Confirm:$false
    Write-Host "Removed old scheduled task."
}

# Create scheduled task
$action = New-ScheduledTaskAction -Execute "cmd.exe" -Argument "/c `"$batPath`""
$trigger = New-ScheduledTaskTrigger -AtStartup
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -LogonType ServiceAccount -RunLevel Highest
$settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)

Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Force | Out-Null
Write-Host "Scheduled task '$taskName' created (triggers at system startup)." -ForegroundColor Green

# Start it now
Start-ScheduledTask -TaskName $taskName
Write-Host "Agent started." -ForegroundColor Green

Write-Host ""
Write-Host "============================================================" -ForegroundColor Green
Write-Host "  Installation complete!" -ForegroundColor Green
Write-Host "  Agent will auto-start on every boot." -ForegroundColor Green
Write-Host "  To check status: Get-ScheduledTask -TaskName '$taskName'" -ForegroundColor Green
Write-Host "  To uninstall: Unregister-ScheduledTask -TaskName '$taskName'" -ForegroundColor Green
Write-Host "============================================================" -ForegroundColor Green

pause
