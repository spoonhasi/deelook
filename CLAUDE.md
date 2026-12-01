# deelook: 개발을 이어받는 사람(과 Claude Code)을 위한 안내

deelook은 다른 개발자에게 **FANUC 고속 샘플링(FOCAS2 `cnc_sdt*`)의 예시와 시험 도구**를 주려고 만든 프로그램입니다.
동시에 deemesh(무료 CNC 공통 인터페이스)를 쓰는 예제이기도 합니다.

- **HMI 화면**(`/hmi`): deemesh-hub에서 읽은 값으로 Fanuc 화면을 다시 그립니다.
- **시계열 수집**(`/sampling`): deelook이 FOCAS2를 직접 불러 `cnc_sdt*`의 모든 기능을 쓰고 SQLite에 저장합니다.

사용자 문서는 [README.md](README.md)(한국어)와 [help.md](help.md)(실행 중 도움말 페이지)에 있습니다. 이 문서는
**규칙과 지금 상태**만 다루고, 나머지는 그 문서를 가리킵니다.

## 꼭 지킬 것 (공개 저장소, MIT)

- 사용자에게 하는 설명은 **한국어**로 합니다. 화면 문구와 문서도 한국어입니다. 코드 주석, 커밋 메시지, 로그는 영어입니다.
- **커밋하면 안 되는 것**:
  - FANUC 라이브러리(`.dll`, `.so*`): [fwlib/README.md](fwlib/README.md) 참고.
  - NC Guide 화면 캡처(`docs/reference/`, 로컬 전용).
  - `deelook-data/`, `deelook.toml`(실제 주소가 들어 있음).
  - 실제 CNC·벤치·시뮬레이터 PC의 IP와 포트.
  - 예시 주소는 `192.0.2.x`, `198.51.100.x`(문서용 주소)만 씁니다.
- **푸시하기 전에 검사합니다.**
  - 스테이징한 diff와 실행 파일을 비공개 목록과 대조합니다: `git diff --cached | grep -aF -f ~/.deelook-apt/forbidden.txt`.
    목록은 배포하는 PC에만 있고, 그 내용(주소)은 어디에도 적지 않습니다.
  - 바이너리가 섞이지 않았는지 봅니다: `git diff --cached --numstat | awk '$1=="-"'`.
- CNC의 host·port는 **브라우저와 API 응답에 절대 내보내지 않습니다.** 기계 편집 화면은 새 주소를 받기만 하고 지금 주소는 보여 주지 않습니다.
- deemesh로 기계에 **쓰지 않습니다**(HMI는 읽기 전용). 시험용 프로그램을 올리는 일 같은 것은 사용자가 요청할 때만 합니다.
- 사용자 데이터(세션, 설정)를 지우는 일은 먼저 묻습니다.
- 강제 푸시나 기록 고쳐 쓰기(`gh-pages` 포함)는 먼저 묻습니다. 일반 커밋과 푸시는 필요하다고 판단하면 해도 됩니다.

## 설계 원칙 (지금까지 사용자와 정한 것)

- **설정 파일**: `deelook.toml`(실행 파일 옆, 또는 `-config`)에는 **지금 쓰이는 실제 값**이 적힙니다.
  - 없으면 [deelook.example.toml](deelook.example.toml)로 만들어집니다. `TestSettingsTemplate`이 기본값과 같은지 지킵니다.
  - 실행 파일 옆에 `deelook.toml.default`가 있으면 그것을 대신 씁니다(Linux 패키지).
  - 화면에서 바꾸는 값(허브 주소)은 `setSetting`이 주석을 살린 채 그 줄만 바꿉니다.
- **데이터 폴더** `deelook-data/`:
  - `sessions/*.db`: 수집 한 건마다 SQLite 파일 하나. 넘겨줄 것은 이것입니다.
  - `deelook.db`: 내부용. 세션 목록, 기계 목록과 주소, `ui` 표(화면 설정).
  - `fwlib/`: 화면에서 올린 FOCAS2 라이브러리.
