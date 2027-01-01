# 설계안: NativeView — 네이티브 뷰를 끼워 넣는 자리만 코어에 두기

상태: 1~3단계 완료 (§10.1~§10.4). 공개된 것은 `ggui.TextureView`와, macOS의 구멍 방식 뷰를 위한 `ggui.NativeView`이다. §4는 처음 제안이고, 실제로 공개한 모양은 §10.4에 있다. 대상 저장소: ggui. ggwd와 ggfx는 변경 없음.

[구조](architecture.md) · [루트 패키지](root-package.md) · [창 프레임](window-frame.md) · [커스텀 위젯](../rendering.md#custom-widgets)

## 1. 왜 필요한가

ggui는 `ggui.WebView`로 WKWebView, WebView2, WPE WebKit을 창 안에 보여 준다. 이 구현이 모두 코어 모듈에 있다.

| 부분 | 테스트를 뺀 줄 수 | 웹에만 쓰이나 |
|---|---|---|
| `internal/platform/webview` (엔진별 드라이버) | 19,121 | 예 |
| 루트의 `webview*.go` (컨트롤러, 위젯, 창 연결) | 2,699 | 절반가량 |

문제는 셋이다.

1. **공개 API가 섞인다.** 쿠키, 브라우저 확장, 프록시, 인증서 예외가 UI 라이브러리의 API가 됐다.
2. **릴리스가 묶인다.** WebKit이나 WebView2 하나의 문제를 고쳐도 ggui를 릴리스해야 한다.
3. **다른 뷰는 같은 일을 할 수 없다.** 동영상, 지도, 카메라 미리보기도 창에 구멍을 뚫고 네이티브 뷰를 맞춰야 하는데, 그 기능은 웹뷰 전용으로 `internal`에 있다.

바이너리 크기는 이유가 아니다. 웹뷰를 쓰지 않는 `examples/counter`(macOS, 24 MB)에서 웹뷰 심볼은 약 0.2 MB였다.

## 2. 목표와 비목표

목표
- 외부 모듈이 **공개 API만으로** 지금의 웹뷰와 같은 품질의 네이티브 뷰를 만들 수 있다.
- 웹뷰를 별도 모듈로 옮긴다. 코어에는 "웹"이라는 말이 남지 않는다.
- 어려운 부분(겹침, 프레임 동기화, 창 사이 이동, 포커스)은 코어가 한 번만 구현한다.

비목표
- 네이티브 뷰를 ggui 위젯 **위에** 올리는 것. 지금처럼 ggui가 항상 위에 그린다.
- 네이티브 뷰의 회전, 투명도, 둥근 모서리 잘림.
- 원격 표시(`PlatformRemote`)에서 네이티브 뷰를 보여 주는 것.
- IME, 접근성, 클립보드, 파일 드래그를 코어에서 빼는 것. 입력 경로와 얽혀 있고 모든 앱에 필요하다.

## 3. 낮은 수준의 기능만 열지 않는 이유

가장 작은 방법은 창 핸들, 구멍 뚫기, 가려진 영역 조회, present 훅을 각각 공개하는 것이다. 채택하지 않는다.

- 네 가지는 순서가 맞아야 한다. 뷰를 붙이고, 구멍을 뚫고, 다 그린 뒤 가려진 영역을 빼고, 같은 present에서 뷰를 옮기고 클릭 통과 영역을 바꾼다. 하나라도 어긋나면 한 프레임 동안 빈 구멍이 보이거나 메뉴 클릭이 뒤의 뷰로 샌다.
- 뷰가 창 A에서 B로 옮겨 가면 A가 늦게 보낸 숨기기가 B의 뷰를 숨길 수 있다. 웹뷰는 이를 세대 번호(`gen`)로 막는다. 뷰마다 다시 만들 일이 아니다.
- 루트의 `webview*_test.go`는 7,724줄이고, 상당 부분이 이런 순서와 경합을 검사한다.

그래서 코어는 기능 묶음이 아니라 **계약**을 공개한다. 뷰는 "붙어라, 여기 놓여라, 떨어져라"에 답하고, 언제 부를지는 코어가 정한다.

## 4. 핵심 API

```go
// NativeView는 창 안의 자리 하나를 채우는, ggui 밖에서 그리는 뷰다.
type NativeView interface {
    // Attach는 뷰를 창에 붙인다. 처음 보일 때와 다른 창으로 옮길 때 부른다.
    // 엔진을 기다리며 막지 않는다. 준비 전이면 NativePresenter로 알린다.
    Attach(at NativeAttachment) (NativeMode, error)
    // Place는 뷰를 놓는다. present와 같은 트랜잭션에서 부르며, 같은 값으로
    // 여러 번 불려도 결과가 같아야 한다.
    Place(p NativePlacement)
    // Detach는 창이 뷰를 놓았다고 알린다. 뷰를 없애라는 뜻이 아니다.
    Detach()
}

type NativeMode uint8

const (
    NativeUnderlay NativeMode = iota + 1 // 투명 구멍 뒤에 있는 OS 뷰
    NativeTexture                        // 캔버스에 그리는 *ggfx.Image
)

type NativeAttachment struct {
    Lease    NativeLease
    Target   NativeTarget
    Underlay bool // 이 창에서 NativeUnderlay를 쓸 수 있는지
}

type NativeTarget struct {
    Platform     native.Platform   // ggwd/native
    WindowHandle uintptr           // NSWindow, HWND, X11 Window
    ContentView  uintptr           // macOS에서만
    RenderView   uintptr           // macOS에서만. 뷰는 이 아래에 넣는다
    Scale        float64
    Composition  NativeComposition // Windows DirectComposition에서만. 없으면 nil
}

type NativePlacement struct {
    Bounds, Clip image.Rectangle   // 창의 논리 좌표. Clip이 작아도 내용은 다시 배치하지 않는다
    Pixels       image.Point       // 자리 자신의 크기(장치 픽셀). 이 크기의 이미지는 늘어나지 않고 그려진다. 변환 안에서는 변환 전 크기
    Region       []image.Rectangle // Clip에서 ggui가 덮은 곳을 뺀, 서로 겹치지 않는 사각형들
    Scale        float64
    Visible      bool
}
```

앱이 갖는 것은 `NativeHost`이다. 위젯은 매 프레임 새로 만들어도 되지만 host는 뷰와 수명이 같다.

```go
func NewNativeHost(v NativeView) *NativeHost
func (h *NativeHost) Invalidate()             // 자리를 다시 그린다. 어느 고루틴에서나
func (h *NativeHost) Release()                // 임대를 끝낸다. 뷰를 없애기 전에 부른다
func (h *NativeHost) Focused() Readable[bool]

func Native(h *NativeHost) Widget
```

두 방식을 다 두는 것은 플랫폼 때문이다. macOS와 Windows의 웹뷰는 OS가 그리는 뷰라 구멍이 필요하고, Linux의 WPE는 화면을 버퍼로 내주므로 텍스처로 그린다. 창이 지원하는 것(`Underlay`)을 보고 뷰가 고른다.

### 4.1 임대(lease)

`NativeLease`는 뷰가 창 하나에 붙어 있는 동안만 유효한 권한이다. 지금은 모든 콜백이 `gen` 번호를 들고 다니고 받는 쪽이 비교한다. 임대는 그 번호를 안에 숨긴다. 끝난 임대의 메서드는 아무 일도 하지 않는다.

```go
func (NativeLease) Live() bool
func (NativeLease) Post(fn func(UI)) bool     // 끝난 임대면 버리고 false
func (NativeLease) Invalidate()               // 준비 상태, 커서, 크기가 바뀜. 창 전체를 다시 그린다
func (NativeLease) FrameReady()               // 텍스처에 새 프레임만 생김. 그 자리만 다시 그린다
func (NativeLease) FocusChanged(focused bool) // OS 포커스가 뷰로 오거나 떠남
// TakesKey는 ggui가 페이지보다 먼저 받을 키인지 답한다. 잠금이 없어
// 메인 스레드의 네이티브 키 처리 안에서 바로 부를 수 있다.
func (NativeLease) TakesKey(key KeyboardKey, mods Mods) bool
func (NativeLease) SendKey(key KeyboardKey, mods Mods, repeat bool)
```

`TakesKey`와 `SendKey`가 지금 공개된 `ShortcutSnapshot`을 대신한다. 뷰가 알아야 하는 것은 규칙이 아니라 답이다.

### 4.2 선택 인터페이스

뷰는 필요한 것만 구현한다.

| 인터페이스 | 메서드 | 구현하는 뷰 | 지금의 이름 |
|---|---|---|---|
| `NativePresenter` | `Presentable() bool` | 비동기로 준비되는 뷰. false면 구멍 대신 불투명한 자리 표시 | `Presenter` |
| `NativeTexturer` | `Texture() *ggfx.Image` | `NativeTexture` 뷰 (필수) | `View.Texture` |
| `NativeFocuser` | `SetFocused(bool)` | 키보드 포커스를 받는 뷰 | `View.Focus`, `Blur` |
| `NativePointerInput` | `SendPointer`, `SendWheel` | OS가 포인터를 직접 주지 않는 뷰 | `PointerInputView` |
| `NativeKeyInput` | `SendKey`, `SendText` | 텍스처 뷰 | `KeyInputView` |
| `NativeCursor` | `Cursor() CursorShape` | 포인터를 전달받는 뷰 | `CursorView` |
| `NativeWindowMover` | `WindowMoved()` | 팝업을 화면 좌표로 띄우는 뷰 | `WindowMoveView` |
| `NativeFramer` | `DrainFrame()` | 다른 스레드에서 만든 프레임을 UI 고루틴에서 올리는 뷰 | `PaintDrainer` |
| `NativeCompositionLoser` | `CompositionLost()` | `Composition`을 쓰는 뷰 | `OnDCompHostRemoved` |
| `NativeAutomation` | `AutomationProvider() uintptr` | Windows에서 자기 UIA 트리를 가진 뷰 | `a11ybridge.RegisterNativeUIACookie`, `a11ybridge.PublishNativeUIACookie` |

`VisibleRegionView`는 `NativePlacement.Region`으로 합친다. 팝업, 쿠키, 확장 인터페이스는 웹뷰 모듈로 간다.

Windows 접근성은 빠뜨리기 쉽다. DirectComposition으로 붙인 WebView2는 자기 HWND가 없어서, 드라이버가 UIA 제공자를 코어의 접근성 브리지에 등록하고 화면 위치와 가려지지 않은 영역을 계속 알려 준다. 새 구조에서는 뷰가 제공자만 내주고, 위치·`Region`·포커스는 이미 아는 코어가 채운다. 제공자가 준비되면 뷰가 `Invalidate`한다.

포인터 전달은 코어에 남긴다. enter를 다른 이벤트보다 먼저 보내기, 드래그 중 leave를 미루기, 더블클릭 세기, 창을 옮길 때 눌린 버튼 놓기는 어떤 뷰에도 똑같이 필요하다.

### 4.3 Windows 합성

지금은 `wdfx`가 HWND별 전역 표에 DirectComposition 호스트를 등록하고 웹뷰 드라이버가 찾아 쓴다. 전역 표를 없애고 `Attach`로 건넨다.

```go
type NativeComposition interface {
    DCompDevice() uintptr
    CreateUnderlayVisual() (uintptr, error)
    SetUnderlayVisualBounds(visual uintptr, bounds, clip image.Rectangle, visible bool) error
    RemoveUnderlayVisual(visual uintptr)
    CommitDComp() error
}
```

메서드 이름은 ggfx `*host.Surface`의 것을 그대로 쓴다. 그러면 ggfx를 바꾸지 않고 표면을 그대로 건넬 수 있다. 지금의 `webview.DCompHost`도 같은 메서드다.

- 표면이 없어질 때 코어는 장치를 버리기 **전에** 메인 스레드에서 `CompositionLost`를 부르고, 새 표면이 생기면 `Attach`를 다시 부른다. 이 순서는 지금의 `OnDCompHostRemoved`와 같다.
- `ggui`가 `wdfx`를 import하므로 `wdfx`는 이 타입을 `ggui`에서 가져올 수 없다. 인터페이스는 `internal/nativehost`에 두고 `ggui`가 별칭으로 공개한다.
- `RegisterWebViewDCompHost`, `UnregisterWebViewDCompHost`, `LookupWebViewDCompHost`는 없앤다.

## 5. 한 프레임의 순서

지금 웹뷰의 순서와 같다. 이름만 일반적인 것으로 바뀐다.

1. **그리기 전**: 붙어 있는 `NativeFramer`에 `DrainFrame`을 부른다.
2. **그리기**: `Native` 위젯이 히트 영역을 등록하고, 텍스처를 그리거나 구멍을 뚫거나 자리 표시를 칠한다. 이후에 그 위를 덮는 그림을 기록한다.
3. **새 뷰**: 이번에 처음 보인 구멍 방식 뷰가 있으면 `Attach`하고 한 번 다시 그린다. 첫 프레임부터 구멍의 쌓임 순서가 맞는다.
4. **맞추기**: 자리마다 `Region`을 계산한다. 안 그려진 뷰의 임대를 끝내고 숨기기를 예약한다. 구멍이 하나라도 있을 때만 표면을 투명하게 한다.
5. **present**: 같은 트랜잭션에서 숨기기, `Place`, 클릭 통과 영역을 차례로 적용한다.

네이티브 자리가 있는 창은 지금처럼 항상 전체를 다시 그린다. 스크롤로 사라진 자리와 새로 덮인 구멍을 빠뜨리지 않기 위해서다.

### 스레드

| 호출 | 어디서 |
|---|---|
| `Attach`, `Detach`, `SetFocused`, 입력 전달, `Texture`, `DrainFrame`, `Presentable`, `Cursor`, `WindowMoved` | 그 창의 UI 고루틴. 막으면 안 된다 |
| `Place`, `CompositionLost`, `AutomationProvider` | 플랫폼 메인 스레드 |
| `NativeLease`와 `NativeHost`의 메서드 | 어느 고루틴에서나 |

`Release`가 돌아온 뒤 **새로 시작하는** `Place`는 없다. 이미 시작된 호출은 겹칠 수 있으므로, 뷰는 자원을 없앤 뒤의 `Place`를 무시해야 한다. 지금의 `applyNativeShow`도 잠금을 푼 뒤 뷰를 부르므로 드라이버가 같은 조건을 지고 있다.

## 6. 예: 동영상 뷰

macOS에서 `AVPlayerView`를 렌더 뷰 아래에 넣는 뼈대다. 외부 모듈에 필요한 코드는 이 정도다.

```go
type Player struct {
    host  *ggui.NativeHost
    view  uintptr
    ready atomic.Bool
    State *ggui.StateValue[string]
}

func NewPlayer() *Player {
    p := &Player{State: ggui.State("idle")}
    p.host = ggui.NewNativeHost(p)
    return p
}

func (p *Player) Widget() ggui.Widget { return ggui.Native(p.host) }

func (p *Player) Attach(at ggui.NativeAttachment) (ggui.NativeMode, error) {
    if !at.Underlay {
        return 0, errors.New("video: this window has no underlay")
    }
    if p.view == 0 {
        p.view = newPlayerView()
    }
    addBelow(at.Target.ContentView, at.Target.RenderView, p.view)
    onReady(p.view, func() { // AVFoundation의 스레드
        p.ready.Store(true)
        at.Lease.Invalidate()
        at.Lease.Post(func(u ggui.UI) { u.Set(p.State, "playing") })
    })
    return ggui.NativeUnderlay, nil
}

func (p *Player) Place(at ggui.NativePlacement) { setFrame(p.view, at) }
func (p *Player) Detach()                       { pause(p.view) }
func (p *Player) Presentable() bool             { return p.ready.Load() }

func (p *Player) Close() {
    p.host.Release()
    destroy(p.view)
}
```

§4의 선언과 이 예제는 현재 ggui의 공개 타입을 가지고 컴파일해 확인했다. 코어 쪽은 빈 구현이었으므로 동작을 확인한 것은 아니다.

## 7. 웹뷰를 이 API 위로 옮기면

지금 코어가 빌리는 대상은 엔진의 뷰이고 컨트롤러는 그 주인이다. 새 구조에서는 **컨트롤러 자신이 `NativeView`** 이고, 엔진 뷰는 그 안에서 생겼다 없어진다. 그러면 다음이 코어에서 사라진다.

| 지금 코어에 있는 것 | 옮긴 뒤 |
|---|---|
| `Suspend`와 자동 재개 | 컨트롤러가 엔진 뷰를 닫고 `Presentable`을 false로 한다. 다음 `Attach`에서 다시 만든다 |
| 크래시 뒤 재생성과 대기 시간 | 컨트롤러가 마지막 `NativeAttachment`로 다시 만들고 `Invalidate`한다 |
| `Reparent` 실패 시 새로 만들기 | `Attach` 안의 일 |
| 팝업 입양, `openChildren` | 웹뷰 모듈 |
| 엔진이 없는 이유 보고 | `Attach`의 오류. 코어는 자리 표시를 그리고 진단에 남긴다 |

1단계를 마친 뒤 코어에 남은 것은 `native_view.go`(계약과 임대), `native_window.go`(창 쪽 맞추기), `native_input.go`(포인터와 키 전달), `native_widget.go`, `native_geom.go`, `native_shortcuts.go`이고 주석을 포함해 1,934줄이다. 이 파일들은 `internal/platform/webview`를 import하지 않는다. `webview.go`는 1,849줄에서 1,305줄이 됐다. Windows 접근성 브리지의 `windows_webview.go`는 아직 그대로다.

`Suspend`와 크래시는 컨트롤러가 임대를 끝내는 것으로 처리했다. 그러면 다음 프레임이 자리를 그리며 다시 `Attach`하고, 컨트롤러는 그때 엔진 뷰를 새로 만든다. 지금의 "보이는 컨트롤러를 `Suspend`하면 다음 프레임이 재개한다"는 동작이 그대로 남는다. 공개 API에는 이를 위해 `NativeHost`에 임대만 끝내는 메서드가 하나 더 필요하다(§10.1).

## 8. 모듈 나누기

`github.com/ironpark/ggui/webview`를 같은 저장소의 별도 모듈로 둔다. `cmd/ggui`와 같은 방식이고 태그는 `webview/vX.Y.Z`다.

- **`internal` 접근**: Go의 `internal` 규칙은 모듈이 아니라 import 경로를 본다. 그래서 `ggui/webview`는 다른 모듈이 돼도 `ggui/internal/...`을 import할 수 있다. 직접 확인했다. 막아 주는 것이 없으므로 **CI에서 금지한다**. 이걸 허용하면 공개 API가 충분한지 알 수 없고, 버전이 다른 두 모듈이 비공개 코드로 묶인다.
- **OS 호출 도우미**: 드라이버가 쓰는 ggui 내부 패키지는 셋이다. macOS의 `internal/platform/cocoa`와 Windows의 `internal/platform/win32`는 작은 호출 도우미라 쓰는 부분을 새 모듈에 복사한다. `internal/platform/a11ybridge`는 복사할 수 없고 `NativeAutomation`이 대신한다. Linux는 쓰는 것이 없다.
- **옛 API는 바로 지우지 않는다**: `ggui.WebView`와 `WebViewController`는 1단계부터 새 계약 위에서 돈다. 공개 API도 같다. 새 모듈이 `ggui`를 import하므로 `ggui.WebView`가 새 모듈을 부를 수는 없다(순환 import). 그래서 4단계에서는 옛 구현을 코어에 둔 채 deprecated로 표시하고, 쓰는 쪽이 옮겨 간 것을 확인한 뒤에 지운다.
- **둘이 함께 링크될 때**: 겹치는 기간에는 한 프로그램에 두 구현이 들어갈 수 있다. Objective-C 클래스 이름은 프로세스에서 하나뿐이므로 새 모듈은 다른 이름을 쓴다. Linux 헬퍼의 환경 변수와 인자도 바꾼다.
- **사용자 데이터**: macOS 저장소 UUID는 `"ggui.webview.store:"`와 `StoreID`로 만든다. 이 문자열과 Windows 사용자 데이터 폴더의 기본 경로를 **바꾸지 않는다**. 바꾸면 앱 사용자의 로그인과 쿠키가 사라진 것처럼 보인다.
- **`ggui build`**: `WebView2Loader.dll`은 프로그램 데이터에 있는 표식 `ggui:webview2-loader:v1`을 보고 넣는다. 새 모듈이 같은 표식을 남기면 CLI는 바꿀 것이 없다.
- **Linux 헬퍼**: 드라이버의 `init`이 헬퍼 프로세스를 가려낸다. 모듈을 import한 프로그램에만 들어가므로, 웹뷰를 안 쓰는 앱에서는 이 `init`도 없어진다.

## 9. 테스트

- `WindowProbe`의 `SetWebViewDriver`는 `internal` 타입을 받아서 외부 모듈이 쓸 수 없다. `SetUnderlay(bool)`, `FlushPresents()`, `DropPresents()`, `PassThrough()`, `Opaque()`로 바꾼다. 뷰는 가짜 `NativeView`를 넘기면 되므로 드라이버를 끼울 자리가 필요 없다.
- 임대와 순서를 검사하는 테스트(`webview_contract_homun_test.go`, `webview_sched_homun_test.go`, `webview_stateful_homun_test.go`)는 가짜 `NativeView`로 코어에 남긴다. 탐색, 쿠키, 팝업, 크래시를 검사하는 부분은 모듈로 간다.
- 새 모듈의 테스트는 공개 API만 쓴다.

## 10. 단계별 계획

| 단계 | 내용 | 끝났다는 기준 |
|---|---|---|
| 1 (완료) | `NativeView`를 비공개로 만들고 내장 웹뷰를 그 위로 옮긴다 | 기존 웹뷰 테스트가 검사 내용을 바꾸지 않고 통과. homun 4,000 시드 실패 0 |
| 2 (완료) | 전혀 다른 뷰 둘을 붙여 본다: macOS 동영상(구멍), 모든 OS에서 도는 텍스처 뷰 | 웹뷰용으로만 있는 메서드가 없다. 필요하면 여기서 API를 고친다 |
| 3 (완료, macOS) | API를 공개하고 `examples/nativeview`와 문서를 추가한다 | 예제가 `internal`을 import하지 않는다 |
| 4 | `ggui/webview` 모듈을 만들고 `ggui.WebView`를 deprecated로 한다 | macOS, Windows, Linux에서 예제가 같은 저장소의 로그인을 그대로 읽는다 |
| 5 | 쓰는 쪽이 옮겨 간 뒤 옛 구현을 지운다 | 코어에 `internal/platform/webview`가 없다 |

공개는 3단계에서 한다. 1, 2단계 동안에는 호환성을 걱정하지 않고 고칠 수 있고, 거기서 멈춰도 코드는 지금보다 낫다.

### 10.1 1단계에서 알게 된 것

1단계에서 바꾼 것은 다음과 같다. 테스트는 비공개 필드 이름(`ctrl.gen`이 `ctrl.host`의 임대로, `w.web`이 `w.natives`로)만 고쳤고 검사 내용은 그대로다.

- 코어가 임대를 갖는다: 주인 창, 세대, 표시 방식, 포커스, 입력 상태(`nativeHost`). 컨트롤러는 엔진 뷰, 팝업, 크래시 대기, `Suspend`만 다룬다.
- 엔진 콜백은 임대의 세대를 그대로 쓴다. 전에 컨트롤러가 쥐던 `gen`이다.
- 자리를 그릴 때 구멍은 창이 구멍을 지원할 때만 뚫는다. 전에는 창 전체의 표시 방식이 이를 막았는데, 표시 방식이 뷰마다로 바뀌면서 따로 확인해야 했다. 이것도 리뷰에서 잡았다.
- 잠금 순서는 뷰의 잠금이 먼저고 `nativeHost`의 잠금이 나중이다. 코어는 `nativeHost` 잠금을 쥔 채 뷰를 부르지 않는다. 그래서 컨트롤러는 자기 잠금 안에서 임대를 확인하거나 끝낼 수 있다.

검증: 루트 패키지 전체 테스트, 웹뷰 테스트의 `-race`, darwin·linux·windows의 vet과 staticcheck를 통과했다. `TestWebViewContractV2StatefulHomun`은 4,000 시드에서 실패 0이었다. 다른 웹뷰 homun 테스트 네 개는 1,500 시드씩 돌렸고, 계약 테스트와 팝업 경합 테스트는 `-race`로 400 시드씩 더 돌렸다. 모두 실패 0이었다.

API에 반영할 것:

1. **선택 기능은 타입만으로 정해지지 않는다.** 웹뷰는 안의 엔진 뷰가 바뀌므로 포인터, 키, 커서를 받는지가 때에 따라 다르다. 그래서 `NativePointerInput` 같은 인터페이스는 받을 곳을 돌려주는 메서드가 됐다. nil은 "지금은 아님"이다. 받을 곳 둘이 같은 대상을 가리키면 같다고 비교되어야 한다. 코어는 받을 곳이 바뀌면 포인터 상태를 처음부터 다시 시작한다.
2. **`DrainFrame`은 뷰가 아니라 드라이버 단위다.** 여러 뷰가 한 드라이버를 나눠 쓰므로 `NativeFramer`는 drainer를 돌려주고, 코어가 프레임마다 중복을 없앤다. 창은 한 번 만난 drainer를 계속 부른다. 그래서 떨어진 텍스처 뷰의 자원도 정리된다(§12의 2번 질문).
3. **숨기기는 `Place`로 충분하다.** 빈 `Bounds`에 `Visible` false면 "그 자리에서 숨겨라"로 정했다. 웹뷰는 이때 `SetBounds` 없이 숨기기만 한다.
4. **`Attach`보다 임대가 먼저지만, 거절은 그 전에 묻는다.** 엔진은 만들어질 때 새 세대를 받아야 하므로 코어가 임대를 먼저 만들고, `Attach`가 실패하면 되돌린다. 그런데 그 사이에 뷰는 원래 창에서 이미 떨어진다. 처음 구현에서는 구멍을 못 쓰는 창(원격 표시)이 다른 창에 보이는 뷰를 그리면 매 프레임 그 창에서 뷰를 빼앗았다. 코드 리뷰에서 잡았다. 그래서 붙을 수 없는 경우(엔진 없음, 구멍 없는 창, 크래시 대기)는 임대를 건드리기 전에 묻는다. 비공개 이름은 `nativeCanAttach`다. 공개 API에는 `CanAttach() bool` 같은 선택 인터페이스로 넣는다.
5. **창을 옮길 때는 옛 표시 방식으로 정리한다.** 눌린 키를 놓는 일은 텍스처 뷰에만 하므로, 새 `Attach`가 답하기 전까지 표시 방식을 바꾸지 않는다. 처음 짠 코드에서 이 순서가 틀렸고 기존 회귀 테스트가 잡았다.
6. **`NativeHost`에 임대만 끝내는 메서드가 필요하다.** `Release`는 영구적이다. `Suspend`나 크래시처럼 "다음에 다시 붙여 달라"를 위한 별도 메서드를 3단계에서 정한다. 비공개 이름은 `endLease`다.

아직 웹 전용으로 남은 자리는 셋이다. 모두 4단계에서 모듈로 옮긴다.

- 테스트 드라이버를 넣는 `Window.webDriver`
- `nativeFrameDrainer`의 창 인자
- `WindowProbe.SetWebViewDriver`

### 10.2 2단계의 텍스처 뷰에서 알게 된 것

자기 고루틴에서 프레임을 만드는 텍스처 뷰(`native_texture_test.go`의 `textureBoard`)를 붙였다. 카메라나 동영상 디코더와 같은 구조이고 포인터, 휠, 키, 커서, 포커스를 모두 받는다. 웹뷰 하나만 있을 때는 드러나지 않던 문제가 넷 나왔고 모두 고쳤다.

1. **새 프레임마다 창 전체를 다시 그렸다.** `Invalidate` 하나로 모든 변화를 알렸기 때문이다. 프레임만 바뀐 것은 `FrameReady`로 나누었고, 창은 그 자리만 다시 그린다. 글자 400줄 옆에 320×180 뷰를 둔 벤치마크에서 CPU 시간이 프레임당 약 1.45ms에서 0.55ms로 줄었다. 다른 이유로 자리의 일부만 다시 그릴 때는 자리 전체로 넓힌다. 그러지 않으면 한 자리에 두 프레임이 섞여 보인다. 알림은 표시만 남기고, 어디를 그릴지는 창이 프레임을 시작할 때 정한다. 부분 프레임에서 자리의 위치, 크기, 클립이 달라졌거나 자리가 사라졌으면 전체를 다시 그린다.
2. **창이 떠난 뷰를 놓지 않았다.** 창은 한 번 만난 drainer를 계속 불렀다. 웹뷰는 드라이버 하나를 나눠 쓰므로 괜찮았지만, 뷰마다 drainer가 다르면 지나간 뷰가 모두 쌓인다. 이제 마지막 뷰가 빠진 뒤 두 프레임의 그리기 앞뒤로 부르고 놓는다. Linux 드라이버는 바뀐 텍스처를 두 번 뒤의 호출에서 풀기 때문에 한 프레임으로는 모자란다. 그래서 `Detach` 뒤에도 불릴 수 있다. 닫힌 창은 부르지 않으므로 뷰가 스스로 정리한다. §10.1의 2번을 대신한다.
3. **텍스처 뷰의 `Focused`가 늘 false였다.** 뷰가 OS 포커스를 알려 줄 때만 바뀌었는데 텍스처 뷰에는 OS 포커스가 없다. 이제 코어가 ggui의 포커스를 그대로 반영한다.
4. **소수 좌표에서 그림이 흐려졌다.** `Bounds`는 바깥쪽 정수로 넓힌 값이라 `Scale`을 곱해도 실제 픽셀 크기가 아니다. `Pixels`를 더했고, 텍스처는 정수 픽셀에 맞춰 그린다. `Pixels`는 위치와 무관해서 스크롤해도 바뀌지 않는다.

macOS에서는 IOSurface를 복사 없이 가져와 그리고, 바뀐 표면과 마지막 표면이 모두 반납되는 것까지 테스트한다. Windows의 D3D 공유 텍스처와 Linux의 DMA-BUF는 이 뷰로 확인하지 않았다. 계약은 `*ggfx.Image`만 받으므로 가져오는 방법과 무관하다.

### 10.3 텍스처 뷰의 공개 API

`NativeView` 전체를 공개하기 전에, 텍스처 뷰만 쓰기 쉬운 형태로 먼저 공개했다. `ggui.TextureViewController`와 `ggui.TextureView`이고, `WebViewController`와 `ggui.WebView`처럼 계약 위에 있는 뷰 하나다. 구멍 방식의 뷰는 아직 웹뷰뿐이라, OS 창 핸들과 합성 인터페이스가 들어간 계약은 macOS 동영상 뷰로 확인한 뒤에 공개한다.

텍스처 뷰에 남아 있던 문제는 이렇게 정했다.

| 문제 | 결정 |
|---|---|
| 다 쓴 이미지를 언제 푸나 | 뷰가 맡는다. `Show(img, done)`은 더 그리지 않을 때 `done`을 부르고, `done`이 없으면 이미지를 푼다. drainer의 횟수를 세는 일은 밖으로 드러나지 않는다 |
| 첫 프레임 전의 `Visible`, 처음 크기 | 계약에 `nativeSlotter`를 더했다. 자리의 크기와 보임 여부를 그림이 있는지와 상관없이 UI 고루틴에서 알린다. `nativePlacement`는 그대로다 |
| 최소화 | 같은 통로로 알린다. 최소화된 창에는 프레임이 오지 않으므로 창 이벤트를 받은 자리에서 바로 알린다 |
| `Release`의 뒷정리 | `nativeHost.end`가 창에서 뷰를 빼고 다시 그리게 한다 |
| 비율 | `Fit`과 `SetFit` |
| 입력과 입력기 조합 | 텍스처 뷰는 그림이고 입력을 받지 않는다. `ggui.Custom`으로 감싸면 포인터, 키, `ggui.NewIME`의 조합까지 이미 공개된 API로 받는다. 입력을 받지 않는 뷰는 Tab 순서에도 들어가지 않는다 |

이미지를 푸는 시점은 한 번 뒤의 호출이면 충분하다. 그린 뒤의 호출에서 바뀐 이미지는 그 프레임이 이미 그렸을 수 있으므로 다음 호출까지 둔다. 닫을 때는 바로 푼다. ggfx는 어느 고루틴에서나 이미지를 풀 수 있고, 가져온 표면은 GPU가 다 읽은 뒤에 돌려준다.

실제 macOS 창에서 돌려 보고 잡은 것이 둘 있다. `WindowProbe`로는 드러나지 않았다.

- `Window.Visible`은 첫 프레임을 그릴 때 아직 false다. 플랫폼은 그림이 생긴 뒤에 창을 보여 준다. 그래서 창이 보일 **예정**인지(`Window.toShow`)로 판단한다.
- 처리기나 `Post`에서 부른 `Hide`는 프레임 도중에 돌고, 그 프레임이 뷰를 다시 붙인다. 그래서 `Show`가 보임을 직접 알린다.

그 뒤에 남은 것:

- **계약의 선택 기능.** 텍스처를 쓰는 웹뷰(Linux)에 조합 중인 글자를 보내는 방법(§12의 6번).
- **핀치 확대.** ggwd에 확대 동작 이벤트가 없다. 뷰가 아니라 ggui의 입력에 더할 일이다.
- **가려진 창.** 다른 창에 완전히 가려졌거나 앱 전체가 숨겨진 것은 ggwd가 알리지 않는다. 지금은 보이는 것으로 친다.

### 10.4 동영상 뷰로 확인하고 공개한 계약

`AVPlayerView`를 실제 macOS 창에 붙여 보았다. 재생, ggui가 위에 그린 그림, 잘림, 화면 밖으로 나감, 창 사이 이동, 최소화, 숨김, 재생 중 종료, Tab으로 들어가는 포커스, 뷰가 키보드를 쥔 동안의 ggui 단축키를 확인했다. `Attach`, `Place`, `Detach`와 임대는 그대로 충분했다. 고친 것은 둘이다.

- **`Place`의 스레드.** 창을 숨기거나 닫을 때는 present가 없어서 UI 고루틴에서 바로 불렀다. 웹뷰 드라이버는 스스로 메인 스레드로 옮기므로 드러나지 않았다. 공개 계약에서는 항상 메인 스레드에서 부른다.
- **포커스를 돌려주는 순서.** `Detach` 뒤에 `SetFocused(false)`가 왔다. 뷰가 창을 이미 놓은 뒤라 키보드를 돌려줄 수 없었다. 이제 `SetFocused(false)`가 먼저 오고, 떨어진 뷰에는 포커스를 알리지 않는다.

§4의 제안보다 적게 공개했다. 넓히는 것은 언제든 할 수 있지만 줄이는 것은 그렇지 않다.

| 제안 | 공개한 모양 |
|---|---|
| `Attach`가 `NativeMode`를 돌려준다 | 오류만 돌려준다. `NativeView`는 구멍 방식뿐이고, 이미지는 `TextureView`가 맡는다 |
| `NativeTexturer`, `NativeFramer`, `NativePointerInput`, `NativeKeyInput`, `NativeCursor` | 뺐다. 이미지 방식에 필요한 것들이다 |
| `NativeAttachment.Underlay` | 뺐다. 쓸 수 없는 창에서는 `Attach`를 부르지 않는다 |
| `NativePlacement`의 `Pixels`, `Region`, `Scale` | 뺐다. macOS의 뷰는 쓰지 않았다. 클릭 통과 영역은 코어가 정한다 |
| `NativeHost.Release` | `Close`. `TextureViewController`와 같은 이름이다 |
| `NativeComposition` | `NativeAttachment.Visual`과 `Device`. §10.5 |
| `NativeCompositionLoser` | 뺐다. `Detach`와 `Attach`로 충분하다. §10.5 |
| `NativeAutomation` | 아직 없다 |

내부 계약(`nativeView`)은 그대로 두고, `NativeView`는 그 위의 어댑터(`native_underlay.go`)로 만들었다. 내부 계약의 메서드를 공개하면 `WebViewController`에도 `Attach`와 `Place`가 드러나기 때문이다.

남은 것:

- **Linux.** 창에 구멍 방식이 없다. 이미지로 받아 `TextureView`로 보여 준다.
- **웹뷰 모듈 분리(4단계).**

### 10.5 Windows에서 확인한 계약

Media Foundation의 `IMFMediaEngine`을 실제 Windows 창에 붙여 보았다(`examples/nativeview/player_windows.go`). 재생, 겹침, 잘림, 크기 변경, 최소화, 숨김, 창 사이 이동, 웹뷰와 나란히 놓기, 재생 중 종료를 확인했다. ggui가 WARP로 그리고 뷰가 NVIDIA GPU로 디코딩하는, 어댑터가 다른 경우도 된다.

- **비주얼은 ggui가 만든다.** §4.3은 `CreateUnderlayVisual`부터 `CommitDComp`까지를 뷰에 건네자고 했다. 그러면 모든 뷰가 같은 위치·잘림·정리 코드를 쓴다. 그래서 코어가 비주얼을 만들어 옮기고 자르고 지우며(`native_composition.go`), 뷰는 내용만 넣는다. 내용의 크기는 `NativePlacement.Pixels`다.
- **표면이 없어질 때.** 코어가 비주얼과 장치의 참조를 쥐고 있어서 `Detach`까지는 유효하다. 표면이 새로 생기면 `Attach`가 다시 온다. ggwd v0.11은 창을 닫을 때만 표면을 놓고 장치를 잃으면 앱을 끝내므로, 다시 붙는 경로는 테스트에서만 돈다.
- **포인터.** 비주얼은 창이 아니라서 OS가 포인터를 줄 곳이 없다. 클릭 통과 영역을 내지 않으면 포인터가 ggui에 남고, `Native`를 감싼 위젯이 받는다. 포인터 인터페이스를 공개할 필요가 없었다.

남은 것:

- 자리가 커질 때 뷰의 내용이 늦으면 그동안 창 뒤가 비친다. 뷰 아래에 불투명한 비주얼을 하나 더 깔면 막을 수 있다. ggfx에 단색 비주얼이 필요하다.
- `NativeAutomation`(화면 낭독기)은 아직 없고, 실제 고배율 모니터는 확인하지 않았다.

## 11. 다른 기능

같은 기준을 적용한다. **모든 앱에 필요하거나 입력·그리기 경로와 얽혀 있으면 코어, 아니면 모듈.**

| 대상 | 판단 | 이유 |
|---|---|---|
| `ship/installer` (4,717줄), `ship/updater` (6,912줄) | 다음 후보 | 화면과 무관하다. 직접 import하는 내부 패키지는 `internal/reactive`뿐이다 |
| `dev/record` | 보류 | `internal/bridge`와 `internal/headless`에 기댄다. 먼저 공개할 경로를 정해야 한다 |
| `ui/chart`, `ui/chat` | 그대로 | 이미 별도 패키지라 import한 프로그램에만 들어간다. `ui/internal/controlkit`을 쓴다 |
| 알림, 트레이, 전역 단축키, 자격 증명 | 따로 검토 | 창과의 연결 정도가 저마다 다르다. 이 문서에서 정하지 않는다 |

## 12. 열린 질문

1. `Attach`가 실패한 뒤 언제 다시 시도하나. 지금은 자리를 그리는 전체 프레임마다 다시 만든다. `Invalidate`나 재마운트 때만 시도하는 쪽을 제안한다.
2. ~~떨어진 텍스처 뷰의 자원 정리.~~ 정했다: 창은 뷰가 빠진 뒤 두 프레임 동안 drainer를 더 부르고 놓는다(§10.2).
3. macOS와 Linux에서 네이티브 뷰의 접근성 트리를 ggui 트리에 어떻게 잇나. `NativeAutomation`은 지금 있는 Windows 동작만 옮긴 것이다.
4. 네이티브 뷰 없이 창 핸들만 필요한 경우를 위해 `Window`에 따로 접근자를 둘까. 쓰임새가 나오기 전에는 넣지 않는다.
5. 4단계 이후 `ggui/webview`의 버전을 ggui와 맞출까, 따로 올릴까.
6. 텍스처를 쓰는 웹뷰(Linux)에 입력기 조합을 어떻게 전달하나. 조합 중인 글자를 뷰에 보내고, 뷰는 커서 위치를 돌려줘야 한다. `ggui.TextureView`는 감싸는 위젯이 입력을 받으므로 해당하지 않는다(§10.3).
