# GGUI 구조적 리팩토링 계획 개요

기준 시점: `2027-01-02` · 기준 커밋: `89dad323` (`origin/main`, `#116` 반영 완료) · 분석 범위: `2026-12-31` ~ `2027-01-01` 커밋 36건, PR 25건(`#93`–`#121`, 병합 20건 · P0-1 대체 종료 2건 `#117`/`#121` · 오픈 3건 `#118`–`#120`), 3×3 멀티 프로바이더 정적 리뷰 기록 · **계획 교차 검토: Opus (`claude`, high) & Astra High (`codex:implementer`, high) 반영 완료**

> **문서 구성**
> - [overview.md](overview.md) — 전체 로드맵, 근거 요약, 오픈 PR(`#117`–`#121`) 통합 순서, 모델 검토 반영 내역, 공통 제약 및 완료 기준
> - [p0.md](p0.md) — **P0 (최우선)**: Owner 판정 통일(`resolveOwnerIn`)·Paint-time 측정 컨텍스트·동적 위젯 슬롯 수명, 코어 `PointerCancel`·명시적 Hover 격리·`ScrollWidget` 외부 오프셋 감지
> - [p1.md](p1.md) — **P1 (높음)**: UIA 세대 레이스 선행 수정, `EnvColor` 디버그 런타임+vet 이중 방어·`Theme.menu` 극성/상속 정책, `ui/menu` 4-파일 분해·리스트 경계 분리, Offload 슬롯·`canvas.go` 분해·GPU/Headless 패리티
> - [p2.md](p2.md) — **P2 (중간)**: `internal/xutil` 최소 수치 헬퍼·세터별 계약표, `vet.AllChecks()` 실행 표·`ui`↔`vet`↔`api_test` 자동 검증·`hitPressable` 커서 계약, 전역 상태 테스트 격리

---

## 1. 배경 및 진단 요약

최근 48시간 동안 실전 외부 앱(채팅 클라이언트) 기반 PR 19건과 코어 PR(`offload`, `NativeView`, `remote`, `ggui vet`)이 집중 유입되면서, 3×3 정적 리뷰가 **25건 이상의 P1 결함**을 사전에 차단했습니다. 그러나 실패 원인을 가로질러 보면 개별 PR의 실수가 아니라 **6개의 구조적 균열에서 파생된 반복 결함**입니다.

