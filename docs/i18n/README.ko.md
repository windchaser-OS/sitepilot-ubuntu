# SitePilot · Ubuntu에서 여러 도메인 관리하기

[简体中文](../../README.md) · [English](README.en.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · **한국어** · [العربية](README.ar.md)

**공인 IPv4 주소 하나로 Ubuntu 서버 한 대에서 여러 웹사이트를 운영하세요.** 브라우저에서 도메인을 입력하고 HTML 파일이나 ZIP을 올리거나 로컬 앱을 선택합니다. SitePilot이 Caddy 설정을 만들고 검사한 다음 적용합니다. 관리 패널은 루프백 주소에서만 연결을 받습니다. 원격에서는 SSH 터널로 접속하거나 터미널의 번호 메뉴로 사이트를 관리할 수 있습니다.

**1.4.1 · 미리 보기 버전** · [오프라인 패널 체험](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) · [서버 사양 계산기 다운로드](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) · [패키지 및 오프라인 안내서](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1) · [커밋 기록](https://github.com/windchaser-OS/sitepilot-ubuntu/commits/main/) · [Release v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/releases/tag/v1.4.1)

GitHub 파일 페이지에서 **Download raw file** 을 눌러 받은 HTML을 브라우저로 여세요. 오프라인 패널은 선택한 파일 크기를 읽고 서버 자원, 사이트, 검사 과정을 시뮬레이션합니다. 파일은 기기에 남습니다. 새로고침하면 데모가 초기화됩니다. 실제 백업은 Ubuntu 패널에 로그인해 받으세요. Windows용 실행기는 필요 없습니다. 화면 캡처와 동봉된 안내서는 중국어입니다. 패널과 CLI 언어는 변경할 수 있습니다.

**일상적인 관리.** 게시하기 전에 사이트와 각 페이지의 크기, 남은 용량을 확인합니다. **사이트 수정** 에서 나머지 파일을 유지한 채 첫 페이지나 다른 페이지 하나를 교체할 수 있습니다. **운영 관리** 에서는 CPU, 메모리, 디스크, 네트워크 속도, 조회 수, 트래픽, 접속 로그를 볼 수 있습니다. 검사, 두 버전의 다운로드, 롤백, 사이트 활성화와 비활성화, 경로 검사와 다시 불러오기도 지원합니다.

## 서버 사양은 어느 정도 필요할까요?

**독립된 사이트 수를 먼저 세고 페이지 크기와 트래픽을 추정하세요.** `example.com` 과 `www.example.com` 이 같은 파일을 제공하면 저장 공간은 한 번만 계산하고 트래픽은 두 이름의 값을 합산합니다. `/about` 경로와 `/posts/1` 은 사이트 내부 경로입니다.

아래는 방문이 적은 정적 사이트의 **초기 권장 사양** 입니다. 사이트마다 하루 100회 조회, 한 달 30일을 가정하고 각 행의 사이트 수 상한으로 계산했습니다. 최대 부하는 전체 사이트에서 초당 불러오는 페이지 수의 합입니다. 디스크와 대역폭에는 각각 30%의 여유를 포함했습니다.

| 사이트 수 | CPU / 메모리 | 사이트당 버전 하나의 압축 해제 크기 | 페이지당 전송량 | 전체 최대 부하 | 디스크 예산 | 30일간 송신량 | 권장 업로드 대역폭 |
|---|---|---|---|---|---|---|---|
| 1–10 | 1 vCPU / 1 GiB | 10 MiB | 0.5 MiB | 1 페이지/초 | 27 GiB | 14.65 GiB | ≥ 5.45 Mbps |
| 11–50 | 1 vCPU / 2 GiB | 20 MiB | 1 MiB | 2 페이지/초 | 29 GiB | 146.48 GiB | ≥ 21.81 Mbps |
| 51–100 | 2 vCPU / 2 GiB | 50 MiB | 2 MiB | 3 페이지/초 | 39 GiB | 585.94 GiB | ≥ 65.43 Mbps |
| 101–200 | 2 vCPU / 4 GiB | 100 MiB | 5 MiB | 4 페이지/초 | 77 GiB | 2929.69 GiB | ≥ 218.10 Mbps |

- **소규모 설치.** 최소 Ubuntu 클라우드 이미지에서 가벼운 사이트 몇 개는 1 GiB로도 동작할 수 있습니다. 새로 설치하거나 업데이트와 백그라운드 작업에 여유를 두려면 2 GiB 이상으로 시작하고 [Ubuntu 요구 사양](https://ubuntu.com/server/docs/reference/installation/system-requirements/)을 확인하세요. CPU와 메모리 수치는 계획용 추정치입니다. 처리량과 응답 시간은 부하에 따라 달라집니다.
- **리버스 프록시.** 표의 프런트엔드 사양에 백엔드, 캐시, 데이터베이스의 최대 CPU와 메모리 사용량, 영구 저장 공간을 더하세요. 하나의 앱이 도메인 10개를 담당하면 한 번, 독립 앱 10개는 각각 계산합니다. 앱에 2 GiB, 프런트엔드에 2 GiB가 필요하면 4 GiB로 시작하세요.
- **한도.** 비활성 사이트를 포함해 최대 200개 사이트, 사이트당 1–20개 도메인, 업로드당 32 MiB까지입니다. ZIP은 압축 해제 후 100 MiB 이하, 항목 3000개 이하입니다. 이미지와 동영상은 압축해도 크기가 잘 줄지 않습니다. 큰 사이트에는 리버스 프록시나 외부 객체 스토리지를 고려하세요.
- **시험 결과.** 별도의 Ubuntu 가상 머신에서 정적 사이트 200개와 앱 하나로 연결되는 프록시 경로 200개의 응답 내용을 확인했습니다. 두 환경 모두 201번째 사이트를 거부했습니다. 별도 시험에서는 한 사이트에 도메인 20개를 연결했습니다. [측정 결과와 원본 데이터](../benchmarks.md)를 참고하세요. 유효한 공인 인증서가 있는 도메인 4000개를 동시에 시험하지는 않았습니다.

## 업로드 크기와 남은 용량 확인

1. **패널을 엽니다.** 요약에 추가할 수 있는 정적 사이트 수, 기준 크기, 제한 요인, 남은 디스크, 사용 가능한 메모리, CPU 코어 수가 표시됩니다. 기존 정적 사이트의 현재 버전 평균 크기를 쓰며, 아직 없다면 10 MiB를 기준으로 합니다.
2. **HTML이나 ZIP을 선택합니다.** 로그인한 패널의 최신 용량을 바탕으로 게시 후 같은 크기의 사이트를 몇 개 더 올릴 수 있을지 파란색 미리 보기에 표시합니다. 이때 파일은 아직 로컬에 있습니다. 업데이트는 기존 자리를 사용합니다. **페이지 크기** 를 펼치면 HTML별 바이트 수를 볼 수 있습니다. ZIP 미리 보기는 압축 파일의 디렉터리 정보를 읽습니다. 게시할 때 서버가 파일을 검사하고 실제 크기를 측정합니다.
3. **게시 후** 사이트 목록에서 파란색 크기를 선택하면 두 버전의 크기, HTML 파일 크기, 인식된 로컬 리소스를 포함한 페이지별 합계가 표시됩니다. **용량 상세** 에서 항목별 한도를 비교하세요. 용량은 탭이 보이는 동안 약 1분마다, 탭으로 돌아올 때, 작업을 마칠 때 갱신됩니다. 바로 갱신하려면 **목록 새로 고침** 을 누르세요.

![두 페이지로 구성된 사이트의 로컬 미리 보기와 추가 가능 수](../size-upload.png)

**공유 리소스.** 2 MiB짜리 시험 사이트의 HTML 두 개는 각각 2 KiB와 1 KiB에 불과합니다. 둘 다 같은 1 MiB 이미지를 참조합니다. 어느 페이지를 볼 때든 해당 이미지가 전송될 수 있습니다. 서버는 이미지를 한 번만 저장하므로 두 페이지 합계를 더하면 디스크 사용량을 과대평가합니다.

![HTML 크기와 인식한 로컬 리소스를 포함한 합계](../size-pages.png)

SitePilot은 일반적인 이미지, 스크립트, 스타일, 글꼴의 로컬 참조를 페이지마다 중복 없이 집계합니다. 스크립트를 실행하거나 외부 URL을 가져오지 않습니다. HTML 또는 CSS 한 파일당 최대 2 MiB, 상세 조회당 8 MiB를 분석하며 참조 수와 탐색 범위에도 한도가 있습니다. 누락 가능성이 있으면 표시하고 HTML 자체의 실제 바이트 수도 알려 줍니다. 외부 리소스, 동적 호출, 캐시, 압축, 동영상 재생은 실제 트래픽에 영향을 줍니다.

### 추가 사이트 수 계산 방식

패널은 각 제약에서 나온 추정치 중 가장 작은 값을 씁니다. Ubuntu 가상 머신에서 1, 10, 50, 99 MiB인 사이트 4개의 평균은 40 MiB였습니다. 여유 공간이 약 5.86 GiB일 때 **비슷한 정적 사이트 60개 추가 가능** 으로 표시됐습니다. 99 MiB짜리 사이트를 선택하자 **게시 후 같은 크기로 23개 추가 가능** 으로 바뀌었습니다. [시험 자료와 화면 예시](../benchmarks.md)를 참고하세요.

| 제한 항목 | 낮은 부하에 적용되는 기본 규칙 |
|---|---|
| 사이트 수 | 200에서 비활성 사이트와 프록시를 포함한 기존 사이트 수를 뺍니다. 별칭은 한 자리를 공유합니다 |
| CPU | 1코어 미만이면 코어 수에 50을 곱해 내림합니다. 1코어 이상 2코어 미만은 50개, 2코어 이상은 200개로 잡고 기존 사이트 수를 뺍니다 |
| 메모리 | 1, 2, 4 GiB 등급에 각각 10, 100, 200개를 허용하며 시스템 예약분으로 약 10%의 오차를 둡니다. 첫 등급에 못 미치면 추가를 보류합니다. 기존 사이트 수를 빼고 사용 가능한 메모리를 확인합니다. 총 메모리의 15%와 256 MiB 중 큰 값을 남기고 새 정적 사이트당 4 MiB를 잡습니다 |
| 디스크 | 총량의 15%와 512 MiB 중 큰 값에 임시 공간 64 MiB를 더해 남깁니다. 남은 공간에는 기존 파일 사용량이 이미 반영됩니다. 기존 사이트의 두 번째 버전과 가장 큰 사이트의 업데이트 1회를 고려합니다. 새 사이트마다 디렉터리를 포함해 두 버전을 잡습니다. 파일과 디렉터리는 파일시스템 블록 단위로 올림합니다 |
| 아이노드 | 값을 확인할 수 있으면 5%를 남기고 두 번째 버전, 전체 업데이트 1회, 새 사이트마다 두 버전에 필요한 파일과 디렉터리를 계산합니다 |

Ubuntu에서는 사이트가 있는 파일시스템의 [사용 가능 블록과 아이노드](https://man7.org/linux/man-pages/man2/statfs.2.html), [시스템 메모리](https://man7.org/linux/man-pages/man5/proc_meminfo.5.html), 프로세스가 쓸 수 있는 CPU 용량을 읽습니다. [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html)에서 확인 가능한 상위 그룹의 한도도 반영합니다. 핵심 데이터가 빠지면 추정치를 표시하지 않습니다. 업그레이드 후 기존 사이트를 자동으로 측정합니다.

![자원별 가용 용량 비교](../size-server.png)

**추정값이 0이면** 공간 확보, 자원 증설, 부하 감소에 앞서 제한 항목을 확인하세요. 추정치 때문에 가동 중인 사이트를 중지하지는 않습니다. 프로그램의 상한은 200개입니다. 순간 부하, 인증서, 데이터베이스, 앱 부하는 별도 검토하세요. 서버 구매 전에는 아래 계산기를 사용하세요.

### 자신의 페이지로 서버 사양 계산하기

패널의 **서버 사양 계산** 을 열거나 별도 계산기를 받으세요. 사이트 유형마다 한 그룹씩 입력합니다. 브라우저 개발자 도구의 네트워크 탭을 열고 대표 페이지를 불러옵니다. HTML, 이미지, 글꼴, 스크립트, API 응답을 포함합니다. 첫 방문과 재방문을 따로 측정하고 예상 비율로 가중 평균합니다. CDN을 쓴다면 원본 서버 트래픽 보고서를 이용합니다. 스트리밍, 다운로드, 지속 연결은 따로 계산하세요.

| 추정 항목 | 계산 |
|---|---|
| 30일간 송신량(GiB) | 그룹별 `사이트 수 × 사이트당 하루 조회 수 × 페이지당 MiB` 를 합산해 30 ÷ 1024를 곱합니다 |
| 권장 업로드 대역폭(Mbps) | `그룹의 최대 초당 페이지 수 × 페이지당 MiB` 를 합산해 8.388608 × 1.3을 곱합니다. 각 그룹의 최대 부하가 동시에 발생한다고 가정합니다 |
| 정적 파일 두 버전(MiB) | `사이트 수 × 버전당 압축 해제 후 MiB` 를 합산해 2를 곱합니다. 첫 게시 때는 한 버전만 사용합니다 |
| 디스크 예산(GiB) | `(시스템 및 기타 파일 GiB + (두 버전 MiB + 최대 사이트 MiB + 64 MiB) ÷ 1024) × 1.3` 을 올림합니다 |

예시의 20 GiB는 운영체제, 로그, 백업, 삭제한 사이트의 잔여 파일에 맞게 조정합니다. 게시 시 새 디렉터리에 쓰고 성공한 뒤에 가장 오래된 버전을 정리합니다. 따라서 가장 큰 업데이트 크기에 임시 공간 64 MiB를 더한 여유가 필요합니다. 작은 파일이 많으면 블록과 아이노드도 확인하세요. 1 MiB = 1,048,576바이트, 1 GiB = 1024 MiB입니다. Mbps는 십진 단위입니다.

**사이트 10개** 에서 각각 하루 100회 조회, 조회당 2 MiB이면 30일에 약 58.59 GiB입니다. 전체 최대 초당 3페이지라면 업로드 65.43 Mbps 정도를 계획하세요. 같은 방문 수에서 전송량을 0.25 MiB로 줄이면 월 약 7.32 GiB와 8.18 Mbps로 낮아집니다.

![크기가 다른 사이트 그룹을 계산기에 추가](../capacity.png)

## 주요 기능

![SSH 터널로 접속한 Ubuntu의 SitePilot](../dashboard.png)

| 용도 | SitePilot의 기능 | 필요한 항목 |
|---|---|---|
| 정적 사이트 | 압축 해제, 도메인 연결, 이전 버전 보관, SPA 대체 페이지 지원 | 공개 가능한 HTML 또는 빌드 결과 ZIP |
| 리버스 프록시 | 허용된 로컬 포트를 감지하고 확인 후 프록시 규칙 생성 | 실행 중인 HTTP 앱 |
| 공개 HTTPS | Caddy가 조건을 충족한 도메인의 인증서를 발급·갱신하고 HTTP를 리디렉션 | 정확한 DNS와 외부에서 연결 가능한 포트 |
| 운영 | 검사, 페이지 또는 사이트 업데이트, 두 버전 다운로드, 롤백, 활성화와 비활성화, 다시 불러오기, 용량 추정 | 관리자 토큰. 토큰 재설정과 시스템 관리에는 SSH와 sudo |
| 모니터링 및 로그 | 3초마다 측정. 별칭을 묶어 요청, 조회, 오류, 양방향 HTTP 본문 바이트를 집계 | 추적 스크립트는 필요 없음. 대역폭 사용률은 회선 한도를 입력 |
| 원격 관리 | 패널과 CLI가 `127.0.0.1:9180` 에 연결된 로컬 API를 공유 | SSH 계정 및 로컬 전달을 허용하는 서버 |

관리자 한 명을 위한 도구입니다. 토큰을 가진 사람이 모든 사이트를 관리하며 사이트마다 같은 서비스 계정을 사용합니다. 고객별 격리, 도메인 등록, DNS 호스팅, 데이터베이스, 앱 프로세스 관리, 클러스터 부하 분산, 고가용성은 지원 범위 밖입니다. 클라우드 방화벽, DNS 레코드 설정과 기존 웹 서비스 이전은 직접 관리해야 합니다.

macOS 스타일의 밝은 화면, 어두운 화면 또는 시스템 설정을 선택할 수 있습니다. 로그인 화면 오른쪽 위나 사이드바의 지구본으로 언어를 바꾸며 브라우저가 선택을 기억합니다. 휴대전화에서는 도구가 아이콘으로 표시됩니다.

![어두운 화면](../dark.png)

## IPv4 주소 하나로 서로 다른 사이트를 제공하는 원리

정적 사이트 2개와 앱 1개를 예로 듭니다. 4개의 A 레코드 모두 같은 공인 IPv4를 사용합니다. 예시 주소 `203.0.113.10` 을 외부에서 접속할 수 있는 서버의 공인 IP로 바꾸세요.

| DNS 영역 | 호스트 | A 레코드 값 | SitePilot에 등록할 도메인 | 목적지 |
|---|---|---|---|---|
| example.com | @ | 203.0.113.10 | example.com | 정적 사이트 A |
| example.com | www | 203.0.113.10 | www.example.com | 사이트 A의 별칭 |
| example.org | @ | 203.0.113.10 | example.org | 독립된 사이트 B |
| example.com | api | 203.0.113.10 | api.example.com | `127.0.0.1:3001` 주소로 전달 |

~~~text
방문자 브라우저
    │  ① 모든 이름이 DNS에서 같은 IPv4로 확인됨
    ▼
203.0.113.10 ─── TCP 80 / 443 ─── Caddy
                                   │  ② TLS가 SNI에 따라 인증서 선택
                                   │  ③ 요청한 호스트 이름으로 경로 선택
                                   ├── example.com / www.example.com  →  사이트 A
                                   ├── example.org                    →  사이트 B
                                   └── api.example.com                →  3001 포트의 로컬 앱

관리자 브라우저 → 내 기기 127.0.0.1:19180
    │  암호화된 SSH 터널
    ▼
서버 127.0.0.1:9180 → SitePilot ── 검사 후 다시 불러오기 ──▶ Caddy
~~~

1. **DNS로 주소를 찾습니다.** 여러 [DNS A 레코드](https://www.cloudflare.com/learning/dns/dns-records/dns-a-record/)가 한 IPv4를 가리킬 수 있습니다. A 레코드에는 IP 주소만 입력합니다. 경로와 포트는 URL과 프로토콜에 따라 정해집니다.
2. **HTTPS가 인증서를 선택합니다.** TLS 핸드셰이크에서 브라우저는 보통 [SNI](https://www.rfc-editor.org/rfc/rfc6066.html#section-3)로 이름을 보냅니다. Caddy가 그 이름을 포함하는 인증서를 고르고 클라이언트가 검증합니다.
3. **HTTP가 사이트를 구분합니다.** `https://example.org/posts/1` 요청 시 HTTP/1.1은 보통 `Host: example.org` 를 보냅니다. HTTP/2와 HTTP/3은 [`:authority`](https://www.rfc-editor.org/rfc/rfc9110.html#section-7.2)를 사용할 수 있습니다. [Caddy는 호스트 이름을 확인](https://caddyserver.com/docs/caddyfile/concepts)한 뒤 사이트 B에서 리소스를 찾습니다. IP로 직접 접속하면 일치하는 사이트가 없을 수 있습니다.
4. **프록시가 앱에 접속합니다.** `api.example.com/orders?id=7` 요청에 대해 Caddy는 내부에서 `http://127.0.0.1:3001/orders?id=7` 을 호출해 응답을 돌려줍니다. 주소 표시줄에는 공개 도메인이 유지됩니다. 백엔드는 루프백에서만 연결을 받아도 됩니다. [Caddy reverse_proxy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)를 참고하세요.
5. **관리 경로는 분리되어 있습니다.** SSH 터널을 닫아도 게시한 사이트는 계속 작동합니다. 관리 터널만으로 서버가 인터넷에 공개되지는 않습니다.

### 게시를 누르면 일어나는 일

브라우저와 CLI 모두 변경 내용을 로컬 API에 보냅니다. API는 토큰, 설정 버전, 도메인 중복, 파일 제한을 확인하고 새 디렉터리에 파일을 준비해 후보 Caddyfile을 만듭니다. `caddy validate` 를 먼저 실행하고 로컬 Unix 소켓을 통해 `caddy reload` 를 실행합니다. 성공하면 설정을 교체하고 이전 파일을 보존합니다. 실패하면 기존 설정 복원을 시도하고 오류를 표시합니다. 오래된 버전에 기초한 편집은 거부됩니다. 새로고침한 뒤 내용을 확인하고 다시 제출하세요.

아래 예시는 경로 선택 방식을 보여 줍니다. 실제 디렉터리는 SitePilot이 사이트와 버전 식별자로 관리합니다.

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

## 서버에 설치할 때 따르는 절차

설치 없이 체험하려면 [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) 을 내려받아 여세요. 아래 단계에서는 systemd 서비스가 활성화됩니다. 기존 사이트부터 백업하고 포트 사용 계획을 세우세요.

### 1. Ubuntu에서 아키텍처와 포트 확인

systemd와 sudo를 사용할 수 있는 Ubuntu Server 24.04 LTS를 권장합니다. amd64 및 arm64 패키지를 제공합니다. 용량은 amd64에서 측정했습니다. 명령을 순서대로 실행하세요.

~~~bash
dpkg --print-architecture
ps -p 1 -o comm=
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
~~~

`amd64` 또는 `arm64` 가 나오고 이어서 `systemd` 가 표시되어야 합니다. 세 포트가 모두 비어 있으면 마지막 명령은 머리글만 출력합니다. 변경 전에 80, 443, 9180 포트를 Nginx, Apache 또는 다른 프로세스가 사용 중인지 확인하세요. SitePilot은 별도의 Caddy 서비스를 구동하고 기존 설정을 인수하지 않습니다.

### APT 저장소에서 설치하기(권장)

Ubuntu에서 실행하세요. curl이 없다면 먼저 `sudo apt update && sudo apt install ca-certificates curl`을 실행합니다. 아래 명령은 소스 파일을 검증하고 이 저장소에만 키를 적용합니다. APT가 아키텍처에 맞는 패키지를 선택하고 검증합니다. 체크섬 또는 서명 오류가 발생하면 중단하세요.

설치하지 않고 현재 디렉터리에 deb만 받으려면 아래 명령의 `sudo apt install sitepilot`부터 마지막 줄까지를 `apt download sitepilot`으로 바꾸세요.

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

점검이 통과되면 4단계로 이동해 처음 표시되는 토큰을 보관하세요. 저장소는 한 번만 추가하면 됩니다. 서버에서 GitHub에 접속할 수 없다면 2단계와 3단계를 따르세요.

### 2. 패키지 다운로드 및 복사

[packages/v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1) 을 열고 파일을 선택한 뒤 **Download raw file** 을 누르세요.

| 파일 | 용도 |
|---|---|
| [sitepilot_1.4.1_amd64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_amd64.deb) | Intel 또는 AMD x86-64 서버 |
| [sitepilot_1.4.1_arm64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_arm64.deb) | 64비트 ARM 서버 |
| [SHA256SUMS](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SHA256SUMS) | 다운로드 파일의 SHA-256 체크섬 |
| [SitePilot-README.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-README.html) | 10개 언어 오프라인 문서와 예제 |
| [SitePilot-Guide.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Guide.html) | 목차와 명령, 화면 예시가 포함된 중국어 오프라인 안내서 |
| [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) | 서버 토큰 없이 실행하는 로컬 브라우저 데모 |
| [SitePilot-Capacity.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) | 별도의 자원 및 대역폭 계산기 |

**내 컴퓨터의 다운로드 폴더에서** PowerShell이나 터미널을 엽니다. `USER`, `SERVER`, `22` 를 SSH 사용자 이름, 서버 주소, 포트로 바꾸세요. ARM에서는 `amd64` 를 `arm64` 로 바꿉니다. 파일이 이미 서버에 있으면 복사는 건너뛰세요. 처음 접속할 때 SSH 호스트 키 지문을 제공업체의 정보와 대조하세요.

~~~bash
scp -P 22 sitepilot_1.4.1_amd64.deb SHA256SUMS USER@SERVER:/tmp/
ssh -p 22 USER@SERVER
~~~

포트를 지정할 때 `scp` 는 대문자 `-P` 를, `ssh` 는 소문자 `-p` 를 사용합니다. 업로드가 끝나면 100%가 표시됩니다. 로그인한 뒤 Ubuntu 터미널에서 계속합니다.

### 3. 검증 후 APT로 설치

~~~bash
cd /tmp
pkg="sitepilot_1.4.1_$(dpkg --print-architecture).deb"
grep -F "  $pkg" SHA256SUMS | sha256sum -c -
~~~

파일 이름과 `OK` 가 나와야 합니다. 파일이나 체크섬 항목이 없거나 검증에 실패하면 진행하기 전에 버전과 다운로드 출처를 확인하세요. 무결성을 확인한 다음 아래 명령을 실행합니다.

~~~bash
sudo apt update
sudo apt install "./$pkg"
sitepilot doctor
sudo sitepilot menu
~~~

sudo 비밀번호를 입력할 때 터미널에 문자가 보이지 않습니다. 승인 전에 APT가 제안한 변경을 검토하세요. APT가 로컬 deb를 설치하고 의존성을 처리하도록 `./` 를 유지합니다. 모든 의존 패키지를 이미 구할 수 있다면 색인 갱신은 생략할 수 있습니다. 실행에는 Docker, Python, Node.js, 데스크톱 환경이 필요 없습니다. 별도 APT 저장소도 추가하지 않습니다. 소스의 선택 도구 `setup.sh` 는 같은 디렉터리의 패키지를 검사합니다.

systemd, Caddy, 관리 서비스, 패널 인증 **네 가지 검사를 모두 통과** 해야 합니다. 사이트가 아직 없으면 Caddy가 80/443을 사용하지 않을 수 있습니다. 공용 DNS, 인증서, 앱은 따로 확인하세요.

### 4. 첫 로그인과 토큰 재설정

- 설치 중 `sitepilot keygen` 명령이 시스템의 안전한 난수 소스를 이용해 **16진수 48자리** 를 만듭니다. 처음 대화형으로 `sudo sitepilot menu` 를 실행하면 토큰과 저장 안내가 나옵니다. 즉시 비밀번호 관리자에 저장하세요. 설치 로그에는 기록되지 않습니다.
- **11** 을 선택하거나 `sudo sitepilot token` 을 실행하면 현재 토큰이 표시됩니다. 메시지, Git, 링크, 화면 캡처에 넣지 마세요. 대화형 터미널은 저장을 안내합니다. 명시적으로 `token` 명령의 출력을 리디렉션하면 토큰 값만 기록됩니다.
- **12** 를 선택하거나 `sudo sitepilot reset-token` 을 실행합니다. 대문자 `RESET` 를 입력해 확인합니다. 다른 입력은 취소됩니다. SitePilot이 새 토큰을 생성하고 관리 서비스를 재시작합니다. 성공하면 이전 토큰은 모두 만료되고 브라우저는 다음 API 요청 때 다시 로그인해야 합니다. Caddy는 계속 실행됩니다.
- **13** 은 SSH 안내, **14** 는 CLI 언어 저장, **15** 는 용량과 크기, **16–18** 은 페이지 업데이트, 백업 내보내기, 다시 불러오기, **19–20** 은 지표와 접속 로그, **0** 은 종료입니다. `sudo sitepilot` 로도 메뉴를 엽니다.

## 내 컴퓨터에서 SSH로 패널 열기

**내 컴퓨터에서 별도 터미널을 열고** SSH 사용자, 호스트, 포트를 바꾸세요. 원격 SSH 세션 밖에서 로컬로 포트 전달을 실행합니다.

~~~bash
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:19180:127.0.0.1:9180 -p 22 USER@SERVER
~~~

1. 인증하고 창을 열어 두세요. 인증 뒤 아무 출력이 없어도 정상입니다.
2. 내 컴퓨터에서 [http://127.0.0.1:19180/](http://127.0.0.1:19180/) 을 열고 저장한 토큰을 붙여 넣은 뒤 **로그인** 을 선택합니다. **Caddy 연결됨** 이 보이면 사이트를 만들 수 있습니다.
3. 끝나면 **로그아웃** 을 누르고 터널 창에서 `Ctrl+C` 를 누릅니다. 로컬 포트 19180을 사용 중이면 명령과 브라우저 양쪽에서 19181 같은 빈 포트로 바꾸세요. 서버 쪽 포트는 9180으로 유지합니다.

[OpenSSH의 로컬 포트 전달](https://man.openbsd.org/ssh.1#L)은 내 컴퓨터의 루프백 주소에 19180을 연결합니다. 로컬 브라우저가 HTTP를 사용하고 두 기기 사이는 SSH로 암호화합니다. 서버가 자신의 127.0.0.1:9180에 접속합니다. 패널과 Caddy 관리 인터페이스는 인터넷에 공개하지 마세요. 같은 Ubuntu 호스트의 브라우저에서는 [로컬 포트 9180](http://127.0.0.1:9180/)에 직접 접속할 수 있습니다.

![로그인 화면 및 언어 선택](../login.png)

## 첫 페이지에서 자동 프록시 설정까지

### 1. 도메인 구매 없이 사이트 시험

빈 사이트 목록에서 **예제 사이트 체험** 을 선택합니다. `hello.test`, 정적 파일, HTTP 전용을 유지하고 **저장** 을 누르세요. Ubuntu에서 아래 명령을 실행하고 `SitePilot OK` 를 확인합니다.

~~~bash
curl -H "Host: hello.test" http://127.0.0.1/
~~~

필요하면 `sudo apt install curl` 로 curl을 설치하세요. `.test` 는 시험용으로 예약되어 있습니다. 보통 브라우저에서는 로컬 이름 매핑을 해야 합니다. 공용 DNS가 없어도 80번 포트에 연결해 알맞은 Host를 보낼 수 있는 사람은 사이트를 볼 수 있습니다. 공개 가능한 콘텐츠만 사용하세요.

![여러 도메인을 편집하는 화면](../editor.png)

![Ubuntu에서 반환된 예시 첫 페이지](../check.png)

### 2. 내 파일 게시

1. 한 페이지라면 `.html` 이나 `.htm` 파일을 하나 선택하면 `index.html` 이 됩니다. 파일이 여러 개라면 빌드 결과를 ZIP으로 묶고 첫 페이지를 최상위나 모든 파일을 담은 공통 폴더 바로 아래에 두세요. 비밀 정보, 백엔드 소스 코드, `.env`, `.git`, `__MACOSX` 는 제외합니다.
2. **파일 업로드** 를 누르고 `blog.test` 또는 `https://example.org/` 처럼 도메인이나 루트 URL을 입력합니다. 하위 경로, 쿼리, 포트는 제외하세요. 새 도메인 이름만 입력하면 기본값은 HTTPS이며 `.test` 는 HTTP를 사용합니다. `http://` 를 명시하면 암호화되지 않은 연결을 요청합니다.
3. 파일을 끌어 놓고 페이지 크기와 여유 용량을 확인한 뒤 **게시** 를 선택합니다. 기존 사이트와 일치하면 **사이트 수정** 이 표시됩니다. 교체 범위를 검토하세요. 모든 별칭은 콘텐츠를 공유합니다. 편집할 때 파일을 비워 두면 기존 파일이 남습니다.
4. 여러 도메인이 한 사이트를 공유하도록 하려면 **고급 설정** 또는 **수정** 에서 `example.com, www.example.com` 처럼 프로토콜 없이 이름들을 공백이나 쉼표로 구분합니다. 일반 HTML은 SPA 대체 페이지를 꺼 둡니다. Vue나 React의 클라이언트 라우팅에서는 하위 경로 새로고침을 지원하도록 켜세요.
5. **확인** 을 선택합니다. 정적 사이트의 경우 서버가 해당 도메인으로 로컬 요청을 보내 첫 페이지의 길이와 SHA-256을 비교합니다. 서버 외부에서 실제 도메인을 통해 이미지, 스크립트, 인증서도 따로 확인하세요.

![업로드 화면](../quick.png)

![정적 사이트의 로컬 검사](../verified.png)

### 3. 리버스 프록시 자동 구성

이 서버에서 Node.js, Python, Go 등의 HTTP 앱을 실행합니다. 컨테이너를 쓴다면 호스트의 루프백 주소에 포트를 게시합니다. 두 명령으로 확인합니다.

~~~bash
curl -i http://127.0.0.1:3001/
sudo sitepilot apps
~~~

**앱 연결** 을 선택하고 `api.example.com` 을 입력합니다. 패널이 허용된 로컬 포트로 HTTP HEAD 요청을 보냅니다. 하나만 응답하면 자동으로 선택하며 여러 개면 직접 고릅니다. 응답이 없을 때 앱을 시작하고 **다시 검색** 을 누르세요. **프록시 설정** 을 선택해 목적지를 확인합니다. 빠른 게시에서는 저장 전에 다시 검사합니다.

**HTTP 응답은 어떤 서비스가 응답했다는 사실만 알려 줍니다.** 루트 경로가 404나 405를 반환해도 다른 경로는 동작할 수 있습니다. 공개해도 되는 앱인지 확인하세요. 비공개 콘솔과 인증 없는 내부 API는 외부에 열지 마세요. 프록시 검사는 외부 진입점의 `HEAD /` 를 확인합니다. 앱의 실제 경로도 시험하세요. 고급 양식에서는 감지 없이 허용된 포트를 직접 선택할 수 있습니다.

기본값은 `3000 3001 8000 8080` 입니다. `/etc/sitepilot/ports` 안에서 포트를 공백이나 줄바꿈으로 구분하세요. 허용 범위는 1024–65535이며 2019와 9180은 제외됩니다. `sudo systemctl restart sitepilot` 명령을 실행하고 패널을 새로고침합니다. 포트를 빼기 전에 관련 사이트를 비활성화하세요. 목록에서 포트만 빼면 기존 프록시는 계속 동작합니다.

![감지된 로컬 서비스 선택](../proxy.png)

![프록시 진입점 검사](../proxy-check.png)

### 4. 실제 도메인과 HTTPS 사용

DNS 업체의 관리 화면에서 A 레코드를 추가하세요. 루트 도메인에는 보통 `@` 를, 하위 도메인에는 `www` 또는 `api` 를 사용합니다. IPv6가 실제로 동작할 때만 AAAA를 추가합니다. 공인 주소, NAT, 클라우드 보안 그룹, 방화벽과 TCP 80/443을 확인합니다. SSH 포트에 계속 접근할 수 있게 두세요. 공개 사이트 도메인에는 19180, 9180이나 앱의 내부 포트 연결이 필요 없습니다.

HTTPS를 선택하고 DNS 반영과 인증서 발급을 기다립니다. 요건이 충족되면 [Caddy 자동 HTTPS](https://caddyserver.com/docs/automatic-https)가 인증서를 발급하고 갱신합니다. 다른 기기에서 확인하세요. Windows PowerShell에서는 필요에 따라 `curl.exe` 를 사용합니다.

~~~bash
nslookup example.com
curl -I http://example.com/
curl -i https://example.com/
~~~

DNS, HTTP 리디렉션, 실제 HTTPS 응답을 확인하세요. CDN이 에지 IP를 돌려줄 수 있습니다. 문제를 진단할 때는 원본 서버도 따로 시험합니다. 인증서 경고를 무시하지 마세요. **활성** 은 경로가 활성 상태라는 것만 나타냅니다.

### 5. 휴대전화 사용

로컬 전달을 지원하는 모바일 SSH 클라이언트에서 같은 터널을 만들고 그 기기로 로컬 URL을 여세요. 컴퓨터의 127.0.0.1은 그 컴퓨터 자신을 가리킵니다. 작은 화면에서 터미널 아이콘은 SSH 도움말, 차트는 계산기, 지구본은 언어 선택을 엽니다.

![좁은 화면에서 사이트 관리](../mobile.png)

## 업데이트, 백업, 롤백

**사이트 목록** 에서 도메인을 찾아 **사이트 수정** 을 누릅니다. **운영 관리** 에서 시작하거나 게시 입력란에 기본 도메인 또는 별칭을 입력해도 됩니다. DNS는 바뀌지 않습니다. 특히 여러 파일을 바꿀 때는 먼저 백업하세요.

### 예제로 연습하기

오프라인 안내서의 업데이트 절에서 `garden-v1.zip` 과 `news-v2.html` 을 저장하세요. 둘 다 안내서에 들어 있습니다. [예제 소스](../../examples/update)도 볼 수 있습니다. 서버 설치용 ZIP은 사이트 업로드 파일과 구분해 보관합니다.

1. 안내서에서 오프라인 패널을 엽니다. `garden.test` 를 입력하고 **garden-v1.zip** 을 선택한 뒤 크기 미리 보기를 펼칩니다. 페이지 2개와 파일 3개를 확인하고 **게시** 를 누릅니다.
2. `garden.test` 를 찾아 **사이트 수정** 을 누르고 **news-v2.html** 을 선택합니다. **업데이트 범위** 에서 `news/index.html` 을 선택해 확인합니다. 첫 페이지와 공통 스타일시트는 유지됩니다.
3. **운영 관리** 에서 작업을 검토하고 **복원** 을 선택합니다. 오프라인 패널은 올린 페이지를 실행하지 않고 사이트 상태를 모의로 보여 줍니다. Ubuntu에서 `/news/` 에 접속하면 공지가 토요일에서 일요일로 바뀌었다가 롤백 후 다시 토요일로 돌아갑니다. 방문자 기기에서 `.test` 의 로컬 이름 해석을 설정하세요.

![Ubuntu에서 글을 새로고침하면 보이는 일요일 공지](../garden-preview.png)

### 업데이트 범위 선택

| 목적 | 선택할 파일 | 패널에서 확인할 사항 |
|---|---|---|
| 첫 페이지 교체 | 새 HTML | 여러 파일의 사이트에서는 **index.html만 교체하고 나머지 파일 유지** 가 기본입니다. 파일이 하나라면 바로 첫 페이지를 교체합니다 |
| 글 하나 수정 | 어떤 파일 이름이든 새 HTML | **업데이트 범위** 에서 `docs/index.html` 또는 다른 기존 페이지를 고르고 `/docs/` 같은 URL을 확인합니다 |
| 이미지, 스타일, 스크립트 변경 또는 페이지 추가 | 전체 사이트 ZIP | ZIP이 사이트 전체를 교체합니다. 빠진 파일은 새 버전에서 사라집니다 |
| 여러 파일을 단일 파일 사이트로 전환 | HTML 파일 하나 | **전체 사이트 교체 및 나머지 파일 제거** 를 명시적으로 선택합니다 |
| 도메인이나 프로토콜만 변경 | 파일 없음 | **수정** 에서 설정을 저장합니다. 파일은 유지됩니다 |

![docs/index.html만 교체하고 나머지 파일 유지](../page-update.png)

1. 현재 주소, 대상 페이지, 업데이트 후 총크기, 모든 별칭을 확인합니다. **사이트 수정** 을 누르고 확인 내용을 검토한 뒤 제출합니다. 취소하면 기존 사이트에 영향이 없습니다.
2. 패널이 서버 안에서 해당 도메인으로 Caddy에 요청을 보내고 첫 페이지나 선택한 페이지의 내용을 업로드와 비교합니다. 검사 후 외부에서 공개 주소를 새로고침하고 이미지와 스타일, CDN 캐시, HTTPS 인증서를 확인합니다.
3. 새 버전에 문제가 있으면 **운영 관리** 에서 **복원** 을 선택하고 확인합니다. 기본 도메인과 별칭을 다시 검사하세요. 현재 버전과 이전 버전의 정적 파일을 서로 바꾸며 도메인과 프로토콜은 유지합니다. 최대 두 버전만 보관합니다. 추가로 게시하면 더 오래된 파일은 삭제될 수 있습니다.
4. 내려받은 사이트 ZIP을 복원하려면 원래 사이트에서 **사이트 수정** 을 누르고 전체 압축 파일을 올린 뒤 확인하고 검사합니다. 같은 업로드 제한이 적용됩니다. **서버 전체 백업을 사이트 ZIP으로 올리지 마세요.**

### 운영 관리

![두 도메인의 실제 검사, 백업, 최근 작업](../operations.png)

- **상태 검사** 는 패널 API, Caddy 관리 연결, 저장된 설정의 일치 여부를 보여 줍니다. 불일치가 있으면 SSH로 조사합니다. 공개 접속은 따로 시험하세요.
- **전체 점검** 은 활성화된 도메인과 별칭 전체를 한 번에 최대 4개씩 검사합니다. 진행 상황과 실패를 볼 수 있으며 중단할 수 있습니다. 정적 사이트는 첫 페이지를 비교합니다. 프록시는 `HEAD /` 를 확인하고 백엔드가 중지된 경우 502 같은 응답을 보고합니다.
- **현재 버전 백업** 과 **이전 버전 백업** 은 선택한 정적 파일을 ZIP으로 내려받습니다. 토큰, 설정, 인증서, 데이터베이스, 백엔드는 포함되지 않습니다. 이전 버전 버튼은 해당 버전이 있을 때만 표시됩니다. 장기 보관용 복사본을 전체 시스템 백업과 함께 서버 외부에 두세요.
- **검증 후 다시 로드** 는 확인 후 파일을 유지하고 서버를 중단하지 않은 채 저장된 경로를 다시 불러옵니다. **중지** 는 파일과 자리를 보존하며 사이트의 모든 이름을 중지합니다. **활성화** 로 서비스를 재개합니다.
- **최근 작업** 은 두 클라이언트에서 최근 수행한 변경 및 다시 불러오기 50건의 시각, 작업, 기본 도메인, 결과, 설정 버전을 표시합니다. 거부된 로그인, 미리 보기, 다운로드, 취소는 제외됩니다. 서비스 상세 로그 확인, 업그레이드, 토큰 재설정, 재시작은 SSH를 사용하세요.

## 실시간 모니터링, 사이트별 트래픽과 접속 로그

로그인하고 **운영 관리** 를 엽니다. 탭 세 개 모두 최근 1분간의 서버 상태를 보여 줍니다. 오프라인 패널은 자원, 트래픽, 로그를 기기 안에서 시뮬레이션합니다. 일시 정지 중에도 **모의 서버** 표시가 남습니다.

![Ubuntu에서 20 MiB 전송 중 자원 그래프, 대역폭 사용률, 사이트 4개의 순위](../monitor-transfer.png)

격리된 시험에서 `size4.test` 의 HTML과 리소스를 가져왔더니 조회 1회, 요청 2건, 송신 본문 20 MiB가 늘었습니다. 나머지 3개 사이트는 그대로였습니다. 기준으로 업로드 100 Mbps와 다운로드 200 Mbps를 사용했습니다.

### 서버 부하 읽기

| 지표 | 측정 방식 | 해석 |
|---|---|---|
| CPU | `/proc/stat` 를 두 차례 읽고 모든 코어 시간의 증분에서 유휴 시간과 I/O 대기를 제외합니다 | 호스트 전체의 0–100%입니다. 두 코어 중 하나가 최대 부하면 약 50%입니다 |
| **메모리** | `MemTotal − MemAvailable` 및 사용량과 총량을 바이트로 표시 | 가용 메모리에 Linux에서 회수 가능한 캐시가 반영됩니다. 용량 추정에서는 서비스 할당량도 고려합니다 |
| **사이트 디스크** | `/var/lib/sitepilot/www` 가 속한 파일시스템에 `statfs` 를 호출합니다. 사용 블록은 전체에서 빈 블록을 뺀 값입니다 | 파티션 전체를 포함합니다. 용량 추정은 서비스 계정이 사용 가능한 공간에서 예약분을 제외합니다 |
| **대역폭** | 녹색 실선 ↑ 송신, 파란색 점선 ↓ 수신. 누적 바이트 증분을 실제 경과 시간으로 나눕니다 | B/s, KiB/s, MiB/s로 자동 전환합니다. SSH 등 호스트의 다른 트래픽도 포함합니다. 장치가 연결된 인터페이스를 우선하며 없다면 루프백 외 인터페이스를 합산합니다 |

1. 서버는 3초마다 측정하며 최대 21개 지점을 유지합니다. CPU와 네트워크 속도 계산에는 유효한 측정값이 두 번 필요합니다. `—` 는 데이터 누락을 뜻합니다. 시간은 브라우저의 현지 시각입니다. 그래프는 외부 분석 도구 없이 로컬 SVG로 그립니다.
2. **대역폭 한도 및 사용률** 을 펼칩니다. 업로드 100 Mbps, 다운로드 200 Mbps라면 `100` 과 `200` 을 입력합니다. 값은 현재 페이지에서만 유지하고 새로고침이나 로그아웃 시 지웁니다. 속도만 보려면 비워 두세요.
3. 사용률은 `바이트/초 × 8 ÷ (한도 Mbps × 1,000,000) × 100%` 입니다. 10 MiB/s 송신은 약 83.89 Mbps로 100 Mbps의 약 83.9%입니다. 가상 링크 속도는 가입 요금제와 다를 수 있습니다. 여러 어댑터, 내부 트래픽, 순간 부하로 100%를 넘을 수도 있습니다.
4. **일시 정지** 를 선택하면 순간 값을 살펴볼 수 있습니다. 필터를 변경하면 계속 데이터를 가져옵니다. 탭을 숨기거나 창을 닫으면 주기적 조회가 멈추지만 서버는 수집을 계속합니다. 수집과 조회가 독립적으로 실행되므로 완료된 요청이 몇 초 뒤에 나타날 수 있습니다. 연결이 끊어지면 경고와 마지막 갱신 시각을 확인합니다.

카운터 정보는 [Linux proc 파일시스템](https://docs.kernel.org/filesystems/proc.html)과 [네트워크 인터페이스 통계](https://docs.kernel.org/networking/statistics.html)를 참고하세요.

### 방문이나 전송량이 많은 사이트 찾기

**접속 통계** 에서 현재 시간대, 오늘, 최근 7일을 고릅니다. 조회, 요청, 오류, 수신량, 송신량을 기준으로 내림차순 정렬할 수 있습니다. 시간과 날짜의 경계는 **UTC** 기준입니다. 7일은 오늘과 이전 6일을 포함합니다. 패널이 실제 집계 시작 시각을 표시합니다. 이전의 미기록 트래픽은 복구할 수 없습니다. 별칭은 하나의 사이트 ID를 공유합니다. 업데이트와 롤백은 카운터를 유지합니다. 삭제한 사이트는 합계에서 빠지며 다시 만들면 새 ID를 받습니다.

- **조회 수** 는 HTML 또는 XHTML을 반환한 성공한 2xx GET 수로 봇도 포함합니다. 순 방문자 수를 측정하지 않습니다. SPA 내부 이동, 304 응답, 브라우저나 CDN 캐시 적중은 조회가 늘지 않을 수 있습니다.
- **요청** 은 완료된 페이지, 이미지, CSS, API 호출, HEAD 요청과 실패를 포함합니다. 원본 서버에서 페이지 1개와 이미지 5개를 정상적으로 받으면 조회 1회, 요청 6건입니다. **오류** 는 4xx와 5xx입니다. 일치하지 않는 호스트, 경로 선택 전 자동 HTTPS 리디렉션, 내장 검사는 제외합니다.
- **전송량** 은 Caddy가 읽은 HTTP 요청 본문과 보낸 응답 본문의 바이트 수입니다. 사이트별 합계에서 헤더, TLS, 재전송, 관리 터널, 내부 백엔드 호출과 다른 앱은 제외됩니다. 전체 부하는 호스트 속도로 확인하고 전송량이 큰 사이트는 송신 순위에서 찾으세요. 과금 대상은 회선 제공업체가 정합니다.

![SSH로 접속한 Ubuntu의 정적 사이트 및 프록시 사이트](../monitor-traffic.png)

### 비정상 요청 살펴보기

![사이트, HTTP 상태, 경로로 필터링한 실제 접속 기록](../monitor-logs.png)

1. **사이트 관리** 또는 **접속 통계** 에서 사이트 옆 **접속 로그** 를 선택하면 해당 사이트가 미리 선택됩니다. 상단 탭으로 모든 사이트를 볼 수도 있습니다.
2. `4xx` 를 선택하고 `/missing` 을 검색해 누락된 파일을 찾습니다. 압축 내용과 파일 이름 대소문자를 확인합니다. `5xx` 는 도메인, 시간, 경로를 파악합니다. 프록시에서 `502` 가 나타나면 백엔드 프로세스, 포트, 공개하려는 경로를 확인합니다.
3. 각 행에 브라우저 현지 시각, 상태, 메서드, 원래 경로, 일치한 도메인, 출발지 네트워크, 소요 시간, 양방향 본문 바이트가 표시됩니다. **필터 초기화** 로 기간 내 전체 사이트를 다시 표시합니다. 특정 별칭은 이름으로 검색하세요.
4. 필터는 **사이트마다 사용 가능한 최근 100건** 을 검색하고 전체 합계로 최대 100건을 반환합니다. 기간별 카운터는 별도 집계하므로 훨씬 클 수 있습니다. 긴 경로는 줄여서 표시합니다. 경로에 비밀 정보와 개인정보를 넣지 마세요.

### 로그 출처와 보관 기간

[Caddy 접속 로그](https://caddyserver.com/docs/caddyfile/directives/log)와 [log_append](https://caddyserver.com/docs/caddyfile/directives/log_append)가 사이트 ID와 요청 필드를 기록합니다. [log_skip](https://caddyserver.com/docs/caddyfile/directives/log_skip)은 내장 검사 표시가 있는 로컬 요청을 제외합니다. 프록시 사이트에도 클라이언트 스크립트가 필요 없습니다. 접속 로그에 요청·응답 헤더와 쿼리 문자열은 남지 않습니다. 직접 연결된 상대 주소는 IPv4에서 /24, IPv6에서 /48로 줄입니다. CDN이 출발지 네트워크로 표시될 수 있습니다.

서비스가 비공개 파일을 증분으로 읽으며 약 30초마다, 그리고 정상 종료 시 합계와 읽은 위치를 저장합니다. 원본 로그는 8 MiB 또는 24시간마다 교체됩니다. 최대 3개 보관 파일을 168시간까지 유지합니다. 트래픽이 크면 기간이 짧아질 수 있습니다. 재시작할 때 남은 파일에서 최근 기록을 다시 만들고 미처 읽지 못한 접속을 집계합니다. 장시간 중지, 디스크 부족, 손상, 이른 로그 교체로 누락될 수 있습니다. 통계가 늦거나 불완전하면 디스크와 두 서비스를 확인하세요. 단기 통계는 전체 감사나 요금 정산에 적합하지 않습니다.

## 번호 메뉴와 명령 목록

Ubuntu에서 `sudo sitepilot` 또는 `sudo sitepilot menu` 를 실행합니다. 번호를 입력하고 Enter를 누릅니다. 업로드 경로는 **서버에 있는 파일** 을 가리킵니다. 내 컴퓨터의 파일은 브라우저로 올리세요.

| 번호 | 작업 | Ubuntu에서 실행할 명령 |
|---|---|---|
| 1 | 사이트, 도메인, 설정 버전 목록 확인 | `sudo sitepilot list` |
| 2 | 사이트를 만들거나 전체 교체. 한 페이지만 바꾸려면 16번 참조 | `sudo sitepilot publish blog.test /tmp/index.html` |
| 3 | 리버스 프록시 설정 | `sudo sitepilot proxy api.test 3001` |
| 4 | 허용한 포트에서 앱 검색 | `sudo sitepilot apps` |
| 5 | 첫 페이지와 DNS 검사. CLI에서는 페이지 경로도 지정 가능 | `sudo sitepilot verify blog.test` |
| 6 | 중지된 사이트 활성화 | `sudo sitepilot enable blog.test` |
| 7 | 사이트의 모든 도메인 비활성화 | `sudo sitepilot disable blog.test` |
| 8 | 현재 파일과 이전 버전 교체 | `sudo sitepilot rollback blog.test` |
| 9 | 모든 이름의 연결을 풀고 디스크에 파일 보존 | `sudo sitepilot remove blog.test` |
| 10 | 서비스 검사 | `sitepilot doctor` |
| 11 | 현재 토큰 표시 | `sudo sitepilot token` |
| 12 | 확인 후 새 토큰 생성 | `sudo sitepilot reset-token` |
| 13 | SSH 로컬 전달 절차 표시 | `sitepilot tunnel` |
| 14 | CLI 언어 저장 | `sudo sitepilot --lang en menu` 이번 세션을 영어로 실행 |
| 15 | 자원, 사이트 크기, 페이지 수, 추가 가능 수 | `sudo sitepilot capacity` |
| 16 | 기존 HTML 한 페이지만 교체 | `sudo sitepilot page blog.test docs/index.html /tmp/article.html` |
| 17 | 한 버전 내보내기. 현재 버전은 `previous` 를 `current` 로 변경 | `sudo sitepilot backup blog.test previous` |
| 18 | 저장된 경로 전체를 확인하고 검증 후 다시 불러오기 | `sudo sitepilot reload` |
| 19 | 서버 지표와 오늘의 사이트별 트래픽 | `sudo sitepilot monitor` 필요에 따라 `hour`, `day` 또는 `week` 추가 |
| 20 | 기본 도메인이나 별칭으로 최근 접속 조회. 비우고 Enter를 누르면 전체 | `sudo sitepilot logs blog.test` 모든 사이트는 도메인 생략 |
| 0 | 사이트를 멈추지 않고 종료 | `sitepilot --help` 명령 도움말 |

19번은 현재 값을 한 번 표시합니다. Ubuntu에서 `sudo watch -n 3 sitepilot monitor day` 를 실행하면 계속 갱신되며 Ctrl+C로 중지합니다. 20번은 최근 7일에 해당하는 최신 기록을 최대 100건 표시합니다. CLI 시각은 UTC입니다.

**한 페이지 업데이트.** 16번에서 기존 HTML을 번호로 선택하고 Ubuntu에 있는 새 HTML 경로를 입력합니다. 변경 내용을 검토한 뒤 `y` 를 입력합니다. 모든 별칭에 함께 반영됩니다. 게시 후 활성 사이트를 검사합니다. `sudo sitepilot verify blog.test docs/index.html` 로 검사를 반복할 수 있습니다. `publish` 명령은 여전히 사이트 전체를 교체합니다.

17번은 서버의 현재 디렉터리에 임의의 접미사와 0600 권한을 가진 ZIP을 만듭니다. 웹 루트 밖의 비공개 디렉터리를 사용하세요. 파일 이름을 출력하기 전에 파일 길이, ZIP 무결성, 첫 페이지가 비어 있지 않은지 검사합니다.

**터미널 연습.** 시험 서버의 임시 디렉터리에 페이지 두 개를 만드세요. `mktemp` 명령으로 기존 파일 덮어쓰기를 방지합니다. 시험 도메인 둘 다 사용 중이 아니어야 합니다.

~~~bash
work=$(mktemp -d)
printf '<h1>Hello from A</h1>\n' > "$work/a.html"
printf '<h1>Hello from B</h1>\n' > "$work/b.html"
sudo sitepilot publish a.test "$work/a.html"
sudo sitepilot publish b.test "$work/b.html"
curl -H 'Host: a.test' http://127.0.0.1/
curl -H 'Host: b.test' http://127.0.0.1/
~~~

두 요청 모두 127.0.0.1로 가며 각각 A와 B를 반환해야 합니다. 도메인을 확인하고 `y` 를 입력해 업데이트, 프록시, 활성화, 비활성화, 롤백을 확정합니다. 삭제에는 전체 기본 도메인 이름이 필요합니다. 프록시 포트를 생략하면 검색을 시작하고 여러 응답이 오면 선택할 수 있습니다. CLI는 기존 별칭과 경로 설정을 유지합니다. 여러 별칭 추가, 프로토콜 변경, SPA 대체 페이지 설정은 패널을 사용하세요.

![SSH와 CLI 안내](../commands.png)

### 10개 언어

브라우저가 선택을 로컬에 저장합니다. 메뉴 14는 서버의 CLI 언어를 `/etc/sitepilot/language` 에 저장합니다. 우선순위는 `--lang`, `SITEPILOT_LANG`, 저장된 설정, 중국어 순서입니다. 명령 이름, `y`, `RESET` 는 그대로입니다. 아랍어는 오른쪽에서 왼쪽으로, 명령, 도메인, 포트는 왼쪽에서 오른쪽으로 표시합니다. 번역에는 패널, 검사 메시지와 CLI가 포함됩니다. APT, 운영체제와 외부 도구는 자체 설정을 따릅니다.

| 코드 | 언어 | 코드 | 언어 |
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

## 유지 관리, 업그레이드와 문제 해결

### 데이터와 권한

| 위치 | 역할 |
|---|---|
| `sitepilot.service` | 제한된 `sitepilot` 계정의 관리 프로세스. `127.0.0.1:9180` 에서만 연결 수신 |
| `sitepilot-edge.service` | 사이트 포트와 관리 소켓 `/run/sitepilot-edge/admin.sock` 을 사용하는 별도의 Caddy 서비스 |
| `/etc/sitepilot/token` | root 전용 토큰으로 권한은 0600. 서비스는 systemd LoadCredential로 복사본을 읽음 |
| `/etc/sitepilot/ports` | 게시를 허용한 로컬 HTTP 포트 |
| `/var/lib/sitepilot/Caddyfile` | 사이트 상태, 설정 버전과 생성된 경로. 수동 변경과 부분 복원은 피하세요 |
| `/var/lib/sitepilot/operations.json` | 최근 작업 50건, 권한 0600. 첫 작업 전에는 없을 수 있음 |
| `/var/lib/sitepilot/access/access.log` | 웹 루트 바깥의 비공개 Caddy 접속 로그. 파일 0600, 디렉터리 0700 |
| `/var/lib/sitepilot/traffic.json` | UTC 달력 기준 7일간의 카운터와 로그 위치, 권한 0600. 개별 요청 경로는 포함하지 않음 |
| `/var/lib/sitepilot/www/` | 사이트 ID 및 버전별 정적 파일 |
| `/var/lib/sitepilot/data/` | 인증서, 키, Caddy 실행 데이터. 백업을 민감한 정보로 보호하세요 |
| `/usr/bin/sitepilot`, `/usr/lib/sitepilot/caddy` | 관리 실행 파일과 함께 제공되는 Caddy 2.11.9 |

브라우저의 토큰은 해당 탭의 sessionStorage에 보관됩니다. 공용 기기에서는 로그아웃하세요. 공개 가능한 콘텐츠만 게시하세요. 토큰, 개인 키와 백업을 사이트 ZIP이나 Git에 넣지 마세요. 사이트를 제거해도 DNS, 인증서, 파일은 남습니다. 여러 번 제거했다면 디스크 사용량을 확인하세요. 서버 장애는 전체 사이트에 영향을 줍니다. 외부에 백업을 두고 복구를 연습하세요.

### 일상 점검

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

| 증상 | 확인할 내용 |
|---|---|
| SSH 창이 조용함 | `-N` 옵션은 원격 명령을 실행하지 않습니다. 창을 열어 두고 로컬 포트 19180에 접속하세요. 바인딩 오류가 있으면 다른 로컬 포트를 선택하세요 |
| 접속 실패 또는 403 | 터널, `http://127.0.0.1:19180/`, SSH 전달 권한을 확인하세요. 서버에서 `sitepilot doctor` 를 실행하세요 |
| 로그인 오류 401 | 11번으로 토큰과 불필요한 공백을 확인하세요. 유출됐다면 12번으로 재설정하고 모든 브라우저에서 다시 로그인하세요 |
| 사이트 게이트웨이 연결 끊김 | 80/443과 `sitepilot-edge` 로그를 확인하세요. 충돌을 해결한 뒤 서비스를 복구하세요 |
| 조회 수 0 | 요청이 이 서버에 도달하는지 확인하세요. **접속 통계** 에서 최근 7일의 요청을 보세요. 내장 검사는 제외되며 이미지와 API 호출은 조회로 집계하지 않습니다 |
| 로그가 비었거나 늦음 | 필터를 해제하고 갱신 두 번을 기다리세요. `/var/lib/sitepilot/access` 에 대한 Caddy 쓰기 권한, 디스크, 시계, 두 서비스의 로그를 확인하세요 |
| 네트워크 속도가 없음 | 측정 두 번을 기다리고 `ip -s link` 로 루프백을 제외한 활성 인터페이스를 확인하세요. 백분율에는 양방향 한도를 모두 입력하세요 |
| DNS 결과가 틀림 | A/AAAA 레코드, TTL, 캐시와 CDN 설정을 외부 조회 결과와 비교하세요 |
| 첫 페이지 404 또는 리소스 누락 | 도메인, 압축 구조, 대소문자, 빌드 경로를 확인하세요. `curl -H` 는 로컬 HTTP 시험에만 사용하세요 |
| 인증서 대기 중 | 공인 IP, 포트 전달, 시각, ACME 로그를 확인하세요. 발급 요청을 반복하지 마세요 |
| 프록시 502 또는 앱 미감지 | 로컬에서 `127.0.0.1:PORT` 를 검사한 뒤 수신 주소, 허용 목록, 실제 앱 경로를 확인하세요 |
| 업로드 실패 | 압축 전후 크기, 파일 수, 첫 페이지, 숨김 경로, 심볼릭 링크와 디스크 여유를 확인하세요. 빌드된 사이트를 올리세요 |
| 업데이트 후에도 이전 내용이 보임 | 범위, 경로, 도메인과 로컬 검사 결과를 살펴본 뒤 브라우저, 서비스 워커, CDN 캐시를 확인하세요 |
| 용량이 없거나 0 | 표시되지 않으면 새로고침하고 디렉터리 접근, 시스템 카운터와 설정을 확인하세요. 0이면 **용량 상세** 를 열고 `df -h` 와 `df -i` 를 확인하세요 |
| 백업 다운로드 실패 | 버전 유무, 읽기 권한, 임시 공간과 저장 대상을 확인하세요. 한 번에 한 버전씩 내보내세요 |
| 데이터 변경됨 | 다른 탭이나 CLI가 변경 사항을 저장했습니다. 새로고침하고 검토한 뒤 다시 제출하세요 |

서비스가 비활성화되어 있고 포트가 비어 있으면 `sudo systemctl enable --now sitepilot-edge sitepilot` 명령을 실행한 뒤 `sitepilot doctor` 를 실행합니다.

### 백업, 복구, 업그레이드

게시를 잠시 멈추세요. Ubuntu에서 root만 읽을 수 있는 압축 파일을 만들고 체크섬을 확인한 뒤 암호화해 다른 기기에도 복사합니다. 여기에는 토큰과 키, 접속 경로가 포함됩니다. 온라인 백업 중에도 요청이 기록될 수 있습니다. 일관된 스냅샷이 필요하면 점검 시간에 두 서비스를 정지한 후 백업하고 다시 시작해 확인합니다.

~~~bash
sudo sh -c 'umask 077 && tar -C / -czf /root/sitepilot-$(date +%F-%H%M%S).tar.gz etc/sitepilot var/lib/sitepilot'
sudo ls -lh /root/sitepilot-*.tar.gz
~~~

- **업그레이드 · APT** 저장소를 추가했다면 백업 후 `sudo apt update && sudo apt install --only-upgrade sitepilot`을 실행하세요. 로컬 deb로 설치했다면 먼저 저장소를 추가하거나 계속 수동으로 업데이트를 받으세요.
- **업그레이드 · .deb** 백업하고 앞서 설명한 대로 새 deb를 확인합니다. 아키텍처에 맞춰 `sudo apt install ./sitepilot_1.4.1_amd64.deb` 명령을 실행합니다. 서비스 재시작 일정을 잡고 이후 `sitepilot doctor`, `sudo sitepilot list`, `sudo sitepilot verify example.com` 과 외부 접속으로 확인합니다.
- **1.3.0에서 1.4.0으로.** 설치기는 이전 자동 생성 설정과 정확히 일치하는 경로에만 로그 설정을 추가합니다. 사이트, 별칭, 버전, 토큰, 콘텐츠와 수동 편집 내용은 유지합니다. 브라우저를 새로고침하고 **운영 관리** 에서 일관성을 확인합니다. 공개 URL에 접속하고 몇 초 뒤 로그를 보세요.
- **복구.** 호환 버전을 갖춘 깨끗한 격리 Ubuntu 인스턴스를 권장합니다. 두 서비스를 멈추고 압축 파일을 확인한 다음 신뢰할 수 있는 백업에서 `etc/sitepilot` 디렉터리와 `var/lib/sitepilot` 디렉터리를 함께 복원합니다. 덮어쓰기 전에 현재 자료를 보관하세요. 토큰의 소유자가 root이며 권한은 0600인지, 사이트 디렉터리 소유자가 sitepilot인지 확인합니다. Caddy를 먼저 시작하고 패널을 시작합니다. 각 사이트를 검사하고 기존 토큰을 교체합니다.
- **제거.** `sudo apt remove sitepilot` 명령은 호스팅 중인 사이트를 멈추고 데이터와 토큰은 유지합니다. `sudo apt purge sitepilot` 명령은 토큰, CLI 언어, 포트 설정도 지웁니다. 사이트 파일과 인증서는 `/var/lib/sitepilot` 에 남습니다. 재설치 시 저장된 경로를 읽으므로 다시 서비스할 사이트를 검토하세요.

## 개발과 테스트

기본 브랜치에는 소스와 화면 캡처가, `packages/v1.4.1` 에는 배포 파일이 있습니다. Go 서비스는 표준 라이브러리와 로컬 HTML 참조에 [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html) v0.65.0을 사용합니다. 웹 리소스와 언어는 실행 파일에 포함됩니다. 빌드에 Go 1.26 이상, Python 3, 네트워크 연결이 필요합니다. 스크립트가 각 아키텍처의 Caddy 압축 파일 SHA-256을 검사합니다. 이 버전은 Go 1.27.5로 빌드했습니다. 패키지에는 제3자 라이선스가 들어 있습니다.

~~~bash
go test -count=1 ./...
go vet ./...
python3 build.py
python3 -m pip install Markdown markdown-it-py beautifulsoup4
python3 guide.py
~~~

개발 컴퓨터의 가상 환경에 Python 의존 패키지를 설치합니다. `build.py` 로 deb 두 개를 만들고 `guide.py` 로 안내서, 미리 보기, 계산기와 체크섬을 생성합니다. 브라우저 시험에는 PATH에 `python` 이 있어야 합니다. 설치된 Chrome을 사용하려면 `CHROME_PATH` 를 설정하세요.

~~~bash
python tests/readme.py
python -m pip install playwright
python -m playwright install chromium
SITEPILOT_BROWSER=1 go test -count=1 -run TestBrowser -timeout 2m
python tests/offline.py
python tests/sample.py
python tests/distribution.py
~~~

**선택 사항인 오프라인 읽기 도구.** 저장소 최상위에서 `python3 -m pip install markdown-it-py beautifulsoup4` 실행 후 `python3 docs/reader/build.py` 명령을 실행합니다. 브라우저에서 `dist/SitePilot-README.html` 파일을 열면 인터넷 없이 10개 언어를 전환하고 두 안내서와 내장 화면 캡처를 볼 수 있습니다. 패키지 다운로드와 외부 링크에는 네트워크가 필요합니다. 브라우저 준비 후 `python tests/readme_browser.py` 명령으로 검사합니다.

| 소스 | 역할 |
|---|---|
| [main.go](../../main.go), [manager.go](../../manager.go), [sites.go](../../sites.go) | 로컬 API, 동시 접근, 사이트 상태 및 설정 |
| [publish.go](../../publish.go), [applications.go](../../applications.go), [verify.go](../../verify.go) | 파일 검사, 앱 감지 및 사이트 검증 |
| [storage.go](../../storage.go), [resources.go](../../resources.go), [capacity.go](../../capacity.go), [host_linux.go](../../host_linux.go) | 버전 크기, 리소스 분석, 용량, Linux 자원과 할당량 |
| [page_update.go](../../page_update.go), [operations.go](../../operations.go) | 페이지 교체, 이력, 설정 검사 및 백업 |
| [monitor.go](../../monitor.go), [monitor_api.go](../../monitor_api.go), [web/monitor.js](../../web/monitor.js) | 샘플링, 인증된 조회, 그래프 및 로그 필터 |
| [access_config.go](../../access_config.go), [traffic.go](../../traffic.go), [ledger.go](../../ledger.go), [cli_monitor.go](../../cli_monitor.go) | Caddy 로그, 카운터, 재시작, 로그 교체와 터미널 보고 |
| [cli.go](../../cli.go), [cli_operations.go](../../cli_operations.go), [credentials.go](../../credentials.go), [cli_language.go](../../cli_language.go) | 명령, 운영, 메뉴, 토큰 갱신 및 언어 |
| [web](../../web), [locales](../../locales) | 패널, 계산기 및 10개 언어 |
| [packaging](../../packaging), [build.py](../../build.py) · [APT · 中文](../apt.md) | systemd 유닛, 설치 및 두 아키텍처 빌드 |
| [테스트](../../tests), [측정 방법](../benchmarks.md) | Ubuntu 설치, 업그레이드, 브라우저, CLI, 경로 설정 및 용량 |

**폐기 가능한 가상 머신에서만 실행하세요.** `tests/ubuntu.py` 는 사이트를 변경하고 서비스를 재시작합니다. `tests/cli_ubuntu.py` 와 `tests/rotate_live.py` 는 토큰을 교체합니다. `tests/upgrade.py` 는 업그레이드를 설치합니다. `tests/capacity.py` 는 사이트를 대량으로 만듭니다. `tests/monitor_guest.py` 와 `tests/rotation_guest.py` 는 제어된 트래픽을 만들고 패널을 재시작합니다. `tests/tunnel.py` 는 게시 및 검사를 실행할 수 있습니다. `SITEPILOT_DISPOSABLE=yes` 는 비어 있는 일회용 환경에서만 설정하세요. 운영 환경에서는 절대 실행하지 마세요.

[수동 구성 예시](../../examples/i18n/README.ko.md)는 Caddy의 경로 선택을 설명합니다. SitePilot 서버에서 같은 포트에 두 번째 Caddy를 실행하지 마세요.
