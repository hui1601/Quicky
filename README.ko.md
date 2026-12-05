# QuiCkY

[English](README.md) | [한국어](README.ko.md)

리눅스에서 BLE GATT로 QCY 블루투스 이어폰을 제어하는 Go 라이브러리와 세 가지
프런트엔드입니다. 표준 QCY 서비스, JL/JL-NEW RCSP, ZR 페이로드, BES/H4 EQ,
WuQi SoundProtocol3936 폴백을 구현했고, 패킷 코덱은 레퍼런스 Android
클라이언트와 동일하게 맞췄습니다.

> **현재 상태: 코덱 동등성 검증 단계이며 하드웨어 검증은 아닙니다.** 개발과
> 테스트는 QCY 실기기 없이 진행했습니다. 패킷/프레이밍 동작은 단위 테스트로
> 검증했지만, 실제 이어폰에서의 BLE 동작은 아직 확인하지 않았습니다. 사용에 따른
> 책임은 사용자에게 있습니다.

## 프런트엔드

| 프런트엔드 | 바이너리 | 설명 | 실행 |
|---|---|---|---|
| CLI | `quicky` | 연결마다 명령 하나를 실행하며, 스캔·진단과 모든 디바이스 명령을 지원합니다 | `go build -o quicky ./cmd/quicky` |
| TUI | `quicky-tui` | Bubble Tea 기반 6화면 키보드 콘솔 | `go build -o quicky-tui ./cmd/quicky-tui` |
| GUI | `quicky-gui` | `127.0.0.1:8787` 로컬 웹 앱, JSON API와 SSE | `go build -o quicky-gui ./cmd/quicky-gui` |

다음 명령으로 CLI를 설치할 수 있습니다.

```bash
go install github.com/hui1601/Quicky/cmd/quicky@latest
```

Go 1.23.1 이상과 리눅스 BlueZ가 필요합니다. 시스템 D-Bus와 Bluetooth 어댑터에
접근할 수 있어야 하며, 보통 `bluetooth` 그룹에 속하거나 root로 실행해야 합니다.

## 빠른 시작

```bash
# 주변 QCY 기기 스캔
quicky scan --timeout 15s

# 연결 후 배터리/펌웨어 확인, ANC와 볼륨 설정
quicky device AA:BB:CC:DD:EE:FF info
quicky device AA:BB:CC:DD:EE:FF anc anc
quicky device AA:BB:CC:DD:EE:FF volume 70

# TUI
go run ./cmd/quicky-tui --device AA:BB:CC:DD:EE:FF

# GUI (브라우저에서 http://127.0.0.1:8787 자동 열기)
go run ./cmd/quicky-gui
```

자동 벤더 판별이 틀리면 `--vendor`로 직접 지정할 수 있습니다.

```bash
quicky device --vendor jl-new AA:BB:CC:DD:EE:FF info
```

## 기능 요약

- **탐색** — Company ID `0x521C`, 배터리/충전(케이스 배터리 슬롯을 숨기는 모델
  포함), 제어 MAC과 상대 이어버드 MAC, 벤더 라우팅, 중복 광고 억제.
- **벤더** — STANDARD(`0xA001`), JL/JL-NEW(RCSP 터널 및 ADV), ZR(raw EQ/키/시간
  페이로드), BES(표준 서비스 + H4 EQ), WuQi(SoundProtocol3936, `0x7033` 폴백
  포함).
- **명령** — ANC(`0x0C`/`0x17`), 볼륨, 착용 감지/이어팁 핏, 전원 관리, LED,
  음악/알람, 공간 음향, LDAC, 키 매핑, 시간 동기화, raw 명령/특성 I/O.
- **EQ** — 레퍼런스 앱과 같은 반올림·정렬·20밴드 제한을 적용한 파라메트릭
  v1(`0x20`)·v2(`0x22`/`0x46`/`0x47`), `0x000B` raw 쓰기, BES H4
  125/127바이트 코덱.
- **연결 수명주기** — 40초 이내에 2회 연결 시도, GATT 작업 직렬화와 명령 ID별
  쓰기 병합, 모든 notify/indicate 특성 구독, 협상된 MTU 보고, 상태 전환마다
  정확히 한 번씩 발생하는 `EventConnected`/`EventDisconnected`(원격 연결 손실
  포함).
- **제품 카탈로그** — 벤더 ID로 조회하는 248개 내장 제품, 벤더 타입과 EQ
  프로토콜 메타데이터 포함.

## 아키텍처 한눈에 보기

```mermaid
flowchart TD
    CLI["cmd/quicky"] --> LIB["lib<br/>공개 파사드"]
    TUI["cmd/quicky-tui"] --> LIB
    GUI["cmd/quicky-gui"] --> LIB
    LIB --> DEV["internal/device<br/>BlueZ 전송 · 클라이언트 · 큐"]
    LIB --> DISC["internal/discovery<br/>스캐너"]
    LIB --> PROD["internal/product<br/>248개 제품 카탈로그"]
    DEV --> PROTO["internal/protocol<br/>JL · WuQi · ZR 코덱"]
    DEV --> CMD["internal/command + internal/response<br/>QCY 빌더 · 타입 파싱"]
    DEV --> UTIL["internal/utils<br/>제조사 데이터 파서"]
    DISC --> UTIL
```

라이브러리는 프런트엔드에 의존하지 않습니다. 프런트엔드는 `lib`에만
의존하며, 벤더 문자열로 분기하는 대신 `SupportsParametricEQ`,
`SupportsRawGATT`, `HasWuqiChannel`, `MTU`처럼 기능 지원 여부를 확인합니다.
전송/수명주기 설계는 [docs/architecture.md](docs/architecture.md)에
정리했습니다.