- **deemesh-hub는 없어도 됩니다.** 허브 주소가 `""`이면 HMI는 꺼지고, 시계열 수집은 IP로 직접 추가한 기계로 합니다.
- **화면이 흔들리지 않게 합니다.**
  - 모드나 목록이 바뀌어도 컨트롤은 자리에 그대로 둡니다. 숨길 때는 `visibility: hidden`을 씁니다.
  - 안내는 한 줄로 쓰고, 긴 설명은 "?" 버튼 모달로 뺍니다.
  - 컨트롤 높이는 32px로 맞춥니다.
- FOCAS2 라이브러리 업로드는 **라이브러리가 없을 때만** 받습니다. SHA-256 허용 목록(`internal/sampling/library.go`)에 있는 파일만 받습니다.
- 화면 상태(채널 구성 등)는 서버의 `deelook.db`에 저장합니다(`GET/PUT /api/ui/{key}`). 재시작해도, 다른 탭을 다녀와도 그대로입니다.
- **HTTP 라우트**: Go 1.22 `ServeMux` 패턴이 겹치면 등록할 때 panic이 납니다. 라우트를 추가하면 `TestRoutes`가 잡습니다.

## FOCAS2에서 알아낸 것

README의 ["실측으로 알게 된 것"](README.md#실측으로-알게-된-것)과 `internal/sampling/types.go`의 주석에 모아 두었습니다.
새로 확인한 사실은 날짜와 함께 거기에 더합니다. 자주 걸리는 것:

- 책갈피("트리거")는 수집을 시작하거나 멈추지 않습니다. 시작할 때 이미 1인 신호는 표시되지 않습니다.
- PMC 비트 채널은 CNC에 맨 뒤로 보냅니다. 앞에 두면 데이터가 밀립니다.
- 점 수를 정한 확장 수집은 끝이 0으로 옵니다. 그래서 16점 더 요청하고 버립니다(`endPad`).
- O/N 번호 채널은 다음 블록이 시작될 때까지 0입니다.
- Linux 32비트 라이브러리(`libfwlib32.so.1.0.2`)에는 `cnc_sdt*2`(확장)가 없습니다. 핸들을 쓰는 스레드마다 `cnc_startupprocess`가 필요합니다.

## 개발 환경과 명령

Go 1.25(`GOTOOLCHAIN=local`), Node 24, Svelte 5(runes), Vite. Windows에서는 Git Bash로 작업합니다.

```bash
go vet ./... && go test ./...                # 실제 CNC가 필요한 테스트는 환경 변수를 줄 때만 돔 (README "개발")
cd web && npm run build                      # 화면 → web/dist (Go가 embed)
cd web && npm run dev                        # 화면 개발 서버, /api는 :8090으로
go run . -data deelook-data                  # 서버 (:8090); .claude/launch.json 의 "deelook"
./build.sh                                   # bin/ 아래 windows-amd64, linux-386, linux-arm
./package-deb.sh                             # dist/deelook_<VERSION>_i386.deb
./release.sh -n 0.1.1                        # 배포 시험 (커밋·푸시 없음, dist/apt-try)
./release.sh 0.1.1                           # 배포
```

- 이 개발 PC는 Node를 fnm으로 씁니다: `eval "$(fnm env)" && fnm use 24 && ...`.
- **nfpm은 v2.46.3에 고정**했습니다. v2.47 이상은 Go 1.26.4 이상이 필요합니다.
- 실행 중인 `bin/.../deelook.exe` 위로 빌드해도 됩니다. Git Bash의 `rm`이 쓰고 있는 exe를 휴지통으로 옮깁니다.
- **WSL**(Ubuntu-24.04)에서 apt 도구를 쓰고 패키지를 시험합니다.
  - WSL에 경로를 넘길 때는 `MSYS_NO_PATHCONV=1 wsl.exe ... bash /mnt/c/...`로 부릅니다. 복잡한 `bash -c` 문자열은 따옴표가 깨지니 스크립트 파일로 넘깁니다.
  - WSL은 mirrored 네트워크라 포트를 Windows와 같이 씁니다. 시험한 deelook 서비스를 켜 두면 Windows deelook의 8090과 부딪힙니다.

## 구조

README의 ["개발"](README.md#개발) 표에 디렉터리별 설명이 있습니다. 그 뒤에 더해진 것:

| 위치 | 내용 |
|---|---|
| `portable.go` | 설정 파일 읽기, 기본값 파일 쓰기, 옵션 정의 |
| `hubsetting.go` | 허브 주소 바꾸기 API(`/api/hub`)와 설정 파일 한 줄 고치기 |
| `internal/sampling/library.go` | FOCAS2 라이브러리 업로드(허용 목록), 실행 중에 불러오기 |
| `internal/sampling/sessions.go`, `zip.go` | 세션 목록 거르기, 날짜별 요약, 여러 건 지우기와 zip |
| `internal/sampling/ui.go` | 화면 상태 저장(`ui` 표) |
| `web/src/lib/` | 공통 컴포넌트: 모달, "?" 도움말 버튼, 허브 주소 칩 |
| `VERSION` | 판 번호. `build.sh`가 실행 파일(`-version`, 로그, 도움말)과 패키지에 넣음 |
| `packaging/linux/` | `.deb` 구성(nfpm), systemd 서비스, 설치 스크립트, apt 저장소 스크립트·페이지·공개키 |
| `release.sh` | 새 판 배포: 빌드 → 검사 → apt 저장소에 추가·서명 → `main`·`gh-pages`·태그 함께 푸시 |

## 배포

- **Windows**는 포터블만 씁니다(`bin/deelook-windows-amd64`를 폴더째). 업데이트 기능은 없습니다.
- **Linux**(x86, 32비트 패키지)는 apt 저장소 <https://spoonhasi.github.io/deelook/>에서 받습니다.
  - 저장소는 이 저장소의 `gh-pages` 브랜치이고, 로컬에서는 `dist/apt` worktree로 다룹니다.
  - 패키지가 저장소 등록 파일과 공개키를 함께 설치하므로, 그다음부터는 `apt update && apt upgrade`로 받습니다.
  - 설치 위치: `/opt/deelook`, `/etc/deelook/deelook.toml`, 데이터 `/var/lib/deelook`, 서비스 `deelook`.
- **서명 키는 배포하는 PC의 WSL에만 있습니다**(`~/.gnupg-deelook-apt`). 공개키는 `packaging/linux/deelook-archive-keyring.asc`입니다.
  - 키가 없는 PC에서는 `release.sh`가 서명하지 못합니다. 키 백업과 비공개 문자열 목록(`forbidden.txt`)은 저장소 밖에 있습니다.

## 지금 상태와 다음 할 일 (2026-12-01)

- **0.1.0을 배포했습니다**(2026-10-22, apt 저장소). WSL에서 설치 → 서비스 → 라이브러리 업로드 → 수집 → 재설치·삭제·purge를 확인했습니다.
  0.1.0 → 0.1.1 업그레이드는 시험 저장소(`release.sh -n`)로만 확인했습니다.
- **다음 판(0.1.1)에 이미 들어간 것**: 패키지 의존성 `libgcc-s1 | libgcc1`(Ubuntu 18.04·Debian 10 대응).
- **다음 판을 낼 때 할 일: 실제 저장소로 업그레이드 시험.**
  1. 0.1.0이 설치된 PC를 준비합니다.
  2. `./release.sh 0.1.1`로 배포합니다.
  3. 그 PC에서 `apt update && apt upgrade`를 합니다.
  4. 설정·세션·라이브러리가 남는지, 서비스가 새 판으로 다시 시작하는지 봅니다.
- 사용자가 실제 64비트 Linux PC에 설치해 보려는 중입니다. 결과는 아직 듣지 못했습니다.
- **남은 것**:
  - HMI의 틀만 있는 화면: PROG FOLDER·NEXT·CHECK, OFS/SET SETTING, SYSTEM, GRAPH, 알람 이력. README "지금 되는 것" 참고.
  - `linux-arm`은 빌드만 되고 기기에서 시험하지 않았습니다. arm 패키지도 없습니다.
  - `gh-pages`는 판마다 약 5.4 MB씩 커집니다. 판이 많이 쌓이면 오래된 판을 정리하는 방법을 사용자와 정합니다.
