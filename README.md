# SitePilot · Ubuntu 多域名网站管理器

**一台 Ubuntu 服务器，一个公网 IPv4，分别托管多个网站。** 在浏览器中输入域名，上传 HTML / ZIP 或选择本机应用，SitePilot 会生成、校验并加载 Caddy 配置。管理面板只监听本机，远程用 SSH 隧道访问。也可以全程使用数字菜单。

**1.2.0 试用版** · [直接体验离线面板](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.2.0/SitePilot-Preview.html) · [下载配置估算器](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.2.0/SitePilot-Capacity.html) · [安装包和离线手册](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.2.0) · [逐步提交记录](https://github.com/windchaser-OS/sitepilot-ubuntu/commits/main/)

在 GitHub 文件页点 **Download raw file** 下载，HTML 文件下载后直接用浏览器打开。离线演示仅在内存模拟操作，不上传网页，不连接服务器，刷新后恢复示例。正式程序没有 Windows 启动器。

## 先看需要多大的服务器

**先数独立网站，再看每页大小和流量。** `example.com` 与 `www.example.com` 如果显示同一套网页，按一个站点算磁盘，两个域名的浏览量都要算进流量。同一站点里的 `/about` 和 `/posts/1` 是页面路径，无需另建站点。

下面是低访问量静态站的**起步建议**。每一行都用网站数区间的上限计算，假设每站每天 100 次浏览、每月 30 天。峰值为所有站点合计每秒打开的页面数。按每组示例输入计算，带宽与磁盘各加 30% 余量。

| 独立网站数 | CPU / 内存 | 每站一版解压后 | 每页实际传输 | 合计峰值 | 磁盘预算 | 30 天出站 | 建议上行带宽 |
|---|---|---|---|---|---|---|---|
| 1–10 | 1 vCPU / 1 GiB | 10 MiB | 0.5 MiB | 1 页/秒 | 27 GiB | 14.65 GiB | ≥ 5.45 Mbps |
| 11–50 | 1 vCPU / 2 GiB | 20 MiB | 1 MiB | 2 页/秒 | 29 GiB | 146.48 GiB | ≥ 21.81 Mbps |
| 51–100 | 2 vCPU / 2 GiB | 50 MiB | 2 MiB | 3 页/秒 | 39 GiB | 585.94 GiB | ≥ 65.43 Mbps |
| 101–200 | 2 vCPU / 4 GiB | 100 MiB | 5 MiB | 4 页/秒 | 77 GiB | 2929.69 GiB | ≥ 218.10 Mbps |

- **小型起步**。已有精简 Ubuntu 云镜像、只有几个轻量静态站可从 1 GiB 评估。全新安装或希望给更新和后台任务留空间，优先考虑 2 GiB 以上，并核对 [Ubuntu 系统要求](https://ubuntu.com/server/docs/reference/installation/system-requirements/)。表中的 CPU 和内存是规划值，不能据此保证吞吐量或响应时间。
- **反向代理**。先按表估算入口，再加后端进程、缓存和数据库的实际峰值内存、CPU 与持久化磁盘。十个域名共用一个应用时不要把该进程计十遍。十个独立应用则要分别计。若应用合计需要 2 GiB，入口按 2 GiB 算，总计先按 4 GiB 评估。
- **软件限制**。最多 200 个网站，含停用站。每个网站 1–20 个域名。每次上传最大 32 MiB，ZIP 解压后最大 100 MiB，至多 3000 个条目。图片、视频难以压缩，大站可改用反向代理或外部对象存储。
- **实测范围**。用独立的 Ubuntu 虚拟机分别验证 200 个静态网站和 200 条通向同一应用的代理路由。逐站检查内容，第 201 个站点被拒绝。另测一个站点绑定 20 个域名。详见[测试记录与原始数据](docs/benchmarks.md)。没有测试 4000 个域名同时使用公网证书。

### 按自己的网页计算

在面板点 **配置估算**，或下载上方独立估算器。每种网站填一组。用浏览器开发者工具的“网络”面板实际加载典型页面，记录 HTML、图片、字体、脚本和接口响应的总传输量。分别测首次和重复访问，再按实际比例取平均。用了 CDN 时估算源站流量应看回源统计。流媒体、下载和持续连接另算。

| 估算项目 | 算法 |
|---|---|
| 30 天出站量（GiB） | 各组的 `站点数 × 每站日浏览量 × 每页传输 MiB` 求和，再乘 30 ÷ 1024 |
| 建议上行（Mbps） | 各组的 `合计峰值页数/秒 × 每页传输 MiB` 求和，再乘 8.388608 × 1.3。默认各组同时达到峰值 |
| 静态文件两版（MiB） | 各组的 `站点数 × 每站一版解压大小` 求和，再乘 2。第一次发布实际仅占一版 |
| 磁盘预算（GiB） | `(系统及其他文件 GiB + (两版文件 MiB + 最大单站 MiB + 64 MiB) ÷ 1024) × 1.3`，向上取整 |

系统及其他文件示例预留 20 GiB，包含系统、日志、备份和已移除站点的留存文件，按实际修改。发布时在新目录写入，成功后才清理最老版本，所以额外预算一次最大站点更新和 64 MiB 临时空间。大量小文件还需留意文件系统块与 inode。1 MiB = 1,048,576 字节，1 GiB = 1024 MiB，网络带宽按十进制 Mbps 计算。

**同样是 10 个站**，每站每天 100 次浏览，每次传输 2 MiB，30 天约 58.59 GiB。高峰时合计 3 页/秒，建议上行约 65.43 Mbps。若每次只传 0.25 MiB，相同访问量只需约 7.32 GiB/月、8.18 Mbps。

![配置估算器，可以添加多组不同大小的网站](docs/capacity.png)

## 能做什么

![通过 SSH 隧道访问 Ubuntu 上的 SitePilot](docs/dashboard.png)

| 场景 | 程序会做什么 | 需要你准备什么 |
|---|---|---|
| 静态站 | 上传、解压、按域名分流、保留上一版，支持单页应用路由回退 | 公开的 HTML 或构建好的 ZIP |
| 反向代理 | 探测允许的本机端口，确认后写入代理规则 | 已运行的 HTTP 应用 |
| 公网 HTTPS | Caddy 为符合条件的域名申请、续期证书并处理跳转 | 域名解析正确、入口可达 |
| 运维 | 提供站点筛选、访问验证、启停、回退、移除、令牌重置、容量估算 | 一台可用 sudo 的 Ubuntu Server |
| 远程管理 | 管理服务绑定 `127.0.0.1:9180`，网页和 CLI 共用本机 API | SSH 账号、允许本地端口转发的 SSH 服务 |

单管理员工具，持有令牌的人可以管理全部站点。适合自己管理的站点。所有站点共用服务账户，未提供互不信任租户的隔离、域名注册、DNS 托管、数据库、应用进程托管、负载均衡集群或高可用。程序不会替你开云防火墙、修改域名服务商记录或迁移已有 Web 服务。

界面支持 macOS 风格浅色、深色和跟随系统。登录页右上角或面板侧栏的地球图标可切换语言，浏览器会记住选择。手机端工具折叠为图标。

![深色模式](docs/dark.png)

## 原理 · 同一个 IPv4 如何区分不同网站

假设有两套静态网页和一个应用。四条 A 记录都填同一个公网 IPv4。下面的 `203.0.113.10` 是文档示例，请换成你服务器实际可达的公网地址。

| DNS 区域 | 主机记录 | A 记录值 | SitePilot 中的域名 | 处理结果 |
|---|---|---|---|---|
| example.com | @ | 203.0.113.10 | example.com | 静态首页 A |
| example.com | www | 203.0.113.10 | www.example.com | 首页 A 的别名 |
| example.org | @ | 203.0.113.10 | example.org | 独立网站 B |
| example.com | api | 203.0.113.10 | api.example.com | 转发至 `127.0.0.1:3001` |

~~~text
访客浏览器
    │  ① DNS 查询得到同一个 IPv4
    ▼
203.0.113.10 ─── TCP 80 / 443 ─── Caddy
                                   │  ② HTTPS 握手按 SNI 选择证书
                                   │  ③ 根据请求中的域名选择路由
                                   ├── example.com / www.example.com  →  网页 A
                                   ├── example.org                    →  网页 B
                                   └── api.example.com                →  本机应用 3001

管理员浏览器 → 本机 127.0.0.1:19180 → SSH 加密隧道 → 服务器 127.0.0.1:9180
                                                         │
                                                      SitePilot
                                                         │ 校验并重载
                                                         ▼
                                                     Caddy 入口
~~~

1. **DNS 负责找地址。** 浏览器将域名解析为 IP。多条 [DNS A 记录](https://www.cloudflare.com/learning/dns/dns-records/dns-a-record/) 可以指向同一 IPv4。A 记录中只填 IP，网址里的路径和端口由访问时的协议与 URL 决定。
2. **HTTPS 先选择证书。** 浏览器建立 TLS 连接时，通常通过 [SNI](https://www.rfc-editor.org/rfc/rfc6066.html#section-3) 告知服务器要访问的名称。Caddy 选择覆盖该名称的证书。证书与域名是否匹配由客户端校验。
3. **HTTP 请求带着域名。** 请求 `https://example.org/posts/1` 时，HTTP/1.1 通常带 `Host: example.org`，HTTP/2 和 HTTP/3 可以用 [`:authority`](https://www.rfc-editor.org/rfc/rfc9110.html#section-7.2)。[Caddy 按站点名称匹配请求](https://caddyserver.com/docs/caddyfile/concepts)，再在网页 B 的目录下寻找对应资源。直接访问 IP 可能无法命中任何已绑定的网站。
4. **代理将请求交给应用。** 对 `api.example.com/orders?id=7`，Caddy 在服务器内部请求 `http://127.0.0.1:3001/orders?id=7`，取得响应后交还浏览器。访客地址栏保留原域名，后端端口可只监听环回地址。详见 [Caddy reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)。
5. **管理和访客流量分开。** SSH 隧道只供管理员访问面板。关闭隧道后，已发布的网站继续由 Caddy 提供。若服务器没有公网入口，仅建立管理隧道不会让外网访客自动访问网站。

### 点击发布后发生什么

浏览器和 CLI 都把变更交给本机 SitePilot API。API 核对管理令牌与配置版本，检查域名唯一性和文件限制，创建新的文件目录，生成候选 Caddyfile。程序先执行 `caddy validate`，再通过本机 Unix 套接字执行 `caddy reload`。成功后用新文件替换配置并保留上一版网页。失败时尝试恢复旧配置，页面提示错误。多人同时操作时，过期的编辑会被拒绝，刷新核对后再提交。

下例只展示分流思路。实际目录含独立站点标识和版本号，程序会自动维护文件。

~~~caddyfile
example.com, www.example.com {
    root * /var/lib/sitepilot/www/SITE_A/VERSION_A
    file_server
}
example.org {
    root * /var/lib/sitepilot/www/SITE_B/VERSION_B
    file_server
}
api.example.com {
    reverse_proxy 127.0.0.1:3001
}
~~~

## 安装 · 仅在决定部署时执行

只想了解操作，下载 [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.2.0/SitePilot-Preview.html) 后打开即可。下面的安装步骤会启用 systemd 服务，已有正式站点的机器请先做备份和端口规划。

### 1. 在 Ubuntu 检查架构和端口

推荐 Ubuntu Server 24.04 LTS，有 sudo 权限，使用 systemd。分别执行以下命令。

~~~bash
dpkg --print-architecture
ps -p 1 -o comm=
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
~~~

第一条显示 `amd64` 或 `arm64`，第二条应显示 `systemd`。第三条正常空闲时只有表头。已有 Nginx、Apache 或其他进程监听 80、443、9180 时，请先核实用途，避免停掉已有站点。程序使用独立 Caddy 服务，不会自动接管现有配置。

### 2. 下载并复制安装包

打开 [packages/v1.2.0](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.2.0)，选择文件后点 **Download raw file**。私有仓库需要先登录有权限的 GitHub 账号。

| 文件 | 用途 |
|---|---|
| [sitepilot_1.2.0_amd64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.2.0/sitepilot_1.2.0_amd64.deb) | Intel 或 AMD x86-64 服务器 |
| [sitepilot_1.2.0_arm64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.2.0/sitepilot_1.2.0_arm64.deb) | 64 位 ARM 服务器 |
| [SHA256SUMS](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.2.0/SHA256SUMS) | 比对下载文件的 SHA-256 |
| [SitePilot-Guide.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.2.0/SitePilot-Guide.html) | 带目录、命令和截图的离线手册 |
| [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.2.0/SitePilot-Preview.html) | 纯浏览器模拟，不读取服务器令牌 |
| [SitePilot-Capacity.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.2.0/SitePilot-Capacity.html) | 独立资源与带宽估算器 |

在**自己电脑的下载目录**打开 PowerShell 或终端，把示例里的 `USER`、`SERVER`、`22` 改为 SSH 用户、服务器地址和端口。ARM 机器将 `amd64` 换成 `arm64`。文件已在服务器时跳过复制。第一次连接请向服务器提供方核对 SSH 主机指纹。

~~~bash
scp -P 22 sitepilot_1.2.0_amd64.deb SHA256SUMS USER@SERVER:/tmp/
ssh -p 22 USER@SERVER
~~~

`scp` 的端口参数是大写 `-P`，`ssh` 使用小写 `-p`。上传成功后应看到 100%。登录后继续在 Ubuntu 终端执行。

### 3. 校验并用 APT 安装

~~~bash
cd /tmp
pkg="sitepilot_1.2.0_$(dpkg --print-architecture).deb"
grep -F "  $pkg" SHA256SUMS | sha256sum -c -
~~~

应看到对应文件名与 `OK`。如提示文件缺失、没有有效校验行或校验失败，请先重新核对版本和下载来源。校验值用于比对文件完整性。然后执行以下命令。

~~~bash
sudo apt update
sudo apt install "./$pkg"
sitepilot doctor
sudo sitepilot menu
~~~

输入 sudo 密码时屏幕不会显示字符。APT 列出变更后，核对无误再按提示继续。保留 `./`，这是本地 deb 安装，APT 负责补齐依赖。已具备全部依赖时可跳过更新索引。程序无需 Docker、Python、Node.js 或图形桌面，也没有添加第三方 APT 源。源码里的 `setup.sh` 提供可选的同目录安装检查，直接使用上面的 APT 命令即可。

自检应显示 **4 项通过**，分别检查 systemd、网站入口、管理服务、面板是否要求认证。无网站时 Caddy 可以暂不监听 80/443。自检不代表公网 DNS、证书或每个应用已经就绪。

### 4. 首次登录和令牌重置

- 首次安装时安装脚本调用 `sitepilot keygen`，用系统安全随机源生成 **48 个十六进制字符**。首次进入交互式 `sudo sitepilot menu` 时展示它并提醒保存。请立刻存入密码管理器。安装日志不打印令牌。
- 选 **11** 查看当前令牌，或使用 `sudo sitepilot token`。不要发给他人、提交到 Git、放进链接或截图。交互式终端会提醒保存，显式调用 `token` 并重定向时会输出原值。
- 选 **12** 或使用 `sudo sitepilot reset-token`，输入大写 `RESET` 确认。程序生成新值并重启管理服务，成功后所有旧令牌失效，原浏览器在下次向 API 请求时需重新登录。网站入口服务不随令牌重置而重启。其他输入取消。
- 选 **13** 查看远程访问命令，选 **14** 保存 CLI 界面语言，选 **0** 退出菜单。单独执行 `sudo sitepilot` 也会打开菜单。

## SSH 隧道 · 在自己电脑打开面板

**在自己的电脑上另开终端**，替换 SSH 用户、地址和端口。不要在服务器的 SSH 会话里面再运行此转发命令。

~~~bash
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:19180:127.0.0.1:9180 -p 22 USER@SERVER
~~~

1. 输入 SSH 认证信息，保持窗口运行。认证成功后没有额外输出通常是正常的。
2. 在自己电脑的浏览器打开 [http://127.0.0.1:19180/](http://127.0.0.1:19180/)，粘贴刚才保存的令牌，点击“登录”。面板显示“网站入口已连接”后可以建站。
3. 使用完点“退出登录”，再回到转发窗口按 `Ctrl+C`。如果本地 19180 被占用，把命令中第一个端口和浏览器地址同时改成 19181 等空闲端口，服务器的 9180 保持不变。

[OpenSSH 本地转发](https://man.openbsd.org/ssh.1#L) 让 SSH 客户端只在你电脑的环回地址监听 19180。数据经 SSH 加密传给服务器，再由服务器访问它自己的 127.0.0.1:9180。本机浏览器使用 HTTP，跨机器的部分经 SSH 隧道传输。不要将管理面板或 Caddy 管理接口映射到公网。若浏览器与服务就在同一 Ubuntu 主机上，可以直接访问 [本机 9180](http://127.0.0.1:9180/)。

![登录页和语言选择](docs/login.png)

## 从第一张网页到自动代理

### 1. 不买域名也能试

空站点列表点击“试用示例网站”。保留自动填入的 `hello.test`、静态文件、仅 HTTP，点击“保存配置”。打开 Ubuntu 终端执行下面一行，输出中应该出现 `SitePilot OK`。

~~~bash
curl -H "Host: hello.test" http://127.0.0.1/
~~~

如果还没有 curl，先执行 `sudo apt install curl`。`.test` 只供测试，普通浏览器不会自动解析这个域名。即使没有公开 DNS，任何能连到 80 端口并使用该 Host 的人仍可能访问页面。不要用测试页面存放私密文件。

![可同时绑定多个域名的编辑表单](docs/editor.png)

### 2. 发布自己的网页

1. 单页可以直接选一个 `.html` 或 `.htm` 文件，系统会把它作为 `index.html`。多文件站点把网站构建产物压成 ZIP，首页在 ZIP 根层，或让所有文件共用一层外部文件夹。不要包含密钥、后台源码、`.env`、`.git` 或 `__MACOSX`。
2. 面板选“上传网页”，输入一个域名或网站根网址，例如 `blog.test` 或 `https://example.org/`。不要带子路径、查询串或端口。裸域名新建时默认 HTTPS，`.test` 使用 HTTP。显式填写 `http://` 表示未加密访问。
3. 拖入文件，点“一键发布”。已有站点同名时，系统提示“更新网页”，确认后替换整套文件。所有别名同步更新。编辑时留空文件字段会保留当前内容。
4. 需要共享一套网页时，点击“高级建站”或“编辑”，用空格或逗号输入多个裸域名，如 `example.com, www.example.com`。普通 HTML 保持单页应用回退关闭。Vue、React 等前端使用客户端路由时，可以开启以应对刷新子路径。
5. 选择“验证”。静态站验证会用指定域名在服务器本机访问入口，对比首页长度和 SHA-256。它不检查每一张图片或脚本。在服务器外面再用实际域名访问一次，核对资源与证书。

![上传入口](docs/quick.png)

![静态网站的本机验证](docs/verified.png)

### 3. 自动反向代理

已有 Node.js、Python、Go 等 HTTP 应用时，让应用先在同一台服务器运行。若用容器，先将服务发布至宿主机环回地址。用下面两条命令检查端口。

~~~bash
curl -i http://127.0.0.1:3001/
sudo sitepilot apps
~~~

选择“连接应用”，输入 `api.example.com`。面板以 HTTP HEAD 请求检查允许的本机端口。只发现一个会自动选中，多个时由你选择，未发现时请先启动应用再点“重新识别”。点“配置代理”后核对实际转发地址并确认。保存前快速发布流程会复查目标。

**探测到 HTTP 响应只能说明端口有服务。** 即使根路径返回 404 或 405，应用也可能在其他路径正常运行。请确认允许对外提供服务，避免把个人管理后台或缺少鉴权的接口公开。代理验证只检查入口 `HEAD /` 的响应，还要访问真实业务路径。高级表单允许手工选择已授权的端口，不依赖自动探测。

默认可选端口是 `3000 3001 8000 8080`。修改 `/etc/sitepilot/ports` 时用空格或换行分隔，只允许 1024–65535，排除 2019 和 9180。保存后 `sudo systemctl restart sitepilot` 并刷新面板。移出允许列表不会自动撤销已存在的代理，撤销前先停用相应网站。

![选择已识别的本机服务](docs/proxy.png)

![代理入口实测](docs/proxy-check.png)

### 4. 切换到真实域名和 HTTPS

到域名服务商控制台添加前面示例的 A 记录。通常根域名用 `@`，子域用 `www` 或 `api`。只有真实可用的 IPv6 地址才配置 AAAA。按实际访问路径确认公网 IP、NAT、云安全组、防火墙和 TCP 80、443，保留 SSH 管理端口。网站域名不用指向 19180、9180 或内部应用端口。

在面板选择 HTTPS，等解析和签发生效。[Caddy 自动 HTTPS](https://caddyserver.com/docs/automatic-https) 会在条件满足时获取和续期证书。客户端可在服务器外执行以下检查，Windows PowerShell 里可使用 `curl.exe`。

~~~bash
nslookup example.com
curl -I http://example.com/
curl -i https://example.com/
~~~

检查解析地址、HTTP 跳转与 HTTPS 实际响应。若使用 CDN，查询到的 IP 可能是边缘节点。初次排查可单独验证源站。浏览器显示证书错误时不要跳过警告。面板中的“已启用”仅表示路由写入生效。