## 라이브러리 예제

```go
package main

import (
	"context"
	"fmt"
	"time"

	quicky "github.com/hui1601/Quicky/lib"
)

func main() {
	client, err := quicky.NewWithVendor("AA:BB:CC:DD:EE:FF", quicky.VendorStandard)
	if err != nil {
		panic(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := client.Connect(ctx); err != nil {
		panic(err)
	}
	defer client.Disconnect()

	go func() {
		for ev := range client.Events() {
			if ev.Type == quicky.EventDisconnected {
				return
			}
			fmt.Printf("event cmd=0x%02X raw=%X\n", ev.CmdID, ev.Raw)
		}
	}()

	_ = client.SetNoiseCancelMode(quicky.NoiseCancelANC)
	battery, err := client.ReadBattery()
	if err == nil {
		fmt.Printf("L=%d%% R=%d%% case=%d%%\n",
			battery.Left.Level, battery.Right.Level, battery.Case.Level)
	}
}
```

`NewFromScan(result)`는 스캔 결과에서 벤더 프로토콜을 자동으로 선택합니다.
라이브러리는 raw GATT 읽기/쓰기, 상태/설정/EQ/키 읽기, 파라메트릭·BES EQ,
WuQi 사운드 명령 헬퍼도 제공합니다. 기존 `New`/`NewWithVendor` 호출은 그대로
동작합니다.

## 테스트

```bash
gofmt -l cmd internal lib
go build ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./internal/gui ./internal/tui
go run ./cmd/quicky help
go run ./cmd/quicky-tui --snapshot
```

하드웨어 없이 검증한 범위는 표준 패킷 빌더/파서, EQ v1/v2/BES 코덱, JL
RCSP/ADV 프레임, WuQi 프레이밍/체크섬, ZR 레이아웃/계수, 제조사 데이터/MAC
스크램블, 벤더 판별, 제품 카탈로그, 전송 큐/이벤트, 원격 연결 해제 상태 전이
등입니다.

## 문서

- [CLI 레퍼런스](docs/cli.md) — 전체 명령, 플래그, 종료 코드, 예제
- [TUI 가이드](docs/tui.md) — 화면, 키 바인딩, 수명주기
- [GUI 가이드](docs/gui.md) — 플래그, 패널, HTTP API, SSE, 보안
- [아키텍처](docs/architecture.md) — 패키지 맵, 전송, 벤더 라우팅
- [프로토콜](docs/protocol.md) — 와이어 포맷과 명령
- [GATT 서비스](docs/service.md) — 특성 UUID
- [검증 보고서](VERIFICATION_REPORT.md) — 테스트된 범위와 미검증 항목

## 하드웨어 상태

레퍼런스 Android 클라이언트를 바탕으로 구현하고 단위 테스트한 범위: 프레이밍,
명령 페이로드, EQ 코덱, 체크섬, 파서 동작. 아직 실기기에서 확인하지 않은 범위:
실제 ATT 쓰기 절차 선택, CCCD/notify 결과, MTU 협상, 펌웨어의 명령/EQ 수용
여부, JL 프래그멘테이션, WuQi 상태 처리, ZR DSP 출력, 실제 원격 연결 손실.

## 면책

이건 취미 프로젝트지 제품이 아닙니다. 취미는 원래 이럴 수 있습니다.

248개 제품 항목, 다섯 개 칩셋 방식, 세 개 프런트엔드, 그리고 하드웨어 테스트
0회가 들어 있습니다. 이 비율은 의도된 것입니다.

코드 대부분은 AI가 썼습니다. 사람은 일부를 읽었습니다. 테스트는 같은 AI가 세운
가정을 코드와 대조합니다. 테스트는 통과합니다. 검증은 그게 전부입니다.

이 프로젝트는 제어 대상인 이어폰에 연결된 적이 없습니다. 이어폰에서 소리를
내거나, 모드를 바꾸거나, 설정을 변경한 적도 없습니다. 코덱 테스트는 통과하고,
빌드는 통과합니다. 이어폰은 테스트하지 않았습니다.

CLI는 67개 명령을 제공합니다. 그중 실제 이어폰 설정을 바꾼 명령은 0개입니다.

아키텍처 다이어그램은 정확합니다. 화살표 10개 중 이어폰을 가리키는 화살표는
0개입니다. 실수가 아닙니다. 이 프로젝트는 이어폰에 연결된 적이 없으니까요.

명령은 문서화되지 않았고 리버스 엔지니어링한 것입니다. 잘못된 명령은 이어폰이
응답하지 않게 하거나 배터리를 소모시킬 수 있습니다.

QCY는 이 프로젝트를 보증하지 않습니다. QCY에 요청한 적도 없습니다.

이어폰이 작동을 멈추면 공식 QCY 앱이 권장 복구 방법입니다. 그 방법도 여기서는
테스트하지 않았습니다.

보증도, 책임도, 지원도, 환불도 없습니다. 가격은 0원, 환불도 0원, 하드웨어
테스트도 0회입니다. 이 프로젝트에서 일관된 부분은 이것뿐입니다.

WTFPL로 배포됩니다. 하고 싶은 대로 하십시오. 작성자는 이미 그랬습니다.

유지보수는 작성자가 QCY 이어폰을 쓸 때 이루어집니다. 작성자가 쓰지 않으면
프로젝트도 멈춥니다. 이에 대한 계획은 없습니다.

## 라이선스

WTFPL v2 — Do What The Fuck You Want To Public License. [LICENSE](LICENSE) 참고.
