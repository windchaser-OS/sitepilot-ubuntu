# SitePilot · Ubuntu 多域名网站管理器

**简体中文** · [English](docs/i18n/README.en.md) · [Español](docs/i18n/README.es.md) · [Français](docs/i18n/README.fr.md) · [Deutsch](docs/i18n/README.de.md) · [Português](docs/i18n/README.pt.md) · [Русский](docs/i18n/README.ru.md) · [日本語](docs/i18n/README.ja.md) · [한국어](docs/i18n/README.ko.md) · [العربية](docs/i18n/README.ar.md)

**一台 Ubuntu 服务器，一个公网 IPv4，分别托管多个网站。** 在浏览器中输入域名，上传 HTML / ZIP 或选择本机应用，SitePilot 会生成、校验并加载 Caddy 配置。管理面板只监听本机，远程用 SSH 隧道访问。也可以全程使用数字菜单。

**1.4.1 试用版** · [直接体验离线面板](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) · [下载配置估算器](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) · [安装包和离线手册](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1) · [逐步提交记录](https://github.com/windchaser-OS/sitepilot-ubuntu/commits/main/) · [Release v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/releases/tag/v1.4.1)

在 GitHub 文件页点 **Download raw file** 下载，HTML 文件下载后直接用浏览器打开。离线面板会读取你选的文件大小，服务器资源、站点和巡检结果使用示例数据。它不会上传网页或连接服务器，刷新后恢复示例。真实备份下载需要登录 Ubuntu 面板。正式程序没有 Windows 启动器。

**日常使用**　选文件时查看整站、各页大小和发布后余量。从网站列表点「更新网页」可只换首页或指定子页，保留其他文件。在「运维中心」看 CPU、内存、磁盘和上下行速率，按站点查浏览量、流量和访问日志。还可以巡检、下载两版备份、回退、启停和校验重载。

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
- **反向代理**。先按表估算入口，再加后端进程、缓存和数据库的实际峰值内存、CPU 与持久化磁盘。十个域名共用一个应用时不要把该进程计十遍。十个独立应用要分别统计。若应用合计需要 2 GiB，入口按 2 GiB 算，总计先按 4 GiB 评估。
- **软件限制**。最多 200 个网站，含停用站。每个网站 1–20 个域名。每次上传最大 32 MiB，ZIP 解压后最大 100 MiB，至多 3000 个条目。图片、视频难以压缩，大站可改用反向代理或外部对象存储。
- **实测范围**。用独立的 Ubuntu 虚拟机分别验证 200 个静态网站和 200 条通向同一应用的代理路由。逐站检查内容，第 201 个站点被拒绝。另测一个站点绑定 20 个域名。详见[测试记录与原始数据](docs/benchmarks.md)。没有测试 4000 个域名同时使用公网证书。

## 上传时自动检测大小和剩余容量

1. **打开面板**，顶部显示预计可新增的静态站数、计算样本、主要限制、可用磁盘、可用内存和 CPU 核数。已有静态站时采用各站当前版本的平均大小。没有静态站时按每站 10 MiB 举例。
2. **选择 HTML 或 ZIP**，先看蓝色预览区。文件仍在本机，浏览器会向已登录的面板读取服务器余量，按所选文件估计发布后还能新增多少个同样大小的静态站。更新已有网站不会占用新名额。展开「页面大小」看各个 HTML 文件的字节数。ZIP 预览使用压缩包目录声明的大小，发布时服务器会重新检查文件并核算实际大小。
3. **发布后**，点网站列表里的蓝色大小数字，查看当前和上一版的大小、各页 HTML 以及加上可识别本地资源后的大小。点「容量详情」比较各项资源的限制。页面可见时约每分钟刷新一次余量，切回标签页和完成操作时也会重取。可以点「刷新列表」手动更新。

![上传前在本地检测两页网站并预估还可新增的站数](docs/size-upload.png)

**举个例子**，2 MiB 的测试站中，两页 HTML 分别只有 2 KiB、1 KiB，但都引用了一张 1 MiB 的图片。打开任意一页需要考虑那张图，服务器只存一份图片。不能把两页的资源合计直接相加来算整站占用。

![每个页面的 HTML 大小与可识别的本地资源合计](docs/size-pages.png)

页面分析会检查常见的图片、脚本、样式表、字体等本地引用，在单页内去重。它不执行脚本，不请求外部地址。单个 HTML 或 CSS 最多分析 2 MiB，一次详情读取最多分析 8 MiB，并限制引用数和遍历量。达到限制时提示结果可能偏低，HTML 文件自身的大小仍按实际字节统计。外链、动态请求、缓存、响应压缩和视频播放量会影响真实网络流量。

### 还能放多少站是怎么算的

面板对每个约束分别算出还可以增加的站数，取最小值。以实际 Ubuntu 测试机为例，放入 1、10、50、99 MiB 四站后，每站平均 40 MiB，剩余磁盘约 5.86 GiB，估计还能放 **60 个同类静态站**。此时再选择一个 99 MiB 的站点，预览变为**发布后还可新增 23 个同类站**。详见[实测数据和截图](docs/benchmarks.md)。

| 约束 | 内置的低流量规划规则 |
|---|---|
| 站点名额 | 200 减去已有网站数，含停用站和代理站。同一网站的别名不重复占用名额 |
| CPU | 少于 1 核按核数乘 50 向下取整。1 核至不足 2 核按 50 站，2 核起按 200 站，再减去已有网站数 |
| 内存 | 按 1、2、4 GiB 三档分别规划 10、100、200 站，允许系统保留约 10% 内存。低于最低档时建议暂缓新增。扣除已有网站数后，再用当前可用内存校正，保留总量的 15% 且至少 256 MiB，每个新增静态站预算 4 MiB |
| 磁盘 | 可用空间中保留总容量的 15% 且至少 512 MiB，另留 64 MiB 临时空间。已存在的文件已从可用空间扣除。补足已有网站第二版可能增加的空间，加留一次最大站点更新，再按每个新站两版文件及目录估算。小文件和目录按文件系统块取整 |
| 文件节点 | 文件系统提供 inode 数时保留 5%，再考虑现有站点的第二版、一次整站更新和新站两版所需的文件及目录数 |

Ubuntu 读取网站存储目录所在文件系统的[可用块和文件节点](https://man7.org/linux/man-pages/man2/statfs.2.html)、[系统内存](https://man7.org/linux/man-pages/man5/proc_meminfo.5.html)和进程可用 CPU。对能读取的 [cgroup v2 配额](https://docs.kernel.org/admin-guide/cgroup-v2.html)也检查上级限制。关键数据不完整时显示暂不估算。旧版网站升级后自动统计，无需重新上传。

![查看各资源分别能够增加多少个网站](docs/size-server.png)

**估算为 0 时**，先看限制项，再决定清理文件、扩容或减少负载。规划数字用于提醒，不会自动停站。200 站是程序上限。流量峰值、证书开销、数据库和后端应用需要另行评估。下面的手动估算器适合购买服务器前按预期访问量做预算。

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
| 运维 | 网页巡检、单页或整站更新、两版下载、回退、启停、校验重载和容量估算 | 管理令牌。重置令牌和系统级维护使用 SSH 与 sudo |
| 监控与日志 | 每 3 秒采样，按网站合并别名，统计请求、浏览、错误、入站和出站正文流量 | 不用插统计脚本。查看带宽百分比时填写服务商提供的上下行上限 |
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

只想了解操作，下载 [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) 后打开即可。下面的安装步骤会启用 systemd 服务，已有正式站点的机器请先做备份和端口规划。

### 1. 在 Ubuntu 检查架构和端口

推荐 Ubuntu Server 24.04 LTS，使用 systemd 并有 sudo 权限。amd64 和 arm64 均有安装包。容量实测数据来自 amd64。请依次执行。

~~~bash
dpkg --print-architecture
ps -p 1 -o comm=
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
~~~

第一条显示 `amd64` 或 `arm64`，第二条应显示 `systemd`。第三条正常空闲时只有表头。已有 Nginx、Apache 或其他进程监听 80、443、9180 时，请先核实用途，避免停掉已有站点。程序使用独立 Caddy 服务，不会自动接管现有配置。

### 通过 APT 在线安装（推荐）

在 Ubuntu 终端执行。缺少 curl 时先运行 `sudo apt update && sudo apt install ca-certificates curl`。下面的命令校验软件源文件，加入仅供此源使用的公钥，再由 APT 选择架构并验证软件包。看到校验失败或签名错误时请停止。

只下载、不安装时，在下方命令中把 `sudo apt install sitepilot` 及其后的内容改成 `apt download sitepilot`。文件会保存在当前目录。

~~~bash
src=$(mktemp) &&
curl -fsSL https://raw.githubusercontent.com/windchaser-OS/sitepilot-ubuntu/apt/sitepilot.sources -o "$src" &&
echo "3b82454dbc115965ce89d70ee677311a59cba4b4ead419cd3f99f3847251b918  $src" | sha256sum -c - &&
sudo install -m 0644 "$src" /etc/apt/sources.list.d/sitepilot.sources &&
rm -f "$src" &&
sudo apt update &&
sudo apt install sitepilot &&
sitepilot doctor &&
sudo sitepilot menu
~~~

自检通过后直接跳到第 4 步，保存首次显示的令牌。软件源只需添加一次。无法从服务器访问 GitHub 时，可按第 2、3 步手动安装。

### 2. 下载并复制安装包

打开 [packages/v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1)，选择文件后点 **Download raw file**。

| 文件 | 用途 |
|---|---|
| [sitepilot_1.4.1_amd64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_amd64.deb) | Intel 或 AMD x86-64 服务器 |
| [sitepilot_1.4.1_arm64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_arm64.deb) | 64 位 ARM 服务器 |
| [SHA256SUMS](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SHA256SUMS) | 比对下载文件的 SHA-256 |
| [SitePilot-README.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-README.html) | 十种语言的离线说明与示例 |
| [SitePilot-Guide.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Guide.html) | 带目录、命令和截图的离线手册 |
| [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) | 纯浏览器模拟，不读取服务器令牌 |
| [SitePilot-Capacity.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) | 独立资源与带宽估算器 |

在**自己电脑的下载目录**打开 PowerShell 或终端，把示例里的 `USER`、`SERVER`、`22` 改为 SSH 用户、服务器地址和端口。ARM 机器将 `amd64` 换成 `arm64`。文件已在服务器时跳过复制。第一次连接请向服务器提供方核对 SSH 主机指纹。

~~~bash
scp -P 22 sitepilot_1.4.1_amd64.deb SHA256SUMS USER@SERVER:/tmp/
ssh -p 22 USER@SERVER
~~~

`scp` 的端口参数是大写 `-P`，`ssh` 使用小写 `-p`。上传成功后应看到 100%。登录后继续在 Ubuntu 终端执行。

### 3. 校验并用 APT 安装

~~~bash
cd /tmp
pkg="sitepilot_1.4.1_$(dpkg --print-architecture).deb"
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
- 选 **13** 查看远程访问命令，选 **14** 保存 CLI 界面语言，选 **15** 查看容量和各站大小。选 **16–18** 可进行单页更新、导出备份或重载。选 **0** 退出菜单。单独执行 `sudo sitepilot` 也会打开菜单。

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

![示例首页在 Ubuntu 上返回正确的内容](docs/check.png)

### 2. 发布自己的网页

1. 单页可以直接选一个 `.html` 或 `.htm` 文件，系统会把它作为 `index.html`。多文件站点把网站构建产物压成 ZIP，首页在 ZIP 根层，或让所有文件共用一层外部文件夹。不要包含密钥、后台源码、`.env`、`.git` 或 `__MACOSX`。
2. 面板选“上传网页”，输入一个域名或网站根网址，例如 `blog.test` 或 `https://example.org/`。不要带子路径、查询串或端口。裸域名新建时默认 HTTPS，`.test` 使用 HTTP。显式填写 `http://` 表示未加密访问。
3. 拖入文件，核对页面大小和剩余容量，点“一键发布”。已有站点同名时，系统提示“更新网页”。这时先确认要更新的范围。所有别名共享同一套内容。编辑时留空文件字段会保留当前内容。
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

### 5. 手机上查看

在有本地 SSH 端口转发能力的客户端建立相同的隧道，在同一台设备的浏览器使用本地 URL。电脑上的 127.0.0.1 只对那台电脑有效。小屏导航中的终端图标提供 SSH 用法，柱状图图标打开配置估算，地球图标切换语言。

![手机宽度下的站点管理](docs/mobile.png)

## 普通更新、备份和回退

不需要重建网站或改 DNS。在**网站列表**找到域名，点击「更新网页」。也可以从「运维中心」进入，或者在发布框中输入已绑定的主域名或别名。建议先备份，尤其是准备替换多个文件时。

### 先用示例练一次

打开离线手册中的「普通更新、备份和回退」，保存示例站 `garden-v1.zip` 和新版文章 `news-v2.html`。文件已嵌入手册，也可以查看[示例源文件](examples/update)。不要上传服务器安装套件 ZIP。

1. 点手册里的「打开离线面板」，输入 `garden.test`，选择 **garden-v1.zip**。展开大小预览，看到两个页面和三个文件后点「一键发布」。
2. 在网站列表找到 `garden.test`，点「更新网页」。选 **news-v2.html**，在「更新范围」选 `news/index.html`，确认更新。保留首页和共用样式。
3. 打开「运维中心」查看记录，再点「回退」。离线面板只模拟站点状态，不执行上传的网页。真实 Ubuntu 测试时，在访客端打开 `/news/` 可看到通知从周六改为周日，回退后恢复周六。`.test` 在访客端需要本地解析。

![在 Ubuntu 上只更新文章后，访客刷新能看到周日的通知](docs/garden-preview.png)

### 选择更新范围

| 想做的事 | 选什么文件 | 在面板中如何确认 |
|---|---|---|
| 只换首页 | 新的 HTML | 多文件站默认「仅替换 index.html，保留其他文件」。单文件站直接替换首页 |
| 只改一篇文章 | 新的 HTML，文件名可以不同 | 在「更新范围」选择已有的 `docs/index.html` 或其他目标。更新后检查目标网址，如 `/docs/` |
| 修改图片、样式、脚本或新增页面 | 包含完整网站的 ZIP | ZIP 替换整站，未放入 ZIP 的旧文件不会出现在新版中 |
| 将多文件网站改成单文件站 | 单个 HTML | 主动选择「替换整个网站，移除其他文件」 |
| 只改域名、协议等配置 | 不选新文件 | 点「编辑」修改配置后保存，原网页保留 |

![单独更新 docs/index.html 并保留其他文件](docs/page-update.png)

1. 核对当前网址、选择的目标页面、更新后的整站大小和所有别名。点击「更新网页」，检查弹出的说明，确认才会提交。取消不会改变旧站。
2. 成功后，面板在服务器上用该域名访问 Caddy，并比对首页或指定子页的内容与上传版本。看到「本机验证通过」后，在访客浏览器刷新实际地址，并检查图片和样式。若有 CDN，检查边缘缓存。HTTPS 还需在服务器外核对证书。
3. 如果新版有误，进入「运维中心」点「回退」，确认后再检查主域名和别名。回退交换当前和上一版的静态文件，域名与协议设置保留。每站最多保留两版，继续发布后更早的文件可能被清理。
4. 如果要恢复下载过的 ZIP，在原网站点「更新网页」，上传这份完整 ZIP，再按上面的步骤确认和验证。上传上限同样适用。**不要把整个服务器的备份当作网站 ZIP 上传**。

### 运维中心

![运维中心实测，展示两条域名的巡检结果、备份和最近操作](docs/operations.png)

- **状态检查**会显示面板 API、Caddy 管理接口连接和已保存配置的一致性。若配置与面板记录不一致，先用 SSH 检查原因。通过这些检查仍需验证对外访问。
- **全站巡检**遍历所有已启用域名和别名，最多并行检查 4 个，显示进度和失败域名，可以中途停止。静态站核对首页内容，代理站检查入口对 `HEAD /` 的响应。代理后端下线时会列出异常响应，例如 502。
- **备份当前版 / 备份上一版**下载该站所选版本的静态文件 ZIP。它不包含管理令牌、配置、证书、数据库或反向代理后端。上一版存在时才显示相应按钮。长期备份请另存到其他设备，同时做整机数据备份。
- **校验并重载配置**需要确认。它检查并重新加载已有路由，保留网站文件和运行中的服务器。用「停用」可暂停一个网站的所有域名，用「启用」恢复。停用后的站仍保留文件与名额。
- **近期操作**保留最近 50 条站点变更或重载记录，含时间、动作、主域名、结果和配置版本，面板和 CLI 共用。被拒绝的登录、预览、下载和取消操作不属于变更记录。详细系统日志、升级、令牌重置和服务重启通过 SSH 操作。

## 实时监控、访问统计和日志

登录后打开 **运维中心**。三个页签上方都能看到服务器近一分钟的曲线。打开离线版时，这里的资源、流量和日志都是本地模拟数据。「演示服务器」标识会保留在暂停后的界面上。

![Ubuntu 上实际传输 20 MiB 时的资源曲线、上下行占用率和四个网站的流量排行](docs/monitor-transfer.png)

上图记录了一次真实的隔离测试。打开 `size4.test` 的 HTML 并加载资源文件后，该站增加 1 次浏览、2 次请求和 20 MiB 出站正文。其他三个站的计数保持不变。测试时上行参考值填 100 Mbps、下行填 200 Mbps。

### 看整台服务器的负载

| 指标 | 如何读取 | 怎么用 |
|---|---|---|
| CPU | 读取两次 `/proc/stat`，按所有核心合计时间的增量计算，扣除空闲和 I/O 等待 | 显示整机 0–100%。两核机器只跑满一个核，大致为 50% |
| 内存 | `MemTotal − MemAvailable`，同时显示已用和总量 | Linux 可回收的缓存会反映在可用内存中。容量预估还考虑服务配额，读数可能不同 |
| 站点所在磁盘 | 对 `/var/lib/sitepilot/www` 所在文件系统调用 `statfs`，已用为总块数减空闲块数 | 包含该分区上的系统、网站和其他文件。容量估算另用服务账户可写的剩余空间并扣除预留 |
| 网络带宽 | 绿色实线 ↑ 发出，蓝色虚线 ↓ 接收。读取网卡累计字节，除以实际采样间隔 | 单位自动切换 B/s、KiB/s、MiB/s。包含整机 SSH 等流量。优先合计有设备关联的网卡，找不到时合计所有非回环接口 |

1. 默认每 3 秒采样，保留最多 21 个点。启动后要有两个有效读数才能算 CPU 和网速，暂时缺数据时显示 `—`。上方时间为浏览器本地时间。图表使用本地 SVG 绘制，无外部分析脚本。
2. 展开「带宽上限与占用率」。例如云服务器上行 100 Mbps、下行 200 Mbps，分别填 `100`、`200`。这些值只在当前浏览器页面会话内有效，刷新页面或退出后清空。留空可直接看速度。
3. 占用率按 `字节/秒 × 8 ÷ (上限 Mbps × 1,000,000) × 100%` 计算。上行 10 MiB/s 约等于 83.89 Mbps，在 100 Mbps 的套餐下约占 83.9%。虚拟网卡速率不一定等于购买的公网带宽，多网卡、内网流量和突发速度可使结果超过 100%。
4. 点击「暂停刷新」方便阅读，主动切换筛选仍会取数。切到后台或关闭运维中心会停止浏览器轮询，服务器仍持续记录。采样和轮询分别进行，请求结束后可能几秒才显示。连接失败时请看提示和上次更新时间。

整机读数的来源可查 [Linux proc 文件系统](https://docs.kernel.org/filesystems/proc.html)和[网络接口统计](https://docs.kernel.org/networking/statistics.html)。

### 找出哪个站访问多、占流量

进入「访问统计」，切换本小时、今天或近 7 天，按浏览、请求、错误、入站或出站流量降序查看。时段按 **UTC** 的自然整点和日期划分，近 7 天为今天及前 6 天。面板显示实际统计起点。升级前没有采集的访问无法补回。别名跟主域名共用网站标识，换网页和回退都保留该站计数。移除的站点退出统计，重新创建会产生新标识。

- **浏览**按返回 2xx 且内容类型为 HTML 或 XHTML 的 GET 计数，包含爬虫。不统计独立访客人数。单页应用内部切换、304、本地缓存和 CDN 缓存命中也可能不增加浏览数。
- **请求**计入该站已经完成的页面、图片、CSS、接口、HEAD 和失败响应。一个页面和 5 张图片都从源站成功取回时，计 1 次浏览、6 次请求。**错误**计 4xx 与 5xx。未命中站点、路由处理前的自动 HTTPS 跳转以及内置本机巡检不计入站点访问。
- **流量**使用 Caddy 读入的请求正文字节和发出的响应正文字节。请求头、响应头、TLS、重传、管理隧道、后端内部通信和其他应用流量不计入该站。用顶部网速判断服务器忙不忙，用网站出站排行定位消耗大的内容。云服务商账单以其计量规则为准。

![通过 SSH 在 Ubuntu 实测的静态站与反向代理统计](docs/monitor-traffic.png)

### 从异常访问定位问题

![运维中心按网站、状态和请求路径查看真实记录](docs/monitor-logs.png)

1. 在「网站运维」或「访问统计」中点站点旁边的「访问日志」，会自动选中该站。直接点顶部页签也可查看全部站点。
2. 选择 `4xx` 并搜索 `/missing`，可看到找不到文件的记录。确认上传包是否缺文件、链接大小写是否一致。若为 `5xx`，先定位出错的域名、时间和路径。反向代理出现 `502` 时，核对后端进程、监听端口及允许公开的路径。
3. 每行显示浏览器本地时间、HTTP 状态码、方法、原始请求路径、实际命中的域名、来源网段、耗时和双向正文大小。点「清除筛选」恢复本时段的全部站点。排查单个别名时可在搜索框填入该域名。
4. 每站在最近 **100 条**可用记录内筛选，合并后最多显示 100 条。时段统计使用独立计数，访问量可远大于可见日志数。长路径在查看时截短。若请求本身包含用户信息或令牌，请避免把秘密放入路径中。

### 记录从哪里来，保留多久

网站入口使用 [Caddy 访问日志](https://caddyserver.com/docs/caddyfile/directives/log)和 [log_append](https://caddyserver.com/docs/caddyfile/directives/log_append) 记录站点标识及请求字段，使用 [log_skip](https://caddyserver.com/docs/caddyfile/directives/log_skip) 跳过带内置校验标记的本机探测。站点无需插入 JavaScript，反向代理站也适用。访问日志省略请求头、响应头和查询参数。直接连接来源的 IPv4 保留 /24 网段，IPv6 保留 /48。前面有 CDN 时看到的可能是节点网段。

管理服务增量读取私有文件，约每 30 秒和正常停止时保存汇总及读取位置。原始日志按 8 MiB 或 24 小时轮转，最多留 3 个归档，归档另设 168 小时过期上限。高流量时会更早覆盖。重启会从仍在的日志重建最近记录并补算尚未计入的访问。停机过久、磁盘满、日志损坏或读取前已经轮转清除都可能造成缺口。出现「统计可能延迟或不完整」提示时检查磁盘与两个服务。请勿把短期统计用作完整审计或计费记录。

## 数字菜单和命令速查

在 Ubuntu 上执行 `sudo sitepilot` 或 `sudo sitepilot menu`。输入数字后按回车，带路径的上传操作读取**服务器上的文件**。想直接选自己电脑的文件，使用网页上传即可。

| 数字 | 作用 | 在 Ubuntu 直接运行 |
|---|---|---|
| 1 | 查看网站、域名和当前配置版本 | `sudo sitepilot list` |
| 2 | 新建或整站发布，已有多文件站请看第 16 项 | `sudo sitepilot publish blog.test /tmp/index.html` |
| 3 | 配置反向代理 | `sudo sitepilot proxy api.test 3001` |
| 4 | 识别允许端口上有响应的应用 | `sudo sitepilot apps` |
| 5 | 检查首页、DNS，命令行可加站内页面路径 | `sudo sitepilot verify blog.test` |
| 6 | 启用已停用的网站 | `sudo sitepilot enable blog.test` |
| 7 | 停用网站的全部域名 | `sudo sitepilot disable blog.test` |
| 8 | 交换当前版和上一版网页文件 | `sudo sitepilot rollback blog.test` |
| 9 | 移除所有域名绑定，保留磁盘文件 | `sudo sitepilot remove blog.test` |
| 10 | 服务自检 | `sitepilot doctor` |
| 11 | 查看当前令牌 | `sudo sitepilot token` |
| 12 | 生成新令牌，需确认 | `sudo sitepilot reset-token` |
| 13 | 查看电脑端 SSH 转发步骤 | `sitepilot tunnel` |
| 14 | 选择并保存 CLI 语言 | `sudo sitepilot --lang en menu` 可临时用英语启动 |
| 15 | 查看资源、各站文件大小、页面数和还能新增的站数 | `sudo sitepilot capacity` |
| 16 | 只替换站内已有 HTML，保留其他文件 | `sudo sitepilot page blog.test docs/index.html /tmp/article.html` |
| 17 | 导出两版中选定的一版，`previous` 可换成 `current` | `sudo sitepilot backup blog.test previous` |
| 18 | 确认后校验并重新加载已保存的全部路由 | `sudo sitepilot reload` |
| 19 | 服务器资源与今日各站流量 | `sudo sitepilot monitor`，可加 `hour`、`day` 或 `week` |
| 20 | 查最近访问。输入主域名或别名，留空回车查全部 | `sudo sitepilot logs blog.test`，省略域名查全部 |
| 0 | 离开菜单，不停网站 | `sitepilot --help` 查看命令帮助 |

第 19 项打印一次快照。需要持续刷新时在 Ubuntu 运行 `sudo watch -n 3 sitepilot monitor day`，用 Ctrl+C 停止。第 20 项显示近 7 天内的最近记录，最多 100 条。命令行时间使用 UTC。

**更新单页**时，第 16 项会先列出站内已有的 HTML，请按编号选择，再输入 Ubuntu 上新 HTML 的路径，核对后输入 `y`。同时列出主域名和别名时，两者一起生效。已启用站点会检查更新后的页面，稍后可用 `sudo sitepilot verify blog.test docs/index.html` 再次验证。整站发布命令 `publish` 仍会替换全站。

第 17 项在服务器当前工作目录生成带随机后缀的新 ZIP，权限为 0600。请选择自己管理的私有目录，避免放在网站目录下。程序检查文件长度、ZIP 条目完整性和非空首页后输出文件名。

**终端试跑**。在测试服务器上新建一个临时目录，写两份网页并分别发布。`mktemp` 避免覆盖原有文件。以下假定两个测试域名空闲。

~~~bash
work=$(mktemp -d)
printf '<h1>Hello from A</h1>\n' > "$work/a.html"
printf '<h1>Hello from B</h1>\n' > "$work/b.html"
sudo sitepilot publish a.test "$work/a.html"
sudo sitepilot publish b.test "$work/b.html"
curl -H 'Host: a.test' http://127.0.0.1/
curl -H 'Host: b.test' http://127.0.0.1/
~~~

两次请求都连到 127.0.0.1，预期分别出现 A 和 B。更新、代理发布、启停和回退时，核对域名后输入 `y` 执行。移除需完整输入主域名。代理命令省略端口时会先探测，多个目标会提示你选择。CLI 保留已有站点的别名与路由设置。首次添加多个别名、编辑协议和单页应用回退选项可在网页里操作。

![SSH 和终端命令提示](docs/commands.png)

### 十种语言

浏览器记住本机选择。CLI 的第 14 项将服务器默认语言保存在 `/etc/sitepilot/language`。临时覆盖优先级为 `--lang`、`SITEPILOT_LANG`、已保存偏好，默认中文。命令名、`y` 和 `RESET` 不随语言改变。阿拉伯语界面从右向左排列，命令、域名和端口保持从左向右。内置的语言包覆盖面板、验证提示及 CLI。APT、操作系统和外部软件的输出使用各自语言设置。

| 代码 | 界面语言 | 代码 | 界面语言 |
|---|---|---|---|
| zh | 简体中文 | en | English |
| es | Español | fr | Français |
| de | Deutsch | pt | Português |
| ru | Русский | ja | 日本語 |
| ko | 한국어 | ar | العربية |

~~~bash
sitepilot --lang en --help
sudo sitepilot --lang ja menu
sitepilot --lang es tunnel
~~~

## 维护、升级和排错

### 数据与权限

| 位置 | 作用 |
|---|---|
| `sitepilot.service` | 以受限的 `sitepilot` 账户运行管理进程，只监听 `127.0.0.1:9180` |
| `sitepilot-edge.service` | 独立的 Caddy 进程，按路由监听网站入口，管理接口使用 `/run/sitepilot-edge/admin.sock` |
| `/etc/sitepilot/token` | root 专用令牌文件，权限 0600，服务由 systemd 的 LoadCredential 读取副本 |
| `/etc/sitepilot/ports` | 允许发布的本机 HTTP 端口 |
| `/var/lib/sitepilot/Caddyfile` | 同时保存站点状态、版本号和生成的路由，禁止手改或只恢复其中一部分 |
| `/var/lib/sitepilot/operations.json` | 最近 50 条操作记录，权限 0600。没有记录时文件可能尚未生成 |
| `/var/lib/sitepilot/access/access.log` | Caddy 私有访问日志，文件权限 0600，目录权限 0700，位于所有网站目录之外 |
| `/var/lib/sitepilot/traffic.json` | 近 7 个 UTC 日期的计数和日志读取位置，权限 0600。没有逐条访问路径 |
| `/var/lib/sitepilot/www/` | 按网站标识和版本分目录存放的静态文件 |
| `/var/lib/sitepilot/data/` | 证书、密钥和 Caddy 运行数据，备份时按敏感数据保护 |
| `/usr/bin/sitepilot`、`/usr/lib/sitepilot/caddy` | 管理程序和随包提供的 Caddy 2.11.9 |

网页令牌保存在当前标签页的 sessionStorage，使用共享设备时请主动退出。发布内容应全部允许公开。管理令牌、私钥、备份文件不能放进网站 ZIP 或 Git。删除站点不会自动删除 DNS、证书或磁盘文件。若反复移除和重建网站，请额外检查留存文件的磁盘用量。单服务器故障会影响全部站点，重要业务应安排异机备份和恢复演练。

### 日常检查

~~~bash
sitepilot doctor
sudo sitepilot list
sudo sitepilot capacity
sudo sitepilot monitor week
sudo sitepilot logs
sudo systemctl status sitepilot sitepilot-edge --no-pager
sudo journalctl -u sitepilot -n 40 --no-pager
sudo journalctl -u sitepilot-edge -n 60 --no-pager
sudo du -sh /var/lib/sitepilot/www /var/lib/sitepilot/data
df -h /var/lib/sitepilot
df -i /var/lib/sitepilot
~~~

| 现象 | 排查顺序 |
|---|---|
| SSH 窗口无输出 | `-N` 不启动远程命令，保持终端运行，打开本地 19180。出现 bind 错误时更换本机端口 |
| 浏览器连接失败或 403 | 确认隧道还在，使用 `http://127.0.0.1:19180/`。检查 SSH 服务允许转发、服务器运行 `sitepilot doctor` |
| 登录出现 401 | 用菜单 11 核对令牌，确认无空格。怀疑泄露时菜单 12 重置，所有浏览器重新登录 |
| 网站入口未连接 | 检查 80/443 是否冲突，查看 `sitepilot-edge` 日志。排除原因后再恢复服务 |
| 访问量为 0 | 确认访客实际请求了当前服务器，在「访问统计」选择近 7 天核对「请求」。巡检不会产生访问量，API 或图片请求也不会计作浏览 |
| 日志为空或延迟 | 清除筛选，等待两次刷新，确认入口正在运行并可写入 `/var/lib/sitepilot/access`，再检查磁盘、系统时间和两项服务的日志 |
| 网速显示横线 | 至少需要两次有效采样。查看 `ip -s link` 是否有活动的非回环网卡。上行和下行百分比需要分别填写上限 |
| 域名解析错误 | 对照域名服务商的 A/AAAA、TTL、本地缓存、CDN 设置与外网查询结果 |
| 首页 404 或静态资源缺失 | 检查实际请求域名、ZIP 结构、大小写和前端构建路径。用 `curl -H` 只适合本机 HTTP 测试 |
| 证书未就绪 | 确认公网 IP、端口转发、系统时间和 ACME 日志。不要不断重复申请 |
| 代理 502 或未发现应用 | 先在服务器访问 `127.0.0.1:应用端口`，检查监听地址和允许列表，再确认后端真实路径 |
| 上传失败 | 检查压缩前后大小、文件数、首页、隐藏路径、符号链接与磁盘空间。不能把整个源代码目录当成网页 |
| 页面更新了但看到旧版 | 核对更新范围、实际访问路径和域名。检查面板本机验证，再看浏览器、服务工作线程或 CDN 缓存 |
| 不显示容量或显示 0 | 前者先刷新，检查站点目录、系统资源可读性及配置是否变化。后者打开「容量详情」，检查限制项，核对 `df -h` 和 `df -i` |
| 备份下载失败 | 检查所选版本是否仍保留、网站目录能否读取、临时空间及目标设备空间是否足够。一次导出一个版本 |
| 数据已更新 | 另一窗口或 CLI 已提交修改，刷新后重新确认，避免覆盖他人的变更 |

如果服务被停用且已排除端口冲突，可执行 `sudo systemctl enable --now sitepilot-edge sitepilot` 后再次运行 `sitepilot doctor`。

### 备份、恢复和升级

先暂停发布操作。在 Ubuntu 上创建仅 root 可访问的归档，确认校验和并将备份加密后另存到其他设备。归档内含令牌、密钥和访问路径。在线备份期间可能仍有新的请求写入，如要完全一致，请在维护窗口停止两个服务再做快照，完成后恢复服务并检查。

~~~bash
sudo sh -c 'umask 077 && tar -C / -czf /root/sitepilot-$(date +%F-%H%M%S).tar.gz etc/sitepilot var/lib/sitepilot'
sudo ls -lh /root/sitepilot-*.tar.gz
~~~

- **升级 · APT**　已添加此源时，备份后执行 `sudo apt update && sudo apt install --only-upgrade sitepilot`。仅安装本地 deb 的机器需要先添加此源，或继续手动下载更新。
- **升级 · .deb**　备份后，按前文校验新版本 deb，执行 `sudo apt install ./sitepilot_1.4.1_amd64.deb`（依架构调整）。升级会重启相关服务，建议安排维护窗口。随后用 `sitepilot doctor`、`sudo sitepilot list`、`sudo sitepilot verify 域名` 和外网访问核对结果。
- **从 1.3.0 升级到 1.4.0**。安装时仅为与旧版自动生成结果完全匹配的路由文件添加日志配置，保留原网站、别名、版本、令牌和网页。手工改过的配置不会自动覆盖。升级后刷新浏览器，在「运维中心」确认配置一致，再用正常访客地址试访问，等待几秒查看日志。
- **恢复**。优先在隔离的空白 Ubuntu 实例中安装兼容版本，停止面板与入口，列出备份目录确认内容，再将可信归档中的 `etc/sitepilot` 与 `var/lib/sitepilot` 一起恢复。核对令牌属主 root、权限 0600，站点目录由 sitepilot 账户拥有。按入口、面板顺序启动服务，逐站验证并重置旧令牌。恢复覆盖前应保留当前数据。
- **卸载**。`sudo apt remove sitepilot` 会停掉托管站点并保留数据与令牌。`sudo apt purge sitepilot` 另移除令牌、CLI 语言与端口配置，仍保留 `/var/lib/sitepilot` 下的网站和证书。重装会读回保留的路由，请先核对哪些网站应该恢复。

## 开发与复测

主分支保留源码和操作图，`packages/v1.4.1` 只放可分发文件。Go 管理服务使用标准库和 [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html) v0.65.0 解析本地 HTML 引用。网页、样式和语言资源嵌入可执行文件。构建需要 Go 1.26 及以上、Python 3 与网络，构建脚本按架构核对 Caddy 归档的 SHA-256。当前构建使用 Go 1.27.5。安装包内包含第三方组件的许可文件。

~~~bash
go test -count=1 ./...
go vet ./...
python3 build.py
python3 -m pip install Markdown markdown-it-py beautifulsoup4
python3 guide.py
~~~

在有 Python 虚拟环境的开发机中执行 Python 依赖安装。`build.py` 生成两种架构的 deb，`guide.py` 生成指南、交互式演示、估算器与校验清单。浏览器测试需在 PATH 中提供 `python`。可通过 `CHROME_PATH` 指定已安装的 Chrome。

~~~bash
python tests/readme.py
python -m pip install playwright
python -m playwright install chromium
SITEPILOT_BROWSER=1 go test -count=1 -run TestBrowser -timeout 2m
python tests/offline.py
python tests/sample.py
python tests/distribution.py
~~~

**可选的离线多语版。** 在源码根目录运行 `python3 -m pip install markdown-it-py beautifulsoup4`，然后运行 `python3 docs/reader/build.py`。用浏览器打开 `dist/SitePilot-README.html` 即可离线切换十种语言、阅读两套说明和查看截图。下载软件包和访问外部链接需要网络。准备好浏览器测试环境后，用 `python tests/readme_browser.py` 复测。

| 代码 | 负责范围 |
|---|---|
| [main.go](main.go)、[manager.go](manager.go)、[sites.go](sites.go) | 本机 API、并发控制、站点状态和配置生成 |
| [publish.go](publish.go)、[applications.go](applications.go)、[verify.go](verify.go) | 文件检查、应用识别、域名与首页验证 |
| [storage.go](storage.go)、[resources.go](resources.go)、[capacity.go](capacity.go)、[host_linux.go](host_linux.go) | 版本字节数、本地资源分析、容量计算及 Linux 资源和配额读取 |
| [page_update.go](page_update.go)、[operations.go](operations.go) | 仅替换指定页面、操作记录、配置比对与静态网站备份 |
| [monitor.go](monitor.go)、[monitor_api.go](monitor_api.go)、[web/monitor.js](web/monitor.js) | 服务器采样、鉴权查询、曲线和日志筛选 |
| [access_config.go](access_config.go)、[traffic.go](traffic.go)、[ledger.go](ledger.go)、[cli_monitor.go](cli_monitor.go) | Caddy 日志生成、按站统计、重启和轮转处理、终端访问 |
| [cli.go](cli.go)、[cli_operations.go](cli_operations.go)、[credentials.go](credentials.go)、[cli_language.go](cli_language.go) | 命令、运维、数字菜单、令牌轮换和语言选择 |
| [web](web)、[locales](locales) | 浏览器界面、估算器和十种语言 |
| [packaging](packaging)、[build.py](build.py) · [APT · 中文](docs/apt.md) | systemd 单元、安装脚本、双架构构建 |
| [测试目录](tests)、[实测方法](docs/benchmarks.md) | Ubuntu 安装升级、浏览器、CLI、路由及容量试验 |

**测试隔离**。`tests/ubuntu.py` 会操作站点和重启服务，`tests/cli_ubuntu.py` 和 `tests/rotate_live.py` 会更改令牌，`tests/upgrade.py` 会执行升级，`tests/capacity.py` 会创建大量网站。`tests/monitor_guest.py`、`tests/rotation_guest.py` 会产生受控流量并重启管理服务。`tests/tunnel.py` 可启动真实发布和巡检测试。只在一次性空白测试机使用 `SITEPILOT_DISPOSABLE=yes` 执行。不要在生产服务器上运行。

[手工配置对照](examples/README.md)只用于理解 Caddy 原理。已安装 SitePilot 的服务器不要再启动第二个监听相同端口的 Caddy。
