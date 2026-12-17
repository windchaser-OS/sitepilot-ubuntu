# 一台服务器托管多个域名

**简体中文** · [English](i18n/README.en.md) · [Español](i18n/README.es.md) · [Français](i18n/README.fr.md) · [Deutsch](i18n/README.de.md) · [Português](i18n/README.pt.md) · [Русский](i18n/README.ru.md) · [日本語](i18n/README.ja.md) · [한국어](i18n/README.ko.md) · [العربية](i18n/README.ar.md)

← [返回 SitePilot 主说明](../README.md) · [Caddyfile](Caddyfile) · [sites/](sites/)

> 本例在新服务器上手动配置 Caddy。已安装 SitePilot 时请通过管理面板或 CLI 添加网站，避免另一套 Caddy 争用 80/443。

适用于自己维护的多个站点。假设使用 Ubuntu / Debian、systemd、固定公网 IPv4，Caddy 直接接收公网请求。若已有宝塔、1Panel、Nginx 或 Apache 占用 80/443，优先在现有入口按域名添加站点，避免两个程序争用端口。以下安装流程针对新服务器。

## 1. 规划和解析

|域名|DNS 所在区域和主机记录|处理方式|
|---|---|---|
|example.com|example.com 下的 @|官网静态目录|
|www.example.com|example.com 下的 www|308 永久跳转至官网，保留路径和参数|
|example.org|example.org 下的 @|第二个独立网站|
|api.example.com|example.com 下的 api|转发到本机 3001 端口|

在各域名的 DNS 控制台给上述记录添加 A 记录，值都填同一个真实公网 IPv4。部分控制台用空白表示根域名。只给已可达的 IPv6 地址添加 AAAA。迁移旧站前先记录旧解析和 TTL，确认新站已备好后再切换。初次调试建议使用直接解析。

云安全组和系统防火墙允许公网 TCP 80、443。保留自己的 SSH 管理通道并限制来源。后端监听 127.0.0.1:3001，数据库和管理接口不对公网开放。若后端用 Docker，宿主机可用端口映射 127.0.0.1:3001:8080，假设容器内应用监听 0.0.0.0:8080。

## 2. 准备文件

按 [Caddy 官方安装指南](https://caddyserver.com/docs/install#debian-ubuntu-raspbian) 安装带 systemd 服务的 Caddy 2。在服务器上解压本例，或进入源码仓库的 `examples` 目录。在同时包含 `Caddyfile` 和 `sites` 的目录执行命令。先检查端口占用。

~~~bash
sudo ss -lntp | grep -E ':(80|443|3001)\b'
~~~

把 sites 文件中的示例域名、跳转目标和目录都换成自己的值，文件名也可同步修改。没有后端就移走 api 配置，没有 www 就删去对应块。若多个域名需要保持地址栏不变并展示同一内容，用逗号加空格把域名并列写在一个站点块开头，删除重复定义。需要跳转时可先用 302 测试，再改成 308，避免浏览器长期缓存错误目标。

以下命令中的示例域名也要一起替换。每个 public 目录只上传可公开的构建产物，例如 dist 里面的内容，确保 index.html 直接位于 public 下。不要上传 .env、源码仓库、备份或指向目录外的软链接。Caddy 用户只需有目录遍历和文件读取权限。

~~~bash
sudo mkdir -p /srv/www/{example.com,example.org}/public
# 上传后检查
sudo -u caddy test -r /srv/www/example.com/public/index.html && echo 'Site A OK'
sudo -u caddy test -r /srv/www/example.org/public/index.html && echo 'Site B OK'
~~~

如果使用 Vue 或 React 的前端路由，在对应站点的 file_server 前加入一行 `try_files {path} /index.html`。普通静态网站保留默认的 404 行为。API 子域名与官网跨源，前端需要调用时在后端按需允许具体的官网来源。

## 3. 首次加载

主配置通过相对路径导入 sites/*.caddy。以下命令仅用于全新安装，先保存默认配置，检查通过才加载。已有 Caddy 的服务器应合并 import 行并保留原站点，检查是否存在重复域名。

~~~bash
sudo cp -a /etc/caddy/Caddyfile /etc/caddy/Caddyfile.before-$(date +%Y%m%d-%H%M%S)
sudo install -d -m 755 /etc/caddy/sites
sudo install -m 644 sites/*.caddy /etc/caddy/sites/
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo -u caddy caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
sudo journalctl -u caddy -n 60 --no-pager
~~~

Caddy 会为符合条件的域名申请和续期证书，并将 HTTP 跳转到 HTTPS。签发依赖正确的域名解析、网络可达和可写的持久化存储。配置校验通过只说明配置可以加载。若校验失败，恢复备份或修正文件后再重载，避免带着错误配置重启。

## 4. 从外网验收

~~~bash
curl -I http://example.com
curl -I 'https://www.example.com/a?q=9'
curl -fsS https://example.com/
curl -fsS https://example.org/
curl -i https://api.example.com/health
~~~

依次检查 HTTP 跳 HTTPS、www 跳转目标为 https://example.com/a?q=9、两站首页内容各自正确、API 返回预期结果。将 /health 改为实际存在的接口。若发生 502，先在服务器执行 curl -i http://127.0.0.1:3001/health 检查后端。若发生 403，检查目录权限。证书失败时检查 A、AAAA、端口及服务日志。

## 5. 日常管理

- 新增站点时新增 DNS 记录、目录或独立后端端口，再添加一个 .caddy 文件。每次变更前备份原文件到 sites 之外，执行第 3 节的校验和重载命令，再复测新旧站点。只更新网页文件无需重载。
- 回滚时恢复原配置或移走新增文件，再校验并重载。网页发布单独保留上一版。下线时先移除 DNS 并等待旧解析缓存过期，再撤站。
- 用 sudo journalctl -u caddy -f 查看访问日志，按请求中的 host 区分站点。不要把密钥放进 URL。为每个域名分别监测 HTTPS、状态码及页面关键字，监测磁盘和内存。
- 每个动态站点使用独立系统用户或容器、数据库账号和资源限额。静态目录分开便于管理，共用进程仍可读取多个站点。互不信任的客户建议分虚拟机部署。
- 每日异机加密备份 /etc/caddy、网站文件、上传内容、数据库一致性导出及 Caddy 服务数据目录（官方 systemd 默认位于 /var/lib/caddy/.local/share/caddy，含私钥），定期演练恢复。单机故障会影响全部站点。

参考 [自动 HTTPS](https://caddyserver.com/docs/automatic-https) · [服务管理](https://caddyserver.com/docs/running) · [导入配置](https://caddyserver.com/docs/caddyfile/directives/import) · [静态文件](https://caddyserver.com/docs/caddyfile/directives/file_server) · [反向代理](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)
