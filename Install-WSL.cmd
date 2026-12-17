@echo off
setlocal
chcp 65001 >nul
set "WSL_UTF8=1"
set "IMAGE=%USERPROFILE%\Downloads\ubuntu-24.04.5-wsl-amd64.wsl"
echo [1/4] 检查 WSL 和 Ubuntu 24.04。请先保存工作并完成 Windows 重启。
wsl.exe --version
if errorlevel 1 goto wslerror
wsl.exe --list --quiet | findstr.exe /i /x "Ubuntu-24.04" >nul
if not errorlevel 1 goto installed
echo [2/4] 准备注册 Ubuntu 24.04。不会删除现有发行版。
if not exist "%IMAGE%" goto online
echo 正在验证 Ubuntu 离线镜像，请稍候。
powershell.exe -NoProfile -Command "if ((Get-FileHash -LiteralPath $env:IMAGE).Hash -ne 'bb415d824822c4b878125729af451a5d18fb13d1cf5cbed9a7393ad64ac6039e') {exit 1}"
if errorlevel 1 goto badimage
wsl.exe --install --from-file "%IMAGE%" --name Ubuntu-24.04 --no-launch
if errorlevel 1 goto wslerror
goto configure
:online
echo 未找到离线镜像，改用 WSL 联网下载。请保持网络畅通。
wsl.exe --install -d Ubuntu-24.04 --web-download --no-launch
if errorlevel 1 goto wslerror
goto configure
:installed
echo [2/4] 已找到 Ubuntu-24.04，保留现有系统。
:configure
echo [3/4] 首次启动可能需要几分钟。出现用户名提示时输入英文小写用户名。
echo 设置 Ubuntu 密码并再次输入确认。密码不会显示，输入完按回车。
wsl.exe -d Ubuntu-24.04 --exec /bin/true
if errorlevel 1 goto wslerror
echo [4/4] 在 Ubuntu 中使用 APT 安装 SitePilot，按屏幕提示操作。
wsl.exe -d Ubuntu-24.04 --cd "%~dp0." --exec /bin/bash ./setup.sh
if errorlevel 1 goto apterror
echo 安装和自检完成。请复制上面的令牌，并保持 Ubuntu 在运行。
echo 如果面板稍后断开，打开 Ubuntu 终端并保持窗口开启，再刷新浏览器。
pause
exit /b 0
:badimage
echo 镜像校验失败。请将下载目录下的 Ubuntu 镜像改名后重新运行，改用联网安装。
goto failed
:wslerror
echo WSL 尚未就绪。若提示 HCS_E_SERVICE_NOT_AVAILABLE，请先重启 Windows。
echo 重启后仍失败请检查任务管理器的 CPU 虚拟化状态，运行 wsl --status 查看原因。
goto failed
:apterror
echo 安装或自检未完成。请查看上方错误提示，确保 setup.sh 和安装包齐全。
echo 如果是 APT 找不到依赖，请在 Ubuntu 执行 sudo apt update 后重试。
:failed
pause
exit /b 1
