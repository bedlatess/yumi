@echo off
REM ============================================================
REM  Yumi Agent — Windows Startup Script
REM  Edit the variables below, then double-click to run.
REM  To auto-start on boot, use install-agent.ps1 instead.
REM ============================================================

REM --- REQUIRED: Your Yumi server WebSocket URL ---
set YUMI_SERVER_URLS=ws://your-server:8080/ws/agent

REM --- REQUIRED: A "full" type token from Dashboard > Tokens ---
set YUMI_TOKEN=ym_your_full_token_here

REM --- OPTIONAL: Agent display name (defaults to %COMPUTERNAME%) ---
set YUMI_AGENT_NAME=%COMPUTERNAME%

REM --- OPTIONAL: Metrics push interval in seconds (default 5) ---
set YUMI_INTERVAL=5

echo Starting Yumi Agent...
echo   Server:  %YUMI_SERVER_URLS%
echo   Name:    %YUMI_AGENT_NAME%
echo   Interval: %YUMI_INTERVAL%s
echo.

cd /d "%~dp0"
yumi-agent.exe
pause
