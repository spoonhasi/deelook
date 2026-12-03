# sdt-lab: 개발을 이어받는 사람(과 Claude Code)을 위한 안내

sdt-lab은 다른 개발자에게 **FANUC 고속 샘플링(FOCAS2 `cnc_sdt*`)의 예시와 시험 도구**를 주려고 만든 프로그램입니다.
동시에 deemesh(무료 CNC 공통 인터페이스)를 쓰는 예제이기도 합니다. 2026-12-03까지 이름은 **deelook**이었습니다(아래 "지금 상태").

- **HMI 화면**(`/hmi`): deemesh-hub에서 읽은 값으로 Fanuc 화면을 다시 그립니다.
- **시계열 수집**(`/sampling`): sdt-lab이 FOCAS2를 직접 불러 `cnc_sdt*`의 모든 기능을 쓰고 SQLite에 저장합니다.

사용자 문서는 [README.md](README.md)(한국어)와 [help.md](help.md)(실행 중 도움말 페이지)에 있습니다. 이 문서는
**규칙과 지금 상태**만 다루고, 나머지는 그 문서를 가리킵니다.

## 꼭 지킬 것 (공개 저장소, MIT)

- 사용자에게 하는 설명은 **한국어**로 합니다. 화면 문구와 문서도 한국어입니다. 코드 주석, 커밋 메시지, 로그는 영어입니다.
- **커밋하면 안 되는 것**:
  - FANUC 라이브러리(`.dll`, `.so*`): [fwlib/README.md](fwlib/README.md) 참고.
  - NC Guide 화면 캡처(`docs/reference/`, 로컬 전용).
  - `sdt-lab-data/`, `sdt-lab.toml`(실제 주소가 들어 있음).
  - 실제 CNC·벤치·시뮬레이터 PC의 IP와 포트.
  - 예시 주소는 `192.0.2.x`, `198.51.100.x`(문서용 주소)만 씁니다.
- **푸시하기 전에 검사합니다.**
  - 스테이징한 diff와 실행 파일을 비공개 목록과 대조합니다: `git diff --cached | grep -aF -f ~/.sdt-lab/forbidden.txt`.
    목록은 배포하는 PC에만 있고(deelook 때 경로는 `~/.deelook-apt/forbidden.txt`), 그 내용(주소)은 어디에도 적지 않습니다.
    `release.sh`도 압축 파일에 넣을 것을 이 목록과 대조합니다(`SDT_LAB_FORBIDDEN`).
  - 바이너리가 섞이지 않았는지 봅니다: `git diff --cached --numstat | awk '$1=="-"'`.
- CNC의 host·port는 **브라우저와 API 응답에 절대 내보내지 않습니다.** 기계 편집 화면은 새 주소를 받기만 하고 지금 주소는 보여 주지 않습니다.
- deemesh로 기계에 **쓰지 않습니다**(HMI는 읽기 전용). 시험용 프로그램을 올리는 일 같은 것은 사용자가 요청할 때만 합니다.
- 사용자 데이터(세션, 설정)를 지우는 일은 먼저 묻습니다.
- 강제 푸시나 기록 고쳐 쓰기는 먼저 묻습니다. 일반 커밋과 푸시는 필요하다고 판단하면 해도 됩니다.

## 설계 원칙 (지금까지 사용자와 정한 것)

- **설정 파일**: `sdt-lab.toml`(실행 파일 옆, 또는 `-config`)에는 **지금 쓰이는 실제 값**이 적힙니다.
  - 없으면 [sdt-lab.example.toml](sdt-lab.example.toml)로 만들어집니다. `TestSettingsTemplate`이 기본값과 같은지 지킵니다.
  - 화면에서 바꾸는 값(허브 주소)은 `setSetting`이 주석을 살린 채 그 줄만 바꿉니다.
  - 예전 이름의 `deelook.toml`, `deelook-data`, `deelook.db`는 처음 실행할 때 새 이름으로 바꿉니다(`renameOld`, `portable.go`).
    그래서 코드에 `deelook`이 남은 곳(그것과 옛 판의 `deelook-machines.json`)은 일부러 둔 것입니다.
- **데이터 폴더** `sdt-lab-data/`:
  - `sessions/*.db`: 수집 한 건마다 SQLite 파일 하나. 넘겨줄 것은 이것입니다.
  - `sdt-lab.db`: 내부용. 세션 목록, 기계 목록과 주소, `ui` 표(화면 설정).
  - `fwlib/`: 화면에서 올린 FOCAS2 라이브러리.
