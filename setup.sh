#!/bin/bash
set -eu
cd "$(dirname "$0")"
printf '\n[1/5] 检查 Ubuntu 环境和安装包\n'
arch=$(dpkg --print-architecture)
pkg="sitepilot_1.1.0_${arch}.deb"
if [ ! -f "./$pkg" ] && [ -f "./dist/$pkg" ]; then cd dist; fi
if [ ! -f "./$pkg" ]; then
    echo "缺少 $pkg。请从 GitHub 安装包分支下载对应架构的安装包，放在脚本旁或 dist 目录中。"
    exit 1
fi
if [ ! -d /run/systemd/system ]; then
    echo '当前系统没有运行 systemd。在 Ubuntu 的 /etc/wsl.conf 中配置 [boot] 下的 systemd=true。'
    echo '保存全部工作，在 PowerShell 运行 wsl --terminate Ubuntu-24.04，然后重试。'
    exit 1
fi
if [ -f SHA256SUMS ]; then
    grep -F "  $pkg" SHA256SUMS | sha256sum -c -
fi
printf '\n[2/5] 检查端口。安装不会停止其他 Web 服务。\n'
if command -v ss >/dev/null; then
    ss -lnt '( sport = :80 or sport = :443 or sport = :9180 )'
    echo '若上方列出其他服务，请先确认端口用途。端口冲突会影响网站或面板启动。'
fi
printf '\n[3/5] 使用 APT 安装。输入 Ubuntu 密码时屏幕不会显示字符，输入完按回车。\n'
echo '如询问是否继续，请核对安装列表后输入 Y 并回车。'
sudo apt install "./$pkg"
printf '\n[4/5] 等待网站入口和面板启动，检查服务状态。\n'
sitepilot doctor
printf '\n[5/5] 用浏览器打开 http://127.0.0.1:9180/ 。以下是本机管理令牌，请勿分享。\n'
sudo sitepilot token
echo '复制令牌登录，点击「试用示例网站」，保存后按提示验证。'
echo '如果是在远程服务器上操作，请先在自己电脑上建立 SSH 隧道。'
