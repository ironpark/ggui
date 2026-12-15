# IME Architecture & Redesign Plan (v2 — Post-Review)

[Documentation](README.md) · [Input and focus](input.md) · [Windows and the desktop](windows-and-platform.md)

`ggwd`(기준 `v0.5.1`)와 `ggui`(기준 `v0.22.3`)의 IME(Input Method Editor) 파이프라인에서 발생한 이벤트 순서 역전, 주변 텍스트 오프셋 불일치, 플랫폼별 상태 동기화 기술부채를 제거하기 위한 **3단계(Phase 1, Phase 2, Phase 3) 상세 설계 문서**입니다.

> [!NOTE]
> 본 문서(v2)는 `ggui` 및 `ggwd` 실제 코드베이스 대조 검토(Astra / Fable 아키텍처 리뷰)에서 식별된 하위 호환성, 포인터-키 인터리빙, `unmark`+`insertText` 원자성, 메인 스레드 ↔ UI 고루틴 시차(`seq`), 비-macOS `KeyEvent` 소비 표시, 선택 영역 가상 문서 오프셋, 원격 프로토콜(`remote`/`ggviewer`) 이슈를 모두 반영한 개정판입니다.

---

## On this page

- [1. 배경 및 문제 정의](#1-배경-및-문제-정의)
- [2. 목표 아키텍처 및 핵심 불변식](#2-목표-아키텍처-및-핵심-불변식)
- [3. Phase 1: `ggwd` 플랫폼 계층 정렬 (Opt-in Ordered Mode)](#3-phase-1-ggwd-플랫폼-계층-정렬-opt-in-ordered-mode)
- [4. Phase 2: `ggui` 단일 순차 입력 스트림 및 `platformIME` 직결](#4-phase-2-ggui-단일-순차-입력-스트림-및-platformime-직결)
- [5. Phase 3: 에디터 가상 문서 오프셋 통합 및 macOS 입력소스 스탬프](#5-phase-3-에디터-가상-문서-오프셋-통합-및-macos-입력소스-스탬프)
- [6. 롤아웃 및 하위 호환성 전략](#6-롤아웃-및-하위-호환성-전략)
- [7. 검증 및 테스트 매트릭스](#7-검증-및-테스트-매트릭스)

---

## 1. 배경 및 문제 정의

### 1.1 현행 파이프라인의 구조적 한계

1. **macOS `keyDown:`의 선행 `KeyEvent` 발행 (`ggwd/internal/glfw/cocoa_window_darwin.go`)**
   - 현행 macOS 백엔드는 `window.inputKey(..., Press, ...)`를 먼저 발행한 뒤 `interpretKeyEvents:`를 실행합니다.
   - 이를 사후 보정하기 위해 `TextEvent.Passthrough`, `Window.pendingKeyDown`, `Window.pendingKeyCanConsume`, `Window.imeComposing`, `canKeyStartIME()`, `shouldDeferIME()` 같은 휴리스틱 상태머신이 `ggui`에 누적되었습니다.

2. **프레임 내 이중 입력 큐 및 포인터 분리 (`ggui/window.go`, `ggui/input.go`)**
   - 포인터(`down`/`up`), 키(`keys`), IME(`internal/platform/ime`의 `chan textInputState` + `Composer`)가 서로 다른 큐로 분리되어 있습니다.
   - 한 프레임 안에 `Backspace → TextEvent → Enter` 또는 `Field A 커밋 → Field B 클릭 → 새 입력`이 들어오면 도착 순서가 깨지거나 `imeSteps` / `dispatchSegmentedKeys()`로 재조립해야 합니다.

3. **메인 스레드 ↔ UI 고루틴 시차 및 세션 토글 우회**
   - `ggwd`는 OS 메인 스레드에서 `native.before/after`를 기반으로 상대 `Replacement` 오프셋을 계산하고, `ggui`는 UI 고루틴에서 프레임 단위로 `ed.Text`를 갱신합니다.
   - 세대/시퀀스(`seq`) 구분 없이 컨텍스트를 덮어쓰거나 `SetTextInputEnabled(false/true)` 토글로 TSM을 초기화하면, 빠른 연속 입력 시 첫 자모 유실이나 이전 문맥 기준 오삭제가 발생할 수 있습니다.

### 1.2 Zed(`gpui`) 비교와 `ggui` 맞춤 설계 원칙

| 영역 | Zed (`gpui`) | `ggui` / `ggwd` 제약 | 본 설계의 해법 |
|---|---|---|---|
| **스레드 경계** | OS 메인 스레드가 에디터 버퍼를 동기 직접 호출 | OS 메인 스레드(`ggwd`) ↔ UI 고루틴(`ggui`) 분리 | **`ggwd` 트랜잭션 버퍼에서 IME 선행 처리 후 단조 시퀀스(`Seq`)가 찍힌 시간순 이벤트 발행** |
| **키 억제 vs 보존** | IME 소비 시 `KeyDown` 미발행 | `ggwd` 직접 소비자(게임 등) 및 `Tab → Space` 시차, `Keyboard` 상태 유지 필요 | `KeyEvent`를 삭제하지 않고 **IME 이벤트 뒤에 `KeyEvent{ConsumedByIME: true}`로 발행** (옵트인 모드) |
| **이벤트 싱크** | `EntityInputHandler` 직접 구현 | 공개 `ggui.NewIME(IMEHandler)` + `TickHandler` + `SetIME` + Wasm(`js`) 호환 필수 | 신규 위젯 인터페이스 도입 없이 **`platformIME` 드라이버를 단일 싱크로 유지** |
| **조합(preedit) 저장** | 실제 버퍼에 삽입 + 하이라이트 | `State[string]` 바인딩 (`OnChange` 조기 발화 방지 필요) | **`t.composition` 분리 유지** + 커밋/조합종료 원인 구분으로 단일 원자 편집 보장 |

---

## 2. 목표 아키텍처 및 핵심 불변식

### 2.1 데이터 흐름 (Target Flow)

```mermaid
flowchart TD
    A1["OS Main Thread (ggwd Ordered Mode)"] --> A2["keyDown: [inputContext handleEvent:] 트랜잭션 실행"]
    A2 --> A3["1. CompositionEvent / TextEvent (Seq 스탬프) 먼저 큐잉"]
    A3 --> A4["2. KeyEvent(Press, ConsumedByIME, IMEInputSource) 뒤에 큐잉"]
    A4 --> A5["UI Goroutine Window.handle(): 단일 순차 슬라이스 pending.events"]
    A5 --> A6[" 포인터 Down/Up + Key + Text + Composition 모두 도착 순서 보존 "]
    A6 --> A7["inputState.dispatch(): 이벤트별 Mods/Focus 갱신 및 라우팅"]
    A7 --> A8["platformIME -> IMEHandler -> TextInputWidget (Seq 검증 & 원자 편집)"]
```

### 2.2 핵심 불변식 (Invariants)

1. **시간순 불변식 (Chronological Transaction Order)**: 옵트인(`OrderedTextInput`) 창에서 하나의 네이티브 키 입력이 IME 출력과 키 이벤트를 함께 만들면, 모든 `CompositionEvent`/`TextEvent`가 해당 `KeyEvent(Press)`보다 **먼저** 발행된다.
2. **비파괴 소비 마킹 (Non-Destructive IME Consumption)**: 출력 가능 키나 후보 조작 키가 IME에 소비되더라도 `KeyEvent(Press)` 자체를 유실시키지 않고 `ConsumedByIME: true`를 표시해 뒤에 발행한다. 이를 통해 `ggwd.Keyboard` 상태와 `KeyRelease` 짝을 보존하고, UI 고루틴에서 포커스가 이미 비편집 위젯(예: `Tab → Space` 버튼)으로 이동한 경우 키를 정상 복구한다.
3. **단일 순차 스트림 (Unified Discrete Event Stream)**: 한 프레임 내 `PointerDown`, `PointerUp`, `KeyPress`, `KeyRelease`, `Composition`, `Text`는 발생 시점의 좌표·모디파이어를 가진 단일 슬라이스에서 순서대로 실행된다(순수 이동 `MouseMove`와 `Scroll`만 인접 구간 합산).
4. **커밋·취소 원자성 (Atomic Commit & Non-Destructive Cancel)**:
   - 대체 조합(`imeReplaced`) 중 커밋은 중간 삭제 없이 **1회의 편집·1회의 `OnChange`·1개의 undo 단위**로 적용된다.
   - 앱 유발 취소(`ResetTextInput`, `Escape`, 포커스 이탈)의 종료 이벤트는 원본 텍스트를 삭제하지 않고 선택만 접는다.
5. **시퀀스 정합성 및 UTF-8 안전성 (Sequence & UTF-8 Safety)**:
   - 메인 스레드와 UI 고루틴 간 `SetTextInputContext` / `ResetTextInput`은 단조 증가 `Seq`를 기준으로 더 새로운 메인 스레드 입력을 덮어쓰거나 취소하지 않는다.
   - 모든 주변 텍스트 치환은 가상 문서(`before + after`) 원점 기준 **시작 내림(floor)·끝 올림(ceil)** UTF-8 룬 경계 스냅을 따른다.

---

## 3. Phase 1: `ggwd` 플랫폼 계층 정렬 (Opt-in Ordered Mode)

> 대상 저장소: `github.com/ironpark/ggwd` (목표 릴리즈: `v0.6.0`)

### 3.1 하위 호환을 위한 명시적 Opt-in (`Window.SetTextInputOrdered`)

- `ggwd`의 창은 기본값이 `textEnabled = true`(`internal/glfw/native_window.go:58`)이며, `ggui v0.22.x`의 `Window.handle()`은 기존 `KeyEvent → TextEvent(Passthrough)` 순서를 전제로 `pendingKeyDown`을 계산합니다.
- 기본 동작을 바꾸면 기존 `ggui v0.22.x`에서 `Backspace↓ → Text(Passthrough) → Enter↓` 시 `Backspace`가 `Text`의 원인 키로 오인되어 커밋된 글자 끝이 잘리고, 일반 `ggwd` 게임/도구 소비자와도 호환이 깨집니다.
- **설계**:
  - `Window.SetTextInputOrdered(ordered bool)`(또는 `WindowOptions.OrderedTextInput bool`, 기본값 `false`)를 추가합니다.
  - `ordered == false`(기본): `ggwd v0.5.1`과 100% 동일하게 동작합니다.
  - `ordered == true`: `ggui v0.23.0`이 창 생성 직후 활성화하며, 아래 §3.2~§3.5 계약을 따릅니다.

### 3.2 macOS `keyDown:` 트랜잭션 처리 (`cocoa_window_darwin.go`, `native_window_darwin.go`)

#### `[NSTextInputContext handleEvent:]` 및 트랜잭션 버퍼

`interpretKeyEvents:`는 반환값이 없어 후보창 전용 키(`Tab`/`Enter`/`Escape`/`Arrow`, `setMarkedText:` 미호출)와 길게 누르기 악센트 팝업 소비 여부를 구분할 수 없습니다. 대신 `[inputContext handleEvent:event]`의 `BOOL` 반환값과 트랜잭션 버퍼를 함께 사용합니다(수식키 단독 입력은 macOS에서 `flagsChanged:`로 오므로 `keyDown:`의 수식키 체크는 불필요).

```go
// cocoa_window_darwin.go — keyDown: (ordered == true 경로)
hasMarked := window.platform.markedText != 0
// 조합 중(hasMarked)에는 일본어 IME의 Ctrl+J/K/L/H/P/N 등이 동작하도록 IME에 먼저 전달한다.
// 조합 중 Cmd(ModSuper) 단축키는 잔존 markedText가 남지 않도록 먼저 확정/정리한 뒤 키로 보낸다.
if hasMarked && mods&ModSuper != 0 {
    window.commitOrDiscardMarkedForShortcut()
    window.inputKeyEx(key, int(keyCode), Press, mods, false)
    return
}

useIME := window.native.textEnabled && (hasMarked || mods&(ModControl|ModSuper) == 0)
if !useIME {
    window.inputKeyEx(key, int(keyCode), Press, mods, false)
    if !window.native.textEnabled {
        characters := cocoa.NSString{ID: event.Send(sel_characters)}
        window.inputCharacters(characters.String(), mods, mods&(ModSuper|ModControl) == 0)
    }
    return
}

// 트랜잭션 시작: 내부의 setMarkedText / unmarkText / insertText / doCommandBySelector 기록
tx := window.beginKeyTransaction()
handled := false
if ctx := self.Send(sel_inputContext); ctx != 0 {
    handled = cocoa.Send[bool](ctx, sel_handleEvent, event)
}
res := window.endKeyTransaction(tx, handled)
// 1) res.events (CompositionEvent / TextEvent) 를 발생 순서대로 먼저 emit.
//    단, insertNativeText 내부의 sel_unmarkText 가 만든 직전 빈 Done 은
//    뒤따르는 TextEvent 커밋에 통합하여 불필요한 선행 빈 Done 발행을 억제한다(§4.3 원자성).
res.flushIMEEvents()

// 2) KeyEvent(Press) 는 항상 뒤에 발행하되 소비 여부를 정확히 표시한다.
consumedByIME := !res.doCommand && (res.handled || res.producedIME)
window.inputKeyEx(key, int(keyCode), Press, mods, consumedByIME)
```

- **판정 순수 함수 분리**: `classifyIMEKey(doCommand, handled, producedIME, wasComposing, stillComposing bool) (consumed bool)`을 순수 함수로 분리해 `NSEvent` 합성 없이 모든 조합을 단위 테스트합니다(실제 macOS 버전/입력기별 `handleEvent:` 반환값은 `textinput_darwin_test.go` 및 실기 테스트로 교차 검증).
- **`Option(Alt)` 처리**: `ModAlt`는 `useIME = true`를 통과합니다. `Option+e → é`(dead key `setMarkedText` → `consumedByIME=true`)와 `Option+Left` / `Option+Shift+Left`(`doCommandBySelector:moveWordBackward:` → `doCommand=true`, `consumedByIME=false`)가 모두 정확히 구분됩니다.
- **`performKeyEquivalent:`**: 현행 `cocoa_window_darwin.go:516-540`은 `Ctrl+Tab`, `Ctrl+Esc`, `Cmd+.`만 직접 처리 후 `YES`를 반환하고 나머지는 `super`(앱 메뉴 가속키 등)에 위임합니다. 메뉴가 소비한 `Cmd+V` 등은 `keyDown:`에 도달하지 않으므로 위젯의 클립보드/메뉴 액션 핸들러가 `Confirm()`(내부 리셋 포함)을 호출해 TSM 표식을 정리합니다.
- **`KeyRelease` 짝 보장**: `KeyEvent(Press)`를 억제하지 않고 `ConsumedByIME: true`로 발행하므로 `w.keys[key]` 상태, repeat 판정, focus-loss synthetic release, `ggwd.Keyboard`가 모두 예외 없이 대칭을 유지합니다.

### 3.3 비-macOS 백엔드의 `ConsumedByIME` 통일

Windows, X11, Wayland에서도 `ordered == true`일 때 동일한 `KeyEvent.ConsumedByIME` 의미를 제공합니다.

- **Windows (`win32_window_windows.go`)**:
  - `wParam == _VK_PROCESSKEY`는 기존대로 IME가 소비(내부 조합 키).
  - 일반 `WM_KEYDOWN` 직후 `window.native.textEnabled && mods&(ModControl|ModSuper) == 0`일 때 `_PeekMessageW(..., _WM_CHAR, _WM_DEADCHAR, _PM_NOREMOVE)`가 존재하고 제어문자가 아니면 `ConsumedByIME: true`를 찍어 발행합니다. 덕분에 `ggui`에서 `Key(A, ConsumedByIME: true) → Text("a")`가 `Window.OnKey`나 `Exclusive` bare-key 단축키를 오발화시키지 않습니다.
- **X11 (`x11_window_linbsd.go`)**:
  - `XFilterEvent`가 필터링한 키는 XIM 소유. 필터링되지 않은 `KeyPress`에서 `Xutf8LookupString`이 출력 가능 텍스트(`inputText`)를 함께 생성하는 경우 `ConsumedByIME: true`를 표시합니다.
- **Wayland (`wl_input_linbsd.go`)**:
  - `zwp_text_input_v3` 활성 조합 중에 `wl_keyboard`로 도착한 키는 IME가 소비하지 않고 통과시킨 키이므로 `ConsumedByIME: false`를 유지합니다(단, xkb 문자 합성은 계속 생략). 반대로 xkb compose(dead key) 시퀀스가 진행 중이거나 xkb 문자 합성이 출력 가능 텍스트를 생성해 소비한 키에는 `ConsumedByIME: true`를 표시합니다.

> [!IMPORTANT]
> **플랫폼별 프로토콜 한계 명시**: macOS(`handleEvent:` 단일 콜백)와 달리 Wayland(`wl_keyboard` ↔ `zwp_text_input_v3` 별도 프로토콜 스트림)와 X11 비동기 XIM(forward/put-back)은 OS 프로토콜 수준에서 모든 후보창 키에 대해 단일 트랜잭션 원자성을 제공하지 않습니다. 따라서 이들 백엔드에서는 프로토콜이 제공하는 수신 순서를 그대로 보존하며, 확인되지 않은 절대 순서 가정을 강제하지 않습니다.

### 3.4 macOS `mouseDown:` 소유권 및 클릭 시 조합 확정 (`cocoa_window_darwin.go`)

1. **후보창 클릭 소비와 드래그/릴리즈 짝맞춤**:
   - `window.native.textEnabled`일 때 `[ctx handleEvent:event]`가 `true`를 반환하면 후보 UI가 소비한 클릭이므로 `window.native.imeMouseButtons |= 1 << button`에 기록하고 앱 `MouseDown`을 생략합니다.
   - 대응하는 `mouseDragged:` / `mouseUp:`에서도 해당 비트가 켜져 있으면 `[ctx handleEvent:event]`에만 전달하고 비트를 내린 뒤 앱 `MouseUp`을 생략해 **고아 `PointerUp`과 오작동 네이티브 DnD(`noteMouseDown`)를 방지**합니다.
2. **앱 클릭 시 데이터 무손실 확정 (Discard 금지)**:
   - `[ctx handleEvent:event]`가 `false`를 반환했을 때 `ggwd`가 임의로 `discardMarkedText` + 빈 `unmarkText`를 보내면 `t.composition`에 있던 마지막 한글 음절이 증발하거나 재변환 원문이 삭제됩니다.
   - 대신 `MouseButtonEvent`를 단일 스트림 순서대로 `ggui`에 전달하고, `ggui`의 포커스 이동/`TextInputWidget.HandlePointer`가 기존 정책대로 **`Confirm()`(현재 preedit 1회 커밋 + `ResetTextInput(seq)`)**을 실행해 macOS·Windows·X11·Wayland 4개 플랫폼 모두 동일하게 "클릭 시 조합 확정 후 커서/포커스 이동"을 보장합니다.

### 3.5 세대 안전 `Window.ResetTextInput(seq uint64)` 및 컨텍스트 시퀀스 (`ggwd`)

#### 시퀀스 모델
- `ggwd` 창은 메인 스레드에서 IME 이벤트(`CompositionEvent`, `TextEvent`)를 생성할 때마다 단조 증가 `uint64` 시퀀스(`native.imeSeq++`)를 부여해 이벤트의 `Seq` 필드에 실어 보냅니다.
- **퍼블릭 API (`ggwd/window.go`)**:
  - `SetTextInputOrdered(ordered bool)`
  - `ResetTextInput(upToSeq uint64)` (또는 인자 없는 `ResetTextInput()`이 마지막 전달 시퀀스를 사용; 내부 `ui` 계층은 `upToSeq` 전달)
  - `SetTextInputContextAt(before, after string, seq uint64)` (기존 `SetTextInputContext(before, after)`는 하위 호환 래퍼로 유지)

#### 메인 스레드 경쟁 방어 규칙
1. **`ResetTextInput(upToSeq)`**:
   - 메인 스레드 도착 시 `upToSeq != 0 && window.native.imeSeq > upToSeq`이면, UI 고루틴이 제출(`Enter`)을 처리하는 사이에 사용자가 **이미 다음 새 자모(예: `"ㄴ"`)를 입력하기 시작한 것**이므로 `discardMarkedText`를 건너뛰어 첫 자모 유실을 막습니다.
   - `window.native.imeSeq <= upToSeq`일 때만 플랫폼별 리셋을 수행하며, 이 리셋이 내부적으로 유발하는 `unmarkText` 콜백은 `Reason: Reset`(또는 앱 리셋 가드)으로 처리해 에디터가 원문을 삭제하지 않게 합니다.
2. **`SetTextInputContextAt(before, after, seq)`**:
   - `seq < window.native.imeSeq`이면 메인 스레드가 그사이 새 커밋/조합으로 `native.before/after`를 더 앞으로 전진시킨 상태이므로 낡은 스냅샷으로 덮어쓰지 않습니다(단, 앱이 명시적으로 텍스트를 강제 변경한 새 세대 리셋과 함께 호출된 경우는 반영).

#### 플랫폼별 `ResetTextInput` 구현 세부

| 플랫폼 | 구현 (`withNativeWindow` 메인 스레드 경로) | 주의 사항 및 기존 가드 재사용 |
|---|---|---|
| **macOS** | `[ctx discardMarkedText]` + `[ctx invalidateCharacterCoordinates]` + `unmarkText` (`discardingIME=true` 가드 하에 실행) | `markedText == nil` 상태의 한글 TSM 단어 버퍼까지 비워지는지 실기 E2E로 확정 전까지 `resetNeedsReactivate` 폴백 플래그 유지. |
| **Windows** | 기존 `discardingIME` 재진입 가드(`native_window_windows.go:30`) 안에서 `ImmGetContext` → `ImmNotifyIME(NI_COMPOSITIONSTR, CPS_CANCEL, 0)` → `ImmReleaseContext` | 취소 도중 동기 재진입하는 `WM_IME_COMPOSITION`/`ENDCOMPOSITION` 중복 발행 차단. |
| **X11** | 기존 `w.ResetInputContext()`(`x11_ime_linbsd.go:321`) 재사용 | `callXIMSync(xmbResetIC)` put-back 순서 보존, 반환 포인터 `XFree`, 반환값 없는 XIM의 지연 커밋 억제(`discardedText`), `native.composing` 정리 유지. |
| **Wayland** | 자유 함수 `wlResetInputContext(w)`(`wl_ime_linbsd.go:493`) 호출 | `disable→commit` 및 `enable+상태재전송→commit`의 **2-serial** 프로토콜 사이클임을 명시하고 `minValidSerial` 방어로 이전 serial의 늦은 `Done` 무시. |
| **JS (Wasm)** | `ggwd` 창 메서드는 no-op; `ggwd/exp/textinput`의 DOM `<textarea>` `Confirm`/`Cancel`/`Rebase`가 담당 | 브라우저 경로 변경 없음. |
| **Remote** | `remote/protocol.go`의 `WindowRequest` / `TextInputState`에 단조 증가 `ResetCounter uint64`와 `Ordered bool` 추가 + `cmd/ggviewer` 라우팅 | 프로토콜 버전 협상: 구버전 뷰어 연결 시 기존 `Enabled: false → true` 토글로 자동 폴백하며, 호스트는 구 뷰어 스트림에 한해 `Passthrough` 1-키 보정을 유지. |

---

## 4. Phase 2: `ggui` 단일 순차 입력 스트림 및 `platformIME` 직결

> 대상 저장소: `github.com/ironpark/ggui` (목표 릴리즈: `v0.23.0`)

### 4.1 포인터·키·IME를 아우르는 단일 순차 스트림 (`input.go`, `window.go`)

포인터 클릭이 포커스를 바꾸므로 `PointerDown`/`PointerUp`을 키·IME와 **같은 슬라이스**에 넣어야 불변식 3이 성립합니다.

```go
// TextRange aliases ggwd.TextRange so ggui and widget share one offset type.
type TextRange = ggwd.TextRange

type frameEventKind uint8

const (
	frameEventPointerDown frameEventKind = iota
	frameEventPointerUp
	frameEventKeyPress
	frameEventKeyRelease
	frameEventComposition
	frameEventText
)

type frameEvent struct {
	kind           frameEventKind
	pos            Point       // PointerDown / PointerUp 시점의 정확한 좌표
	button         MouseButton // 마우스 버튼
	fromTouch      bool        // 터치 합성 여부
	key            KeyboardKey
	mods           Mods        // 해당 이벤트 시점의 정확한 held + event Mods
	consumedByIME  bool        // KeyEvent.ConsumedByIME
	imeInputSource bool        // KeyEvent.IMEInputSource (Phase 3)
	text           string
	start, end     int         // Composition 선택 범위 (UTF-8 byte offset)
	done           bool        // Composition 종료 여부
	replacement    *TextRange  // caret/selection 기준 상대 UTF-8 byte 범위
	seq            uint64      // ggwd IME 이벤트 시퀀스
}
```

#### 기존 `frameInput` 필드와의 호환 뷰 (`OverlayInput`, `Probe`, `idle`, `observers`)
- `OverlayInput`(`overlay.go:36`), `notifyObservers`(`input.go:530`), `frameLoop.noteUserInput`(`window_draw.go:26`), `touch.go`는 여전히 `frameInput`의 요약 필드(`keys`, `text`, `down`, `up`, `mods`)를 참조합니다.
- 따라서 `Window.onKeyEvent` / `onMouseButtonEvent` / `handle`은 **`pending.events`를 단일 진실 공급원(source of truth)으로 기록**하면서 요약 뷰 필드도 함께 채우고(또는 `takeInput()`에서 파생), `Probe`처럼 구형 필드(`keys`/`text`/`down`/`up`)만 직접 채운 테스트 입력은 `normalizeFrameInput(&f)`에서 `[PointerDown..., KeyPress..., Text, KeyRelease..., PointerUp...]` 순서의 `f.events`로 변환해 **단 하나의 디스패치 루프**로 실행합니다.

### 4.2 `platformIME` 단일 싱크 유지 (`ime.go`, `internal/platform/ime`)

서드파티 커스텀 위젯(`NewIME(IMEHandler)` + `TickHandler`), `ui.InputOTPWidget`, `SetIME(fake)` 테스트, Wasm(`js`) 빌드를 100% 보존하기 위해 **위젯에 새 인터페이스를 강제하지 않고 `platformIME`를 이벤트 싱크로 유지**합니다.

1. **공개 API 무변경**:
   - `ggui.IME` (5개 메서드: `Update`, `Confirm`, `Cancel`, `Rebase`, `Typed`) 시그니처 그대로 유지.
   - `ggui.IMEHandler`는 기존 필드를 모두 유지하고, Phase 3용 선택 콜백만 optional 필드로 확장 가능(nil이면 기존 `Commit`/`Replace`/`ReplaceComposition` 호출).
2. **빌드 태그별 드라이버 분리**:
   - **`!js` (`ime_native.go`)**: Ebitengine 포크 `session.go` / `composer.go` / `ime.go` 채널·큐 계층(약 1,100줄)을 대체하는 직접 드라이버 `nativeIME`.
     - 포커스된 위젯이 `HandleTick() → Update(caret)`를 호출하면 현재 창의 활성 `nativeIME` 소유자로 자신을 등록하고 네이티브 `SetTextInputEnabled(true)` 및 캐럿 좌표를 활성화한 뒤 `(false, nil)`을 반환합니다.
     - `dispatchEvents`가 `frameEventComposition` / `frameEventText`를 만나면 활성 `nativeIME`에 직접 전달해 즉시 `IMEHandler` 콜백을 동기 실행합니다.
     - `Confirm()`은 조합 중이면 `IMEHandler.Commit(composition)`을 1회 호출해 로컬 확정한 뒤 `ime.Reset(win, lastSeq)`를 호출합니다.
     - `Cancel()`은 로컬 조합만 비우고(`IMEHandler.Composition("", 0)` — `imeReplaced` 원문 보존) `ime.Reset(win, lastSeq)`를 호출합니다.
   - **`SetIME(fake)` 활성 시**: 현재 world에 커스텀 `SetIME` 팩토리가 설치된 경우, `HandleTick()`의 `consumed == true` 키 억제 및 `KeyText → Typed` 기존 경로가 그대로 동작합니다.
   - **`js` (Wasm, `ime_other.go`)**: 기존 `ggwd/exp/textinput` (`Composer` + DOM `<textarea>`) 경로를 그대로 유지합니다. `js`에서 비포커스 시 올라오는 `ggwd.TextEvent`는 기존처럼 `KeyText → Typed`(Composer 활성 시 무시)로만 흘러 이중 커밋이 발생하지 않습니다.

### 4.3 `Done` + `Text` 원자성 및 취소 의미 분리

1. **커밋 수반 `unmarkText` 병합**:
   - macOS `insertNativeText`가 내부에서 부르는 `sel_unmarkText`는 커밋 트랜잭션의 일부이므로 별도 선행 `Composition("", Done: true)`를 내보내지 않고 `TextEvent` 하나로 발행합니다(트랜잭션이 `TextEvent` 없이 `unmarkText`만 호출한 경우에만 `Composition("", Done: true)` 발행).
2. **빈 조합(`text == ""`)의 3가지 원인 구분**:
   - **원인 A — 커밋 직후 정리**: `deliverText`가 먼저 `IMEHandler.Commit` / `Replace`를 호출해 **단 1번의 편집·undo·`OnChange`**로 대체 범위를 치환하고 `imeReplaced = false`로 내린 뒤, `IMEHandler.Composition("", 0)`으로 오버레이만 끕니다.
   - **원인 B — 사용자의 조합 삭제(Backspace / 빈 대체)**: `done == false && text == ""`이거나 `done == true && repl != nil && text == ""`인 경우 → IME가 대체 중이던 글자를 지운 것이므로 선택된 `imeReplaced` 구간을 삭제하고 `commit()`합니다.
   - **원인 C — 취소 / 리셋 / 포커스 이탈**: `Cancel()` 호출 또는 `done == true && repl == nil && text == ""`인 경우 → `imeReplaced = false`로 내리고 선택만 캐럿으로 접어 **원본 텍스트를 100% 보존**합니다.

### 4.4 이벤트별 정확한 라우팅 순서 (`input.go`, `keys.go`)

단일 루프에서 각 이산 이벤트를 처리할 때 기존 `ggui`의 모든 키·포커스 우선순위를 정확히 보존합니다.

1. **프레임 시작**:
   - `updateTrap()`, `notifyObservers(f)`, 초기 `updateHover`/`updateCursor`/`panTouch`, 포커스 위젯 초기 `HandleTick()` 1회(세션 등록 및 `SetIME`/JS 틱 구동).
2. **이산 이벤트 루프 (`for _, ev := range f.events`)**:
   - **공통 `Mods` 컨텍스트**: 매 이벤트마다 `activeWorld().mods = ev.mods`로 설정해 핸들러 내부의 `ev.Mods`와 `ggui.CurrentMods()`가 모두 해당 이벤트 시점의 정확한 모디파이어를 반환하게 합니다(`[Cmd+V, Cmd↑, Enter]`에서 `Enter` 시점 `CurrentMods().Meta == false` 보장).
   - **`frameEventPointerDown` / `frameEventPointerUp`**:
     - `ev.pos`, `ev.button`, `ev.mods`로 히트 테스트 및 포인터 전달.
     - 다른 영역 클릭으로 이전 편집기가 blur되면 즉시 `KeyBlur` → `t.ime.Confirm()`(preedit 확정 + `ResetTextInput(lastSeq)`)이 실행된 뒤 새 영역이 `KeyFocus`를 받고, 새 영역이 `TickHandler`이면 즉시 `HandleTick()`으로 자신의 IME 소유권을 등록합니다. 덕분에 `[A에 Text("가"), B 클릭, Text("나")]`가 한 프레임에 와도 `"가"`는 A에, `"나"`는 B에 정확히 기록됩니다.
   - **`frameEventComposition` / `frameEventText`**:
     - 현재 활성 scope 내 유효 포커스 타깃을 확인(`cur == nil` 안전 가드).
     - 활성 `nativeIME` 소유자가 현재 포커스 위젯과 일치하면 `nativeIME`로 전달; 비편집 위젯에 `frameEventText`가 온 경우 `HandleKey(KeyEvent{Kind: KeyText, Text: ev.text})`로 전달.
   - **`frameEventKeyPress`**:
     - (a) 인스펙터 코드 선점(repeat 억제 포함).
     - (b) 활성 앱 드래그 중 `KeyEscape` 취소.
     - (c) `ev.consumedByIME == true`인 경우: 현재 포커스 위젯이 활성 `nativeIME`를 소유한 편집기이면 모든 키바인딩과 `HandleKey`를 건너뜀. **단, 앞선 `Tab`/클릭으로 현재 포커스가 이미 비편집 위젯(예: `Button`)으로 바뀐 상태라면 `consumedByIME`를 무시하고 정상 키로 라우팅**(`Tab → Space` 시차 해결!).
     - (d) 전달 **전** 포커스된 `ChordClaimer.ClaimsChord(keyEv)` 스냅샷 기록.
     - (e) 미청구 `KeyTab` / `Shift+KeyTab` 포커스 순회(`TabStopper`, focus trap, 역순, `KeyBlur`→`KeyFocus`, `focus-within`, 스크롤 reveal).
     - (f) 수식키(`Ctrl || Alt || Meta`, `Shift` 단독 제외) `Within.OnKey`(가까운 조상부터) → `Window.OnKey` → 수식 또는 `Exclusive` 윈도우 단축키 및 활성 scope 내 painted chord → 포커스 위젯 `HandleKey`.
     - (g) 전달 **후** `KeyConsumer.ConsumesKey` 확인(`escapeUsed` 정상 반영) → 미청구·미소비 키에 대해 bare `Within.OnKey` → 무수식 `KeyEscape` dismiss/trap → bare 단축키. (OS 전역 `App.GlobalShortcut`은 자체 콜백에서 `postApp`하므로 중복 실행하지 않음.)
   - **`frameEventKeyRelease`**:
     - release 시점에 포커스된 `KeyReleaseHandler`에 `ev.mods`와 함께 전달.
   - **중간 `RequestFocus` 처리**:
     - 이벤트 핸들러가 `RequestFocus`를 호출한 경우 이미 트리에 존재하는 대상이면 즉시 `applyPendingFocus()`를 반영하고, 아직 마운트되지 않은 새 위젯(다음 프레임 paint 필요)을 향한 포커스 요청이면 남은 `Text`/`Composition` 이벤트가 옛 위젯에 잘못 들어가지 않도록 보호합니다.

---

## 5. Phase 3: 에디터 가상 문서 오프셋 통합 및 macOS 입력소스 스탬프

### 5.1 선택 영역을 고려한 가상 문서 오프셋 해석 (`widget/textinput_ime.go`)

플랫폼 IME에 전달된 주변 텍스트 문맥은 선택 영역 `[selLo, selHi)`를 제외한 가상 문서 `before = ed.Text[:selLo]`, `after = ed.Text[selHi:]`이며, 상대 오프셋 `repl.Start`, `repl.End`의 원점은 가상 문서 내 `preLen = len(before)`입니다.

```go
// resolveVirtualReplacement maps caret-relative UTF-8 byte offsets against the
// virtual document (ed.Text[:selLo] + ed.Text[selHi:]) at origin preLen = selLo.
// Start snaps down (floor) and End snaps up (ceil) to valid UTF-8 rune boundaries.
func (t *TextInputWidget) resolveVirtualReplacement(repl *ggui.TextRange) (prefix, suffix string) {
	selLo, selHi := t.ed.Selection()
	before, after := t.ed.Text[:selLo], t.ed.Text[selHi:]
	if repl == nil {
		return before, after
	}
	preLen := len(before)
	vStart := snapSurroundingOffset(before, after, preLen+repl.Start, false) // floor
	vEnd := snapSurroundingOffset(before, after, preLen+repl.End, true)      // ceil
	if vEnd < vStart {
		vEnd = vStart
	}
	if vStart <= preLen {
		prefix = before[:vStart]
	} else {
		prefix = before + after[:vStart-preLen]
	}
	if vEnd >= preLen {
		suffix = after[vEnd-preLen:]
	} else {
		suffix = before[vEnd:] + after
	}
	return prefix, suffix
}
```

- **검증 예시**:
  - `ab[XY]cd`(`before="ab"`, `after="cd"`, `preLen=2`)에서 `repl={+1, +2}`, `"Z"` → `vStart=3, vEnd=4` → `prefix="abc", suffix=""` → 결과 `"abcZ"` (정확).
  - 한글 `"가"`(3바이트)에 `[0, 1)` → `vStart=0`(내림), `vEnd=3`(올림) → 빈 구간으로 축소되지 않고 `"가"` 전체 선택.
  - preedit 내부 커서 `selStart`/`selEnd` 역시 렌더링 전 `0..len(text)` 및 UTF-8 룬 경계로 클램프.

### 5.2 시차 방어 및 바인딩 즉시 정합성 (`TextInputWidget`)

1. **동일 프레임 내 선행 바인딩 변경 즉시 반영**:
   - `OnSubmit`에서 `u.Set(draft, "")`을 호출한 직후 같은 프레임에 다음 글자 `Text("나")`가 뒤따라올 때, `reactive.Observe`는 디스패치 이후에 flush되므로 `ed.Text`가 아직 옛 문자열일 수 있습니다.
   - 편집/IME 진입점 첫머리에서 `t.syncFromBindingIfPending()`(`v := reactive.Peek(t.value); if v != t.ed.Text { ... }`)을 실행해 같은 프레임의 외부 쓰기를 즉시 반영하고, 이후 `Observe`가 실행될 때는 `v == t.ed.Text`로 no-op이 되어 **이중 `Reset`이 발생하지 않게** 합니다.
   - `OnSubmit`이 입력값을 비우지 않는 검색창 등에서도 항상 정착된 **실제 최종 `ed.Text`** 기준으로 컨텍스트를 보냅니다(`("", "")` 하드코딩 금지).
2. **IME발 이벤트 vs 앱발 편집의 컨텍스트 푸시 분리**:
   - **IME발 커밋/조합**: `ggwd` 메인 스레드가 이미 자체 `native.before/after`를 전진시켰으므로 UI는 `SetTextInputContext`를 다시 푸시하지 않습니다(단, `t.filter != nil`이 커밋 문자열을 변형·잘라낸 경우에만 변형된 결과와 `seq`로 푸시 + 필요 시 리셋).
   - **앱발 편집(컨텍스트 푸시 필수 지점 전수 목록)**:
     - 키보드 삽입/삭제(`editKey`), 클립보드(`clipboardKey`), 실행취소(`historyKey`), **커서 이동 및 선택 변경(`moveKey`)**
     - 마우스 클릭/드래그 선택 변경(`HandlePointer`)
     - 프로그래매틱 `Replace()`, `Select()`
     - `Committer.Revert()`
     - 접근성 `ActionSetValue`, `ActionSetSelection` (`widget/textinput_a11y.go`)
     - `ui.InputOTPWidget` 슬롯 이동/필터 정규화
     - 외부 시그널 변경(`Observe`) 및 리빌드 이관(`Adopt` — **현재 포커스된 활성 소유자이고 실제 텍스트/선택이 달라졌을 때만** 호출하여 매 paint마다 메인 스레드 홉이 발생하지 않도록 `before/after` 중복 제거 유지)
   - **한 프레임 내 `[Key(Backspace), Text("담", Repl:{-3, 0})]` 시차 방어**:
     - `ggwd`가 `TextEvent`/`CompositionEvent`에 대체 대상 원문 조각(`ReplacedText string`, 메인 스레드 `native.before/after`에서 추출)을 함께 실어 보내고, 위젯은 `ed.Text`에서 계산한 피대체 구간이 `ReplacedText`와 일치할 때만 대체를 적용하며, 앞선 앱 키 편집으로 문맥이 어긋난 경우 안전하게 보정/삽입합니다.

### 5.3 macOS 입력소스 스탬프 (`TISCopyCurrentKeyboardInputSource`)

Vim 스타일 멀티스트로크(`jj`)나 단일 키 단축키를 텍스트 편집기와 공존시키기 위해 키 생성 시점의 IME 입력소스 여부를 스탬프합니다.

- **기존 키맵 캐시와의 구분**: `cocoa_init_darwin.go`의 `TISCopyCurrentKeyboardLayoutInputSource`는 물리 키맵용이므로 건드리지 않고, 별도로 `TISCopyCurrentKeyboardInputSource()`를 조회해 반환된 `TISInputSourceRef`를 반드시 `CFRelease`합니다(`kTISProperty*` 심볼 포인터 역참조 주의).
- **판정식**: `kTISPropertyInputSourceType == kTISTypeKeyboardInputMode && !CFBooleanGetValue(kTISPropertyInputSourceIsASCIICapable)` (한국어 2/3벌식, 일본어 히라가나, 중국어 병음 등은 `true`; 영어 ABC, 일본어 Romaji, 우크라이나어 등 직접 레이아웃은 `false`).
- **알림 및 스레드 안전 캐시**:
  - CF 분산 알림 대신 이미 `GLFWHelper`가 로컬 `NSNotificationCenter.defaultCenter`에서 구독 중인 `NSTextInputContextKeyboardSelectionDidChangeNotification`과 `windowDidBecomeKey:` / `applicationDidBecomeActive:`(비활성 중 보류된 전환 반영)에서 메인 스레드가 값을 갱신해 `atomic.Bool`에 저장합니다(teardown 시 observer 해제).
  - UI 고루틴 조회 시점의 레이스를 없애기 위해 메인 스레드가 `KeyEvent` 생성 시점에 `ev.IMEInputSource` 필드로 스탬프해 전달합니다.
  - 에디터가 raw printable key를 우선 수신해야 하는 모드(예: Vim normal mode)를 위해 창이 printable 키의 IME 선행 여부를 제어할 수 있는 설정(`SetTextInputPreferCharacter(bool)`, 기본 `true`)과 연동할 수 있습니다.

### 5.4 캐럿 좌표 무효화 범위 명시

- **macOS**: 로컬 논리 캐럿 `Rect`가 같더라도 창 자체가 이동(`windowDidMove:`)하거나 모니터 DPI가 바뀔 때(`windowDidChangeBackingProperties:`) 화면 좌표가 달라지므로 `[ctx invalidateCharacterCoordinates]`를 명시 호출합니다.
- **X11**: 일부 XIM 구현에서 조합 중 spot 위치 전송 시 조합 문자열이 중복되는 버그를 피하기 위해 기존의 `deferXIMSpotLocation()` 보류 정책(`x11_ime_linbsd.go:558`)을 유지합니다.
- **오클루전/스크롤**: `Window.syncTextInput()`은 `FrameWhole` / `FrameContained` 페인트 후 클리핑·모달/오버레이 가림 여부를 반영해 가려진 캐럿에는 빈 사각형을 전달합니다.

---

## 6. 롤아웃 및 하위 호환성 전략

| 단계 | 대상 버전 | 핵심 변경 | 하위 호환 및 안전장치 |
|---|---|---|---|
| **Step 1** | `ggwd v0.6.0` | `SetTextInputOrdered(bool)` 옵트인, macOS `[inputContext handleEvent:]` 트랜잭션 & `ConsumedByIME`, `mouseDown:` 후보 클릭 짝맞춤, `Seq` 스탬프 & 세대 안전 `ResetTextInput(upToSeq)`, Remote 프로토콜 확장 | 기본값 `ordered=false`이므로 **`ggui v0.22.3` 및 일반 `ggwd` 소비자와 100% 무변경 호환**. 구 원격 뷰어는 `Enabled` 토글 폴백. |
| **Step 2** | `ggui v0.23.0` | `ggwd v0.6.0` 채택 + `SetTextInputOrdered(true)` 활성화, 포인터+키+IME 단일 `frameEvent` 라우터, `!js` `nativeIME` 직결(`session`/`Composer` 제거), 커밋/취소 원자성 보장 | `ggui.IME`, `IMEHandler`, `SetIME`, `TickHandler`, `InputOTP`, `OverlayInput`, `Probe`, Wasm(`js`) **퍼블릭 API 100% 호환**. (`input_test.go` 및 `internal/platform/ime`의 내부 구조체 전용 테스트는 새 스트림 기준으로 갱신.) |
| **Step 3** | `ggwd` + `ggui` | `resolveVirtualReplacement` 가상 문서 직접 적용, `ReplacedText` 시차 검증, 전 편집 진입점 컨텍스트 동기화, macOS `TIS` `IMEInputSource` 스탬프 및 창 이동 좌표 무효화 | 단계적 커밋 및 플랫폼별 실기 검증 후 구 스냅샷 필드 제거. |

---

## 7. 검증 및 테스트 매트릭스

### 7.1 자동화 회귀 테스트 (최종 문자열 + 콜백 인자 + `OnChange` 이력 + Undo 횟수 + `Mods` + 포커스 검증)

1. **Enter 패스스루 & 선행 키 조합**:
   - `[Key(Backspace), Text("케이스", Repl:{-9, 0}), Key(Enter)]` → `Backspace` 실행 후 대체 커밋 반영 후 `Enter` 제출, `OnSubmit` 인자 정확, 제출 후 `val == ""`, 잔존 글자 없음.
2. **한 프레임 내 다중 필드 클릭 전환**:
   - `[Text("가"), PointerDown(FieldB), Text("나")]` → Field A는 `"가"`, Field B는 `"나"`, A의 조합 종료가 B를 지우지 않음.
   - 한 프레임 두 위치 클릭 및 `down → up → down` 좌표·포커스 정확성.
3. **후보창 전용 키 & 악센트 팝업 (`classifyIMEKey` + darwin 테스트)**:
   - `markedText` 변화 없이 `handled=true, doCommand=false`인 `Tab`/`Enter`/`Escape`/`ArrowDown` → `ConsumedByIME=true`로 마킹되어 포커스 이동·오제출 없음.
4. **대체 조합(`imeReplaced`) 원자성 및 취소 복원**:
   - `"가다"` 중간 `"ㅁ"`을 `"매"`로 대체 조합 중 `"맥"` 커밋 → `OnChange` 정확히 **1회**(`["가맥다"]`), undo **1단계**.
   - 동일 상태에서 Backspace로 빈 조합 도달 → `"한다"` 삭제 반영.
   - 동일 상태에서 `Escape` / `ResetTextInput` / 포커스 이탈 → 원문 `"가나다"` **100% 보존**.
5. **선택 영역 가상 문서 치환 & UTF-8 스냅**:
   - 비어 있지 않은 정방향/역방향 선택(`ab[XY]cd` + `{+1, +2}`, 선택 앞 `{-6, -3}`), 한글 3바이트/이모지 4바이트 중간 바이트 오프셋(floor/ceil), CRLF 경계.
6. **동일 프레임 제출 초기화 후 즉시 입력 & `Mods` 격리**:
   - `OnSubmit`이 `u.Set(draft, "")` 호출 + 같은 프레임 뒤따르는 `Text("나")` → 결과가 `"나"`이며 이중 리셋으로 취소되지 않음.
   - `[Key(V, Meta), KeyRelease(Meta), Key(Enter)]` → `Enter` 핸들러 내 `ev.Mods.Meta == false` 및 `CurrentMods().Meta == false`.
   - `[Key(Tab), Text(" "), Key(Space, ConsumedByIME: true)]` (텍스트 필드 → 버튼 포커스 이동) → 버튼 활성화 정상 동작.
7. **비-macOS `ConsumedByIME` & 단축키 격리**:
   - `[Key(A, ConsumedByIME: true), Text("a")]`가 `Window.OnKey`, `TextInput.OnKey`, `Exclusive()` bare-key 단축키를 발화시키지 않고 `"a"`만 입력.
8. **호환성 경로 전수 검증**:
   - `ggwd` `ordered=false` 구모드(구 `ggui v0.22.3` 시나리오 + ASCII `KeyPress`/`KeyRepeat`/`KeyRelease`), 커스텀 `NewIME(h)+HandleTick` 위젯, `InputOTPWidget`, `OverlayInput`/인스펙터, `SetIME(fake)`, `Probe`, 신/구 `ggviewer` 원격 프로토콜, Wasm(`GOOS=js GOARCH=wasm`) DOM `<textarea>`.

### 7.2 플랫폼 실기 E2E 검증

- [ ] **macOS 로컬 (한국어 2벌식 / 일본어 Hiragana / 중국어 Pinyin / ABC Option dead-key)**:
  - `"전송되고 글자가 남는케이스"` + 일반 `Enter` 전송 직후 즉시 다음 단어 입력(첫 자모 유실 0건, 잔존 단어 0건)
  - `markedText == nil` 상태에서 단어 입력 직후 제출 → 동일 단어 재입력 시 TSM 잔존 버퍼 영향 여부 실측 (`discardMarkedText` 단독 vs 재활성화 폴백 확정)
  - 조합 중 일본어 `Ctrl+K/J`, 조합 중 `Cmd+Enter` / `Cmd+V`, 마우스 후보창 클릭 vs 다른 입력창 클릭, 창 드래그 이동 후 후보창 좌표
- [ ] **macOS 화면 공유 / 원격 데스크톱 & `cmd/ggviewer` 원격 세션**: 자모 중복·분리 없음, 신/구 뷰어 리셋 정상 동작
- [ ] **Windows (한국어 Microsoft IME / 일본어 IME)**: `VK_PROCESSKEY`, `WM_CHAR` `ConsumedByIME`, `CPS_CANCEL` 재진입 무결성
- [ ] **Linux (X11 IBus/Fcitx5 + Wayland `zwp_text_input_v3`)**: 후보창 `Enter` vs 커밋 `Enter`, `ResetInputContext` / `wlResetInputContext` 후 첫 입력
- [ ] **Wasm 브라우저 (Chrome / Safari / Firefox)**: 모바일·데스크톱 한글/일본어 조합 및 이중 입력 없음
