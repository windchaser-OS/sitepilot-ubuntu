# SitePilot 的 Ubuntu 软件源

适用于使用 systemd 的 Ubuntu Server 24.04 LTS，提供 amd64 和 arm64。软件源位于[同一仓库的 apt 分支](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/apt)，可匿名下载。系统默认源不包含这个包，需要先添加一次 SitePilot 软件源。

## 只下载到当前目录

在可写的工作目录操作。如果没有 curl，请先运行 `sudo apt update && sudo apt install ca-certificates curl`。第一组命令先核对来源文件，校验失败时不会安装该文件。

~~~bash
src=$(mktemp) &&
curl -fsSL https://raw.githubusercontent.com/windchaser-OS/sitepilot-ubuntu/apt/sitepilot.sources -o "$src" &&
echo "3b82454dbc115965ce89d70ee677311a59cba4b4ead419cd3f99f3847251b918  $src" | sha256sum -c - &&
sudo install -m 0644 "$src" /etc/apt/sources.list.d/sitepilot.sources &&
rm -f "$src" &&
sudo apt update &&
apt download sitepilot
~~~

`apt download` 只保存当前架构的 deb。需要离线安装时还要准备好系统依赖。可从 [GitHub Release](https://github.com/windchaser-OS/sitepilot-ubuntu/releases/latest) 下载对应版本的校验清单。

## 安装与更新

安装会启用两个 systemd 服务。若已有业务，请先备份并检查端口占用。面板使用环回地址的 9180，网站按域名配置使用 80 和 443。端口已有其他用途时先规划迁移。

~~~bash
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
apt-cache policy sitepilot
~~~

确认候选版本和来源后再运行。

~~~bash
sudo apt install sitepilot
sitepilot doctor
sudo sitepilot menu
~~~

第一次进入菜单时，把随机生成的管理令牌保存在密码管理器中。已有站点的升级会重启相关服务，建议安排维护窗口。更新后核对网站、日志和配置状态。

~~~bash
sudo apt update && sudo apt install --only-upgrade sitepilot
sitepilot doctor
sudo sitepilot list
~~~

需要停止从这个源获取更新时，移走对应的源文件后更新索引。这会保留程序和站点，后续需要自行维护版本。

~~~bash
sudo mv /etc/apt/sources.list.d/sitepilot.sources /etc/apt/sitepilot.sources.disabled
sudo apt update
~~~

## APT 如何校验来源与文件

1. 本文固定了 `sitepilot.sources` 的 SHA-256。此文件包含仓库地址和只为该源授权的公钥。公钥完整指纹为 `4B76 723C 2350 47BE BF66 17C0 51DD C26E 48C3 2640`。更换密钥前应通过可信渠道核对新的指纹和校验值。
2. 更新索引时，APT 先验证 [InRelease](https://raw.githubusercontent.com/windchaser-OS/sitepilot-ubuntu/apt/dists/stable/InRelease) 的 OpenPGP 签名，再核对 `Packages` 的 SHA-256。每个架构的索引列出安装包的下载路径、长度和 SHA-256。下载完成后由 APT 核对包内容。技术细节见 [apt-secure](https://manpages.debian.org/stable/apt/apt-secure.8.en.html)。
3. 如果出现校验错误，请核对服务器时间、网络、版本及来源文件，停止本次安装。请保留签名和 HTTPS 校验。访问 GitHub 受限时，可在能访问的电脑下载并校验发布包，再按[主手册](../README.md)中的本地安装步骤传到服务器。

## 发行维护

`main` 存放程序和构建脚本，`packages/vX.Y.Z` 保存对应版本的离线文件，`apt` 仅保存公钥、来源文件、签名、索引与安装包。私钥、口令、令牌和本地密钥目录都不属于分发内容。

在隔离的发布环境中用 Python 3.10 以上、Go、GnuPG 和 gpgv 构建。将 `SITEPILOT_SIGNING_FPR` 设为签名密钥的完整指纹，交由本机 GnuPG 管理私钥。首次建立软件源时省略 `--previous`。后续版本保留旧包和旧索引的按哈希下载路径，避免缓存中的旧索引失效。

~~~bash
python3 build.py
python3 -m pip install Markdown markdown-it-py beautifulsoup4
python3 guide.py
git worktree add --detach ../sitepilot-apt-prev origin/apt
python3 packaging/apt.py ../sitepilot-apt-next --key "$SITEPILOT_SIGNING_FPR" --previous ../sitepilot-apt-prev
python3 tests/apt_archive.py ../sitepilot-apt-next
python3 tests/readme.py
~~~

校验通过后，对照上一版审查变更，保留分支历史再发布。验证公开地址的签名、两种架构的安装包摘要、空白虚拟机安装，以及升级后的域名、令牌和访问记录。版本号相同的已发布 deb 不应替换。验证时使用的 `tests/upgrade.py --apt` 会创建测试站点并执行升级，只能在一次性测试环境中使用。