- **기본은 이 PC에서만 접속을 받습니다**(`listen = "127.0.0.1:8181"`, 2026-12-03 사용자 결정). 암호가 없어 접속하는 누구나
  수집을 시작·종료하고 기계·세션을 지울 수 있으므로, 다른 PC에 여는 것(`":8181"`)은 사용자가 고릅니다.
  포트 8181도 같은 날 사용자가 정했습니다(흔한 8090 대신). deelook으로 쓰던 설정 파일에는 그때 값(`8090`)이 그대로 남습니다.
- **deemesh-hub는 없어도 됩니다.** 허브 주소가 `""`이면 HMI는 꺼지고, 시계열 수집은 IP로 직접 추가한 기계로 합니다.
- **화면이 흔들리지 않게 합니다.**
  - 모드나 목록이 바뀌어도 컨트롤은 자리에 그대로 둡니다. 숨길 때는 `visibility: hidden`을 씁니다.
  - 안내는 한 줄로 쓰고, 긴 설명은 "?" 버튼 모달로 뺍니다.
  - 컨트롤 높이는 32px로 맞춥니다.
- **용어는 FANUC 이름을 씁니다.** `cnc_sdtstartsmpl2`가 표시하는 순간은 "트리거"라고 씁니다(2026-12-03 사용자 결정, 그 전에는
  화면에서 "책갈피"). 수집을 시작·종료하지 않는다는 것은 설명에서 밝힙니다.
- FOCAS2 라이브러리 업로드는 **라이브러리가 없을 때만** 받습니다. SHA-256 허용 목록(`internal/sampling/library.go`)에 있는 파일만 받습니다.
- 화면 상태(채널 구성 등)는 서버의 `sdt-lab.db`에 저장합니다(`GET/PUT /api/ui/{key}`). 재시작해도, 다른 탭을 다녀와도 그대로입니다.
- **HTTP 라우트**: Go 1.22 `ServeMux` 패턴이 겹치면 등록할 때 panic이 납니다. 라우트를 추가하면 `TestRoutes`가 잡습니다.

## FOCAS2에서 알아낸 것

[docs/cnc-sdt.md](docs/cnc-sdt.md)에 모아 두었습니다: 함정 표(함정 → 증상 → 할 일 → 코드 → 확인한 곳), 호출 순서, 다른 언어로
옮길 때, 실측 기록. README에는 요약과 링크만 둡니다. 새로 확인한 사실은 날짜·기계·횟수와 함께 그 문서의 "실측 기록"에 더하고,
함정이면 표에도 넣습니다. 같은 내용이 화면의 `cnc_sdt*` 안내 패널(`web/src/sampling/Reference.svelte`, `reference.ts`)과
코드 주석에도 있으니 함께 맞춥니다. 문서에 기계 주소는 쓰지 않고 "31i 벤치", "연구소의 다른 FANUC 기계"로 부릅니다.

**레퍼런스 링크**(2026-12-03 사용자 결정): inventcom이 옮겨 둔 FANUC 레퍼런스에 링크합니다.
`https://www.inventcom.net/fanuc-focas-library/motor/<함수>`(사이트의 함수 목록 표에는 없는 주소, 2026-03-24 판), 핸들은
`general/handle`, 반환 코드는 `general/errcode`. 제3자 사이트이고 저작권은 FANUC에 있으므로 링크만 걸고 글은 옮기지 않으며(한국어
요약만), 그렇다고 밝힙니다. 링크는 docs의 "함수별 레퍼런스와 실측", `reference.ts`의 `FUNCTIONS`, `focas.go` 주석에 있으니
주소가 바뀌면 셋을 함께 고칩니다. 자주 걸리는 것:

- 확장 수집은 끝나는 모든 길에서 `cnc_sdtendsmpl2`로 닫습니다. 안 그러면 실기는 CNC 전원을 껐다 켜야 풀립니다.
- 기본 수집의 읽기가 실패하면 `cnc_sdtcancelsmpl`로 닫습니다. 레퍼런스의 `cnc_sdtendsmpl`은 `EW_REJECT`이고, 그대로 닫으면
  31i 벤치의 샘플러가 멈춰 전원을 껐다 켜야 풀렸습니다(함정 22). 그래서 `FOCAS_CASE=readfail`의 `end`는 함부로 돌리지 않습니다.
