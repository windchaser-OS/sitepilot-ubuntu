# 1 台のサーバーで複数のドメインを運用する

[简体中文](../README.md) · [English](README.en.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · **日本語** · [한국어](README.ko.md) · [العربية](README.ar.md)

← [SitePilot の README に戻る](../../docs/i18n/README.ja.md) · [Caddyfile](../Caddyfile) · [sites/](../sites/)

> 新しいサーバーで Caddy を手動設定する例です。SitePilot を導入済みの場合は、2 つの Caddy が 80/443 を取り合わないよう管理画面や CLI からサイトを追加してください。

自分で管理する複数のサイト向けの例です。Ubuntu または Debian、systemd、固定の公開 IPv4 を使い、Caddy がインターネットからのリクエストを直接受ける想定です。aaPanel、1Panel、Nginx、Apache などが 80/443 を使っている場合は、既存の入口にドメインごとのサイトを追加してください。以下の導入手順は新しいサーバー向けです。

## 1. ドメインと DNS の計画

| ドメイン | DNS ゾーンとホスト | 処理 |
|---|---|---|
| example.com | example.com · `@` | メインサイトの静的ディレクトリから配信 |
| www.example.com | example.com · `www` | パスとクエリを維持してメインサイトに 308 で恒久転送 |
| example.org | example.org · `@` | 独立した 2 つ目のサイトを配信 |
| api.example.com | example.com · `api` | ローカルポート 3001 に転送 |

各 DNS 管理画面で上の名前に A レコードを追加し、すべてに同じ実際の公開 IPv4 を指定します。ゾーンの頂点を空欄で表す場合もあります。AAAA は接続できる IPv6 に限ります。移行前に以前の値と TTL を記録し、新サイトの準備後に切り替えます。初回テストは DNS で直接サーバーを指す構成がおすすめです。

クラウドのセキュリティグループとサーバーのファイアウォールで外部からの TCP 80、443 を許可します。SSH での管理経路を確保し、接続元を制限します。バックエンドは `127.0.0.1:3001` で待ち受けます。データベースと管理画面は公開しません。Docker 内でアプリが `0.0.0.0:8080` を使う場合、ホスト側では `127.0.0.1:3001:8080` とマッピングできます。

## 2. ファイルを準備する

[Caddy の公式インストールガイド](https://caddyserver.com/docs/install#debian-ubuntu-raspbian)に従い systemd サービス付きの Caddy 2 を導入します。サーバー上でサンプルを展開するか、リポジトリの `examples` に移動します。`Caddyfile` と `sites` のあるディレクトリでコマンドを実行します。まずポートの使用状況を確認します。

~~~bash
sudo ss -lntp | grep -E ':(80|443|3001)\b'
~~~

`sites` 内のドメイン、転送先、ディレクトリを自分の値に置き換えます。ファイル名も変更できます。バックエンドがなければ API の設定を外し、www を使わなければ該当ブロックを削除します。アドレスバーの名前を変えずに同じ内容を出す場合は、1 つのブロックの先頭にドメインをカンマと空白で区切って並べ、重複定義を削除します。転送はまず 302 で試し、正しいことを確認後に 308 にすると誤った転送先が長期間キャッシュされるのを防げます。

コマンド内のドメインも置き換えます。各 `public` には `dist` の中身など公開用のビルド結果だけを置き、直下に `index.html` を配置します。`.env`、ソースリポジトリ、バックアップ、外部を指すシンボリックリンクは除外します。Caddy ユーザーに必要なのはディレクトリをたどる権限とファイルの読み取り権限です。

~~~bash
sudo mkdir -p /srv/www/{example.com,example.org}/public
# アップロード後の確認
sudo -u caddy test -r /srv/www/example.com/public/index.html && echo 'Site A OK'
sudo -u caddy test -r /srv/www/example.org/public/index.html && echo 'Site B OK'
~~~

Vue や React でクライアント側ルーティングを使う場合は対象ブロックの `file_server` の前に `try_files {path} /index.html` を追加します。通常の静的サイトは既定の 404 を維持します。API サブドメインとメインサイトはオリジンが異なるため、ブラウザーから呼び出す場合は必要に応じてバックエンドでメインサイトのオリジンを個別に許可します。

## 3. 初回読み込み

メイン設定は相対パスで `sites/*.caddy` を読み込みます。以下のコマンドは新規導入時専用です。既定設定を保存し、検証成功後だけ再読み込みします。既に Caddy が動作中なら元のサイトを維持して `import` 行を統合し、ドメインの重複を確認します。

~~~bash
sudo cp -a /etc/caddy/Caddyfile /etc/caddy/Caddyfile.before-$(date +%Y%m%d-%H%M%S)
sudo install -d -m 755 /etc/caddy/sites
sudo install -m 644 sites/*.caddy /etc/caddy/sites/
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo -u caddy caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
sudo journalctl -u caddy -n 60 --no-pager
~~~

Caddy は対象ドメインの証明書を取得・更新し、HTTP を HTTPS にリダイレクトします。発行には正しい DNS、外部からの到達性、書き込み可能な永続ストレージが必要です。検証の成功が示すのは設定を読み込めることだけです。失敗時はバックアップに戻すかファイルを修正してから再読み込みします。無効な設定で再起動しないでください。

## 4. 外部から確認する

~~~bash
curl -I http://example.com
curl -I 'https://www.example.com/a?q=9'
curl -fsS https://example.com/
curl -fsS https://example.org/
curl -i https://api.example.com/health
~~~

HTTPS への転送、www の転送先 `https://example.com/a?q=9`、両サイトのトップページの内容、API 応答を確認します。`/health` は実在するエンドポイントに変更します。502 ならサーバー上でまず `curl -i http://127.0.0.1:3001/health` を実行します。403 ならディレクトリ権限、証明書の問題なら A、AAAA、ポート、サービスログを確認します。

## 5. 日常の運用

- サイト追加時は DNS、ディレクトリまたは専用のアプリポート、`.caddy` ファイルを追加します。変更前に元のファイルを `sites` の外に保存し、第 3 節の検証と再読み込み後に新旧サイトを再確認します。Web ファイルだけの更新なら再読み込みは不要です。
- 戻すときは元の設定を復元するか追加したファイルを外し、検証後に再読み込みします。Web コンテンツの前の版は別に保管します。廃止時は先に DNS を削除し、キャッシュが失効してからサイトを外します。
- `sudo journalctl -u caddy -f` でログを読み、リクエストのホスト名でサイトを見分けます。URL に秘密情報を含めないでください。ドメイン別に HTTPS、ステータス、ページのキーワードを監視し、ディスクとメモリも確認します。
- 動的サイトごとに OS ユーザーまたはコンテナー、データベースアカウント、利用上限を分けます。静的ディレクトリの分離は管理に役立ちますが、共通プロセスは複数のサイトを読めます。互いに信頼しない顧客には別々の仮想マシンを使います。
- `/etc/caddy`、サイトファイル、アップロード、整合性のあるデータベースのエクスポート、Caddy のデータディレクトリを毎日暗号化して別の機器に保存します。公式 systemd サービスの既定パス `/var/lib/caddy/.local/share/caddy` には秘密鍵が含まれます。定期的に復元を練習してください。サーバー障害は全サイトに影響します。

参考 [自動 HTTPS](https://caddyserver.com/docs/automatic-https) · [サービス管理](https://caddyserver.com/docs/running) · [設定の読み込み](https://caddyserver.com/docs/caddyfile/directives/import) · [静的ファイル](https://caddyserver.com/docs/caddyfile/directives/file_server) · [リバースプロキシ](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)