| 구조적 균열 | 최근 2일간 직접 근거 (커밋/PR) | 반복되는 실패 양상 | 담당 계획 |
|---|---|---|---|
| **1. Paint-time 지연 측정 & 수명/슬롯/기록기 단절** | `#104`, `#113`, `#114`, `#117`(CLOSED·P0-1 대체), `#118`(OPEN), `#121`(CLOSED·P0-1 대체) | 미레이아웃 자식 `paintRects` 패닉, `SlotScope` 경로 불일치, `needsEphemeralOwner`↔`resolveOwner` 모순, ownerless 위젯 메모리 누수, `UntrackDo`와 레이아웃 기록기 충돌 | [P0-1](p0.md#p0-1-owner-판정-통일-paint-time-지연-측정-컨텍스트-및-동적-슬롯-수명) |
| **2. 입력 취소/호버 격리 부재 & Scroll 물리 충돌** | `0e4b803d`, `a8f16e35`, `#106`, `#107`, `#115`, `#119`(OPEN) | `releasePress`가 `PointerUp`을 합성해 취소에도 `OnCommit` 발생, 클립 밖 드래그 vs 언마운트 구분 부재, 드래그 중 타 영역 hover 침입, `phys.animating`이 외부 오프셋 덮어씀 | [P0-2](p0.md#p0-2-코어-입력-프로토콜pointercancel--명시적-hover-격리-및-scrollwidget-외부-오프셋-감지) |
| **3. `NativeUnderlay` UIA 세대 레이스 · Offload ID 충돌 · `canvas.go` 비대화** | `#110`, `#111`, `#112`, `70b3eb85`, `f1b478a1` | `nativeAttach` 창 전환 시 세대 미검증 UIA 해제 레이스, `nativePlace` 세대 누락, 리스트 prepend/역순 이동 시 offload ID 덮어쓰기, GPU vs `Canvas.Image==nil` 차폐 드리프트 | [P1-1](p1.md#p1-1-nativeunderlay-uia-세대-레이스-선행-수정-독립-긴급-pr), [P1-4](p1.md#p1-4-offload-소유권-슬롯-및-canvasgo-분해--gpuheadless-패리티) |
| **4. `EnvColor` 무음 미해석 & `Theme.menu` 극성 혼선** | `#100`, `#101`, `#108`, `f4aca4df` | 정적 타입 `color.Color`(`OverlaySpec.Scrim` 등)에 미해석 `EnvColor` 전달이 컴파일 통과, `MenuColorInverted`에서 앱 커스텀 `Var` vs 내장 색 전파 규칙 혼선, retained 스타일 잔류 | [P1-2](p1.md#p1-2-envcolor-이중-방어디버그-런타임--vet-및-thememenu-극성상속-정책) |
| **5. `ui/menu` 비대화 & 내부 리스트 프리미티브 결합** | `#101`, `#106`, `#107`, `#119`(OPEN), `#120`(OPEN) | `ui/menu.go`(1,177줄)에 상태·뷰포트·스크롤·크롬 혼재, `Combobox`/`Select`로 `MenuStyle` 누수, `menuBody.content` 비타입화, `#119`/`#120` 엣지케이스 | [P1-3](p1.md#p1-3-uimenu-4-파일-분해-및-selectcombobox-공용-리스트-경계-분리) |
| **6. 수치 검증 파편화 · 수동 레지스트리 드리프트 · 전역 테스트 플레이크** | `#93`, `#95`, `#96`, `#99`, `#100`, `#101`, `#102`, `#107`, `#110`, `#111`, `#113`, `0e4b803d`, `7e5e627b`, `85fbb8bb` | `NaN`/`±Inf`/오버플로 반복, 과도한 clamp로 `Stack.Over` 회귀, 새 컨트롤 추가 시 5개 수동 테이블 누락, 커서 하드코딩 누락, 전역 게이지/폰트 플레이크 | [P2-1](p2.md#p2-1-수치-입력-검증-표준화-internalxutil-최소-헬퍼-및-세터별-계약표), [P2-2](p2.md#p2-2-ggui-vet--uiapi_testgo-자동-검증-및-ui-컨트롤-커서-통합), [P2-3](p2.md#p2-3-전역-상태-테스트-격리-및-환경-진단-정비) |

---

## 2. Opus · Astra High 교차 검토 핵심 반영 내역

초안 작성 후 **Opus**와 **Astra High**가 현재 코드베이스(`6cf42c4c` → `89dad323`) 및 오픈 PR diff를 직접 대조(일부 스크래치 실험 포함)하여 발견한 **치명적(P0) 설계 결함 6건**을 모두 계획에 선반영했습니다.

1. **UIA 세대 수정안 no-op 버그 교정** ([P1-1](p1.md#p1-1-nativeunderlay-uia-세대-레이스-선행-수정-독립-긴급-pr)): `nativeAttach`가 이미 `attachedGen.Store(g)`를 기록한 뒤 `unregisterUIAGen(g-1)`을 부르면 항상 early-return되는 결함 확인 → 활성 lease와 분리된 `uiaGen`/`uiaEndedGen` 도입 + `nativePlace`까지 `gen` 전달 + `visual` 수명 분리 + 독립 선행 PR로 격상.
2. **`PointerCancel`의 클립 탈락·`releasePress`·비-`Interactive` 핸들러 교정** ([P0-2a](p0.md#21-pointercancel-이벤트-및-cancelpress-경로-일원화-p0-2a--pr-1)): `canvas.go:1507` `trimToClip`이 클립 밖 pointer 영역을 버리므로 `findPointer == nil`만으로 취소하면 스크롤 드래그가 회귀 → `pressPainted`(클립 전 기록)로 교체; `window.go:605` blur 및 `drag.go`/`touch.go`/`menu.go`/`filedrag.go`가 이미 `releasePress`로 `PointerUp`을 합성하므로 `cancelPress(reason)` 호출부별 Up/Cancel 계약표 확정; 취소된 버튼의 늦은 실제 `PointerUp` 소비; `native_input.go` 등 10개 비-`Interactive` 핸들러 점검표 추가.
3. **Drag-Hover 격리와 `DragCapturer` 분리** ([P0-2a](p0.md#22-명시적-hover-격리-정책-dragcapturer와-분리-p0-2a--pr-2)): `DragCapturer`는 `PointerWidget.OnDrag`, `Custom`, `Carousel`, `TextInput` 등에도 쓰여 일괄 차단 시 커스텀 D&D가 깨짐 → 별도 opt-in 정책으로 분리하고 조상 hover 체인 유지(EXIT 대신 보존) + `hoverCacheValid`/`updateCursor` 연동 확정.
4. **`#121`의 `needsEphemeralOwner` 모순 & `UntrackDo`/슬롯 소유권 교정** ([P0-1](p0.md#p0-1-owner-판정-통일-paint-time-지연-측정-컨텍스트-및-동적-슬롯-수명)): `#121`이 `resolveOwner`만 바꾸고 `needsEphemeralOwner`를 안 바꿔 Paint 중 첫 측정 시 `ephemeral=true, scopeOwner=nil` 고착 발생 → `resolveOwnerIn(env)` 단일 함수로 통일(`#121` 머지 전/동시 반영); `UntrackDo`가 측정 기록기를 끄지 않는 문제와 overlay 선행 오너 분리; `RichText.BindSpans`의 ambient `Scope`가 `#121` `cacheOwner`에 가려지는 문제 → `slotOwnerKey` Env 전달 + 비비교 `Widget` 패닉 회피 설계.
5. **`EnvColor` 주 방어를 디버그 런타임 검사로 전환** ([P1-2](p1.md#21-envcolor-이중-방어-ggui_debug-런타임-주-방어--ggui-vet-보조-방어)): `OverlaySpec.Scrim` 등의 정적 타입이 `color.Color`여서 정적 `vet` 단독으로는 `#108`을 못 잡음 → `ggui_debug`의 `Canvas` 색 진입점 `IsEnvColor` 검사를 주 방어로, `vet`을 보조 방어로 재편; `Theme`의 `extFallback` 폐기.
6. **레지스트리 테스트 위치·CI 범위·수치 헬퍼 축소** ([P2-1](p2.md#p2-1-수치-입력-검증-표준화-internalxutil-최소-헬퍼-및-세터별-계약표), [P2-2](p2.md#p2-2-ggui-vet--uiapi_testgo-자동-검증-및-ui-컨트롤-커서-통합)): `registry_sync_test`는 `ui`만 수정한 PR에서도 CI가 실행하도록 `ui/`(기존 `TestAutoDiscoverWidgetAndEntryAPIs` 확장)에 배치; `vet` 루트 실행 명령은 `go run -C cmd/ggui . vet ../../...`; `internal/xutil`은 `Finite`/`FiniteOrZero`/`NonNegFinite` 3종으로 시작해 과설계 방지.

---

## 3. 오픈 PR(`#118`–`#120`) 및 대체 종료 PR(`#117`, `#121`) 연계 순서

`#116`은 `origin/main`(`89dad323`)에 병합되었고, **`#117`과 `#121`은 P0-1로 구조적 대체(테스트 및 `Co-authored-by` 계승)하기로 안내하고 종료**했습니다. 남은 오픈 PR 3건(`#118`–`#120`)과 본 계획의 실행 순서는 아래와 같습니다.

```mermaid
flowchart LR
    subgraph OpenPRs["오픈 PR 선반영 순서"]
        direction TB
        O1["#118 (width=0 패닉)<br/>#116 위로 리베이스 후 머지"]
        O3["#119 (TabStopAround 메모화) → #120 (중복 커밋 제거 · 테마 원복 · SpareHeight 가드)"]
    end

    P11["P1-1 (독립 선행)<br/>NativeUnderlay UIA 세대 레이스 수정"]
    P02b["P0-2b (독립 선행)<br/>ScrollWidget 외부 오프셋 감지"]
    P21["P2-1 (독립)<br/>xutil 수치 헬퍼 · 계약표"]
    P23["P2-3 (독립)<br/>전역 테스트 격리 · CI 진단"]

    O1 --> P01["P0-1 (#117/#121 대체 흡수)<br/>resolveOwnerIn · Paint 측정 · BindSpans 수명"]
    O3 --> P02a["P0-2a<br/>PointerCancel · 명시적 Hover 격리"]
    P01 --> P02a
    P12["P1-2<br/>EnvColor 이중 방어 · Theme.menu"] --> P13["P1-3<br/>ui/menu 4-파일 분해 · 리스트 분리"]
    P02a --> P13
    P02b --> P13
    P01 --> P13
    P12 --> P22["P2-2<br/>vet AllChecks · 레지스트리 자동 검증 · 커서"]
    P21 --> P14["P1-4<br/>Offload 슬롯 · canvas.go 분해 · 패리티"]
    P11 --> P14
```

| PR | 현재 상태 | 본 계획과의 관계 및 처리 방침 |
|---|---|---|
| `#116` (`EndFade`) | **MERGED** (`89dad323`) | 완료 (`messagescroller_draw_test.go`에 추가됨) |
| `#117` (`InternalMeasureInPaint`) | **CLOSED** (P0-1 대체) | 임시 `InternalMeasureInPaint` 대신 P0-1 PR 1의 `Canvas.InternalMeasureChild`로 통합 해결. `TestMessageScrollerRowMeasuredInPaintFollowsTheWidth` 및 `Co-authored-by` 계승. |
| `#121` (`ComponentWidget` ownerless) | **CLOSED** (P0-1 대체) | `needsEphemeralOwner` 모순 및 `RichText.BindSpans` 반복 누수까지 포함해 P0-1 PR 1(`resolveOwnerIn(env)`) + PR 2(`slotOwnerKey`)로 해결. `TestOwnerlessComponentEndsWithItsSurroundings` 및 `Co-authored-by` 계승. |
| `#118` (`MessageScroller` width=0) | **OPEN** | `#116` 위로 `messagescroller_draw_test.go` 리베이스 후 즉시 머지(P0-1과 독립된 필수 크래시 수정). |
| `#119` (`ContextMenu` 키보드/`TabStopAround`) | **OPEN** | `focus.go:315–334` 중첩 `TabStopAround` 반복 재귀 메모화(또는 역순 계산) 보완 후 머지. |
| `#120` (`MenuStyle.Bar`/`Edge`/`SpareHeight`) | **OPEN** | `#119` 머지 후 리베이스(중복 커밋 제거), `ui/menu_style.go:126–133` 기본 테마 복귀 시 `Edge`/`SpareHeight` 원복 및 `PopupWidget.SpareHeight` 비유한 가드 보완 후 머지. |

---

## 4. 단계별 우선순위 및 PR 분할 매트릭스

| 단계 | 작업 ID | 핵심 산출물 | 위험도 | 선행 의존 | 권장 PR 수 |
|---|---|---|---|---|---|
| **선행 긴급** | [P1-1](p1.md#p1-1-nativeunderlay-uia-세대-레이스-선행-수정-독립-긴급-pr) | `underlayView` `uiaGen`/`uiaEndedGen` 분리 + `nativePlace` 세대 전달(현존 레이스 제거) | 중간 | 없음 | 1 PR |
| **선행 독립** | [P0-2b](p0.md#23-scrollwidget-외부-오프셋-쓰기-감지-p0-2b--독립-pr) | `ScrollWidget` 바인딩 외부 쓰기 감지(Layout/Paint/Adopt/jumpTo/wheelStep/settle 일관화) | 중간 | 없음 | 1 PR |
| **P0** | [P0-1](p0.md#p0-1-owner-판정-통일-paint-time-지연-측정-컨텍스트-및-동적-슬롯-수명) | ① `resolveOwnerIn(env)` + `Canvas.InternalMeasureChild` + `ggui_debug` Unlaid 가드(PR 1, `#117`/`#121` 회귀 테스트 계승), ② `RichText.BindSpans` `slotOwnerKey` 증분 수명 정리(PR 2) | 높음 | `#118` | 2 PR |
| **P0** | [P0-2a](p0.md#21-pointercancel-이벤트-및-cancelpress-경로-일원화-p0-2a--pr-1) | `PointerCancel` (`pressPainted`·`cancelPress` 표·늦은 Up 소비·비-`Interactive` 10곳 점검) + 명시적 Hover 격리(조상 유지) | 높음 | `#119`, `#120`, P0-1 | 2 PR |
| **P1** | [P1-2](p1.md#p1-2-envcolor-이중-방어디버그-런타임--vet-및-thememenu-극성상속-정책) | `ggui_debug` `Canvas` `IsEnvColor` 검사(주 방어) + `vet` `unresolvedcolor`(보조) + `Theme.menu` 극성 명문화/`WithMenu` | 중간 | 없음 | 2 PR |
| **P1** | [P1-3](p1.md#p1-3-uimenu-4-파일-분해-및-selectcombobox-공용-리스트-경계-분리) | `ui/menu.go` 4-파일 분해(`menu.go`/`menu_nav.go`/`menu_viewport.go`/`menu_chrome.go`), `menuRowsProvider` 타입 강제, `Combobox`/`Select` 모드-스타일 분리 | 중간 | `#120`, P0-1, P0-2a, P0-2b, P1-2 | 2 PR |
| **P1** | [P1-4](p1.md#p1-4-offload-소유권-슬롯-및-canvasgo-분해--gpuheadless-패리티) | ① `canvas_offload_cover.go` 순수 이동 PR(PR 1), ② GPU vs 실제 `Canvas.Image==nil` 패리티 정리(PR 2), ③ Offload 소유권 슬롯(`skeleton`/`spinner`/`shimmer` 포함, 동일 프레임 역순 이동 방어)(PR 3) | 높음 | P1-1, P2-1(권장) | 3 PR |
| **P2** | [P2-1](p2.md#p2-1-수치-입력-검증-표준화-internalxutil-최소-헬퍼-및-세터별-계약표) | `internal/xutil/num.go` 3종(`Finite`, `FiniteOrZero`, `NonNegFinite`), 이관 대상 정비, 세터별 수치 계약표 테스트 | 낮음 | 없음 | 1 PR |
| **P2** | [P2-2](p2.md#p2-2-ggui-vet--uiapi_testgo-자동-검증-및-ui-컨트롤-커서-통합) | `vet.AllChecks()` 실행 표, `ui/api_test.go` 기존 자동 탐색기 확장 + `vet` 테이블 교차 검증, `hitPressable` + `Default`/`Pointer` 커서 감사 | 낮음 | P1-2(권장) | 2 PR |
| **P2** | [P2-3](p2.md#p2-3-전역-상태-테스트-격리-및-환경-진단-정비) | `fontsys` 테스트 격리, `TextureImages` 소유 자원 기준 검증, `TestRendered` CI 실행 보장, `docs/testing.md` homun 가이드 | 낮음 | 없음 | 1 PR |

---

## 5. 전 단계 공통 아키텍처 제약 및 검증 게이트

1. **패키지 경계 불변식** ([imports_test.go](../../../imports_test.go)):
   - `TestEnginePackagesStayBelowTheUI` & `TestBoundaryEnginesMatchTaskfile`: `internal/xutil`은 `enginePackages`에 포함되나 `Taskfile.yml` `ENGINES`에서 제외되어 공용 수치 헬퍼 배치에 적합합니다.
   - `TestOptionalAndShipPackagesUsePublicAPI`: `examples`/`router`/`i18n`/`audio`/`inspect/panel`/`ship/*`/`fonts/*`은 `internal/*` import 금지(단, `imports_test.go:268`에 명시된 대로 `router`, `i18n`, `ship/*`의 `internal/reactive`만 예외 허용).
   - 루트 `ggui`는 `ui`/`widget`을 import할 수 없으며, `wdfx`는 `internal/platform/dcomp`만 사용합니다.
2. **성능·할당·공개 호환성 계약**:
   - `theme.InternalMenu` 0-alloc 계약(`TestInternalMenuBorrowsWithoutAllocating`) 유지.
   - `PointerCancel`처럼 공개 동작(`PointerWidget.OnUp`, `Custom` 포인터, blur 시 `Slider.OnCommit`)이 달라지는 변경은 **CHANGELOG 및 `docs/input.md`에 명시**.
3. **CI `ggui_debug` 커버리지 확대**:
   - 현재 `.github/workflows/ci.yml`의 `-tags ggui_debug` 잡은 `. ./widget ./internal/reactive`만 실행합니다. P0-1의 Unlaid-Paint 진단 및 P1-2의 `IsEnvColor` 디버그 검사가 `ui`/`ui/chat` 컨트롤까지 커버하도록 CI 대상에 `./ui ./ui/chat`을 추가합니다.
4. **공통 검증 명령 세트** (저장소 루트 기준):
   ```bash
   go test -race ./...
   go test -tags ggui_debug . ./internal/reactive ./widget ./ui ./ui/chat
   go test -tags ggui_inspector . ./widget ./internal/apitest
   go test -C cmd/ggui -race ./...
   go run -C cmd/ggui . vet ../../...
   go vet ./... && GOOS=windows go vet ./... && GOOS=linux go vet ./...
   GOOS=js GOARCH=wasm go build .
   HOMUN_CORPUS_STRICT=1 go test ./widget ./ui
   ```
   > 주의: `go run -C cmd/ggui . vet ./...`는 `cmd/ggui` 디렉터리 내부만 검사합니다. 저장소 전체를 검사하려면 반드시 `../../...`를 전달해야 합니다.