- 읽기 버퍼는 채널마다 datanum×4워드입니다(`wordsPerPoint`). `cnc_sdtreadsmpl`의 datanum은 워드 수가 아닙니다.
- 시작 전 정리로 `cnc_sdtclrchnl`·`cnc_sdtcancelsmpl`을 부르지 않습니다(다른 연결의 샘플링을 끊음). 설정부터 시도합니다(`claim`).
- 트리거는 수집을 시작하거나 멈추지 않습니다. 시작할 때 이미 1인 신호는 표시되지 않습니다. 트리거가 표시된 읽기는 그 순간
  바로 앞에서 끝나므로, 트리거 위치는 다음 읽기의 첫 점입니다(`mark(trg, read0, …)`).
- PMC 비트 채널은 CNC에 맨 뒤로 보냅니다. 앞에 두면 데이터가 밀립니다.
- 점 수를 정한 확장 수집은 끝이 0으로 옵니다. 그래서 16점 더 요청하고 버립니다(`endPad`).
- O/N 번호 채널은 다음 블록이 시작될 때까지 0입니다.
- Linux 32비트 라이브러리(`libfwlib32.so.1.0.2`)에는 `cnc_sdt*2`(확장)가 없습니다. 핸들을 쓰는 스레드마다 `cnc_startupprocess`가 필요합니다.

## 개발 환경과 명령

Go 1.25(`GOTOOLCHAIN=local`), Node 24, Svelte 5(runes), Vite. Windows에서는 Git Bash로 작업합니다.

```bash
go vet ./... && go test ./...                # 실제 CNC가 필요한 테스트는 환경 변수를 줄 때만 돔 (README "개발")
cd web && npm run build                      # 화면 → web/dist (Go가 embed)
cd web && npm run dev                        # 화면을 고치는 동안만: 바로 반영되는 화면, /api·/help는 :8181로
go run . -fwlib fwlib/windows-x64/Fwlib64.dll -data sdt-lab-data   # 서버 (:8181), 콘솔 창과 함께; .claude/launch.json 의 "sdt-lab"
                                             # go run의 실행 파일은 임시 폴더라 -fwlib 없이는 라이브러리를 못 찾음(수집 안 됨)
                                             # build.sh 뒤의 창 없는 exe(트레이)는 launch.json 의 "sdt-lab-tray"
./notices.sh                                 # THIRD_PARTY_NOTICES.md 다시 만들기 (의존성을 바꾸면; TestNotices가 잡음)
./build.sh                                   # bin/ 아래 windows-amd64, linux-386, linux-arm
./release.sh -n 0.2.0                        # 배포 시험: dist/에 압축 파일만 (커밋·푸시·올리기 없음)
./release.sh 0.2.0                           # 배포: VERSION 커밋, 태그, 푸시, GitHub Releases에 올리기 (gh 필요)
```

- 이 개발 PC는 Node를 fnm으로 씁니다: `eval "$(fnm env)" && fnm use 24 && ...`.
- 실행 중인 `bin/.../sdt-lab.exe` 위로 빌드해도 됩니다. Git Bash의 `rm`이 쓰고 있는 exe를 휴지통으로 옮깁니다.
- Linux 빌드는 **WSL**(Ubuntu-24.04)에서 시험합니다.
  - WSL에 경로를 넘길 때는 `MSYS_NO_PATHCONV=1 wsl.exe ... bash /mnt/c/...`로 부릅니다. 복잡한 `bash -c` 문자열은 따옴표가 깨지니 스크립트 파일로 넘깁니다.
  - WSL은 mirrored 네트워크라 포트를 Windows와 같이 씁니다. WSL에서 sdt-lab을 켜 두면 Windows sdt-lab의 8181과 부딪힙니다.
  - Git Bash에서는 Linux 실행 파일에 실행 권한이 보이지 않습니다. 그래서 `release.sh`는 tar에 실행 파일만 0755로 따로 넣습니다.

## 구조

