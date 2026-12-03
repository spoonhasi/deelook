# sdt-lab

CNC의 HMI 화면을 웹 브라우저에 다시 그리고, FANUC 서보·주축 고속 샘플링(FOCAS2 `cnc_sdt*`)을 직접 해 보는 프로그램입니다.
**[deemesh](https://github.com/spoonhasi/deemesh)를 쓰는 예제**이기도 합니다.

> **English** — sdt-lab redraws Fanuc CNC HMI screens in a web browser from values read through
> [deemesh](https://github.com/spoonhasi/deemesh), a free unified CNC interface (the same address means the same thing on
> FANUC, SIEMENS SINUMERIK and Mitsubishi controls). It also shows how to build what deemesh does not offer: FANUC
> high-speed servo/spindle sampling with FOCAS2 `cnc_sdt*` — every option of those calls, with the pitfalls measured on real
> CNCs. MIT-licensed: copy what you need. The call order, the pitfalls with what to do about each, notes for porting to
> other languages, and for each call a link to FANUC's reference page (as inventcom reproduces it) next to where the CNCs
> behaved otherwise are in [docs/cnc-sdt.md](docs/cnc-sdt.md) (Korean, with tables and pseudocode). The rest of this
> document is in Korean.

| 부분 | 보여 주는 것 | 어떻게 |
|---|---|---|
| **HMI 화면** (`/hmi`) | CNC 공통 인터페이스로 제어기 화면을 만드는 법 | 값은 전부 **deemesh-hub**에서 읽습니다(읽기 전용, 기계에 쓰는 경로 없음). deemesh는 FANUC·SIEMENS·Mitsubishi 등 여러 제어기를 같은 주소 체계로 다루는 공통 인터페이스입니다(무료). |
| **시계열 수집** (`/sampling`) | deemesh가 다루지 않는 FANUC 고속 샘플링을 **직접 만드는 법** | sdt-lab이 FOCAS2 라이브러리를 직접 불러 CNC에 연결합니다. 서보·주축 데이터, PMC 신호, O·N 번호, 트리거까지 `cnc_sdt*`의 모든 기능을 화면에서 써 보고 SQLite에 저장합니다. |

**무엇을 쓰면 되나**

- 여러 메이커 CNC의 상태·좌표·프로그램·알람 같은 값을 한 가지 방식으로 읽고 쓰고 싶다 → **deemesh**
- FANUC 서보·주축 파형(토크, 속도, 위치 편차 …)을 ms 단위로 모으고 싶다 → 이 저장소의 코드를 보고 직접 만드세요
  (MIT라 그대로 가져다 써도 됩니다). 호출 순서, 실기에서 부딪힌 함정과 할 일, 어디부터 볼지는
  **[docs/cnc-sdt.md](docs/cnc-sdt.md)**에 있습니다.

시계열 수집에는 FANUC의 FOCAS2 라이브러리(`cnc_sdt*`가 든 것)가 필요해서 sdt-lab은 **Windows 64비트와 Linux 32비트**로
나옵니다(그 함수가 든 라이브러리가 있는 조합). 라이브러리는 FANUC의 것이라 sdt-lab에 들어 있지 않습니다. **없어도 sdt-lab은
시작하고 HMI 화면은 그대로 됩니다.** 시계열 수집 화면만 무엇을 어디에 넣으면 되는지 안내하고, 넣은 뒤 다시 시작하면 수집이 됩니다.

## 지금 되는 것 (Fanuc 0i-F, NC Guide 기준 640×480)

화면은 웹의 MDI 키(POS, PROG, OFS/SET, MESSAGE, GRAPH, SYSTEM, PAGE↑↓)와 화면 아래 소프트키로 고릅니다.
고른 화면은 그 브라우저에만 적용되고 기계 화면은 바뀌지 않습니다.

| 화면 | 상태 |
|---|---|
| POS: ABSOLUTE / RELATIVE / ALL | 됨 (이동 중인 축 `*` 표시 포함) |
| PROG: PROGRAM | 됨 (실행 블록 하늘색, 버퍼에 읽힌 블록 파란색, BC) |
| OFS/SET: OFFSET (PAGE로 넘김), WORK | 됨 |
| MESSAGE: ALARM, MESSAGE | 됨. 알람이 뜨면 제어기처럼 ALARM 화면으로 넘어감 |
| 분할 화면 왼쪽 ABSOLUTE / RELATIVE / ALL | 됨 |
| 상태줄 `--EMG--`(빨강, 깜박임), `-RESET-`, `ALM`(빨강) | 됨 (시뮬레이터에서 확인) |
| PROG의 FOLDER·NEXT·CHECK, OFS/SET의 SETTING, SYSTEM, GRAPH, 알람 HISTRY | 틀만 있음 ("NOT AVAILABLE IN SDT-LAB") |

조작반:

- **Main Panel**: 램프 표시. `-lamps 1=ncguide`를 준 기계는 NC Guide 표준 조작반 래더의 PMC 출력(Y0~Y8)을 그대로 비추고, 아닌 기계는 deemesh의 공통 값(모드, 싱글 블록, 드라이 런, 블록 스킵, 머신 록, 사이클 시작/정지)으로 켭니다.
- **Sub Panel**: 비상정지(눌리면 `EMG`), 이송·주축 오버라이드 다이얼 위치.
- **MDI**: 화면을 고르는 키만 동작합니다.

deemesh로 읽을 수 없어 보여 주지 못하는 것: 키인 버퍼 입력, 제어기 확인 메시지(`START FROM MIDDLE OF PROG` 등), 알람 이력.

## 시계열 수집 (FOCAS2 샘플링)

deemesh-hub에 `nc_focas2_fanuc` 프로토콜로 등록된 기계는 모두 대상입니다(따로 지정하지 않음). 목적은 **`cnc_sdt*`로 할 수 있는 것을 전부 직접 써 보는 것**이라, 함수가 주는
선택지를 화면에 그대로 다 내놓았고, 설정마다 "이 설정이 부르는 FOCAS2 함수"와 인수를 보여 줍니다.

기계 목록과 접속 정보(IP·포트)는 허브의 `/machineList`에서 받지만, 수집 자체는 sdt-lab이 CNC에 직접 FOCAS2로 연결하므로
**허브 없이도 됩니다.**

- 허브에서 받은 Fanuc 기계 목록(IP·포트, 축 이름)은 데이터 폴더의 `sdt-lab.db`에 저장합니다. 허브에 연결이 안 되면 화면에
  알림을 띄우고 마지막으로 받은 목록으로 수집합니다. 허브 목록에서 빠진 기계는 다음에 목록을 받을 때 같이 빠집니다.
- 허브에 없는 기계는 기계 옆 **추가**에서 이름·IP·FOCAS2 포트로 직접 추가합니다(번호 `L1`, `L2`…, 이름을 비우면 그 번호).
  추가할 때 연결해서 축·주축 이름을 FOCAS2(`cnc_getpath`, `cnc_setpath`, `cnc_rdaxisname`, `cnc_rdspdlname`)로 읽으므로 기계가
  켜져 있어야 합니다. **변경**에서 이름을 바꾸고, 새 IP·포트로 옮기고(그 주소로 연결해 축 이름을 다시 읽음), 지웁니다. 지금
  IP·포트는 화면에 나오지 않습니다(바꿀 때만 새로 넣음). "축 이름을 CNC에서 읽기"는 허브 기계의 변경 창에도 있습니다(허브가
  꺼져 있고 저장된 이름이 없을 때 등). 이름은 세션 파일 이름에 들어가므로 IP를 넣지 않는 것이 좋습니다.
- 축 이름을 모르면 축은 번호(축1~32, S1~8)로 고릅니다.
- sdt-lab을 디메시와 다른 PC에서 돌리면 sdt-lab PC에서 CNC의 FOCAS2 포트로 직접 접속이 되어야 합니다.

| 방식 | 함수 | 할 수 있는 것 |
|---|---|---|
| 기본 | `cnc_sdtsetchnl` `cnc_sdtstartsmpl` `cnc_sdtreadsmpl` `cnc_sdtendsmpl` `cnc_sdtcancelsmpl` | 서보(0~46번)·주축(0~21번) 데이터. **종료할 때까지**(datanum -1) 또는 **점 수 지정**(다 모으면 CNC가 끝냄 → `cnc_sdtendsmpl`). **즉시** 또는 **블록 N이 실행될 때부터** 시작(그때까지 "시작 블록 대기") |
| 확장 | `cnc_sdtsetchnl2` `cnc_sdtstartsmpl2` `cnc_sdtreadsmpl2` `cnc_sdtendsmpl2` | 위에 더해 **PMC 신호**(비트 최대 16개를 한 채널에, 30i-B 이후의 새 소프트웨어는 바이트·워드)와 **CNC 정보**(O·N 번호, 계통별)를 같은 시간축으로. 늘 즉시 시작하고, 블록 N 실행이나 PMC 비트의 0→1·1→0 순간을 CNC가 **트리거**로 표시함(수집을 시작·종료시키지 않음). 종료할 때까지 또는 점 수 지정 |
| 현재값 | `cnc_sdtsetchnl` `cnc_sdtread1shot` | 수집 없이 서보·주축 데이터의 지금 값을 한 번(또는 1초마다) 읽기 |

- 주기: 서보 1 ms 또는 0.25 ms, 주축 1 ms, CNC 정보는 4 ms마다 갱신(1 ms 채널이면 같은 값 4번).
  0.25 ms 서보와 주축을 같이 모으면 "종료할 때까지"만 됩니다(CNC 제약). 점 수는 채널마다 그 주기로 모은 샘플 수라,
  0.25 ms로 2000점이면 0.5초에 끝납니다(실측).
- 값은 CNC가 주는 16비트 원시값입니다(물리 단위로 바꾸지 않음). 데이터별 환산은 화면의 단위 설명 참고.
  서보·주축은 부호 있는 값, PMC·CNC 정보는 부호 없는 값으로 다룹니다.
- 화면: 수집 중에는 최근 3초를 채널마다 차트로(PMC 비트는 신호별 파형), 트리거는 점선과 목록으로. 상태에는 읽기 호출 수,
  한 번에 오는 점 수, 호출 시간, 읽는 속도 대 CNC 샘플 속도, 밀릴 때 경고, FOCAS2 호출 기록(결과 코드 포함)이 나옵니다.
  기록된 세션은 **보기**로 전체를 차트로 보고(확대·이동, 트리거로 이동) **CSV**로 받습니다.
- 기록된 세션 목록: 높이가 정해진 칸 안에서 날짜별로 묶여(날짜 줄에 건수·크기) 펼친 날의 세션만 100건씩 불러옵니다.
  기간(오늘·7일·30일·전체)·상태·모든 기계로 거르고, 여러 개를 골라(날짜 줄로 그날 전부) **DB 받기 (zip)**와 **지우기**를
  한꺼번에 합니다. **오래된 세션 정리**는 N일보다 오래된 세션을 몇 건·몇 MB인지 먼저 보여 준 뒤 지웁니다(자동 삭제는 없음).
- **cnc_sdt\* 안내** 패널: 레퍼런스를 찾아보지 않아도 되도록 서보 0~46·주축 0~21·CNC 정보의 모든 데이터 종류를
  한국어 이름, 조건별 단위(시프트 0일 때), 권장 시프트, 비고와 함께 표로 보여 주고(찾기, 표에서 바로 채널 추가),
  PMC 주소 종류·경로, 주기·시프트·점 수 규칙, 오류 코드와 상세 번호, 지원 기종, sdt-lab 실측 내용을 정리해 둡니다.
  채널마다 고른 데이터의 단위 전부가 그 밑에 나오고, FOCAS2 오류 메시지에는 한국어 설명이 붙습니다.
- CSV: `time_ms`(첫 샘플부터), 채널마다 한 열(PMC 비트는 신호마다 0/1 한 열), PMC 트리거 없는 확장 수집이면 `pmc_stale` 열(PMC
  값이 앞 수집의 것일 수 있는 처음 8 ms가 1), 트리거가 있으면 `trigger` 열(그 시점의 비트).
- 저장: **수집 한 건 = SQLite 파일 하나**, 데이터 폴더(`data`, 기본 `sdt-lab-data`)의 `sessions\`에
  `20261014-163415_bench-31i_s12.db`처럼(시작 시각, 기계 이름, 세션 번호) 생깁니다. 파일 안에는 그 세션의 설정, 샘플(채널별 묶음),
  트리거만 있고 CNC의 IP·포트는 없습니다(기계 목록은 데이터 폴더의 `sdt-lab.db`에 따로).
  - **`sdt-lab.db`**(데이터 폴더): sdt-lab 내부용입니다. 세션 목록(각 세션 파일 정보의 사본), 지금까지 쓴 세션 번호,
    기계 목록(IP), 수집 화면이 맞춰 둔 설정(고른 목록·기계, 기계마다의 방식·주기·길이·트리거·채널)이 들어 있고 넘겨주지
    않습니다. 화면의 설정은 바꿀 때마다 저장되어 sdt-lab을 다시 시작하거나 HMI 화면에 갔다 와도, 다른 PC의 브라우저에서
    열어도 그대로 나옵니다. 세션 파일이 원본이라, 탐색기에서 세션 파일을 지우거나 넣으면 목록이
    따라가고(번호가 이미 쓰이는 파일은 목록에서 빠지고 로그에 남음), `sdt-lab.db`를 지워도 세션 파일로 목록이 다시 만들어집니다.
    (기계 목록과 직접 추가한 기계는 그때 다시 받거나 추가해야 합니다.)
  - 이름의 시각은 이 PC의 현지 시각, 파일 안의 시각(시작·끝·받은 시각)은 UTC(`2026-10-14T08:06:01.6065281Z`)입니다.
  - 세션 번호는 수집을 시작할 때마다 기계와 상관없이 1씩 늘고(화면의 #과 같음), 지운 세션의 번호도 다시 쓰지 않습니다.
  - **넘겨주기**: 화면의 세션 목록에서 **DB**를 누르면 그 파일을 그대로 받습니다. 끝난 세션의 파일은 혼자서 완전한
    파일(옆에 `-wal` 없음)이라 복사만 하면 됩니다. 수집 중인 세션은 끝난 뒤에 받습니다.
  - **지우기**: 목록의 **삭제**가 그 파일을 지웁니다. 공간이 바로 생깁니다.
  - **디스크 보호**: 데이터 폴더가 있는 디스크의 남은 공간이 `minfree`(기본 1GB)보다 적으면 새 수집을 시작하지 않고, 수집
    중이면 5초 안에 멈춰 "디스크 부족"으로 남깁니다. 저장(쓰기)이 실패하면 그 즉시 수집을 멈춥니다(데이터를 버리며 계속 읽지 않음).
    세션 목록 위에 남은 공간과 세션 파일 합계가 나옵니다.
  - 예전 판의 단일 DB(`sdt-lab-data/sampling.db`)는 처음 실행할 때 세션별 파일로 나누어 옮기고(세션 번호 유지), 샘플과
    트리거 수가 맞는지 확인한 뒤 지웁니다. 그 안의 기계 목록과 예전 `machines.json`은 `sdt-lab.db`로 옮깁니다.
  - 크기: 실측으로 샘플 하나에 약 2.5바이트(원시값 2바이트 + 저장 구조)라, 1 ms·8채널이면 시간당 약 70 MB(하루 약 1.7 GB),
    0.25 ms 서보 8채널이면 시간당 약 290 MB(하루 약 7 GB)입니다. FAT32 USB에서는 파일 하나가 4GB를 넘을 수 없습니다.
  - CSV는 DB보다 몇 배 크고, 엑셀은 104만 행까지라 1 ms 수집은 약 17분 분량까지만 엑셀로 열립니다.
- CNC 한 대에서 샘플링은 하나만 돌 수 있습니다. Servo Guide를 쓰는 중이면 CNC가 거부합니다. 다른 프로그램(다른 sdt-lab 등)이
  샘플링 중이면 sdt-lab은 그것을 끊지 않고 "다른 연결이 샘플링 중"으로 시작하지 않습니다(현재값 읽기도 같음).
  sdt-lab을 끄면(Windows 트레이 메뉴의 종료, Windows 로그오프·종료, Ctrl+C, Linux 서비스 중지) 진행 중인 샘플링을 모두 CNC에서 멈추고 나갑니다.
  작업 관리자 등으로 강제로 끝내면 그럴 수 없고, 실기(31i 벤치)에서는 그때 돌던 확장 수집이 CNC 전원을 껐다 켜야 풀립니다.
- 시작·종료·현재값 API는 `Content-Type: application/json` 요청만 받습니다(다른 사이트에서 폼으로 누르는 것을 막음).
  암호는 없습니다. 그래서 기본으로는 sdt-lab이 도는 PC에서만 접속을 받습니다(`listen = "127.0.0.1:8181"`). `listen = ":8181"`로
  다른 PC에 열면, 접속할 수 있는 사람은 누구나 어느 Fanuc 기계에서든 수집을 시작·종료하고 기계와 세션을 추가·삭제할 수 있습니다.

### FOCAS2에서 알아낸 것

레퍼런스에 없거나 레퍼런스와 다르게 동작하는 것은 [docs/cnc-sdt.md](docs/cnc-sdt.md)에 모았습니다. 함정 표, 호출 순서,
다른 언어로 옮길 때의 주의, 날짜·기계·횟수를 적은 실측 기록이 있습니다. 특히 놓치기 쉬운 것:

- 확장 수집은 끝나는 모든 길(읽기 실패, 예외, 프로그램 종료)에서 `cnc_sdtendsmpl2`로 닫습니다. 안 그러면 실기(31i 벤치)는
  CNC 전원을 껐다 켜야 풀립니다.
- 기본 수집의 읽기가 실패하면(늦게 읽어 `EW_BUFFER`) `cnc_sdtcancelsmpl`로 닫습니다. 레퍼런스가 말하는 `cnc_sdtendsmpl`은
  거절되고, 그대로 닫으면 실기(31i 벤치)의 샘플러가 멈춰 CNC 전원을 껐다 켜야 풀립니다.
- `cnc_sdtreadsmpl(2)`의 datanum은 워드 수가 아닙니다. 읽기 버퍼는 채널마다 datanum×4워드로 잡습니다(datanum워드면 0.25 ms
  채널이 버퍼 밖을 덮어씀).
- 시작 전 "정리"로 `cnc_sdtclrchnl`을 부르면 다른 연결의 샘플링이 끊깁니다. 채널 설정부터 부르고, 받아들여질 때만 지우고
  다시 설정합니다.
- PMC 비트 채널은 맨 뒤 채널로 보냅니다. 핸들은 만든 OS 스레드에서만 씁니다.

FOCAS2 라이브러리는 시작할 때 불러옵니다 (`-fwlib`, 없으면 실행 파일 옆).

| OS | 필요한 파일 (`-fwlib`로 지정, 기본은 실행 파일 옆) | 상태 |
|---|---|---|
| Windows 64비트 | `Fwlib64.dll` 7.3과 `fwlibe64.dll`을 한 폴더에 (이더넷 연결은 이 두 파일이면 됨) | 기본·확장·현재값 모두, 31i 벤치·NC Guide에서 확인 |
| Linux 32비트 | `libfwlib32.so.1.0.2`(x86) / ARM은 `1.0.1` | 기본·현재값 확인. **확장(`cnc_sdt*2`)은 이 라이브러리에 없어** 화면에서 꺼짐 |

라이브러리는 FANUC의 것이라 **저장소에 없습니다.** 구해서 [`fwlib/`](fwlib/README.md)의 플랫폼별 폴더에 넣으면(파일 이름·시험한 판·해시는 그 문서)
`build.sh`가 실행 파일 옆에 복사합니다.

- Windows는 `Fwlib64.dll` 7.3.0.1 + `fwlibe64.dll` 5.3.0.1(포트까지 연결을 가르는 판)로 시험했습니다. 이더넷 연결에는 이 두 파일이면
  되고, 기종별 DLL(`fwlib30i64.dll` 등)은 없어도 NC Guide 0i-F와 30i-B에서 기본·확장·현재값이 모두 됐습니다.
  `fwlibe64.dll`이 같은 폴더에 없으면 연결할 때 `EW_NODLL(-15)`입니다.
- Linux 판마다 다릅니다 (`nm -D` 로 확인, 2026-10-14):

  | 판 | 비트 | `cnc_sdt*` |
  |---|---|---|
  | FOCAS2 디스크 `FOCAS64/LINUX/X64` 의 `libfocas32.so.1.0.0` | 64 | 없음 (함수 335개) |
  | strangesast/fwlib 의 `libfwlib32-linux-x64.so.1.0.5` | 64 | 없음 |
  | FOCAS2 Library `Fwlib/Linux/x86/libfwlib32.so.1.0.2` | 32 (i386) | **있음** (함수 853개) |
  | FOCAS2 Library `Fwlib/Linux/arm/libfwlib32.so.1.0.1` | 32 (ARM) | **있음** |

  64비트 프로그램은 32비트 라이브러리를 불러올 수 없으므로, Linux에서 수집하려면 **32비트 sdt-lab**
  (`bin/sdt-lab-linux-386`, ARM은 `sdt-lab-linux-arm`)을 씁니다. 64비트 Linux에서도 그대로 돌아갑니다
  (2026-10-14 WSL Ubuntu 24.04 x86_64 + 31i 벤치: 서보 0.25 ms + 주축 1 ms 수집·CSV 확인).
  대상 PC에는 32비트 `libc`·`libstdc++`·`libgcc_s` 가 있어야 합니다. 64비트 Ubuntu 에서는 처음 한 번:

  ```bash
  sudo apt install -y libc6-i386 lib32stdc++6 lib32gcc-s1
  ```

  확인은 `ldd libfwlib32.so.1.0.2` 에서 `not found` 가 없으면 됩니다. 32비트 sdt-lab 자체도 이 라이브러리로 실행됩니다.
- Linux 판은 핸들을 쓰는 스레드에서 `cnc_startupprocess` 를 먼저 불러야 합니다. 다른 스레드에서 부르면 연결은 되지만
  그 핸들의 모든 호출이 `EW_HANDLE(-8)` 입니다 (실측). sdt-lab은 연결할 때마다 그 스레드에서 부르고, 끊을 때
  `cnc_exitthread` 로 정리합니다 (deemesh와 같은 방식).

## `cnc_sdt*`를 직접 만들 때

**[docs/cnc-sdt.md](docs/cnc-sdt.md)를 보세요.** 자기 프로그램(C#, Python, C …)에 FANUC 고속 샘플링을 넣으려는 개발자를 위한
문서입니다.

- 함정 한눈에 보기(함정 → 증상 → 할 일 → sdt-lab 코드 → 확인한 곳)
- 호출 순서(언어와 상관없는 의사코드)와 끝내는 법
- 함수별 레퍼런스와 실측: 함수마다 FANUC 레퍼런스 페이지 링크(독일 inventcom이 옮겨 둔 것)와, 실기에서 레퍼런스와 다르게
  동작한 것
- 다른 연결이 샘플링 중일 때 각 함수가 하는 일
- 다른 언어로 옮길 때: 구조체 배치, 버퍼 고정, 스레드
- sdt-lab 코드에서 어느 파일부터 볼지, 날짜·기계·횟수를 적은 실측 기록

sdt-lab의 수집 코드는 다른 프로그램에 옮겨 쓰기 쉽게 나뉘어 있고, 함정마다 코드 주석에 "왜"를 적어 두었습니다.

## 실행

설치가 없습니다. Windows와 Linux 모두 폴더 하나를 풀어 그 안의 실행 파일을 실행합니다(포터블). 판은
[GitHub Releases](https://github.com/spoonhasi/sdt-lab/releases)에 올립니다(Windows `.zip`, Linux `.tar.gz`). 소스에서
만들려면 [빌드](#빌드)를 보세요.

이 프로그램의 예전 이름은 **deelook**입니다. deelook을 쓰던 폴더에 새 실행 파일을 넣고 실행하면 `deelook.toml`,
`deelook-data`, 그 안의 `deelook.db`를 새 이름(`sdt-lab.toml`, `sdt-lab-data`, `sdt-lab.db`)으로 바꿔 그대로 이어 씁니다.

### Windows

`sdt-lab.exe` 하나에 화면(웹 UI)과 SQLite까지 들어 있고, 같은 폴더에 두는 것은 이것뿐입니다.

```
sdt-lab\
  sdt-lab.exe
  Fwlib64.dll, fwlibe64.dll   ← FANUC FOCAS2 (직접 구해 넣음, 이더넷 연결은 이 둘이면 됨)
  sdt-lab.toml          ← 설정 (없으면 처음 실행할 때 기본값으로 생김)
  sdt-lab-data\         ← sdt-lab이 쓰는 것 (처음 실행할 때 생김)
    sessions\                 ← 수집 한 건마다 .db 파일 하나 (넘겨줄 때는 그 파일만)
    sdt-lab.db                ← sdt-lab 내부용: 세션 목록, 세션 번호, 기계 목록과 IP, 수집 화면 설정 (넘겨주지 않음)
    sdt-lab.log               ← 로그 (5 MB를 넘으면 sdt-lab.log.1로 넘기고 새로 씀)
```

- **`sdt-lab.exe`를 더블클릭**하면 시작하고 브라우저에 도움말(`/`)이 열립니다. 거기서 HMI 화면·시계열 수집으로 갑니다.
- 창은 없고, **알림 영역(작업 표시줄 오른쪽)의 아이콘**(청록색 바탕에 흰 물결)으로 돕니다. Windows 11은 새 아이콘을 `^` 안에
  숨기니, 끌어서 작업 표시줄로 꺼내 두면 늘 보입니다. 처음 시작할 때 알림으로도 알려 줍니다.
  - 아이콘을 두 번 누르면 sdt-lab이 열리고, 마우스를 올리면 판 번호와 지금 수집 중인 기계 수가 나옵니다.
  - 오른쪽 메뉴: **sdt-lab 열기**, **시계열 수집**, **HMI 화면**, **로그 보기**, **데이터 폴더 열기**, **종료**.
  - **종료**: 수집 중인 기계가 있으면 먼저 묻고, 모든 CNC에서 수집을 멈춘 뒤 끝납니다. Windows 로그오프·종료 때도
    수집을 멈출 때까지 기다렸다가 끝납니다.
- 로그는 데이터 폴더의 `sdt-lab.log`에 남습니다(메뉴의 **로그 보기**).
- 설정 파일이 잘못됐거나 포트가 이미 쓰이는 등 시작하지 못하면, 그 이유를 메시지 상자로 보여 줍니다.
  FOCAS2 라이브러리가 없으면 시작은 하고, 시계열 수집 화면에 넣는 법이 나옵니다.
- 명령줄(cmd, PowerShell)에서 실행하면 로그가 그 창에도 나옵니다. 다만 그 창은 sdt-lab이 끝나기를 기다리지 않으니,
  끌 때는 트레이 메뉴의 **종료**를 씁니다.
- 설정은 `sdt-lab.toml`(TOML)입니다. 없으면 sdt-lab이 시작할 때 **지금 쓰이는 값(기본값)을 그대로 적은 파일**을 만들어 두니,
  그 값을 고치면 다음 실행부터 적용됩니다(내용: [`sdt-lab.example.toml`](sdt-lab.example.toml)). 지우면 다음 실행 때 기본값으로
  다시 생깁니다. 이름은 아래 옵션과 같고, 명령줄로 준 값이 우선합니다. `db`, `fwlib`의 상대 경로는 그 폴더 기준입니다.

  ```toml
  hub = "http://192.0.2.10:8080"
  listen = "127.0.0.1:8181"

  [lamps]
  1 = "ncguide"
  ```
- 수집 데이터는 어디서 실행하든 `sdt-lab.exe` 옆 `sdt-lab-data\`에 쌓입니다. 폴더를 통째로 옮기면 데이터도 따라갑니다.
- 기본으로는 이 PC의 브라우저에서만 열립니다(`listen = "127.0.0.1:8181"`). 다른 PC에서도 열려면 `listen = ":8181"`로
  바꿉니다. 그러면 처음 실행할 때 Windows 방화벽이 허용을 물을 수 있고, 암호가 없으니 같은 망의 누구나 수집을 다룰 수 있습니다.
- 인터넷에서 받은 서명 없는 실행 파일이라 SmartScreen이 막으면 "추가 정보 → 실행"을 누릅니다.

### Linux

x86 PC에서는 32비트 sdt-lab(`linux-386`)을 씁니다. 64비트 Ubuntu·Debian에서도 32비트 라이브러리만 있으면 돌아갑니다.

```bash
sudo apt install -y libc6-i386 lib32stdc++6 lib32gcc-s1   # 64비트 Ubuntu·Debian에서 처음 한 번
tar xzf sdt-lab-<판>-linux-386.tar.gz
cd sdt-lab-<판>-linux-386
./sdt-lab                                                  # 이 PC의 브라우저에서 http://localhost:8181/
```

- 설정 `sdt-lab.toml`과 데이터 `sdt-lab-data/`는 Windows처럼 실행 파일 옆에 있습니다. 브라우저는 열지 않습니다.
- FOCAS2 라이브러리 `libfwlib32.so.1.0.2`는 실행 파일 옆에 두거나, 시계열 수집 화면에서 올립니다(다시 시작하지 않아도 바로 씀).
- 로그는 터미널에 나옵니다. **Ctrl+C**로 끄면 모든 CNC에서 수집을 멈춘 뒤 끝납니다.
- 다른 PC에서도 열려면 `sdt-lab.toml`의 `listen`을 `":8181"`로 고칩니다(암호가 없으니 믿을 수 있는 망에서만).

PC가 켜질 때 늘 돌게 하려면 systemd 서비스를 직접 만듭니다. 예: 사용자 `lab`이 `/home/lab/sdt-lab`에 풀었을 때
`/etc/systemd/system/sdt-lab.service`:

```ini
[Unit]
Description=sdt-lab
Wants=network-online.target
After=network-online.target

[Service]
User=lab
ExecStart=/home/lab/sdt-lab/sdt-lab
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

`sudo systemctl daemon-reload && sudo systemctl enable --now sdt-lab`으로 켜고, 로그는 `journalctl -u sdt-lab`으로 봅니다.
서비스를 멈추면(SIGTERM) Ctrl+C처럼 수집을 멈추고 끝납니다.

예전 이름 deelook 0.1.0을 apt 저장소의 패키지(.deb)로 설치한 PC: 그 저장소는 없어졌으므로 `apt update`가 그 주소에서 실패합니다.
패키지를 지우면 서비스·설정·저장소 등록이 함께 없어집니다. 수집 데이터(`/var/lib/deelook`)와 사용자 `deelook`은 남습니다.

```bash
sudo cp -r /var/lib/deelook ~/sdt-lab/sdt-lab-data && sudo chown -R "$USER": ~/sdt-lab/sdt-lab-data   # 데이터를 이어 쓸 때 (deelook.db는 sdt-lab이 이름을 바꿈)
sudo apt purge deelook
sudo rm -rf /var/lib/deelook && sudo userdel deelook                                            # 필요 없으면
```

### 명령줄

```bash
bin/sdt-lab-windows-amd64/sdt-lab.exe -hub http://127.0.0.1:8080 -machine 2 -lamps 1=ncguide
```

브라우저에서 `http://localhost:8181/`을 엽니다(다른 PC에서 열려면 `-listen :8181`).

| 주소 | 내용 |
|---|---|
| `/`, `/help` | 도움말: 이 프로그램이 무엇이고 어떻게 쓰는지, 지금 상태(허브 연결, FOCAS2 라이브러리, 기계, 수집, 디스크), 설정, HTTP API. 브라우저에는 HTML, 그 밖(curl, 에이전트)에는 Markdown(`/help.md`는 늘 Markdown). 내용은 [`help.md`](help.md) |
| `/hmi` | HMI 화면. 기계는 화면 아래 메뉴에서 고르거나(주소도 따라 바뀜) 주소에 `/hmi?machine=2`, `/hmi?machine=bench-31i`. 없으면 `-machine` |
| `/sampling` | 시계열 수집 |

예전 주소도 열립니다: `/?machine=2`는 `/hmi?machine=2`로, `/#/sampling`은 `/sampling`으로 넘어갑니다.

| 옵션 | 기본값 | 설명 |
|---|---|---|
| `-config` | 실행 파일 옆 `sdt-lab.toml` | 설정 파일 (명령줄에서만). 안의 상대 경로는 그 파일의 폴더 기준. 예: `sdt-lab -config /srv/lab/sdt-lab.toml` |
| `-listen` | `127.0.0.1:8181` | 웹 서버 주소. 기본은 이 PC에서만, `:8181`이면 다른 PC에서도(암호 없음) |
| `-hub` | `http://127.0.0.1:8080` | deemesh-hub 주소. `""`이면 deemesh 없이(HMI 화면 없음, 시계열 수집은 직접 추가한 기계로). 페이지 오른쪽 위에서 바꾸거나 지우면 바로 적용되고 `sdt-lab.toml`에도 써짐 |
| `-machine` | (없음) | 주소에 machine이 없을 때 HMI 화면에 보여 줄 기계: machine_id 또는 이름. 없으면 허브 목록에서 번호가 가장 작은 FANUC 기계 |
| `-interval` | `1s` | 한 화면을 읽는 간격 |
| `-timeout` | `5s` | 한 번 읽을 때 허브 쪽 제한 시간 |
| `-lamps` | (없음) | PMC로 램프를 읽을 기계: `1=ncguide,13=ncguide` (`sdt-lab.toml`에서는 `[lamps]` 표) |
| `-fwlib` | 실행 파일 옆 `Fwlib64.dll` / `libfwlib32.so*`, 없으면 데이터 폴더의 `fwlib\` | FOCAS2 라이브러리 파일 (실행 파일과 같은 비트). 없을 때는 화면에서 올릴 수도 있음(시험한 판만) |
| `-data` | 실행 파일 옆 `sdt-lab-data` | 데이터 폴더: `sessions\`(수집 한 건마다 SQLite 파일), `sdt-lab.db`(목록·기계) |
| `-minfree` | `1GB` | 데이터 폴더 디스크의 남은 공간이 이보다 적으면 수집을 시작하지 않거나 멈춤 (`0`: 보지 않음) |
| `-open` | 탐색기에서(더블클릭으로) 실행했을 때만 | 시작하면 브라우저로 도움말(`/`) 열기 |
| `-version` | | 판 번호를 찍고 끝냄 |

- 보는 브라우저가 몇 개든 (기계, 화면)마다 허브를 한 번만 읽습니다. 화면을 바꾸면 그 화면에 필요한 값만 읽고, 아무도 보지 않으면 5초 뒤에 읽기를 멈춥니다.
- 허브와 다른 PC에서 돌리면 그 PC의 IP를 허브 설정 `allowed_ips_read`에 넣어야 합니다.

## 빌드

Node(npm)와 Go가 필요합니다.

```bash
./build.sh
```

`bin/` 아래에 대상마다 폴더가 생기고, 실행 파일과 그 대상의 FOCAS2 라이브러리, 라이선스(`LICENSE`,
`THIRD_PARTY_NOTICES.md`)가 함께 들어갑니다. 폴더째 복사해 실행하면 됩니다. 의존성을 바꿨으면 먼저 `./notices.sh`로 라이선스 고지를
다시 만듭니다.
판 번호는 [`VERSION`](VERSION)에 있고(`0.1.0`), 실행 파일·로그·도움말에 찍힙니다.

| 폴더 | 용도 |
|---|---|
| `sdt-lab-windows-amd64/` | Windows 64비트 |
| `sdt-lab-linux-386/` | Linux 32비트 (64비트 Linux에서도 32비트 `libc`·`libstdc++`·`libgcc_s`가 있으면 동작) |
| `sdt-lab-linux-arm/` | 32비트 ARM Linux (기기에서 시험하지 않음) |

새 판은 [`release.sh`](release.sh) 하나로 냅니다. `VERSION`을 올려 커밋하고, 빌드해서 대상마다 압축 파일(Windows `.zip`,
Linux `.tar.gz`)을 만든 뒤, `main`과 태그 `v<판>`을 푸시하고 [GitHub Releases](https://github.com/spoonhasi/sdt-lab/releases)에
올립니다(`gh` 필요). 압축 파일에는 실행 파일, 기본값 설정 파일, 라이선스만 넣습니다. `bin/` 폴더에 있는 FANUC 라이브러리,
쓰던 설정, 데이터는 넣지 않습니다.

```bash
./release.sh -n 0.2.0   # 시험: 커밋·푸시·올리기 없이 dist/에 압축 파일만 만들어 봄
./release.sh 0.2.0      # 냄
```

## 개발

```bash
cd web && npm ci && npm run build && cd ..                         # 처음 한 번: 화면을 web/dist로 (저장소에 없음)
go run . -fwlib fwlib/windows-x64/Fwlib64.dll -data sdt-lab-data   # 서버와 화면 (:8181)
```

- 화면은 `web/dist`가 실행 파일에 들어가 함께 나옵니다. 한 번 만들어 두면 실행하고 시험하는 데는 `go run` 한 줄이면 됩니다.
- `-fwlib`는 꼭 줍니다. `go run`의 실행 파일은 임시 폴더에 생겨서, "실행 파일 옆"에서는 라이브러리를 찾지 못합니다(수집이 안 됨).
- deemesh-hub의 1번 기계가 NC Guide면 `-lamps 1=ncguide`를 더합니다. HMI 화면의 조작반 램프를 NC Guide 표준 조작반 래더의
  PMC Y 신호로 켭니다(실제 기계는 래더가 달라 주지 않음).
- 화면 코드(`web/src`)를 고칠 때:

```bash
cd web && npm run dev     # 고치는 동안: 바로 반영되는 화면(Vite), /api와 /help는 :8181의 서버로 넘김
cd web && npm run build   # 다 고친 뒤: web/dist를 만듦. 안 하면 go run은 예전 화면을 넣음 (build.sh는 스스로 함)
```

FOCAS2 라이브러리는 저장소에 없으므로 먼저 [`fwlib/`](fwlib/README.md)에 넣습니다.

실제 CNC로 FOCAS 호출을 시험하는 테스트는 환경 변수를 줄 때만 돕니다.

> 시험은 sdt-lab과 같은 순서로 채널을 설정합니다([docs/cnc-sdt.md](docs/cnc-sdt.md) 함정 3). 다른 프로그램이 같은 CNC에서
> 샘플링 중이면 건드리지 않고 그 이유를 남기며 멈추고, 끝날 때는 자기가 설정한 채널만 지웁니다. 예외는 `FOCAS_CASE=recover`로,
> 죽은 시험의 뒷정리를 하려고 그 CNC의 샘플링을 끝내고 채널을 지우니 다른 프로그램이 샘플링하지 않을 때만 씁니다.

```bash
FOCAS_LIB=$PWD/fwlib/windows-x64/Fwlib64.dll FOCAS_HOST=192.0.2.10 FOCAS_PORT=8193 go test -count=1 -run TestSampling -v ./internal/focas/
```

- `FOCAS_LIB`는 절대 경로로 줍니다(테스트는 패키지 폴더에서 돕니다).
- 기능 하나씩은 `-run TestFeatures`에 `FOCAS_CASE`를 줍니다:
  `rate`, `datanum`, `others`, `mark`, `fixed`, `oneshot`, `seq`, `ext`, `readfail`, `recover`.
  - `readfail`(읽기 실패 뒤 무엇으로 닫는지)는 일부러 늦게 읽어 `EW_BUFFER`를 낸 뒤 `FOCAS_STEP=cancel|end|endcancel|none`으로
    닫고, 새 연결로 다시 수집해 봅니다. **`end`는 실기(31i 벤치)의 샘플러를 멈추게 했으니**, `end`와 (같은 상태로 닫는)
    `none`은 전원을 껐다 켤 수 있는 CNC에서만 씁니다.
  - `mark`(트리거가 찍히는 점)는 `FOCAS_PMC`(기본 `R9091.6`)와 `FOCAS_PERIOD=250|1000`으로 고릅니다.
  - `others`(다른 연결의 호출이 하는 일)는 `FOCAS_STEP=setchnl|setchnl2|clrchnl|end2|cancel|over|clearfirst|hold`로 고릅니다.
  - `ext`는 `FOCAS_EXT`(채널 순서, 기본 `servo,cnc,pmc`. `servo,pmc,cnc`면 함정 7을 재현), `FOCAS_PMC=Y0.4`, `FOCAS_POINTS`, `FOCAS_MS`(읽기 간격),
    `FOCAS_DUMP=1`(채널별 원시 워드)로 조절합니다.
- 다른 프로세스에서 함수 하나만 부르려면 `-run TestOneCall`에 `FOCAS_CALL=cancel|clrchnl|end2|setchnl|setchnl3`를 줍니다.
  앞뒤로 아무것도 부르지 않고 그 함수 하나만 부릅니다(`setchnl3`은 채널 3개를 설정한 채 끝나, 죽은 연결이 남긴 설정을 흉내 냄).
  `FOCAS_STEP=hold`로 샘플링 중인 다른 프로세스에 대고 쓰며, `cancel`·`clrchnl`은 그 샘플링에 영향을 줄 수 있습니다.

| 위치 | 내용 |
|---|---|
| `main.go` | HTTP 서버, 화면 스트림(SSE) |
| `desktop_windows.go` | Windows: 창 없이 트레이 아이콘(메뉴, 로그오프 처리), 로그 파일, 시작 오류 메시지 상자 |
| `help.go`, `help.md` | 도움말 페이지(`/`, `/help`): Markdown에 지금 상태를 넣어 브라우저에는 HTML로 |
| `internal/hub` | deemesh-hub 읽기 클라이언트 |
| `internal/live` | (기계, 화면)마다 폴링 하나, 구독자에게 분배 |
| `internal/screens/fanuc.go` | Fanuc 화면별로 읽을 deemesh 주소 |
| `internal/focas` | FOCAS2 호출 (샘플링 함수만, cgo 없이 Windows DLL·Linux .so를 실행 중에 불러옴) |
| `internal/sampling` | 수집 세션(기계마다 OS 스레드에 고정된 고루틴 하나), SQLite 저장, CSV, API |
| `web/src/sampling` | 시계열 수집 화면 |
| `web/src/screens/fanuc` | Fanuc 화면(SVG, 원본 픽셀 좌표), 화면 전환(`nav.svelte.ts`), 조작반(`panels/`) |

## 라이선스

[MIT](LICENSE). FANUC FOCAS2 라이브러리는 포함되어 있지 않으며 FANUC의 이용 조건을 따릅니다.

실행 파일에는 Go 라이브러리(SQLite 등)와 화면의 Svelte, JetBrains Mono 글꼴이 함께 들어 있어, 그 라이선스 고지를
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)에 모았습니다. `build.sh`가 실행 파일 옆에, `release.sh`가 압축 파일마다 넣고,
실행 중인 sdt-lab은 `/licenses`에서 보여 줍니다. 의존성을 바꾸면 `./notices.sh`로
다시 만듭니다(`go test`의 `TestNotices`가 맞는지 봅니다).
