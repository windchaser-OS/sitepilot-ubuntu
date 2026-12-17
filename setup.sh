#!/bin/bash
set -eu
cd "$(dirname "$0")"
printf '\n[1/5] 检查 Ubuntu 环境和安装包\n'
arch=$(dpkg --print-architecture)
pkg="sitepilot_1.4.0_${arch}.deb"
if [ ! -f "./$pkg" ] && [ -f "./dist/$pkg" ]; then cd dist; fi
if [ ! -f "./$pkg" ]; then
    echo "缺少 $pkg。请从 GitHub 安装包分支下载对应架构的安装包，放在脚本旁或 dist 目录中。"
    exit 1
fi
if [ ! -d /run/systemd/system ]; then
    echo '当前系统没有运行 systemd。请在启用了 systemd 的 Ubuntu Server 中安装。'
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
printf '\n[5/5] 运行 sudo sitepilot menu，初次进入会显示随机令牌，请存入密码管理器。\n'
echo '菜单 11 查看令牌，12 重置令牌，13 查看 SSH 隧道命令，14 选择语言，15 查看容量。'
echo '菜单 16 更新单个页面，17 导出备份，18 校验并重载，19 查看资源和网站流量，20 查询访问日志。'
echo '在自己电脑上建立隧道后，浏览器打开 http://127.0.0.1:19180/ 。'