README의 ["개발"](README.md#개발) 표에 디렉터리별 설명이 있습니다. 그 뒤에 더해진 것:

| 위치 | 내용 |
|---|---|
| `portable.go` | 설정 파일 읽기, 기본값 파일 쓰기, 옵션 정의 |
| `desktop_windows.go` | Windows: 창 없이 트레이 아이콘(메뉴, `WM_ENDSESSION`에서 수집을 멈출 때까지 기다림), 로그 파일 `sdt-lab.log`, 시작 오류 메시지 상자. 다른 OS는 `desktop_other.go`(빈 것) |
| `hubsetting.go` | 허브 주소 바꾸기 API(`/api/hub`)와 설정 파일 한 줄 고치기 |
| `internal/sampling/library.go` | FOCAS2 라이브러리 업로드(허용 목록), 실행 중에 불러오기 |
| `internal/sampling/sessions.go`, `zip.go` | 세션 목록 거르기, 날짜별 요약, 여러 건 지우기와 zip |
| `internal/sampling/ui.go` | 화면 상태 저장(`ui` 표) |
| `web/src/lib/` | 공통 컴포넌트: 모달, "?" 도움말 버튼, 허브 주소 칩 |
| `VERSION` | 판 번호. `build.sh`가 실행 파일(`-version`, 로그, 도움말)에, `release.sh`가 압축 파일 이름과 태그에 씀 |
| `docs/cnc-sdt.md` | `cnc_sdt*`를 직접 만드는 개발자용: 함정 표, 호출 순서, 다른 언어로 옮길 때, 실측 기록 |
| `notices.sh`, `THIRD_PARTY_NOTICES.md`, `licenses.go` | 실행 파일·화면에 들어가는 오픈소스의 라이선스 고지: 만들기, 그 결과, `/licenses` 페이지 |
| `release.sh` | 새 판 배포: 빌드 → 대상마다 압축 파일(실행 파일, 기본값 설정, 라이선스만) → 비공개 목록 검사 → `main`·태그 푸시 → GitHub Releases |

## 배포

설치 없이 폴더째 쓰는 것(포터블)만 있습니다. 판은 GitHub Releases에 압축 파일로 올립니다(2026-12-03 사용자 결정: 시험용
프로그램이라 apt 저장소·`.deb`·서비스 설치는 두지 않음). 업데이트 기능은 없습니다.

- **Windows**: `sdt-lab-<판>-windows-amd64.zip`. 창 없는 exe(`-H windowsgui`)로 알림 영역의 트레이 아이콘으로 돕니다.
- **Linux**: `sdt-lab-<판>-linux-386.tar.gz`(x86, 32비트, 64비트 Linux에서도 됨), `linux-arm`(시험 안 함). 터미널에서 돌고,
  늘 켜 두려면 사용자가 systemd 서비스를 직접 만듭니다(README "Linux"에 예).
- 압축 파일에는 `bin/` 폴더가 아니라 새로 모은 것만 넣습니다. `bin/`에는 FANUC 라이브러리, 쓰던 설정(실제 주소), 데이터가 있을 수 있습니다.

## 지금 상태와 다음 할 일 (2026-12-03)

- **이름을 deelook에서 sdt-lab으로 바꿨습니다**(2026-12-03 사용자 결정: 디템 제품처럼 보이지 않고, 공부·시험용이라는 성격이
  드러나게). 같은 날 apt 저장소와 `.deb` 패키지를 없앴습니다.
  - GitHub 저장소 이름을 `spoonhasi/deelook`에서 `spoonhasi/sdt-lab`으로 바꿨고(옛 주소는 GitHub가 넘겨 줌), `gh-pages`
    브랜치(apt 저장소)를 지워 Pages 사이트도 내려갔습니다. 다른 PC의 클론은 `git remote set-url origin git@github.com:spoonhasi/sdt-lab.git`.
  - deelook 0.1.0은 apt 저장소로 배포했었습니다(2026-10-22). 그 PC에서 지우는 법은 README "Linux"에 있습니다.
  - 이 개발 PC의 `deelook-data`는 `sdt-lab-data`로 옮겼습니다. 다른 PC의 저장소 폴더에는 아직 `deelook-data`가 있을 수 있어
    `.gitignore`에 옛 이름도 둡니다.
- **새 이름으로 낸 판은 아직 없습니다.** 첫 판의 번호는 사용자와 정합니다(`VERSION`은 0.1.0).
- 사용자가 실제 64비트 Linux PC에서 돌려 보려는 중입니다. 결과는 아직 듣지 못했습니다.
- **남은 것**:
  - HMI의 틀만 있는 화면: PROG FOLDER·NEXT·CHECK, OFS/SET SETTING, SYSTEM, GRAPH, 알람 이력. README "지금 되는 것" 참고.
  - `linux-arm`은 빌드만 되고 기기에서 시험하지 않았습니다.
