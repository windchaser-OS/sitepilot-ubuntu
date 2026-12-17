# SitePilot · Ubuntu 多域名网站管理器

一台 Ubuntu 服务器，一个公网 IP，管理多个网站。用浏览器添加域名、发布 HTML 或 ZIP、连接本机后端、停用网站、回退文件。每个站点可以绑定多个域名。

[下载 v1.1.1 安装包](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.1.1) · [查看 Git 提交](https://github.com/windchaser-OS/sitepilot-ubuntu/commits/main/)

在上方下载页选择对应文件，再点击 GitHub 文件页右侧的 **Download raw file**。普通 x64 Windows 用户下载 SitePilot-1.1.1-WSL.zip。已有 Ubuntu 的用户下载对应的 deb。旧版用户可直接通过 APT 安装新版，现有配置会保留。

![Ubuntu 实测面板](docs/dashboard.png)

**先选一条安装路线。** 如果在这台 Windows 电脑上练习，从第一节开始。如果已经有 Ubuntu 服务器，直接看第二节。安装一次即可，两条路线不需要重复执行。面板为单管理员设计，所有持有管理令牌的人都能控制全部网站。

## 一、在 Windows 上用 WSL 练习

### 1. 重启并检查 WSL

保存工作，选择 Windows 开始菜单 → 电源 → 重启。刚启用虚拟机平台时，重启后才能正常注册 Ubuntu。重新进入桌面，右键开始按钮，打开“终端”，选择 PowerShell，执行下列命令。

~~~powershell
wsl --version
wsl --status
wsl -l -v
~~~

前两条应该能看到 WSL 版本和默认版本 2。最后一条列出已安装的系统。初次显示没有发行版也可以继续。若 Windows 仍未安装 WSL，请用管理员 PowerShell 执行以下命令，然后按提示重启。

~~~powershell
wsl --install --no-distribution
~~~

### 2. 启动图形界面前的安装向导

打开项目目录，或解压安装包分支中的 SitePilot-1.1.1-WSL.zip，双击 **Install-WSL.cmd**。请不要在压缩包里面直接运行。向导检查 Ubuntu-24.04 是否已经存在，已存在时保留原系统。此向导针对 x64 Windows。

1. 若下载文件夹已有 ubuntu-24.04.5-wsl-amd64.wsl，向导先校验 SHA-256，再调用 WSL 注册。没有镜像时通过 WSL 联网安装。
2. 出现 Create a default Unix user account 或类似提示时，输入英文小写用户名，如 peter，按回车。可自行选择名字。
3. 出现 New password 时设置 Ubuntu 密码。输入时屏幕不显示任何字符，输入完按回车。出现 Retype new password 再输入一遍。此密码用于 Ubuntu 的 sudo，和网页管理令牌分开。
4. 向导进入 APT 安装阶段。密码提示中输入上一步的密码。若出现 Do you want to continue?，检查安装清单，确认后输入 Y 并回车。
5. 看到“4 项通过”后，复制最后输出的 48 位管理令牌。请勿发到聊天或提交进 Git。转到第三节。

若向导未进入创建用户界面，打开 PowerShell 手动执行下面的命令。**已经注册过 Ubuntu-24.04 就跳过第一条**。如果没有本地镜像，把第一条换成 wsl --install -d Ubuntu-24.04 --web-download。

~~~powershell
wsl --install --from-file "$HOME\Downloads\ubuntu-24.04.5-wsl-amd64.wsl" --name Ubuntu-24.04 --no-launch
wsl -d Ubuntu-24.04
~~~

看到类似 peter@电脑名:~$ 的提示后，你已进入 Ubuntu。返回项目目录再次运行向导即可。若以后面板打不开，在 PowerShell 执行 wsl -d Ubuntu-24.04，保持 Ubuntu 终端开启，再运行 sitepilot doctor。

### 3. WSL 启动失败时

- 出现 HCS_E_SERVICE_NOT_AVAILABLE，先确认已重启。仍失败时，打开任务管理器 → 性能 → CPU，确认“虚拟化”已启用。管理员 PowerShell 可用下列命令查看虚拟机平台是否为 Enabled。若为 Disabled，再执行第二条并重启。虚拟机内还需要宿主机支持嵌套虚拟化。
- 出现发行版已存在，执行 wsl -l -v 确认名称，用 wsl -d Ubuntu-24.04 打开。不要注销或重置已有发行版。

~~~powershell
Get-WindowsOptionalFeature -Online -FeatureName VirtualMachinePlatform
dism.exe /online /enable-feature /featurename:VirtualMachinePlatform /all /norestart
~~~

若 Ubuntu 提示没有运行 systemd，先在 Ubuntu 执行 sudo nano /etc/wsl.conf，保留原内容，已有 [boot] 就在相应段落修改，缺少时追加以下两行。按 Ctrl+O、回车、Ctrl+X 保存退出。

~~~ini
[boot]
systemd=true
~~~

保存 Ubuntu 内其他工作，在 PowerShell 运行 wsl --terminate Ubuntu-24.04，然后重新启动向导。这会终止该发行版的全部进程。

## 二、在独立 Ubuntu 服务器安装

### 1. 查看系统和端口

在 Ubuntu 终端运行。建议 Ubuntu 24.04 LTS、systemd。第一条输出 amd64 或 arm64，决定下载哪个包。第二条应显示 systemd。

~~~bash
dpkg --print-architecture
ps -p 1 -o comm=
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
~~~

空闲时第三条只有表头。若已有 Nginx、Apache、Caddy 或其他面板占用 80/443，请先规划迁移，保留旧站和配置。该工具自带独立 Caddy，不会接管其他服务。管理端口 9180 同样需要空闲。

### 2. 上传安装包

在 Windows 的下载目录打开 PowerShell。下面以 amd64 为例。把 user 和 server.example.com 换成实际 SSH 用户名和服务器地址。首次连接请核对主机指纹。已有文件在 Ubuntu 上可跳过。

~~~powershell
scp .\sitepilot_1.1.1_amd64.deb user@server.example.com:/tmp/
ssh user@server.example.com
~~~

SSH 使用自定义端口时，scp 增加 -P 端口号，ssh 增加 -p 端口号。上传成功应看到 100%。连接后，接下来的命令在 Ubuntu 中执行。

### 3. 使用 APT 安装

~~~bash
cd /tmp
sudo apt update
sudo apt install ./sitepilot_1.1.1_$(dpkg --print-architecture).deb
sitepilot doctor
sudo sitepilot token
~~~

保留文件名前的 ./。这里使用本地 deb 文件，APT 负责系统依赖。没有添加第三方软件源。依赖齐全时可跳过 apt update 离线安装。发布页附带 SHA256SUMS，将它与下载的包放同一目录，可执行 sha256sum --ignore-missing -c SHA256SUMS，比对输出中对应文件为 OK。

自检预期看到 systemd、网站入口、面板进程、未登录请求拦截共四项通过。最后一条显示管理令牌。

### 4. 建立管理连接

远程访问时在自己电脑新开一个 PowerShell 窗口，保持下方命令运行。Ubuntu 桌面本机或 WSL 本机访问通常跳过此步。

~~~powershell
ssh -N -L 127.0.0.1:9180:127.0.0.1:9180 user@server.example.com
~~~

成功后窗口可能没有新输出。关闭窗口或 Ctrl+C 会断开隧道。若本地 9180 已被占用，把第一个 9180 换为 19180，浏览器也改用 19180。无需向公网开放 9180。

## 三、登录并发布示例

### 1. 登录

浏览器打开 [本机面板](http://127.0.0.1:9180/)，使用 http。粘贴令牌，点击“进入管理器”。正常情况下看到网站总数和“网站入口已连接”。令牌保存在当前标签页的会话存储中，共用电脑请主动退出。

![登录界面](docs/login.png)

### 2. 直接上传网页

1. 首页选择 **上传网页**。输入域名或根网址，例如 example.com 或 https://example.com/。这里绑定整个网站，不支持将单个路径、查询参数、IP 或自定义端口当作域名。
2. 拖入或选择一个 HTML 文件，程序将它作为首页。多个文件请压缩成 ZIP。可以直接压缩整个 dist 文件夹，确保只有这个一级文件夹，且里面有 index.html。大小不超过 32 MiB。
3. 点击 **一键发布**。如果是已有静态站，按钮显示“更新网页”。确认前检查所有受影响的域名。更新会替换整套网页，保持原有别名和路由设置，并保留上一版。
4. 程序生成、校验和加载 Caddy 配置，通过本机入口按域名请求首页并比对内容。绿色通过代表本机返回的首页一致。解析结果来自服务器的 DNS 解析器，仍需在外网确认访问。若正在签发证书，稍后点“重新检测”。
5. 使用裸域名时，新建站默认 HTTPS，.test 测试域名默认 HTTP。显式的 http:// 会发布为不加密 HTTP。编辑已有站点时，裸域名沿用原协议。若要切换协议或绑定别名，使用“编辑”或“高级建站”。

![快速上传](docs/quick.png)

![本机首页验证](docs/verified.png)

### 3. 自动配置反向代理

已有后端服务时，在首页选择 **连接应用**。静态文件上传后直接由 Caddy 托管，不需要单独启动后端。

1. 在同一台 Ubuntu 上启动自己的 HTTP 应用。以端口 3001 为例，运行 curl -i http://127.0.0.1:3001/ 确认能收到响应。容器应用需把端口映射到宿主机的 127.0.0.1。
2. 输入要绑定的域名。面板只向本机允许的端口发送 HEAD / 请求。默认检查 3000、3001、8000、8080，应用没有启动时请启动后点击“重新识别”。一个候选自动选中，多个候选需选择目标。应用返回 404 或 405 也说明端口有 HTTP 响应，不代表业务健康。
3. 点击 **配置代理**。检查目标端口及受影响的域名，确认可以对外发布后点击“确认配置代理”。不要公开数据库或没有访问控制的管理后台。发布后该域名的所有路径和查询参数都会转发到所选应用。
4. 程序会再次检查本机应用，生成反向代理规则，校验并热加载配置。若要切换端口，在“连接应用”中填入同一个代理域名，选择新的目标后点击“更新代理”。同一端口以后若换成私人应用，请先停用原网站。
5. 发布后会自动检查代理入口。若出现 404 或 405，访问后端实际提供的路径。若出现 502，检查后端进程与端口。自动代理不部署、启动或维护你的应用进程。

![自动识别应用](docs/proxy.png)

![反向代理验证](docs/proxy-check.png)

### 4. 没有域名时使用示例

空列表点击“试用示例网站”。会填入 hello.test、静态网站、index.html 和仅 HTTP。保持默认，点击“保存配置”。即使没有域名也能完成该步骤。示例只含公开内容，HTTP 不加密。若 80 端口对外可达，其他人也可以用对应 Host 请求它。

![示例站点四步表单](docs/editor.png)

### 5. 确认访问成功

保存后会弹出验证命令。回到 **Ubuntu 终端** 执行。若已在 PowerShell，先执行 wsl -d Ubuntu-24.04 进入 Ubuntu。

~~~bash
curl -H "Host: hello.test" http://127.0.0.1/
~~~

看到 SitePilot OK 即代表网站入口已按域名找到正确内容。hello.test 是测试域名，直接点击域名通常不会解析。如果提示 curl 未安装，先执行 sudo apt install curl。



### 6. 再建一个不同网站

在电脑上用记事本编写以下内容，另存为 second.html，文件类型选“所有文件”，编码 UTF-8。确认没有额外 .txt 后缀。

~~~html
<!doctype html>
<meta charset="utf-8">
<h1>第二个网站</h1>
~~~

点击“高级建站”，填 second.test，类型选静态网站，选择刚保存的文件，协议选仅 HTTP。保存后依次执行以下两条。两次返回不同网页，说明两个域名已共用同一服务器。

~~~bash
curl -H "Host: hello.test" http://127.0.0.1/
curl -H "Host: second.test" http://127.0.0.1/
~~~

## 四、换成自己的域名

### 1. 设置 DNS

进入域名服务商的解析控制台。下表的每条 A 记录都填写同一个真实公网 IPv4。根域名与子域名需要分别设置。不同域名请切换到对应解析区域。

| 解析区域 | 主机记录 | 面板中填写的域名 | 用途 |
|---|---|---|---|
| example.com | @ | example.com | 首页 |
| example.com | www | www.example.com | 首页别名 |
| example.com | api | api.example.com | 本机接口 |
| example.org | @ | example.org | 第二个网站 |

将示例替换为自己有权使用的域名。仅对已经可达的 IPv6 地址配置 AAAA。公网部署需在云安全组与防火墙允许 TCP 80、443，保留 SSH 管理通道。WSL 本机测试不代表外网能连到你的电脑。家用网络、运营商 NAT、路由器和 Windows 防火墙都可能影响公网访问。

在 Windows 运行 nslookup example.com，检查返回 IP。若使用 CDN，返回值可能是 CDN 地址，首次调试建议先使用直接解析。

### 2. 选择发布方式

- 同一份内容绑定多个域名时，在同一个网站中填 example.com, www.example.com。浏览器地址栏保持原域名。内容不同则分别建站。
- 单页网站可直接上传 HTML。带 CSS、图片或脚本时，选中构建目录内的文件一起压缩，ZIP 内允许一层外部文件夹。不要打包.env、.git、密钥和后台源码。限 32 MiB 上传、100 MiB 解压、3000 个条目。单页应用路由回退只对需要此功能的前端开启。
- 反向代理需要先启动自己的本机 HTTP 应用。假设端口为 3001，先执行 curl -i http://127.0.0.1:3001/ 检查，再新建 api.example.com，选择反向代理和 3001。默认端口为 3000、3001、8000、8080。这里只允许转发应当公开的服务，切勿选择数据库或管理端口。
- 若需添加可选端口，运行 sudo nano /etc/sitepilot/ports，使用空格分隔数字，保存后运行 sudo systemctl restart sitepilot 并刷新面板。范围为 1024 至 65535，排除 2019、9180。修改列表不会撤销已发布路由，撤销前请先停用相应网站。

### 3. 启用 HTTPS

选择 HTTPS，点击保存。Caddy 将自动申请并续期符合条件的证书。面板的“已启用”表示配置已启用，不保证证书已签发或后端健康。等待解析和证书生效，再在外网终端运行。Windows PowerShell 可用 curl.exe。

~~~bash
curl -I http://example.com/
curl -i https://example.com/
~~~

第一条通常跳转到 HTTPS，第二条应返回预期状态和网页。请勿忽略证书错误。若失败，依次检查域名解析、端口、证书日志。

## 五、日常维护与排错

| 要做的事 | 操作与预期结果 |
|---|---|
| 更新网页 | 点击编辑，选择新 HTML 或 ZIP，保存。留空会保留原文件。 |
| 撤销发布 | 点击回退，确认后交换当前版与上一版文件。只保留一份上一版，域名和设置不变。 |
| 暂时关闭 | 点击停用，确认后网站不再提供原内容，点击启用可以恢复。 |
| 移除网站 | 先记录确认框中的文件路径，再输入第一个域名确认。文件仍在磁盘，重新添加会创建新目录，DNS 记录需自行管理。 |
| 面板打不开 | 执行 sitepilot doctor。确认 SSH 隧道、WSL 终端和端口，检查下方日志。 |
| 令牌错误 | 在目标 Ubuntu 重新执行 sudo sitepilot token，确保复制完整 48 位，无多余空格。 |
| 保存失败 | 检查端口占用、重复域名、ZIP 路径、磁盘空间。提示数据已更新时刷新后重试。 |
| 网站 502 | 本机后端没有正确响应。检查代理端口、HTTP 协议和应用进程。 |
| 网站 404 | 检查文件名大小写及 ZIP 根目录，前端路由应用可尝试开启单页应用回退。 |

查看最近日志，先运行下列命令，优先寻找错误行。管理器进程和 Caddy 网站入口分别运行。

~~~bash
sitepilot doctor
sudo journalctl -u sitepilot -n 40 --no-pager
sudo journalctl -u sitepilot-edge -n 60 --no-pager
~~~

若自检显示服务未启用，先排除端口冲突，然后执行以下命令。

~~~bash
sudo systemctl enable --now sitepilot-edge sitepilot
sitepilot doctor
~~~

**令牌泄露时**，在 Ubuntu 运行下面两条并使用新令牌重新登录。原令牌在服务重启后失效。

~~~bash
sudo sh -c 'umask 077 && sitepilot keygen > /etc/sitepilot/token'
sudo systemctl restart sitepilot
~~~

**备份与升级**。暂停发布操作，使用以下命令打包站点数据、服务配置、管理令牌和证书。备份含敏感文件，保存在受保护位置，加密后异机存放。单机故障会影响全部网站。不要把备份上传到 GitHub。恢复前先备份当前数据，核对目录和账号权限。

~~~bash
sudo sh -c 'umask 077 && tar -C / -czf /root/sitepilot-$(date +%F-%H%M%S).tar.gz etc/sitepilot var/lib/sitepilot'
~~~

本地 deb 内置独立的 Caddy 2.11.9。升级时先备份，下载可信的新版本 deb，用 sudo apt install ./新文件名.deb 安装，再做自检和外网验证。常规 apt upgrade 不会从 GitHub 自动拉取该软件或内置 Caddy 的新版本。

**卸载**会中断所有托管站点。确认需要卸载后才运行 sudo apt remove sitepilot。站点数据与令牌保留，重新安装后会重新启用旧站。sudo apt purge sitepilot 还会移除令牌和端口配置，仍保留 /var/lib/sitepilot 内的网站和证书。重新安装前检查保留的路由配置。

## 六、开发与验证

安装包分支 packages/v1.1.1 存放二进制文件。运行 python3 guide.py 可重新生成离线指南和 WSL 套件，需要 Python Markdown。

项目使用 Go 标准库、嵌入式网页和独立 Caddy。发布版用 Go 1.27.5 构建。下载源码后，使用 Go、Python 3 和网络连接执行以下命令。运行时无需 Python 或 Docker。

~~~bash
go test ./...
go vet ./...
python3 build.py
~~~

安装包和 SHA256SUMS 生成在 dist 下。浏览器测试需要 Python Playwright 与 Chromium。设置 SITEPILOT_BROWSER=1 后运行 go test -run TestBrowser -count=1 -timeout 2m。仅在一次性测试 Ubuntu 虚拟机上运行 sudo env SITEPILOT_DISPOSABLE=yes python3 tests/ubuntu.py，它会发布测试站、占用端口和重启服务，不要在生产机执行。

站点配置保存在 /var/lib/sitepilot/Caddyfile，由面板生成。请勿手改。静态文件位于 /var/lib/sitepilot/www。每个网站独立目录，共用服务账号，适合自有站点。对不互信的客户应另外设计租户隔离。

参考 [微软 WSL 安装](https://learn.microsoft.com/en-us/windows/wsl/install) · [WSL 命令](https://learn.microsoft.com/en-us/windows/wsl/basic-commands) · [Caddy 自动 HTTPS](https://caddyserver.com/docs/automatic-https) · [原始手动配置示例](examples/README.md)
