# 서버 한 대에서 여러 도메인 호스팅

[简体中文](../README.md) · [English](README.en.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · **한국어** · [العربية](README.ar.md)

← [SitePilot README로 돌아가기](../../docs/i18n/README.ko.md) · [Caddyfile](../Caddyfile) · [sites/](../sites/)

> 새 서버에서 Caddy를 직접 설정하는 예시입니다. SitePilot이 설치되어 있으면 패널이나 CLI로 사이트를 추가해 두 Caddy 서비스가 80/443 포트를 두고 충돌하지 않도록 하세요.

직접 관리하는 여러 사이트를 위한 예시입니다. Ubuntu 또는 Debian, systemd, 고정 공인 IPv4를 사용하며 Caddy가 외부 요청을 직접 받는 환경을 가정합니다. aaPanel, 1Panel, Nginx, Apache 등이 이미 80/443을 사용 중이면 기존 진입점에 도메인별 사이트를 추가하세요. 아래 설치 과정은 새 서버용입니다.

## 1. 도메인 계획과 DNS 설정

| 도메인 | DNS 영역 및 호스트 | 처리 방식 |
|---|---|---|
| example.com | example.com · `@` | 메인 사이트의 정적 디렉터리에서 제공 |
| www.example.com | example.com · `www` | 경로와 쿼리를 유지하고 메인 사이트로 308 영구 리디렉션 |
| example.org | example.org · `@` | 독립된 두 번째 사이트 제공 |
| api.example.com | example.com · `api` | 로컬 포트 3001로 전달 |

DNS 관리 화면에서 각 이름의 A 레코드를 만들고 같은 실제 공인 IPv4를 입력합니다. 루트 도메인의 호스트를 빈칸으로 나타내는 곳도 있습니다. AAAA는 IPv6로 접속할 수 있을 때만 추가합니다. 이전 전에는 기존 값과 TTL을 기록하고 새 사이트가 준비된 뒤 전환하세요. 처음 시험할 때는 DNS로 서버를 직접 가리키는 구성이 좋습니다.

클라우드 보안 그룹과 호스트 방화벽에서 공개 TCP 80과 443을 허용합니다. SSH 관리 경로를 유지하고 접속 출처를 제한하세요. 백엔드는 `127.0.0.1:3001` 에서 연결을 받도록 하고 데이터베이스와 관리 인터페이스는 공개하지 마세요. Docker 컨테이너 안에서 앱이 `0.0.0.0:8080` 을 사용하면 호스트에서 `127.0.0.1:3001:8080` 으로 매핑할 수 있습니다.

## 2. 파일 준비

[Caddy 공식 설치 안내](https://caddyserver.com/docs/install#debian-ubuntu-raspbian)에 따라 systemd 서비스가 포함된 Caddy 2를 설치합니다. 서버에 예제를 풀거나 저장소의 `examples` 디렉터리로 이동합니다. `Caddyfile` 과 `sites` 가 있는 곳에서 명령을 실행합니다. 먼저 포트 사용 상태를 확인하세요.

~~~bash
sudo ss -lntp | grep -E ':(80|443|3001)\b'
~~~

`sites` 안의 예시 도메인, 리디렉션 대상, 디렉터리를 자신의 값으로 바꾸세요. 파일 이름도 바꿀 수 있습니다. 백엔드가 없으면 API 설정을 빼고 www를 사용하지 않으면 해당 블록을 지웁니다. 주소 표시줄을 유지하며 같은 내용을 제공하려면 한 블록 앞에 도메인을 쉼표와 공백으로 구분해 나열하고 중복 정의를 제거합니다. 잘못된 목적지가 오래 캐시되지 않도록 먼저 302로 시험한 뒤 308로 전환하세요.

명령의 도메인도 바꾸세요. 각 `public` 디렉터리에는 `dist` 안의 파일 등 공개할 빌드 결과만 올리고 바로 아래에 `index.html` 을 둡니다. `.env`, 소스 저장소, 백업, 외부를 가리키는 심볼릭 링크를 빼세요. Caddy 계정에는 디렉터리 통과 권한과 파일 읽기 권한만 있으면 됩니다.

~~~bash
sudo mkdir -p /srv/www/{example.com,example.org}/public
# 업로드 후 검사
sudo -u caddy test -r /srv/www/example.com/public/index.html && echo 'Site A OK'
sudo -u caddy test -r /srv/www/example.org/public/index.html && echo 'Site B OK'
~~~

Vue나 React에서 클라이언트 라우팅을 쓰면 해당 블록의 `file_server` 앞에 `try_files {path} /index.html` 을 추가하세요. 일반 정적 사이트는 기본 404 동작을 유지합니다. API 하위 도메인과 메인 사이트는 출처가 다릅니다. 브라우저에서 호출한다면 필요에 따라 백엔드에서 메인 사이트의 정확한 출처를 허용하세요.

## 3. 첫 설정 적용

주 설정은 상대 경로로 `sites/*.caddy` 를 불러옵니다. 아래 명령은 새로 설치할 때만 사용합니다. 기본 설정을 백업하고 검증을 통과한 뒤에만 다시 불러옵니다. Caddy에 기존 사이트가 있으면 원래 블록을 유지하며 `import` 줄을 합치고 도메인 중복을 검사하세요.

~~~bash
sudo cp -a /etc/caddy/Caddyfile /etc/caddy/Caddyfile.before-$(date +%Y%m%d-%H%M%S)
sudo install -d -m 755 /etc/caddy/sites
sudo install -m 644 sites/*.caddy /etc/caddy/sites/
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo -u caddy caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
sudo journalctl -u caddy -n 60 --no-pager
~~~

Caddy는 요건에 맞는 도메인의 인증서를 발급·갱신하고 HTTP를 HTTPS로 리디렉션합니다. 발급에는 올바른 DNS, 네트워크 연결과 쓰기 가능한 영구 저장 공간이 필요합니다. 검증 성공은 설정을 불러올 수 있다는 뜻입니다. 실패 시 백업을 복원하거나 파일을 고친 뒤 다시 불러오세요. 잘못된 설정으로 재시작하지 마세요.

## 4. 외부에서 확인

~~~bash
curl -I http://example.com
curl -I 'https://www.example.com/a?q=9'
curl -fsS https://example.com/
curl -fsS https://example.org/
curl -i https://api.example.com/health
~~~

HTTP에서 HTTPS로 리디렉션되는지, www 목적지가 `https://example.com/a?q=9` 인지, 두 첫 페이지와 API 응답이 맞는지 확인하세요. `/health` 는 실제 경로로 바꿉니다. 502는 서버에서 먼저 `curl -i http://127.0.0.1:3001/health` 를 실행하세요. 403은 디렉터리 권한, 인증서 문제는 A, AAAA, 포트와 서비스 로그를 확인하세요.

## 5. 일상 관리

- 새 사이트의 DNS와 디렉터리 또는 독립 앱 포트를 추가하고 `.caddy` 파일을 만드세요. 변경 전 원본을 `sites` 외부에 백업하고 3절대로 검증과 다시 불러오기를 실시한 뒤 기존 사이트와 새 사이트를 모두 검사하세요. 웹 파일만 바꾸면 설정을 다시 불러올 필요가 없습니다.
- 롤백할 때 원래 설정을 복원하거나 추가 파일을 옮긴 다음 검증 후 다시 불러옵니다. 이전 웹 버전은 따로 보관하세요. 종료할 때는 먼저 DNS를 삭제하고 이전 캐시가 만료된 뒤 사이트를 내립니다.
- `sudo journalctl -u caddy -f` 로 로그를 보고 요청 host로 사이트를 구별합니다. URL에 비밀 정보를 넣지 마세요. 도메인마다 HTTPS, 상태 코드, 페이지 핵심 단어를 감시하고 디스크와 메모리도 확인하세요.
- 동적 사이트마다 시스템 사용자나 컨테이너, 데이터베이스 계정, 자원 한도를 따로 지정합니다. 정적 디렉터리를 나누면 관리하기 쉽지만 공유 프로세스는 여러 사이트를 읽을 수 있습니다. 서로 신뢰하지 않는 고객은 가상 머신을 분리하세요.
- `/etc/caddy`, 사이트 파일, 업로드, 일관된 데이터베이스 내보내기 결과, Caddy 데이터 디렉터리를 매일 암호화해 외부 장치에 백업합니다. 공식 systemd 기본 경로 `/var/lib/caddy/.local/share/caddy` 에는 개인 키가 들어 있습니다. 복원을 정기적으로 연습하세요. 서버 장애는 모든 사이트에 영향을 줍니다.

참고 [자동 HTTPS](https://caddyserver.com/docs/automatic-https) · [서비스 관리](https://caddyserver.com/docs/running) · [설정 불러오기](https://caddyserver.com/docs/caddyfile/directives/import) · [정적 파일](https://caddyserver.com/docs/caddyfile/directives/file_server) · [리버스 프록시](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)
