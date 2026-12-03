# `cnc_sdt*` 직접 만들기: 호출 순서와 함정

FANUC 서보·주축 고속 샘플링(FOCAS2 `cnc_sdt*`)을 자기 프로그램(C#, Python, C …)에 넣으려는 개발자를 위한 문서입니다.
FANUC 레퍼런스에 없거나 레퍼런스와 다르게 동작해서 sdt-lab이 실기에서 부딪힌 것을 모았습니다.

- 바쁘면 [함정 한눈에 보기](#함정-한눈에-보기)와 [호출 순서](#호출-순서)만 보면 됩니다.
- 함수 하나를 찾아왔다면 [함수별 레퍼런스와 실측](#함수별-레퍼런스와-실측)을 봅니다. 레퍼런스 페이지 링크도 거기 있습니다.
- 다른 언어로 옮긴다면 [다른 언어로 옮길 때](#다른-언어로-옮길-때)도 봅니다.
- 근거(날짜, 기계, 횟수)는 맨 아래 [실측 기록](#실측-기록)에 있습니다.

## 시험한 곳과 용어

**시험한 곳**

| 이름 | 무엇 |
|---|---|
| 31i 벤치 | 연구소의 FANUC 30i-B 실기 시험대. 이 문서의 "실기"는 주로 이것 |
| 연구소의 다른 FANUC 기계 둘 | 생산 기계 두 대(하나는 31i-B5). 함께 확인한 항목에만 적음 |
| NC Guide | FANUC의 0i-F 시뮬레이터. 서보가 없어 서보 값은 0 |
| 라이브러리 | Windows는 `Fwlib64.dll` 7.3(일부 6.9), Linux는 32비트 `libfwlib32.so.1.0.2`. 둘 다 FANUC FOCAS2 Library(품번 A08B-9010-J555, 코드 주석의 "J555") |

**레퍼런스**

- 정본은 FOCAS2 라이브러리와 함께 오는 FANUC 매뉴얼입니다.
- 인터넷에서는 독일 회사 inventcom이 FANUC 레퍼런스를 옮겨 둔 [Fanuc Focas Library](https://www.inventcom.net/fanuc-focas-library/general/fwlib32)를
  볼 수 있습니다. 저작권은 FANUC에 있고, sdt-lab과는 관계없는 사이트입니다. 이 문서에서 "레퍼런스"는 이 페이지들이고, 링크만 걸고
  내용은 옮기지 않습니다(필요한 것만 한국어로 요약).
  - `cnc_sdt*` 11개는 `https://www.inventcom.net/fanuc-focas-library/motor/<함수 이름>`에 있습니다. 사이트의 함수 목록 표에는
    빠져 있어서, 주소로 열거나 Motor 분류 페이지 옆의 목록에서 갑니다(2026-12-03 확인, 페이지 수정일 2026-03-24). 주소가
    바뀌었으면 함수 이름으로 찾으세요.
  - 함수마다 링크와 실측은 [함수별 레퍼런스와 실측](#함수별-레퍼런스와-실측)에 있습니다. 화면의 `cnc_sdt*` 안내 패널도 이 판을
    한국어로 정리한 것입니다.

**용어**

- **점(point)**: 한 채널의 샘플 하나. 0.25 ms 서보 채널은 1 ms 동안 4점입니다.
- **datanum은 두 가지입니다.** 같은 이름이라 헷갈리기 쉽습니다.
  - `cnc_sdtsetchnl(2)`의 datanum: 채널마다 **모을 점 수**입니다. `-1`이면 멈출 때까지 모읍니다.
  - `cnc_sdtreadsmpl(2)`의 datanum: **한 번 읽는 크기**입니다. 워드 수가 아닙니다. 채널마다 datanum/2개의 1 ms 칸까지 옵니다(함정 2).
- **기본 방식**은 `cnc_sdtsetchnl`·`cnc_sdtstartsmpl`·`cnc_sdtreadsmpl`·`cnc_sdtendsmpl`·`cnc_sdtcancelsmpl`입니다.
  **확장 방식**은 `cnc_sdtsetchnl2`·`cnc_sdtstartsmpl2`·`cnc_sdtreadsmpl2`·`cnc_sdtendsmpl2`로, PMC 신호, CNC 정보(O·N 번호), 트리거를 더합니다.
- **트리거**: 이름과 달리 수집을 시작·종료하지 않고, 조건이 맞은 순간을 CNC가 표시만 합니다.
  `cnc_sdtreadsmpl2`의 `trg` 비트로 옵니다.

  | 비트 | FANUC 이름 | sdt-lab 코드 | 뜻 |
  |---|---|---|---|
  | `0x0001` | SEQ | `TrgSeq` | 블록 N이 실행됨 |
  | `0x0002` | P_UP | `TrgUp` | PMC 신호 0→1 (상승) |
  | `0x0004` | P_DW | `TrgDown` | PMC 신호 1→0 (하강) |
  | `0x8000` | STSM | `TrgEnded` | 점 수를 다 모음 (끝) |

## 함정 한눈에 보기

심각한 것부터입니다. "확인한 곳"이 NC Guide뿐이면 실기에서는 다를 수 있습니다.

| # | 함정 | 증상 | 할 일 | sdt-lab 코드 | 확인한 곳 |
|---|---|---|---|---|---|
| 1 | 확장 수집을 `cnc_sdtendsmpl2` 없이 끝냄 (읽기 실패 뒤, 예외, 프로그램 종료) | NC Guide는 새 연결까지 거부. **실기는 전원을 껐다 켜야 풀림**: 다른 연결의 정리가 거절되고, 시작은 timeout 뒤 `EW_SOCKET`, 비상정지·RESET으로도 안 풀림 | 끝나는 **모든 길**(오류, 예외, Ctrl+C, 창 닫기, 로그오프, 서비스 중지)에서 `cnc_sdtendsmpl2`. 프로세스 강제 종료는 막을 수 없음 | `run.go` `closeSampling`, 패닉 때도 | 31i 벤치, NC Guide |
| 2 | 읽기 버퍼를 datanum워드로 잡음 | 0.25 ms 채널이 **버퍼 밖 메모리를 덮어씀**(datanum이 몇백 이하일 때) | 채널마다 **datanum×4워드**(실제 최대 2×datanum). datanum은 8의 배수 | `focas.go` `wordsPerPoint`, `NewReader` | 연구소 CNC 세 대 |
| 3 | 시작 전 "정리"로 `cnc_sdtclrchnl`을 부름 (한 프로세스에서 핸들 여럿이면 `cnc_sdtcancelsmpl`도) | `EW_REJECT`를 받는데도 **다른 연결의 샘플링이 끊김** | 다른 연결을 끊는 정리(`cnc_sdtclrchnl`, 같은 프로세스면 `cnc_sdtcancelsmpl`)를 하지 말고 채널 설정부터 부름. 거절되면 다른 연결이 샘플링 중이니 아무것도 하지 않음. 받아들여지면 `cnc_sdtclrchnl` 뒤 다시 설정 | `run.go` `claim` | 31i 벤치 |
| 4 | 남은 채널 설정 위에 수가 다른 채널을 설정 | 설정·시작은 `EW_OK`인데 **읽기가 멈추거나 프로세스가 죽음** | 3번 순서 그대로(아무도 샘플링하지 않을 때만 `cnc_sdtclrchnl`). 끝낼 때 자기 채널을 지움 | `run.go` `claim`, `closeSampling` | 31i 벤치 |
| 5 | 핸들을 만든 스레드가 아닌 곳에서 씀 | Linux는 모든 호출이 `EW_HANDLE(-8)`. 레퍼런스도 핸들은 만든 스레드 것이라고 함 | 핸들마다 OS 스레드 하나에 고정(C#은 전용 `Thread`, async/Task 금지) | `run.go` `runtime.LockOSThread` | Linux 32비트 |
| 6 | Linux에서 그 스레드의 `cnc_startupprocess`를 안 부름 | 다른 스레드에서 부르면 `EW_HANDLE`, 아예 안 부르면 프로세스가 abort | 연결하는 스레드에서 먼저 부르고, 끝낼 때 `cnc_exitthread` | `focas.go` `Connect`, `Free` | Linux 32비트 |
| 7 | PMC 비트 채널이 맨 뒤가 아님 | 뒤 채널이 8워드마다 2워드씩 밀려 섞이고, 그 값이 `trg`로 새어 늘 1인 신호가 SEQ로 읽힘 | PMC 비트 채널을 CNC에는 맨 뒤로 보내고, 받은 데이터를 원래 순서로 되돌림 | `config.go` `focasChannels2` | 31i 벤치, NC Guide (Fwlib64 6.9·7.3) |
| 8 | 늦게 읽음 | 기본: `EW_BUFFER`로 멈춤. 점 수 지정: CNC가 다 모은 순간 끝나 못 읽은 점이 사라짐 | 계속 읽고(sdt-lab은 20 ms마다 한 번), 저장은 다른 스레드로. 한 번에 오는 양이 모든 채널 합쳐 570~690워드라 채널이 많거나 0.25 ms면 따라가는지 봐야 함 | `run.go` | 31i 벤치 |
| 9 | 점 수를 정한 확장 수집의 끝 | 마지막 몇 점이 0 (PMC 4점, N 번호 8점, 1 ms 서보 4점) | 16점 더 요청하고 끝의 16점(과 그 안의 트리거)을 버림 | `config.go` `endPad` | 31i 벤치, NC Guide |
| 10 | PMC 트리거 없이 확장 수집 시작 | PMC 채널의 **처음 8 ms**(1 ms 8점, 0.25 ms 32점)가 앞 수집의 같은 io 자리 값 | 오르지 않는 신호라도 PMC 트리거를 걸면 처음부터 바름. 걸 수 없으면 처음 8 ms를 버리거나 표시 (sdt-lab은 받은 그대로 두고 그 길이를 알림) | `config.go` `derive` (`pmcStaleUs`) | 연구소 CNC 세 대 |
| 11 | `TRG_DATA`를 레퍼런스대로 값으로 넘김 | 헤더(`Fwlib64.h`)와 어긋남 | **포인터로** 넘김 | `focas.go` `Start2` | 헤더 |
| 12 | 주축 속도(SPEED, VCMD, SPSPD)를 시프트 0으로 받음 | 약 8 min⁻¹부터 16비트가 넘쳐 ±32000 사이를 출렁 | 시프트 12 (1 = 1 min⁻¹, ±32,767 min⁻¹까지) | `types.go` | 31i 벤치 |
| 13 | `fwlibe64.dll`이 `Fwlib64.dll`과 다른 폴더에 있음 | 연결할 때 `EW_NODLL(-15)` | 같은 폴더에 두고, 실행 파일과 다른 폴더면 `SetDllDirectory` | `load_windows.go` | Windows |
| 14 | 0.25 ms 서보와 주축을 함께 모으며 점 수 지정 | CNC가 거부 | 이 조합은 datanum -1(멈출 때까지)로 | `config.go` `Validate` | 레퍼런스 |
| 15 | 두 프로그램이 거의 동시에 시작 | 상대가 설정하는 도중이면 `cnc_sdtsetchnl`이 `EW_BUSY(-1)` | 잠시 뒤 다시 | `run.go` `claim` | 31i 벤치 |
| 16 | 64비트 Linux 라이브러리를 씀 | `cnc_sdt*`가 아예 없음. 32비트 판에는 확장(`*2`)이 없음 | Linux는 32비트 라이브러리와 32비트 프로그램, 기본 방식만 | `load_linux.go` | `nm -D` |
| 17 | 그 기계에 없는 장치의 데이터 종류를 고름 | `EW_DATA` 없이 받아들이고 0을 줌 | "된다"는 값이 의미 있게 나오는지로 판단 | — | 31i 벤치, NC Guide |
| 18 | CNC 정보 채널(O·N 번호) | 수집 시작 뒤 다음 블록이 시작될 때까지 0 | 0은 "프로그램 없음"과 구별되지 않음을 알고 씀 | — | NC Guide |
| 19 | 시작할 때 이미 1인 신호에 상승 트리거 | 상승이 표시되지 않음 | 알고 씀 | — | 31i 벤치, NC Guide |
| 20 | 다른 연결이 샘플링을 내보내는 중에 호출 | 연결·`cnc_sdtsetchnl` 같은 호출이 1~2초씩 걸림 | timeout을 넉넉히 | — | 31i 벤치 |
| 21 | 트리거가 표시된 읽기의 마지막 점을 그 순간으로 봄 | 트리거가 한 점(1 ms 또는 0.25 ms) 일찍 찍힘. 그 점은 아직 바뀌기 전 값 | 그 읽기 다음 점(다음 읽기의 첫 점, 바뀐 뒤의 첫 점)을 그 순간으로 | `run.go` `mark(trg, read0, …)` | 31i 벤치 |
| 22 | 기본 수집의 읽기가 실패(`EW_BUFFER`)한 뒤 레퍼런스대로 `cnc_sdtendsmpl`을 부름 | `EW_REJECT`로 거절되고 샘플링이 남음. 그대로 채널을 지우고 연결을 닫으면 **샘플러가 멈춤**: 새 연결의 설정은 되는데 시작이 timeout 뒤 `EW_SOCKET`, 다른 연결의 정리로도 안 풀리고 **CNC 전원을 껐다 켜야 풀림** | 읽기가 실패하면 `cnc_sdtcancelsmpl`로 닫음. `cnc_sdtendsmpl`은 `stat` 0(다 모음) 뒤에만, 거절되면 `cnc_sdtcancelsmpl` | `run.go` `closeSampling` | 31i 벤치 |

### 다른 연결이 샘플링 중일 때

A가 샘플링하는 동안 B가 부르면 이렇습니다. 시작 전 "정리"에 무엇을 부르면 안 되는지가 여기서 나옵니다.

| B가 부르는 함수 | B가 다른 프로세스 | B가 같은 프로세스의 다른 핸들 |
|---|---|---|
| `cnc_sdtsetchnl`, `cnc_sdtsetchnl2` | `EW_REJECT`, A는 그대로 | `EW_REJECT`, A는 그대로 |
| `cnc_sdtendsmpl2` | `EW_REJECT`, A는 그대로 (A가 확장이어도) | `EW_REJECT`, A는 그대로 |
| `cnc_sdtcancelsmpl` | `EW_REJECT`, A는 그대로 (A가 확장이어도) | **`EW_OK`, A가 취소됨** |
| `cnc_sdtclrchnl` | **`EW_REJECT`인데 A의 데이터가 끊김** | **`EW_REJECT`인데 A의 데이터가 끊김** |

A는 기본 1 ms 수집이었고, 확장(A)에 대해서는 다른 프로세스의 `cnc_sdtendsmpl2`·`cnc_sdtcancelsmpl`·`cnc_sdtsetchnl2`만 시험했습니다.
확장 수집을 끊어 보는 시험은 실기를 멈추게 할 수 있어(함정 1) 하지 않았습니다.

## 호출 순서

언어와 상관없는 의사코드입니다. sdt-lab의 `internal/sampling/run.go`가 이 순서대로 합니다.

```text
# 이 스레드에서만 이 핸들을 씀 (함정 5). Linux는 먼저 cnc_startupprocess (함정 6)
handle = cnc_allclibhndl3(host, port, timeout)

# 확장이면 남은 확장 세션을 닫아 봄. 보통은 EW_REJECT(닫을 것 없음, 또는 남의 것이라 거절)
# NC Guide에서는 죽은 연결이 남긴 세션이 이것으로 닫히고, 실기에서는 닫히지 않음 (함정 1)
if extended: cnc_sdtendsmpl2(handle)

# 다른 연결을 끊는 정리(clrchnl, cancel) 없이 설정부터 (함정 3, 4). PMC 비트 채널은 맨 뒤 (함정 7)
rc = cnc_sdtsetchnl[2](handle, n, datanum, channels)
if rc == EW_REJECT: 다른 연결이 샘플링 중 → 아무것도 더 부르지 말고 해제
if rc == EW_BUSY:   다른 연결이 설정 중 → 해제하고 잠시 뒤 처음부터
cnc_sdtclrchnl(handle)                                 # 아무도 샘플링하지 않으니 남은 설정을 지움
cnc_sdtsetchnl[2](handle, n, datanum, channels)        # 다시 설정

if basic:    cnc_sdtstartsmpl(handle, path, seq_no)               # seq_no 0이면 즉시
if extended: cnc_sdtstartsmpl2(handle, path, condition, &trg)     # TRG_DATA는 포인터 (함정 11)
# 시작이 실패하면 cnc_sdtclrchnl(handle)로 방금 설정한 채널을 지우고 해제

# 버퍼: 채널마다 readDatanum×4 워드, 호출하는 동안 움직이지 않게 고정 (함정 2)
loop 약 20 ms마다 (저장은 다른 스레드로 넘김, 함정 8):
    basic:    rc = cnc_sdtreadsmpl(handle, &stat, readDatanum, odbsd[])
    extended: rc = cnc_sdtreadsmpl2(handle, &trg, readDatanum, odbsd[])
    채널 j의 이번 데이터 = buffer[j][0 : count[j]]
    basic이면 stat: -1 시작 블록 대기, 1 수집 중, 0 다 모음
    extended이면 trg: 트리거 비트, STSM(0x8000)이면 다 모음
        트리거가 있으면 이 읽기는 그 순간 바로 앞에서 끝남: 그 순간은 다음 읽기의 첫 점 (함정 21)
    오류, 다 모음, 멈춤 요청이면 아래 "끝내기"로

# 끝내기 (아래 표), 그다음
cnc_sdtclrchnl(handle)      # 이 연결이 설정한 채널만 지움
cnc_freelibhndl(handle)     # Linux는 이어서 cnc_exitthread
```

**끝내기**

| 상황 | 기본 방식 | 확장 방식 |
|---|---|---|
| CNC가 다 모음 (`stat` 0, `trg` STSM) | `cnc_sdtendsmpl` (거절되면 `cnc_sdtcancelsmpl`, 함정 22) | `cnc_sdtendsmpl2` |
| 사용자가 멈춤 | `cnc_sdtcancelsmpl` | `cnc_sdtendsmpl2` (실패하면 `cnc_sdtcancelsmpl`) |
| 읽기 실패 | **반드시** `cnc_sdtcancelsmpl` (레퍼런스의 `cnc_sdtendsmpl`은 거절됨, 함정 22) | **반드시** `cnc_sdtendsmpl2` (함정 1) |
| 프로그램 종료, 예외 | 위와 같이 | **반드시** `cnc_sdtendsmpl2` (함정 1) |
| 연결이 끊김 (`EW_SOCKET`, `EW_HANDLE`) | 부를 수 없음 (수집 중에 프로세스가 죽었을 때 31i 벤치는 기본 수집을 스스로 닫았음) | 부를 수 없음 |

## 함수별 레퍼런스와 실측

함수마다 레퍼런스 페이지에 있는 것(요약)과 sdt-lab이 실기에서 확인한 것을 나란히 적었습니다. 레퍼런스가 무엇인지는
[시험한 곳과 용어](#시험한-곳과-용어)에, 실측의 근거는 함정 번호와 [실측 기록](#실측-기록)에 있습니다. 레퍼런스대로 했을 때
문제가 되는 것은 **굵게** 적었습니다.

**모든 함수에 걸친 것**

- 지원 기종(레퍼런스의 표): 기본 방식은 0i-D·0i-F·30i-A·30i-B·Power Motion i-A, 확장 방식(`*2`)은 0i-F·30i-B입니다. 내장
  이더넷이면 CNC 옵션이 따로 필요 없습니다.
- [라이브러리 핸들][r-handle]: 핸들은 그것을 얻은 스레드의 것이라고 레퍼런스에 있습니다. 실측: Linux는 그 스레드에서
  `cnc_startupprocess`도 먼저 불러야 합니다(함정 5, 6).
- [반환 코드][r-errcode]: 함수 페이지에는 주요 코드만 있고 나머지는 이 페이지에 있습니다. `EW_REJECT`·`EW_DATA`의 상세 번호는
  `cnc_getdtailerr`로 읽습니다.

### 설정

**[`cnc_sdtsetchnl`][r-setchnl]**: 서보·주축 채널 설정 (기본 방식)

- 레퍼런스: 최대 8채널(서보는 DSP(2축)마다 4채널, 주축은 앰프마다 2채널). datanum은 채널마다 모을 점 수로 8 이상이고,
  `-1`이면 제한 없이 모으며 계속 읽어야 합니다. 주기 0.25 ms는 서보만 되고, 0.25 ms 서보와 주축을 점 수를 정해 함께 모으면
  `EW_DATA`(detail 3)입니다. 틀린 데이터 종류는 `EW_DATA`(detail 20). `EW_REJECT`는 이미 샘플링 중이라는 뜻이고,
  `cnc_sdtcancelsmpl`이나 `cnc_sdtendsmpl` 뒤에 다시 부르라고 합니다.
- 실측:
  - **다른 연결이 샘플링 중일 때도 `EW_REJECT`입니다.** 그때 레퍼런스대로 취소를 부르면 남의 샘플링을 끊을 수 있습니다(함정 3).
    `EW_REJECT`면 아무것도 더 부르지 않고 손을 뗍니다. 그 샘플링은 그대로입니다.
  - 다른 연결이 설정하는 도중이면 `EW_BUSY(-1)`입니다(함정 15).
  - 남은 채널 설정 위에 수가 다른 채널을 설정하면 `EW_OK`인데 읽기가 멈추거나 프로세스가 죽습니다(함정 4). 설정이 받아들여지면
    `cnc_sdtclrchnl` 뒤에 다시 설정합니다.
  - 그 기계에 없는 장치의 데이터 종류도 `EW_DATA` 없이 받아 0을 줍니다(함정 17).
  - 주축 속도(SPEED, VCMD, SPSPD)는 시프트 0이면 16비트를 넘습니다. 시프트 12로 받습니다(함정 12).

**[`cnc_sdtsetchnl2`][r-setchnl2]**: 위에 더해 PMC 신호와 CNC 정보 (확장 방식)

- 레퍼런스: axis `-127`은 PMC 비트(한 채널에 신호 최대 16개, 비트 채널은 하나만: detail 56), `-126` 바이트와 `-125` 워드는
  30i-B 이후, `101`~`115`는 CNC 정보(계통 1~15). PMC·CNC 정보 채널은 시프트를 무시합니다. CNC 정보는 4 ms마다 바뀌어 1 ms
  채널이면 같은 값이 4개 옵니다. 지원하지 않는 종류는 `EW_VERSION`. datanum `-1`도 됩니다.
- 실측:
  - **PMC 비트 채널은 CNC에 맨 뒤 채널로 보냅니다.** 앞에 두면 뒤 채널 데이터가 밀리고 `trg`까지 틀어집니다. 레퍼런스에는
    순서 이야기가 없습니다(함정 7).
  - PMC 바이트·워드: 31i 벤치(30i-B)는 `EW_VERSION`이었고 NC Guide 0i-F는 됐습니다.
  - PMC 트리거 없이 시작하면 PMC 채널의 처음 8 ms가 앞 수집의 값입니다(함정 10).
  - CNC 정보(O·N 번호)는 다음 블록이 시작될 때까지 0입니다(함정 18).
  - 점 수를 정하면 끝의 몇 점이 0으로 옵니다. 16점 더 요청하고 버립니다(함정 9).

**[`cnc_sdtclrchnl`][r-clrchnl]**: 채널 설정 지우기

- 레퍼런스: 채널 수를 바꾸기 전에 부릅니다. 샘플링 중이면 `EW_REJECT`.
- 실측: **다른 연결이 샘플링 중이면 `EW_REJECT`를 주면서도 그 샘플링의 데이터를 끊습니다**(다른 프로세스에서 불러도, 함정 3).
  시작 전 "정리"로 부르지 말고, 자기 설정이 받아들여진 뒤와 끝낼 때만 부릅니다.

### 시작

**[`cnc_sdtstartsmpl`][r-startsmpl]**: 기본 방식 시작

- 레퍼런스: path(1~10)와 seq_no를 줍니다. seq_no 0이면 바로, N이면 그 시퀀스 번호의 블록이 실행될 때 시작합니다. 그때까지
  `cnc_sdtreadsmpl`의 stat이 -1입니다. 채널 설정이 없으면 `EW_DATA`나 `EW_REJECT`(detail 2).
- 실측: 레퍼런스와 다르게 동작한 것은 없었습니다. sdt-lab은 시작이 실패하면 방금 설정한 채널을 `cnc_sdtclrchnl`로 지웁니다
  (다음 설정에 남지 않게, 함정 4).

**[`cnc_sdtstartsmpl2`][r-startsmpl2]**: 확장 방식 시작과 트리거 조건

- 레퍼런스: 늘 바로 시작합니다. condition은 SEQ(블록 N 실행), P_UP(상승), P_DW(하강)이고, 변화를 모두 보려면 P_UP·P_DW 둘
  다입니다. 트리거 데이터 `TRG_DATA`(블록 번호와 PMC 비트 하나)를 값으로 넘기는 선언입니다. T·C 주소는 트리거로 못 쓰고 Z는
  목록에 없습니다. 신호 트리거 옵션이 없으면 `EW_NOOPT`.
- 실측:
  - **헤더(`Fwlib64.h`)는 `TRG_DATA`를 포인터로 넘깁니다.** 헤더를 따릅니다(함정 11).
  - 트리거는 이름과 달리 수집을 시작·종료하지 않고 그 순간을 표시만 합니다.
  - 시작할 때 이미 1인 신호에는 상승이 표시되지 않습니다(함정 19).
  - PMC 트리거를 걸면(바뀌지 않는 신호여도) PMC 채널의 처음 8 ms 문제가 없습니다(함정 10).
  - 블록 트리거는 N 번호 채널이 바뀌기 몇 ms 전에 표시됩니다.

### 읽기

**[`cnc_sdtreadsmpl`][r-readsmpl]**: 기본 방식 읽기

- 레퍼런스: stat은 -1 시작 대기, 1 수집 중, 0 다 모음(그러면 `cnc_sdtendsmpl`). datanum은 읽을 샘플 데이터 수로 8 이상이고,
  8워드 단위로 읽으니 8의 배수로 줍니다. 채널마다 읽은 수가 count에 옵니다. CNC 안의 읽기 버퍼가 차면 `EW_BUFFER`.
- 실측:
  - **datanum은 워드 수가 아닙니다.** 채널마다 datanum/2개의 1 ms 칸까지 와서 0.25 ms 채널은 2×datanum워드까지 옵니다. 버퍼를
    datanum워드로 잡으면 버퍼 밖을 덮어씁니다. 채널마다 datanum×4워드를 잡습니다(함정 2).
  - 한 번에 오는 양은 모든 채널 합쳐 570~690워드라, 20 ms마다 읽고 저장은 다른 스레드로 넘깁니다(함정 8).
  - 늦게 읽어 `EW_BUFFER`가 나면 `cnc_sdtcancelsmpl`로 닫습니다. 레퍼런스가 말하는 `cnc_sdtendsmpl`은 거절되고, 그대로 닫으면
    샘플러가 멈춥니다(함정 22).
  - 라이브러리가 버퍼와 count에 바로 쓰므로 호출하는 동안 움직이지 않게 고정합니다([다른 언어로 옮길 때](#다른-언어로-옮길-때)).

**[`cnc_sdtreadsmpl2`][r-readsmpl2]**: 확장 방식 읽기와 트리거

- 레퍼런스: `trg`에 표시된 트리거(SEQ, P_UP, P_DW)와 끝(STSM)이 옵니다. 트리거가 있으면 그 읽기의 마지막 데이터가 트리거 때의
  값이라고 합니다. datanum은 `cnc_sdtreadsmpl`과 같습니다.
- 실측:
  - **트리거가 표시된 읽기의 마지막 점은 아직 바뀌기 전 값입니다.** 그 순간은 다음 읽기의 첫 점, 곧 바뀐 뒤의 첫 점입니다.
    레퍼런스대로 마지막 점에 두면 한 점(1 ms 또는 0.25 ms) 일찍 찍힙니다(함정 21).
  - 비트 값은 SEQ `0x0001`, P_UP `0x0002`, P_DW `0x0004`, STSM `0x8000`이고, 끝난 뒤의 읽기는 `0x8080`을 줍니다.
  - 읽기가 실패하면 반드시 `cnc_sdtendsmpl2`로 닫습니다(함정 1).
  - datanum과 버퍼는 `cnc_sdtreadsmpl`과 같습니다(함정 2).

**[`cnc_sdtread1shot`][r-read1shot]**: 수집 없이 지금 값

- 레퍼런스: `cnc_sdtsetchnl`로 설정한 채널(최대 8)의 지금 값을 `data[8]`에 줍니다.
- 실측: 채널 설정이 필요해서, 다른 연결이 샘플링 중이면 읽을 수 없습니다(설정이 `EW_REJECT`). 설정은 함정 3의 순서로 하고, 읽은
  뒤 `cnc_sdtclrchnl`로 지웁니다. NC Guide는 모든 종류가 0이고, 31i 벤치는 비상정지 중에도 전류·온도 같은 값이 나왔습니다
  ([데이터 종류와 값](#데이터-종류와-값-함정-12-17)).

### 끝내기

**[`cnc_sdtendsmpl`][r-endsmpl]**: 기본 방식 끝

- 레퍼런스: stat이 0(다 모음)이 된 뒤에 부르고, 그 전이면 `EW_REJECT`입니다. `cnc_sdtreadsmpl`이 오류를 냈을 때도 부르라고
  합니다.
- 실측:
  - **읽기 실패(`EW_BUFFER`) 뒤에는 `EW_REJECT`로 거절됩니다.** 레퍼런스대로 이것만 부르고 채널을 지우고 연결을 닫자 31i
    벤치의 샘플러가 멈췄습니다. 새 연결의 설정은 `EW_OK`인데 시작이 timeout 뒤 `EW_SOCKET`이었고, CNC 전원을 껐다 켜야
    풀렸습니다(함정 22). 읽기가 실패하면 `cnc_sdtcancelsmpl`로 닫습니다.
  - 수집 중에 프로세스가 이것 없이 죽었을 때는 31i 벤치가 기본 수집을 스스로 닫았습니다.
  - sdt-lab은 다 모은 뒤에만 이것을 부르고(거절되면 `cnc_sdtcancelsmpl`), 다 모으기 전에 끝낼 때(멈춤, 읽기 오류)는
    `cnc_sdtcancelsmpl`을 부릅니다.

**[`cnc_sdtendsmpl2`][r-endsmpl2]**: 확장 방식 끝

- 레퍼런스: 확장 샘플링의 끝을 알리고, `cnc_sdtreadsmpl2`가 오류를 냈을 때도 부르라고 합니다. 그 밖의 설명은 거의 없습니다.
- 실측:
  - **끝나는 모든 길에서 부릅니다.** 빠뜨리면 실기(31i 벤치)는 CNC 전원을 껐다 켜야 풀립니다(함정 1). sdt-lab은 다 모으기
    전에 멈출 때도 이것을 부릅니다(실패하면 `cnc_sdtcancelsmpl`).
  - 다른 연결의 확장 샘플링에는 `EW_REJECT`이고 그 샘플링은 그대로입니다. NC Guide에서는 죽은 연결이 남긴 확장 세션이 다른
    연결의 이 호출로 닫히지만, 실기에서는 닫히지 않았습니다.

**[`cnc_sdtcancelsmpl`][r-cancelsmpl]**: 다 모으기 전에 멈춤

- 레퍼런스: 시작한 뒤의 샘플링을 취소합니다. 시작하지 않았으면 `EW_REJECT`.
- 실측:
  - **기본 수집의 읽기가 실패(`EW_BUFFER`)한 뒤에 닫는 것은 이것입니다**(레퍼런스는 `cnc_sdtendsmpl`). `EW_OK`였고, 새
    연결이 바로 다시 수집했습니다(함정 22).
  - **같은 프로세스의 다른 핸들에서 부르면 그 핸들의 샘플링을 `EW_OK`로 취소합니다.** 다른 프로세스에서는 `EW_REJECT`이고
    상대는 그대로입니다(상대가 확장이어도). 핸들을 여럿 쓰는 프로그램은 시작 전 정리로 부르면 안 됩니다(함정 3).

[r-handle]: https://www.inventcom.net/fanuc-focas-library/general/handle
[r-errcode]: https://www.inventcom.net/fanuc-focas-library/general/errcode
[r-setchnl]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtsetchnl
[r-setchnl2]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtsetchnl2
[r-clrchnl]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtclrchnl
[r-startsmpl]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtstartsmpl
[r-startsmpl2]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtstartsmpl2
[r-readsmpl]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtreadsmpl
[r-readsmpl2]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtreadsmpl2
[r-read1shot]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtread1shot
[r-endsmpl]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtendsmpl
[r-endsmpl2]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtendsmpl2
[r-cancelsmpl]: https://www.inventcom.net/fanuc-focas-library/motor/cnc_sdtcancelsmpl

## 다른 언어로 옮길 때

**함수와 값**

- 반환값은 `short`이고, 핸들은 `unsigned short`입니다.
- FOCAS의 `long`은 32비트입니다(64비트 Windows도, 32비트 Linux도). C#이면 `int`로 받습니다.
- 호출 규약: 64비트 Windows는 하나뿐이고, 32비트 Windows(`Fwlib32.dll`)는 `stdcall`(`WINAPI`)입니다.
- 서보·주축 값은 부호 있는 16비트, PMC·CNC 정보는 부호 없는 16비트로 읽습니다.

**구조체** (`#pragma pack(4)`, sdt-lab의 `focas_test.go`가 같은 값을 검사합니다)

| 구조체 | 크기 | 배치 |
|---|---|---|
| `IDBSDTCHAN` | 6 | `short type`, `char chno`, `char axis`, `unsigned short shift`(오프셋 4) |
| `PMC_DATA` | 6 | `short unit`, `char adr`, `char bit`, `unsigned short no` |
| `IDBSDTCHAN2` | 102 | `IDBSDTCHAN`과 같은 앞 6바이트, 이어서 `PMC_DATA io[16]`(오프셋 6) |
| `TRG_DATA` | 12 | `long seq_no`, `PMC_DATA pmc_trg`(오프셋 4), 끝에 2바이트 채움 |
| `ODBSD` | 포인터 2개 | `unsigned short *chadata`, `long *count` |
| `ODBERR` | 4 | `short err_no`, `short err_dtno` |

- `shift`의 윗바이트는 주기(0 = 1 ms, 2 = 0.25 ms. 주축은 늘 0), 아랫바이트는 오른쪽 시프트 0~15입니다.
- **버퍼와 count는 호출하는 동안 움직이면 안 됩니다.** 라이브러리가 `ODBSD`가 가리키는 곳에 바로 씁니다.
  C#은 `GCHandle`로 고정하거나 비관리 메모리를 쓰고, Python ctypes는 배열 객체를 살려 둡니다.
- **핸들은 만든 OS 스레드에서만** 씁니다. C#의 async/Task는 스레드를 바꾸므로 전용 `Thread`를 둡니다.
- **창이 있는 Windows 프로그램**(트레이 아이콘 포함)은 로그오프·Windows 종료를 콘솔 신호(Ctrl+C 처리기)로 받지 못합니다.
  창 메시지 `WM_QUERYENDSESSION`·`WM_ENDSESSION`으로 오니, `WM_ENDSESSION`에서 `cnc_sdtendsmpl2`까지 마치고 돌아와야 합니다
  (돌아오면 Windows가 프로세스를 끝낼 수 있음, 함정 1). sdt-lab은 `desktop_windows.go`에서 그렇게 합니다.
- 라이브러리 불러오기
  - Windows: `Fwlib64.dll`이 `fwlibe64.dll`을 이름으로 불러오므로 둘을 같은 폴더에 둡니다. 그 폴더가 실행 파일과 다르면 `SetDllDirectory`를 씁니다.
  - Linux: 32비트 `libfwlib32.so`를 쓰고, 스레드마다 `cnc_startupprocess`를 부릅니다.

## sdt-lab 코드에서 볼 곳

이 순서로 보면 됩니다. 코드 주석이 함정마다 "왜"를 적어 두었습니다.

| 파일 | 볼 것 |
|---|---|
| [`internal/focas/focas.go`](../internal/focas/focas.go) | 구조체(위 표), 각 `cnc_sdt*` 호출(주석에 레퍼런스 링크), 읽기 버퍼(`wordsPerPoint`), 오류 상세 번호(`cnc_getdtailerr`). 배치는 [`focas_test.go`](../internal/focas/focas_test.go)가 검사 |
| [`internal/focas/load_windows.go`](../internal/focas/load_windows.go), [`load_linux.go`](../internal/focas/load_linux.go) | cgo 없이 실행 중에 DLL·.so를 불러오는 법 (`SetDllDirectory`, `cnc_startupprocess`) |
| [`internal/sampling/config.go`](../internal/sampling/config.go) | 채널 설정: 주기·시프트, PMC 주소 해석, 미리 막는 규칙, PMC 비트 채널을 맨 뒤로, `endPad` |
| [`internal/sampling/run.go`](../internal/sampling/run.go) | 위 "호출 순서" 그대로: `claim`(설정), 읽기 반복, `closeSampling`(끝내기), 패닉 때의 `cnc_sdtendsmpl2` |
| [`internal/sampling/types.go`](../internal/sampling/types.go) | 서보 0~46·주축 0~21 데이터 종류, 단위, 권장 시프트 |
| [`internal/focas/integration_test.go`](../internal/focas/integration_test.go) | 실기에 함수를 하나씩 시험해 보는 코드. 쓰는 법은 README의 "개발". 시험도 위 "호출 순서"대로 채널을 설정하는 `claim`을 써서 다른 프로그램의 샘플링을 끊지 않습니다. `FOCAS_CASE=recover`만 죽은 시험의 뒷정리를 하려고 끊습니다 |

## 실측 기록

위 표의 근거입니다. 새로 확인하면 날짜와 함께 여기에 더하고, 함정이면 위 표에도 넣습니다.

### 읽기 버퍼와 datanum (함정 2, 8)

- `cnc_sdtreadsmpl(2)`의 datanum은 워드 수가 아닙니다. 레퍼런스는 "읽을 샘플 데이터 수"라고만 합니다.
  - 한 번 읽기에 채널마다 datanum/2개의 1 ms 칸까지 옵니다. 그래서 1 ms 채널은 datanum/2워드, 0.25 ms 채널(1 ms에 4점)은 2×datanum워드까지 옵니다. 읽기마다 0.25 ms 채널과 1 ms 채널의 워드 수는 4 : 1입니다.
  - 버퍼를 datanum워드로 잡으면 0.25 ms 채널이 버퍼 밖 메모리를 덮어씁니다. 라이브러리가 돌려주는 count보다 더 쓰지는 않았습니다.
  - 한 번에 오는 양이 작아서(아래) datanum이 수천이면 넘칠 만큼 오지 않지만, 몇백 이하로 잡으면 넘칩니다.
  - sdt-lab은 채널마다 datanum×4워드를 잡습니다(datanum 8192, 버퍼 64 KiB).
  - 2026-12-01 31i 벤치, Fwlib64 7.3, datanum 8~8192, 채널 1~3개, 1 ms·0.25 ms에서 확인(`FOCAS_CASE=datanum`). 연구소의 다른 FANUC 기계 둘에서도 같았습니다.
- 한 번의 읽기로 오는 양은 모든 채널 합쳐 약 570~690워드(약 1.1~1.4 KB)입니다(서보 하나 672, 서보+주축 680, 서보 둘+주축 684).
  - 2026-12-01 31i 벤치(연구소 내부망): 0.25 ms 서보 2 + 주축 1을 초당 약 4000점으로 따라갔습니다.
  - 네트워크가 느리거나 채널이 많으면 CNC보다 늦게 읽을 수 있습니다. 그러면 기본 방식은 `EW_BUFFER`로 멈추고, 점 수를 정한 방식은 CNC가 다 모은 순간 끝나서 못 읽은 점이 사라집니다. sdt-lab은 화면에 경고를 띄웁니다.
- `cnc_sdtsetchnl(2)`의 datanum(점 수)은 채널마다 그 주기로 모은 점 수입니다. 0.25 ms로 2000점이면 0.5초에 끝납니다(기본·확장 모두, 2026-12-01 31i 벤치).
- datanum -1(멈출 때까지)은 확장 방식에서도 됩니다(31i 벤치, NC Guide). 레퍼런스 판에 따라 `cnc_sdtsetchnl2` 페이지에는 없기도
  합니다(inventcom 판에는 있음).
  예전에 이걸로 `EW_BUFFER`가 났던 것은 PMC 채널 순서 문제(함정 7)로 한 번에 몇 점씩만 읽혔기 때문이었습니다.

### 다른 연결과 같이 쓸 때 (함정 3, 4, 15, 20)

2026-12-01 31i 벤치. `FOCAS_CASE=others`는 한 프로세스의 두 핸들, `TestOneCall`은 다른 프로세스로 잽니다.

- 위 ["다른 연결이 샘플링 중일 때"](#다른-연결이-샘플링-중일-때) 표가 결과입니다. `cnc_sdtclrchnl`의 끊김은 그 뒤 A의 count가 0으로 계속 오는 것으로 봤습니다(각 2번).
- 남은 채널 설정: 아무도 샘플링하지 않을 때 A가 채널 3개를 설정만 해 두고 B가 `cnc_sdtclrchnl` 없이 1개를 설정하면, 설정·시작은 `EW_OK`였습니다. 그런데 B의 읽기가 돌아오지 않았고(60초 timeout), ODBSD를 1개만 준 첫 시도에서는 프로세스가 죽었습니다.
- 위 "호출 순서"대로(설정 시도 → `cnc_sdtclrchnl` → 다시 설정) 하자, 채널 3개가 남은 상태에서도 B는 1채널만 바르게 읽었습니다.
- sdt-lab과 FOCAS2 샘플링을 하는 다른 프로그램을 같은 31i 벤치에 함께 쓴 시험입니다(두 프로세스).
  - 상대가 기본·확장 수집 중이면, 시작하는 쪽의 정리(`cnc_sdtcancelsmpl`·`cnc_sdtendsmpl2`)와 `cnc_sdtsetchnl(2)`는 모두 `EW_REJECT`였습니다. 수집 중인 쪽은 끊김이 없었습니다(빠진 점·프레임 없음, 확장끼리도).
  - 거의 동시에 시작하기를 6번 했고, 모두 한쪽만 시작했습니다. 상대가 설정하는 도중에 부른 `cnc_sdtsetchnl`은 `EW_BUSY(-1)`였습니다.
  - 다른 연결이 남긴 채널 3개 위에서도 양쪽 모두 1채널을 바르게 시작했습니다.
  - 상대가 샘플링을 내보내는 동안에는 연결과 `cnc_sdtsetchnl` 같은 호출이 1~2초씩 걸렸습니다.

### 끝내기와 멈춘 샘플러 (함정 1, 22)

- `cnc_sdtreadsmpl2`가 실패한 뒤 `cnc_sdtendsmpl2`를 안 부르면 CNC 샘플러가 멈춰, NC Guide는 새 연결까지 거부했습니다.
- NC Guide에서는 다른 연결의 `cnc_sdtendsmpl2`로 그 세션이 닫힙니다. **실기(31i 벤치)에서는 닫히지 않았습니다.**
  - 확장 수집 중에 프로세스가 `cnc_sdtendsmpl2` 없이 죽으면, 다른 연결의 `cnc_sdtcancelsmpl`·`cnc_sdtendsmpl2`는 `EW_REJECT`였습니다.
  - 모든 시작이 timeout 뒤 `EW_SOCKET`이었고, 비상정지·RESET으로도 안 풀렸습니다. CNC 전원을 껐다 켜야 풀렸습니다.
- 기본 수집은 31i 벤치도 수집 중에 프로세스가 죽으면 스스로 닫았습니다.
- 기본 수집의 읽기가 실패한 뒤 (2026-12-03 31i 벤치, `FOCAS_CASE=readfail`). 레퍼런스(`cnc_sdtendsmpl` 페이지)는 이때
  `cnc_sdtendsmpl`을 부르라고 합니다.
  - 0.25 ms 서보 4채널을 1초마다 8점씩만 읽자, 6번 모두 17번째 읽기(17초)에서 `cnc_sdtreadsmpl`이 `EW_BUFFER`였습니다.
  - `cnc_sdtcancelsmpl`로 닫으면 `EW_OK`였고, 채널을 지우고 연결을 닫은 뒤 새 연결이 바로 설정·시작·읽기를 했습니다(3번).
    `cnc_sdtendsmpl`을 먼저 부르고 거절되면 `cnc_sdtcancelsmpl`로 닫아도 같았습니다(2번, `cnc_sdtendsmpl`은 모두 `EW_REJECT`).
  - **`cnc_sdtendsmpl`만 부르면 `EW_REJECT`였고 샘플러가 멈췄습니다**(1번). 이어서 `cnc_sdtclrchnl`과 연결 해제는 `EW_OK`였습니다.
    그런데 새 연결에서 `cnc_sdtsetchnl`·`cnc_sdtclrchnl`은 `EW_OK`, `cnc_sdtstartsmpl`은 timeout(10초) 뒤 `EW_SOCKET`이었고,
    그 연결의 다음 호출도 모두 `EW_SOCKET`이었습니다.
  - 그 뒤 또 다른 연결에서 `cnc_sdtendsmpl`은 `EW_OK`, `cnc_sdtendsmpl2`·`cnc_sdtcancelsmpl`은 `EW_REJECT`,
    `cnc_sdtclrchnl`은 `EW_OK`였지만 풀리지 않았습니다. 1분마다 5번(약 7분 동안) 다시 시작해도 모두 `EW_SOCKET`이었고,
    CNC 전원을 껐다 켜자 풀렸습니다.

### PMC 채널 (함정 7, 10)

- PMC 비트 채널을 다른 채널 앞에 두면 뒤 채널 데이터가 8워드 묶음마다 2워드씩 밀려 섞여 오고, 그 값이 `cnc_sdtreadsmpl2`의 트리거 비트로까지 새어 나옵니다(늘 1인 신호가 SEQ로 읽힘). 31i 벤치와 NC Guide, Fwlib64 6.9와 7.3 모두 같았습니다.
- PMC 트리거 없이 확장 수집을 시작하면 PMC 채널의 처음 8 ms에 앞 수집에서 같은 io 자리가 받은 값이 남아 옵니다. 앞에서 쓰지 않은 자리는 0입니다.
  - 2026-12-01 31i 벤치: 늘 1인 G8.4 다음에 늘 0인 F0.7을 받으면 1 ms로 처음 8점, 0.25 ms로 처음 32점이 1이었습니다. 반대로 하면 처음 8점이 0이었습니다(각 2번).
  - PMC 트리거를 걸면, 그 신호가 다른 신호여도 처음부터 바른 값이었습니다(각 2번). 그때 늘 1인 신호에 상승 트리거는 찍히지 않았습니다.
  - 연구소의 다른 FANUC 기계 둘에서도 같아 세 대 모두 같습니다(2026-12-03까지).
  - sdt-lab은 FANUC이 주는 그대로 보여 주려고 받은 값을 그대로 저장합니다. 대신 수집 화면에 "⚠ PMC 처음 8 ms" 안내를 띄우고, 세션 보기의 PMC 차트에 그 구간을 옅게 칠합니다.
    프로그램과 에이전트를 위해서는 세션 설정에 그 길이(`pmcStaleUs`, µs)를 적고(API 응답과 세션 파일), CSV에 `pmc_stale` 열을 둡니다.
- PMC 바이트·워드 채널은 30i-B 이후의 새 소프트웨어에서 됩니다. 31i 벤치는 `EW_VERSION`을 줍니다. NC Guide 0i-F는 됩니다(2026-10-22).
  - `R9091` 바이트는 6·38·70·102(깜박이는 5·6번 비트)로 왔습니다.
  - `R9090` 워드는 그 바이트를 위 8비트에 담아 왔습니다(little endian: 낮은 주소가 아래 바이트).
  - 10번 중 첫 번째 한 번만 바이트·워드 채널의 처음 16점이 0이었고, 같은 설정으로 다시 9번 해서는 나오지 않았습니다.

### 트리거 (함정 19, 21)

- 트리거가 있는 읽기는 그 순간 **바로 앞에서** 끊겨 돌아옵니다. 그 읽기의 마지막 점은 아직 바뀌기 전 값이고, 다음 읽기의 첫 점이
  바뀐 뒤의 첫 점입니다. 2026-12-03 31i 벤치에서 `R9091.6`의 상승·하강을 1 ms로 9번, 0.25 ms로 8번 표시하게 해 모두 그랬습니다
  (`FOCAS_CASE=mark`). sdt-lab은 이날부터 트리거를 그 다음 점, 곧 바뀐 뒤의 첫 점에 둡니다. 그 전에 저장한 세션의 트리거는 한 점
  (1 ms 또는 0.25 ms) 앞에 있습니다. 고친 sdt-lab으로 같은 신호를 수집해 보니, CSV의 `trigger` 행이 늘 바뀐 뒤의 첫 행이었습니다
  (1 ms 6번, 0.25 ms 7번).
- 끝난 뒤의 읽기는 `0x8080`을 줍니다.
- 시작할 때 이미 1인 신호는 상승으로 표시되지 않습니다. 2026-10-21에 늘 1인 신호로 31i 벤치와 NC Guide에서 각 10번 해 0번이었고, 0.5초마다 바뀌는 PMC 시스템 릴레이 `R9091.6`은 모든 변화가 표시됐습니다.
  예전에 시작 직후 상승을 본 것은 PMC 채널 순서 문제(함정 7)로 데이터가 트리거 비트로 새던 때로 보입니다.
- 블록 트리거는 CNC 정보 채널의 N 번호가 바뀌기 몇 ms 전에 찍힙니다(N 번호는 4 ms마다 갱신).

### 점 수를 정한 수집의 끝 (함정 9)

- 점 수를 정한 확장 수집이 끝나면 PMC·CNC 정보 채널의 마지막 몇 점이 0으로 옵니다(PMC 4점, N 번호 8점). 그 0으로는 하강이 표시되지 않습니다.
- sdt-lab은 CNC에 정한 점 수보다 16점 더 요청하고 끝의 16점과 그 안의 트리거를 버립니다.
  - 늘 1인 PMC 신호로 31i 벤치와 NC Guide에서 각 5번 해 보니, 저장된 2000점이 끝까지 1이었습니다(바꾸기 전에는 끝이 0).
  - 프로그램이 도는 NC Guide에서 O·N 번호 채널도 바꾸기 전에는 3번 모두 마지막 8점이 0이었고, 바꾼 뒤에는 끝까지 그 번호였습니다(2026-10-22).
- 31i 벤치에서 서보·PMC 채널로 각 4번 해 보니, 1 ms에서는 서보 채널도 끝 4점이 0이었고 0.25 ms에서는 0이 없거나 2점이었습니다(2026-12-01).

### CNC 정보 채널 (함정 18)

- 수집을 시작한 뒤 다음 블록이 시작될 때까지 0입니다. 그 전부터 실행 중이던 블록의 번호는 나오지 않습니다.
- 2026-10-22 NC Guide에서 1초짜리 `G04` 블록에 N 번호를 붙인 프로그램을 돌리며 6번 수집했습니다. 0이 144~712 ms 이어졌고, 0이 끝난 자리는 늘 블록이 바뀐 순간이었습니다(그다음 N은 정확히 1000 ms 뒤에 바뀜).
- 블록이 길면(긴 절삭, 휴지) 그만큼 길고, 프로그램이 돌지 않으면 계속 0입니다. 0은 "프로그램 없음"과 구별되지 않으므로 sdt-lab은 받은 그대로 저장합니다.
- PMC 채널은 이와 달리 처음부터 값이 옵니다. 다만 PMC 트리거가 없으면 처음 8 ms는 앞 수집의 값입니다(함정 10).

### 데이터 종류와 값 (함정 12, 17)

- NC Guide 0i-F는 서보 0~46번, 주축 0~21번 모든 데이터 종류를 받고(`EW_DATA` 없음) 값은 모두 0입니다(2026-10-22, 종류마다 `cnc_sdtread1shot` 3번). 그래서 어떤 종류가 되는지는 NC Guide로는 알 수 없고 실기에서 봐야 합니다.
- 31i 벤치도 서보 0~46번(X1)·주축 0~21번(S1) 모든 종류를 받았습니다. 현재값 3번과, 종류마다 100점짜리 기본 수집 한 번 모두 `EW_DATA` 없이 됐습니다(2026-10-22, 비상정지 중).
  - 그 기계에 없는 장치의 종류(PDM 슬레이브 전류, 가속도 센서, 아날로그 신호, 스마트 백래시 등)도 거부되지 않고 0으로 옵니다. 레퍼런스는 없는 종류가 `EW_DATA`(detail 20)라고 하지만 그렇지 않았습니다.
  - 비상정지 중에도 값이 나온 것: 서보 위치 피드백 누적(0)·내장 펄스코더 절대 위치(30), R·S상 전류(13, 18, ±8 정도 노이즈), 무효·유효 전류(23, 24, -13·-39로 일정), 모터 권선·펄스코더 온도(25, 26: 23·28 °C), 속도 피드백(4, ±1). 주축 위치 누적(0), 속도·주축 속도(1, 18: ±410 = ±0.1 min⁻¹ 노이즈), 부하 토크(6), 전류 진폭(7), 모터 온도(8: 24 °C), 센서 A/D(13~16).
  - 위치 편차·토크 지령·DC 링크 전압 등은 서보가 꺼져 있어 0이었습니다.
- 주축 속도(SPEED 1, VCMD 3, SPSPD 18)는 4096 = 1 min⁻¹이라 시프트 0이면 약 8 min⁻¹부터 16비트가 넘칩니다. 31i 벤치에서 약 1100 min⁻¹일 때 값이 ±32000 사이를 출렁였고, 시프트 12면 1 = 1 min⁻¹로 1095~1100이 바르게 나왔습니다.

### 시간축 (주기가 다른 채널)

- 주기가 다른 채널도 같은 시간축에서 1.5 ms 안으로 맞습니다.
  - 연구소의 다른 FANUC 기계에서 공중 리지드 탭을 3번 하며, 기본 방식으로 0.25 ms 서보(Z축 SPEED)와 1 ms 주축(S1 SPEED)을 함께 모았습니다.
  - 속도가 최대의 절반을 지나는 12 순간 모두 Z축이 주축보다 0.10~1.41 ms(평균 0.75 ms) 늦었고, 바닥에서 0을 지나는 순간은 0.47~1.52 ms 늦었습니다. 동기 제어의 지연과 1 ms 간격이 함께 든 값입니다.
  - 2026-12, 같은 `cnc_sdt*` 호출을 쓰는 다른 프로그램으로 쟀습니다.
- sdt-lab은 채널마다 첫 점을 0으로 해 점 번호 × 주기로 시각을 매깁니다. 차트는 같은 시간 구간을 채널마다 나란히, CSV는 한 행을 한 시각으로 놓습니다.

### NC Guide에서 다른 점

- 실제 서보가 없어 서보 값이 0이고, 초당 샘플 수가 1000이 아니라 약 1300입니다(시뮬레이터 시간).
- PMC 신호, N 번호, 트리거, 블록 N 시작은 NC Guide에서 MDI 프로그램을 돌려 확인했습니다.
