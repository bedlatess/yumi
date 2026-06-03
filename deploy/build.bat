@echo off
setlocal
cd /d "%~dp0\.."

echo === Building Yumi Server ===
cd backend\server
go mod tidy
set CGO_ENABLED=1
go build -o ..\..\deploy\output\yumi-server.exe .
cd ..\..

echo === Building Yumi Agent ===
cd backend\agent
go mod tidy
set CGO_ENABLED=1
go build -o ..\..\deploy\output\yumi-agent.exe .
cd ..\..

echo === Building Dashboard ===
cd frontend\dashboard
call npm ci
call npm run build
cd ..\..

echo === Build Complete ===
dir deploy\output
