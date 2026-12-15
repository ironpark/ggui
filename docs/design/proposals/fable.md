# [1/4] ggui 사용성 문제 34건 — 독립 설계 검토 제안서 (진단 + 통합 설계)

> 메시지 크기 제한(32KB) 때문에 4부로 나눠 보냅니다. [1/4] 진단·통합 설계 K1~K7 → [2/4] R·L·M 항목별 → [3/4] T·U·P·C 항목별 + 반론 → [4/4] 검증·퍼징·로드맵.

**검증 범위**: 기준 커밋 `00e7e71`. 아래 파일은 직접 읽고 확인했습니다 — `internal/reactive/{signal,owner,scope,store,lens,derived,origin_debug,thread_*}.go`, `widget.go`, `boundary.go`, `property/property.go`, `damage.go`, `window_draw.go`, `window_frame.go`, `probe.go`, `canvas.go`, `interactive.go`, `input.go`, `environment.go`, `loop.go`, `app.go`, `reactivity.go`(일부), `layout/{containers,flow,layout}.go`, `widget/{layout,box,scroll,each,popup,text}.go`, `ui/theme/{environment,theme,config}.go`, `router/{router,context}.go`, `ui/{command,toggle,toast}.go`, `i18n/message.go`, `docs/api-conventions.md`. P-2, P-3, U-3, U-5, U-7의 세부 항목과 `scheduler.go`(580줄)는 정독하지 않았으므로, 해당 항목은 문제 문서의 근거를 신뢰한 제안이고 구현 난이도는 추정입니다. 파일 수정이나 테스트 실행은 하지 않았습니다.

---

## 1. 핵심 아키텍처 진단 — 5개 근본 원인 축

**축 A. 수명·호스트·환경이 "고루틴 로컬 암묵 컨텍스트"에 묶여 있다.**
`internal/reactive/scope.go`의 `scope`는 goid로 키잉된 한 구조체에 `listener, owner, building, memory, loop, layoutDepth, base`를 전부 담습니다. `activeWorld()`는 "이 고루틴이 지금 돌리거나 **마지막으로 돌린** 루프의 world"입니다(`loop.go:797`). 그래서 같은 호출이 호출 위치에 따라 패닉하거나, 조용히 누수되거나, 정상 동작합니다. → R-1, R-3, R-6, T-2(init 고루틴), T-3, P-1, P-5, C-3(goid).

**축 B. `Widget` 프로토콜이 `Size`만 반환해서 부모-자식 계약이 사이드채널로 샌다.**
순수 엔진은 이미 `layout.Measurement{Size, Baseline, HasBaseline, Absent}`를 씁니다(`layout/layout.go:95`). 그런데 `Widget.Layout`은 `Size`만 돌려주므로 flex 가중치는 `child.(*FlexWidget)` 단언(`widget/layout.go:174`), positioned는 `child.(*PositionedWidget)`(`:525`), 부재는 "Layout 후에 묻는" `Vacant()`, 베이스라인은 `Baseliner`로 전달됩니다. `Vacant()`를 전달하는 래퍼는 `widget/`의 55개 `Layout` 구현 중 6개뿐입니다. 잊으면 틀리는 구조입니다. → L-2, L-3, L-4, L-6, M-3, C-1.

**축 C. 무효화 채널이 레이아웃 하나뿐이고, 페인트는 휴리스틱으로 추론한다.**
`property.Owner`에는 `Changed()`(레이아웃)만 있습니다. `Box.Fill`/`Corners`/`Border`의 색/`Clip`, `Text.Color`는 값만 바꾸고 아무것도 알리지 않습니다(`widget/box.go:123-174`). 프레임 스킵은 전역 세대 카운터(`skipFrame`, `stateChanged`)로, 부분 페인트는 `damageReach = 48`로 판정합니다. `Probe.Frame()`은 항상 전체 페인트라서(`probe.go:281-303`) 이 경로를 검증하지 못합니다. → M-1, M-2, T-1, C-3.

**축 D. 값·정체성·센티널 의미론이 제각각이다.**
- 가변 포인터를 값처럼 공유: `*theme.Theme`, `State(&Form{})`, 값 타입 `Store[M]`.
- zero = 미설정 센티널: `Box.Width`, radius, `space > 0`(`widget/layout.go:164`), `Retain(0)`, `ClearButton`의 제로값.
- 상태 정체성이 Rect/Key/`Remember`/`Adopt`로 4분할.
- 동등성 구현도 4벌: `reactive.ComparableEqual`, `property.Equal`, `xutil.Same`과 Env의 `isHashable`, `recover()`에 기대는 `Theme.Equal`.
→ T-1, T-2, L-4, L-5, U-1, U-3, U-6, R-5, R-6.

**축 E. API 제약이 타입이 아니라 관례와 문서로 표현된다.**
`...any` 포맷 인자와 숨은 `GetAny`, `InputGroup(ggui.Widget)`, 모드별 무효 세터, 임베딩 승격, `App`이 `*Window`를 임베드(`app.go:27`), 15개 선택적 인터페이스. 규약(`api-conventions.md`)은 있지만 집행 수단이 없습니다. → R-2, R-4, U-2~U-7, P-1, P-2, P-4, C-1, C-3.

---

## 2. 근본 해결안

### 2.0 통합 설계 7개 (K1~K7)

34개 항목 대부분은 아래 7개 구조 변경으로 해소됩니다. 모두 브레이킹 체인지입니다.

**K1. 명시적 `Scope` + 소유자 없는 파생 + 지연 마운트 일원화** (축 A)

규칙 하나로 R-3의 3분류를 대체합니다: **수명이 있는 것은 전부 `Scope`를 받고, 순수 파생은 아무것도 받지 않는다.**

```go
// Before
type Builder func() Widget
func Component(setup func() Widget) *ComponentWidget
func Effect(fn func() Cleanup) Cleanup              // owner 없으면 패닉
func OnCleanup(fn func())                           // owner 없으면 패닉
func UIThread() func(func())                        // loop 없으면 패닉
func Async[T any](work func() (T, error), done func(T, error))   // 취소 불가
func Derived[T any](fn func() T) *DerivedValue[T]   // owner 없으면 Base에 영구 부착

// After
func Component(setup func(s Scope) Widget) *ComponentWidget
func New(cfg Config, build func(s Scope) Widget) *App
func (s Scope) Effect(fn func() Cleanup)
func (s Scope) OnCleanup(fn func())
func (s Scope) Post(fn func()) bool                 // 아무 고루틴에서나. scope 종료 후엔 false
func (s Scope) Context() context.Context            // scope 종료 시 cancel
func (s Scope) Mount(build func(s Scope) Widget) (Widget, Cleanup)
func (s Scope) Watch[T any](src Readable[T], fn func(T), opts ...WatchOption)
func Resource[I, T any](s Scope, input func() I, load func(context.Context, I) (T, error), ...) *ResourceValue[T]
func Async[T any](s Scope, work func(context.Context) (T, error), done func(T, error))
func Tween[T Float](s Scope, v T, d time.Duration) *TweenValue[T]
func Derived[T any](fn func() T) *DerivedValue[T]   // 소유자 불필요. Dispose() 삭제
```

- **봉인 규칙**: `Scope`는 자기 setup 호출 중에만 등록을 받습니다. setup이 끝난 뒤의 `s.Effect`는 모든 빌드에서 패닉합니다. `Mount`, `Post`, `Context`는 언제나 허용합니다. 바깥 scope를 `If` 분기에서 캡처해 쓰는 실수가 결정적으로 드러납니다. `If`/`View`/`Each` 분기 빌더는 `func() Widget` 그대로 두고, 분기 안에서 효과가 필요하면 `Component`로 감쌉니다.
- **소유자 없는 `Derived`**: 구독자가 있을 때만 상류를 구독하고, 없으면 버전 스탬프로 pull 검증합니다. `LayoutVersion`/`Refresh` 인프라가 이미 있습니다. 런타임은 effect만 보유합니다. "Base 영구 누수"(`owner.go:249-268`의 `sc.baseRuntime()` + `effects.add`), `SelectBind`에 `Dispose` 없음, "View 안에서 만든 Derived를 밖에 두면 동결되는" 함정이 함께 사라집니다.
- **지연 마운트 일원화**: `Component`는 지금 생성 시점 또는 첫 Layout 시점의 `reactive.CurrentOwner()`를 암묵 캡처합니다(`widget.go:58-73`). 이를 **첫 Layout의 `env`가 운반하는 scope**로 바꿉니다(`cacheOwner`, `boundaryKey`와 같은 방식). `View`/`Reactive`도 같은 경로로 지연 마운트합니다. eager/lazy 분열과 "빌더 밖 구성 시 누수/패닉"이 없어집니다.
- **모든 런타임은 post 큐를 가진다**: `appPosted`가 이미 있습니다. "Root 안인데 loop가 없어 패닉"하는 상태 자체를 없앱니다.
- **goid는 `listener`와 `derivedDepth` 조회 전용으로 축소**합니다. 암묵 추적을 유지하는 한 goid를 완전히 없앨 수는 없습니다([3/4]의 반론 5 참조).
- **이주 비용은 작습니다**: 비테스트 코드의 호출 수가 `ggui.Effect(` 4, `Watch(` 6, `OnCleanup(` 10, `Component(` 9, `Remember(` 5, `UIThread(` 1입니다.

**K2. `Get`은 항상 추적 읽기, 스냅샷은 `Peek`** (축 A)

`signal.go:172`의 `if Debug && e == nil && sc.building { reportSnapshot() }`에서 `Debug &&`를 떼고 **패닉**으로 올립니다. `sc`는 이미 로드돼 있어 비용이 없습니다. 선례는 `"state write inside Derived"` 패닉(`signal.go:229`)입니다. 의도한 스냅샷은 이미 있는 `ggui.Peek(r)`(`reactivity.go:161`)을 씁니다. 같은 메서드가 문맥에 따라 "구독"과 "스냅샷"을 오가는 것이 뿌리이므로, 경고 강화가 아니라 의미 분리로 해결합니다.

**K3. 레이아웃 프로토콜 확장** (축 B)

```go
// Before
type Widget interface { Layout(c Constraints, env Env) Size; Paint(dst *Canvas, r Rect) }
type Vacant interface{ Vacant() bool }                  // Layout 후 질의
type Baseliner interface{ Baseline() (float64, bool) }  // Layout 후 질의

// After
type Measure = layout.Measurement   // {Size, Baseline, HasBaseline, Absent}
type Widget interface { Layout(c Constraints, env Env) Measure; Paint(dst *Canvas, r Rect) }
func Sized(s Size) Measure
func (m Measure) Shifted(dy float64) Measure   // 패딩/정렬 래퍼의 baseline 이동
type Constraints struct { MinW, MaxW, MinH, MaxH float64; HugW, HugH bool }
type Unwrapper interface{ Unwrap() Widget }    // 기하를 바꾸지 않는 프록시 래퍼
```

- `Vacant`/`Baseliner` 삭제. `return child.Layout(c, env)`만 해도 부재와 베이스라인이 전파되므로 **잊으면 맞는** 구조가 됩니다.
- `HugW/HugH`: flow가 rigid 자식의 main 축에 세팅합니다. `Align`, `Center`, `Stack.Expand`, `Scroll` 같은 탐욕 위젯만 참조합니다. zero value는 지금 동작과 같습니다.
- flex/positioned 같은 부모 데이터는 `Unwrap` 체인을 따라 조회합니다: `ggui.ParentData[T](w)`. `Padding(Expanded(x))`처럼 기하가 바뀌는 래퍼 뒤의 `Expanded`는 모든 빌드에서 진단합니다(지금은 `measuredByFlex` 디버그 전용).
- 단일 자식 래퍼는 커널 구조체 `single{child}`를 임베드합니다. 생성 시 nil 검증, `Unwrap`, 기본 `Paint`를 한 곳에서 제공합니다.
- **불변식**: 뷰포트 `Extent`는 절대 `+Inf`가 아니다.

**K4. 2채널 무효화 + 선언형 프로퍼티 + Probe 경로 동일화** (축 C)

```go
// Before: 세터가 채널을 직접 고르거나 빠뜨림
func (b *BoxWidget) Corners(k ggui.Corners) *BoxWidget { b.corners = k; return b }   // 아무도 모름

// After: 타입이 채널을 결정
type BoxWidget struct {
    props   property.Owner
    width   property.Layout[ggui.Length]
    fill    property.Paint[color.Color]
    corners property.Paint[ggui.Corners]
}
func (o *Owner) Changed()   // 재레이아웃(기존)
func (o *Owner) Repaint()   // 신규: 프레임 요청 + 마지막 페인트 bounds damage
```

- `X`/`BindX` 쌍은 `//ggui:prop` 선언에서 `go generate`로 생성합니다. X/BindX 대칭(T-4), 구체 타입 반환(U-4), nil 검증(U-3, L-6), 마운트 후 구조 세터 패닉(M-2)이 규약이 아니라 생성 결과가 됩니다.
- `Repaint()`의 1차 구현은 전체 페인트 dirty로 두고, bounds 기반 부분 damage는 후속 최적화로 둡니다. 정확성이 먼저입니다.
- `Probe`는 Window와 같은 skip/partial/contained 판정을 탑니다. `Probe.Strict()`는 증분 프레임과 처음부터 다시 그린 프레임을 비교합니다([4/4] §3.2).

**K5. 값·정체성 의미론 통일** (축 D)

- `ggui.Length`: zero value가 `Auto`입니다. `Px(0)`은 진짜 0. `Box` 치수, gap/space, 테마 radius, `Retain`에 공통으로 씁니다.
- 동등성 정책을 `internal/equal` 하나로 합칩니다. 순서는 `Equal` 메서드 → 안전한 `==` → 인터페이스 포함 타입은 `reflect.Value.Comparable()` 가드 후 `==` → 그 외는 항상 알림. `StateValue`, `property`, `Env.With`, `EachKeyed`가 공유합니다.
- 테마는 편집용 값과 불변 핸들로 나눕니다(T-1).
- 상태 정체성은 `AutoID`(scope 경로) 하나로 합칩니다. `.Key`, `Remember`, `Reveal.Key`, Rect 기반 `Anchor` 폴백을 여기에 흡수합니다.

**K6. `App`은 `Window`가 아니다 + 서비스 계층** (축 A, E)

```go
// Before
type App struct{ *Window; ... }   // app.Post == 메인 윈도우 Post
// After
type App struct{ ... }
func (a *App) Main() *Window
func (a *App) Scope() Scope       // 앱 수명. 열린 아무 윈도우 루프가 큐를 배수
func (a *App) Focused() *Window
```

Dialogs/Clipboard/Keychain은 App 기본값 + Window 재정의로 통일합니다. 오버레이는 Window 소유의 레이어 스택으로 둡니다(인스펙터, 토스트, 사용자 오버레이 공존).

**K7. 모드는 타입으로, 설명값은 구조체 리터럴로** (축 E) — [3/4]의 U절에서 상술합니다.

(→ [2/4]로 이어집니다)

---

# [2/4] ggui 설계 검토 제안서 — 항목별 해결안: 반응성(R)·레이아웃(L)·변경/리페인트(M)

K1~K7은 [1/4]에 정의돼 있습니다. 모든 항목은 브레이킹 체인지이며, 예외는 "버그 수정"이라고 표시했습니다.

### 2.1 반응성 (R)

- **R-1 → K2.** `Reactive`(전부 추적) / `View`(r만 추적) / `Component`(비추적)의 비대칭은, 빌더에서 `Get`이 패닉하게 되면 "추적 문맥이 있는 곳에서만 `Get`"이라는 한 규칙으로 정리됩니다. `View2(a, b, build)`, `View3`을 추가해 `Reactive`가 필요한 경우를 줄입니다.

- **R-2 → 4개를 2개로.** `Watch`가 `fn`을 untrack하지 않는 것은 사실입니다(`owner.go:205-207`: `Effect(func() Cleanup { fn(src.Get()); return nil })`).
  ```go
  func (s Scope) Effect(fn func() Cleanup)                             // 자동 추적, 레이아웃 후
  func (s Scope) Watch[T any](src Readable[T], fn func(T), opts ...)   // src만 추적, fn은 항상 untrack, 값이 바뀔 때만
  func Immediate() WatchOption                                         // 지금의 Follow
  ```
  `Observe`는 위젯 저자용 `kernel` 패키지 또는 internal로 내립니다. `Follow`는 삭제합니다. `Watch`의 untrack 자체는 API 변경 없이 먼저 고칠 수 있는 버그 수정입니다.

- **R-3 → K1.** Owner 밖 패닉, Loop 부재 패닉, 조용한 누수, eager/lazy의 네 증상이 "Scope 인자 유무" 하나로 정리됩니다.

- **R-4 → `GetAny`/`AnyReader` 삭제.**
  ```go
  func TextFunc(fn func() string) *TextWidget   // 1차 API: 레이아웃에서 pull, 타입 안전
  ```
  `Textf(format, args...)`는 편의 설탕으로 남기되, 생성 시점에 각 인자의 `Get() T` 메서드를 reflect로 한 번 찾아 캐시합니다. `Readable[T]`의 정의가 곧 "Get() T가 있다"이므로 숨은 추가 인터페이스가 없습니다. `Bind`, `Controlled`, `SelectBind`, `Resource`, 사용자 정의 타입이 모두 동작합니다. typed-nil은 생성 시 `property.Require`로 거릅니다. `string`/`int`/`float64`/`bool`은 타입 스위치 fast-path로 처리합니다.

- **R-5.**
  - `Store`: `NewStore[M any](model *M) *Store[M]`, `Update(func(*M))`. 값 타입 모델이 컴파일되지 않습니다. (Before: `NewStore[M any](model M)`, `Update(func(M))` — `store.go:30-50`)
  - 포인터 상태 + `Field`: `Lens`/`Field` 생성 시 `T`가 pointer/map/slice 종류면 패닉하고 `Store`로 안내합니다. Go 타입 시스템으로 "포인터 아님"을 표현할 수 없어 생성 시 1회 검사로 둡니다.
  - `ComparableEqual`: 포인터/인터페이스 분기에서 `a`의 nil만 검사합니다(`signal.go:113-121`). `b`가 nil이면 `false`를 반환하도록 고칩니다. (버그 수정)
  - `Tween`/`Spring`: `[T Float]`(`~float32 | ~float64`)로 제약합니다. `Tween(0, d)`는 컴파일 에러가 되고 `Tween(s, 0.0, d)`를 써야 합니다. 정수 보간은 `TweenWith`로 명시합니다.
  - UI 스레드 검사: `Set`과 effect 생성은 모든 빌드에서 검사합니다. `current()`가 이미 goid를 조회하므로 추가 비용은 비교 한 번입니다. off-thread 쓰기는 dirty 전파가 보호되지 않는 메모리 안전 문제이므로 디버그 전용일 이유가 없습니다.
  - `scopes sync.Map`: 읽기만 하는 고루틴에는 엔트리를 만들지 않습니다(공유 불변 scope). 런타임에 진입한 고루틴만 등록하고 `Runtime.Close`에서 제거합니다.
  - `Async` 취소 → K1의 `s.Context()`.

- **R-6.**
  - `ggui.Remember`는 삭제를 권장합니다. 비테스트 사용처가 `ui/sidebar`, `collapsible`, `accordion`, `widget/reveal` 4곳뿐이고, Component setup의 상태와 `EachKeyed` 행으로 대체됩니다. `(key, type)` 충돌 클래스와 `memory`/`boundary` 기계가 함께 사라집니다. 내부 4곳은 K5의 ID 기반 보존 상태로 옮깁니다.
  - `StateValue.Keep(key)` → `DevKeep(key)`.
  - `Config.Remember` → `Config.RestorePlacement`.

### 2.2 레이아웃 (L)

- **L-1 → 뷰포트 불변식.**
  - main 축이 unbounded인 `Scroll`은 자기 뷰포트를 세우지 않고 바깥 뷰포트를 오프셋만 보정해 통과시킵니다. 중첩 Scroll 안의 `EachKeyed`는 바깥 뷰포트 기준으로 계속 가상화됩니다. (지금은 `vp.Extent = s.extent(c.Max())`가 Inf가 되어 `each.go:708-721`의 윈도우 조건이 무력화됩니다.)
  - 루트 Env는 항상 윈도우 크기의 유한 뷰포트를 가집니다.
  - `Popup`의 자연 크기 측정(`popup.go:526, 550`)은 `MaxH: Unbounded` 대신 `MaxH: max(room, other)`를 씁니다. 짧은 내용은 자연 크기를 돌려주고, 스크롤 패널은 큰 쪽 방을 받습니다. (버그 수정으로 선행 가능)
  - 지금의 디버그 전용 `scroll-unbounded` 보고(`scroll.go:454-462`)는 모든 빌드의 진단으로 올립니다.
  - 보충: bounded `Column` 안에서는 rigid 자식이 `[0, 남은 공간]`을 받으므로(`layout/flow.go:150-151`) L-1이 아니라 L-2로 나타납니다.

- **L-2 → K3 `Hug` 비트.** flow가 rigid 자식의 main 축에 `Hug`를 세팅하면 `Center`/`Align`은 그 축에서 자식 크기로 줄고, cross 축과 tight/루트에서는 지금처럼 채웁니다. `.ShrinkHeight()`를 수동으로 부르던 것이 자동이 됩니다. Flutter식(rigid 자식에 main 축 Unbounded)은 `Row(icon, Text(long))`의 줄바꿈을 깨뜨리므로 기각합니다.

- **L-3 → K3 `Unwrap` + `ParentData`.** `If`/`View`/`Component`/`Opacity`/`Tap`/`Focus`/`Semantics` 래퍼 뒤의 `Expanded`/`Positioned`가 정상 동작합니다. 내용이 부재인 `Expanded`는 슬롯과 gap을 내놓습니다. 빈 유연 공간은 `Spacer()`로 표현합니다.

- **L-4.**
  - `Box` 0 의미론 → `Length`. `Width(0)`은 0px, 미설정은 `AutoWidth()`. `Size(w, 0)`으로 "폭만" 지정하던 코드는 `Width(w)`로 바꿉니다. `layout.BoxStyle`의 `Width, Height, MaxWidth, MaxHeight float64`도 `Length`가 됩니다.
  - Border → border-box. 테두리 폭만큼 내용을 인셋합니다. `Clip`이 이미 "테두리 안쪽"을 기준으로 하는 것과 일치합니다. 공간을 차지하지 않는 링은 `Outline(w, c)`로 분리합니다. (시각적 브레이킹)
  - `Stretch` vs `MaxWidth` → 프로토콜 규칙 "명시적 Max 캡은 부모 Min보다 우선"을 추가하고, 부모는 undershoot한 자식을 정렬 분수로 배치합니다. CSS의 max-width가 stretch를 이기는 것과 같습니다. (`layout/containers.go:236`의 "Parent minimums take precedence" 규칙을 뒤집습니다.)
  - `Gap`/`Space` → 필드 하나 `gap Length`. `Gap(px)`와 `Space(n)`이 같은 필드를 통째로 덮어쓰므로 last-assignment-wins가 구조로 보장됩니다. `RunGap`/`RowGap`도 같습니다.
  - 유령 Gap → K3 `Measure.Absent` 전파.
  - `Stack`: in-flow 자식이 모두 부재이면 Stack 자신이 `Absent`이고(`Expand` 제외) positioned 자식은 그리지 않습니다. (지금은 `StackWith`의 `!hasNonPos` 분기가 positioned를 loose로 재서 팽창시킵니다.)

- **L-5.**
  - 이름: `ggui.Keyed` → `ggui.Remount(key, build)`(파괴를 동사로), `.Key(id)` → `.ID(id)`(보존). 비교 불가 ID는 생성 시 패닉합니다.
  - 중복 키: 데이터가 프로세스를 죽이면 안 됩니다(`each.go:180-191`). `(key, 출현순번)`으로 결정적으로 분해하고 에러 등급 진단을 냅니다. Probe에서는 테스트 실패입니다.
  - `Retain`: 기본을 윈도우 기준 유한 LRU로, 무제한은 `RetainAll()` 명시.
  - `it.Initial()` 삭제: 빌드 시그니처를 `func(key K, it EachItem[T]) Widget`으로 바꾸면 "불변 ID" 용도는 `key`가 대신합니다.
  - 가상화: `widget.VirtualList(...)`를 별도 타입으로 분리해 `.Transition`/`.StickyHeaders`가 아예 없게 합니다.

- **L-6 → K3 `single` + K4 생성 세터.** 모든 래퍼가 생성 지점에서 실패합니다. `Box(child ...Widget)` → `Box(child Widget)` + `widget.Blank()`로 바꿔 arity를 컴파일 타임에 잡습니다.

### 2.3 변경·리페인트 (M)

- **M-1 → K4.** 페인트 채널이 없는 것이 뿌리입니다. `ui`의 `Dialog.Title`, `Sheet.Title`, `CardHeader.Action` 등의 누락은 생성 세터로 일괄 해소됩니다.

- **M-2 → 공개 표면을 2+1로.**
  - 위젯 저자는 `props.Changed()`/`props.Repaint()`만 씁니다. `Owner`가 Layout에서 자기 boundary를 기록하므로 `Invalidate(env)`와 `Relayout(env)` 중 무엇을 부를지는 커널이 정합니다.
  - 앱 코드는 `Window.Repaint()` 하나입니다.
  - `Component.Invalidate`, `RepaintAll`, `Relayout`은 내부화합니다.
  - Layout 중 호출은 일관되게 다음 프레임으로 큐잉합니다.
  - 마운트 후 구조 세터는 K4의 `structural` 선언으로 균일하게 패닉합니다(지금은 `If`/`Each`만).

- **M-3 → `Owner`에 단일 마운트 검사.** 재사용으로 깨지는 것은 마운트 상태를 가진 위젯뿐이고 그것들은 모두 `Owner`를 가집니다. 프레임 스탬프 비교(O(1), 모든 빌드)로 "같은 프레임에 두 슬롯에서 페인트됨"을 패닉시킵니다. Flutter식 Widget/Element 전면 분리는 비용 대비 과하다고 판단해 기각합니다.

(→ [3/4]로 이어집니다)

---

# [3/4] ggui 설계 검토 제안서 — 항목별 해결안: 테마(T)·ui(U)·플랫폼(P)·커스텀 위젯(C) + 반론

K1~K7은 [1/4]에 정의돼 있습니다.

### 2.4 테마·Env (T)

- **T-1 → 편집용 값과 불변 핸들의 분리.**
  ```go
  // Before
  func Of(env ggui.Env) *Theme   // 공유 가변 포인터. 필드 직접 수정 가능
  func Use() *Theme
  // After
  type Tokens struct{ Primary color.Color; Radius, RadiusLg ggui.Length; ... }   // 복사 의미론, 자유 편집
  type Theme struct{ r *resolved }                                               // 불변
  func New(tok Tokens) Theme
  func (t Theme) Tokens() Tokens
  func (t Theme) Derive(edit func(*Tokens)) Theme
  func (t Theme) Primary() color.Color   // 생성된 접근자
  func Of(env ggui.Env) Theme
  ```
  공유 테마 변조가 컴파일되지 않습니다. `Equal`의 포인터 단락(`theme.go:157`)도 불변이므로 건전해집니다. `Menu()`가 노출하던 전역 `invertedMenus` 포인터도 안전해집니다. 비용은 `t.Primary` → `t.Primary()` 기계 치환입니다.

- **T-2.**
  - `Override(edit func(*Tokens), child)`는 순수 함수로 규정합니다. K2 덕분에 안에서 `Get`을 부르면 패닉합니다. 반응형은 `BindOverride[T comparable](r Readable[T], edit func(*Tokens, T), child)`로 분리합니다. (지금은 `cur != from` 캐시 때문에 `fn` 안의 시그널 변경이 영영 반영되지 않습니다 — `environment.go:195-207`)
  - `init()` 부작용 제거(`environment.go:29`의 `func init() { Set(Default()) }`): 루트에서 명시적으로 `app.SetTheme(theme.Default())`를 부르고, 테스트는 `ui.NewProbe`를 씁니다. 테마 미설치는 1회 진단합니다.
  - 이름 충돌: `theme.Set` → `app.SetTheme`, `(*Theme).Set(k, v)` → `t.WithToken(k, v)`.
  - radius 0 → `Length`. `Px(0)`은 명시적 직각, `Auto`는 추종.

- **T-3.**
  - `CurrentEnv()`가 레이아웃 밖에서 구독하는 것은 사실입니다(`environment.go:138-146`). 암묵 `envAt` 대신 **명시적 EnvReader**로 바꿉니다: `property.Value.Get(env)`가 `interface{ GetIn(Env) T }`를 우선 호출하고, `i18n.Message`가 이를 구현합니다. `CurrentEnv`는 삭제합니다.
  - `CurrentHost`/`CurrentWindow`/`CurrentScale`류는 `s.Host()`, `s.Window() (*Window, bool)`, `env.Scale()`로 옮깁니다. 패닉/nil/기본값 불일치가 사라집니다.
  - `theme.Use()` 삭제(비테스트 사용 3곳): 빌더에서는 토큰 참조(`EnvColor`)를, 값은 Layout에서 `theme.Of(env)`를 씁니다. 루트에서 테마를 읽어 전체가 리빌드되는 T-4 문제도 같이 없어집니다.
  - `TextStyle.Italic bool` → `FontStyle`(`Inherit`/`Normal`/`Italic`, zero = Inherit).
  - `NewEnvKey[T comparable]`로 제약하고 그 외는 `NewEnvKeyFunc`를 쓰게 해, 비비교 값으로 `env.rev`가 매 프레임 증가하는 일을 컴파일 타임에 막습니다.

- **T-4 → K4.** 모든 프로퍼티에 `BindX`가 자동으로 생깁니다. variant는 0-인자 메서드 대신 값으로: `.Variant(ui.Ghost)` + `BindVariant(r)`. `AnimatedBox`에는 `BorderWidth`/`BindBorderWidth`를 추가합니다.

### 2.5 ui (U)

- **U-1 → 재분류(§2.8) 후 구조체 리터럴로.** 설명값은 플루언트 빌더 대신 `ui.CommandEntry{Label: "Save", Run: save, Disabled: true, DisabledWhen: r}`처럼 씁니다(`TabPage`는 이미 이 형태). 결과를 버려서 소실되는 버그가 원천적으로 없어지고, 생성자 이름과 타입 이름의 불일치(`CommandItem()`이 `CommandEntry`를 반환 — `ui/command.go:30`)도 사라집니다. 규칙은 "마운트되는 위젯은 포인터 + 생성 세터, 설명은 리터럴"입니다.

- **U-2.**
  - `InputGroup(input ui.GroupInput)`: `Bare() ggui.Widget`를 구현한 컨트롤만 받습니다. `TextField`도 구현합니다.
  - addon과 `Menubar`의 자식 변조: 부모가 Env로 그룹 문맥을 내려주고 자식이 **기본값으로만** 참조합니다. 명시 variant가 이깁니다.
  - `Card` 크기: 생성 prop-set `Sizing`(Width/Height/MaxWidth).
  - `ui.Label` → `ui.FieldLabel`.
  - `Popover(trigger ui.Trigger, content)`: `ButtonWidget`이 `Trigger`를 구현합니다. `PopoverWith`는 Button이 아니라 `Tap`으로 감쌉니다.

- **U-3.**
  - Icon: 봉인 인터페이스 `ui.IconSource`(`icons.Role`, `*icons.Widget`, `ui.IconOf(w)`) 하나로 통일.
  - `Invalid`/`BindInvalid`: `ui.FormControl` 인터페이스 + 적합성 테스트([4/4] §3.3).
  - nil 바인딩: 생성 세터와 생성자에서 일괄 즉시 패닉.
  - bool 세터 규칙: 상태는 `X(bool)` + `BindX`, 종류는 enum `Variant`/`Size`. 0-인자 토글은 금지.
  - `Combobox.ClearTo(v T)`로 비움 값을 명시.
  - `Field.Errors(...)` 단일화. `Error(s)`는 교체 의미의 설탕.

- **U-4.** `ToggleWidget{ btn *ButtonWidget }`처럼 임베딩을 합성으로 바꾸고(지금은 `*ButtonWidget` 임베드 — `ui/toggle.go:31`) 세터를 생성합니다. `Interactive`도 비임베드 필드로 두어 void 메서드(`BindName`, `SetInert`) 승격을 없앱니다. 재발은 적합성 테스트가 막습니다.

- **U-5.** 모드별 타입 분리: `*DrawerWidget`, `*DateRangePickerWidget`, `chart.Bar`/`Line`/`Pie`. 구현 코어는 합성으로 공유합니다.

- **U-6.**
  - 토스트는 Window 서비스로: `ui.Toasts(s).Push(msg)`. Scope가 윈도우를 알고 오버레이 레이어는 K6이 제공하므로 "마운트 안 한 Toaster"라는 상태가 없어집니다. 만료는 Paint가 아니라 world 타이머로 처리합니다.
  - `Tooltip`/`HoverCard`는 K5의 자동 ID로 Rect 폴백을 대체합니다.
  - `Dialog`/`Sheet`의 트리 내 선언은 유지합니다(§2.8의 9번).

- **U-7.**
  - 차트 색 인덱스는 0-기반 `theme.ChartSlot` 타입 하나로.
  - 각도는 `ggui.Angle`(라디안, `ggui.Deg(90)`) + 방향 규약 하나로.
  - `chart.BindData`는 K4로.
  - Table 선택은 `ui.Selection[K]` 모델 하나에 `BindSelection`.
  - 행 높이 기본은 `Auto`(내용 측정).
  - `BindColumns(Readable[[]Column])`로 동적 스키마 지원.
  - `Questionnaire.Items`/`BindItems`.
  - `chat.Trace`는 생성 시 검증.

### 2.6 플랫폼·라우터·i18n (P)

- **P-1 → K6 + K1.**
  - `s.Post`는 scope가 속한 런타임 큐로 갑니다. 앱 scope면 어느 윈도우가 닫혀도 살아남고, 윈도우 scope면 닫힐 때 드롭되며 `false`를 반환합니다. (지금 `Async`는 `CurrentHost().Post`에 묶여 있습니다 — `reactivity.go:798-804`)
  - `SingleInstance`/`GlobalShortcut`/`OnOpenURL`은 앱 scope에서 실행하고 `app.Focused()`를 디스패치 시점에 해석합니다.
  - 메뉴 액션은 id만 post하고 UI 스레드에서 포커스 창을 해석하며, 창이 없으면 앱 레벨 핸들러로 갑니다.

- **P-2.**
  - 윈도우 상태를 명령이 아니라 **상태(바인딩)**로: `win.Fullscreen()`, `win.Minimized()`, `win.Visible()`이 `Binding[bool]`을 반환합니다. Run 전에 쓰면 오픈 시 적용됩니다. "Run 전 조용히 무시"가 없어집니다.
  - `GlobalShortcut`은 Run 전 등록을 큐잉합니다.
  - `Window.Setup`을 오픈 후 호출하면 패닉합니다(`App.Setup`과 대칭).
  - `OnX`는 `win.OnKey(s, fn)` 형태로 Scope에 묶어 자동 해제합니다.
  - 메뉴는 `app.BindMenu(Readable[[]Menu])`와 단일 `MenuModel`을 네이티브와 `AppMenubar`가 공유합니다.
  - `restorePlacement`를 `start()` 앞으로 옮깁니다. (버그 수정)
  - `RestorePlacement`를 쓰면서 `AppID`가 비어 있으면 `New`에서 에러로 실패시킵니다(Title 폴백 제거).
  - 인스펙터는 K6 오버레이 스택의 한 층이 됩니다.

- **P-3.**
  - 애니메이션이 Scope를 받으므로(K1) world를 압니다. `SystemReducedMotion`을 world 정책으로 한 번만 배선하고 App과 Probe가 자동 연결합니다.
  - Tween/Spring/Motion/Timeline 모두 한 드라이버에서 정책을 적용합니다. (지금은 `timeline.go:143`만 루트 Env를 확인합니다.)
  - `Target()`/`Running()`은 `Readable`로 바꿉니다.
  - `Repeat < 0`은 사이클 반복 대신 모듈로 산술(O(1))로 위상을 계산하고 `OnDone` 호출 수를 프레임당 유한으로 제한합니다. (버그 수정)

- **P-4.**
  - `router.Of(env)`: `r.View()`가 Env에 제공합니다.
  - `Active("/")`는 정확 일치로 바꿉니다(지금은 `len(want) == 0 → true`, `router.go:343-345`). `ActivePrefix`/`ActiveExact`로 명시합니다.
  - `c.Query(name)`은 `Readable[string]`만 반환합니다. 문자열 스냅샷 getter는 삭제하고 K2가 잔여 오용을 잡습니다.
  - `Redirect`에 `:param` 치환과 쿼리 보존을 추가합니다.
  - `Target`은 불변 값으로 두고 컴파일된 라우트 테이블은 Router 내부에 따로 둡니다.
  - `NotFound`는 레이아웃 노드별로 가질 수 있게 합니다.
  - `router.Auto()`를 export하고, `Browser`/`Hash`는 전 플랫폼에서 컴파일되게 합니다(네이티브는 메모리 히스토리).

- **P-5.**
  - `i18n.NumberOf(r)`/`DateOf(r)`: 소유자 없는 `Derived`(K1) 덕에 비용 없이 `Readable`을 받습니다.
  - `Message`에 `Equal(Message) bool`을 구현합니다(`args *[]any` 때문에 `==`가 깨집니다 — `i18n/message.go:27`). K5의 단일 동등성 정책이 이를 존중합니다.
  - `Since`는 EnvReader(T-3)로 받은 env의 world 시계를 쓰고 다음 단위 경계에 `WakeAt`합니다. `Probe.Advance`와 연결됩니다.
  - 트리 밖(메뉴, 토스트)에서는 `app.Env()`나 push한 scope의 env를 **명시적으로** 넘깁니다.

### 2.7 커스텀 위젯·포커스 (C-1, C-2)

- **C-1.**
  - `Vacant`/`Baseliner`는 K3으로 사라집니다.
  - 입력용 선택적 인터페이스 10여 개(`input.go:75-210`의 `DragCapturer`, `KeyConsumer`, `TabStopper`, `ChordClaimer` 등)는 등록 구조체 하나로: `dst.Region(r, ggui.Handlers{Pointer: fn, Key: fn, DragCapture: fn, TabStop: true, ConsumesKey: fn, ...})`. 숨은 인터페이스 이름을 외우는 대신 godoc 한 타입에서 찾을 수 있습니다. 선택적 인터페이스는 최적화 업그레이드(`io.ReaderFrom`)에는 관용적이지만 필수 동작의 발견 수단으로는 맞지 않습니다.
  - `AutoKey`는 생성자가 부르는 대신 첫 Layout에서 Env의 scope 경로로 커널이 부여합니다. `Sync`는 `Hit`에 흡수합니다.
  - `child.Paint(dst, r)` 직접 호출은 런타임에서 구분할 수 없으므로 분석기 `paintdirect`가 정확히 잡습니다([4/4] §3.1).

- **C-2.** `in.setFocus(in.findKey(ev.pos))`(`input.go:720`)는 포인터 차폐와 무관하게 key 영역을 찾습니다(`findKey`는 `r.key != nil && r.contains(p)`만 봅니다 — `hitregion.go:321-323`). 단일 함수 `focusTargetAt(pos)`로 교체해, pos를 포함하는 최상위 **포인터-불투명** 영역보다 아래에 그려진 key 영역은 후보에서 빼고 활성 trap/scope 밖도 뺍니다. 포커스 재검증은 페인트 직후 같은 프레임의 settle 단계에서 수행하고, 바뀌면 같은 루프 반복 안에서 다시 그립니다. (버그 수정으로 선행 가능)

### 2.8 문제 목록에 대한 반론·재분류

1. **U-1은 "혼재"가 아니라 문서화된 의도적 2분류입니다.** `api-conventions.md`가 "Description values such as CommandEntry and AccordionEntry are configuration values, not mounted widgets. Their setters keep their value semantics."라고 명시합니다. 실제 결함은 생성자 이름(`CommandItem` → `CommandEntry`)과, 값 리시버 플루언트의 결과를 버려도 컴파일된다는 점입니다.
2. **R-5의 `safeComparable` 과잉 알림은 성능 문제입니다.** 비교 불가 타입에서 "항상 알림"은 유일하게 건전한 기본값입니다. 진짜 버그는 `b == nil` 패닉 하나입니다.
3. **C-3의 "Probe 기본 Tight 제약"은 부정확합니다.** Window 루트도 `Tight(size)`입니다(`loop.go:707`, 공유 `frameLoop`). 실제 괴리는 항상 전체 페인트하는 것과, 단일 위젯을 루트로 올려 테스트하는 관행입니다. 후자는 `ProbeWidget`(loose, 부모 아래처럼)과 `ProbeApp`으로 나눠 해결합니다.
4. **C-3의 `go 1.27.0` 의존은 부채가 아니라 버전 정책입니다.** 제네릭 메서드는 이미 API의 뼈대입니다(`StateValue.Lens[U]`, `Env.With[T]`).
5. **goid는 관리 가능한 리스크로 재분류합니다.** 패키지 문서상 시작 시 자기 검증을 하고 실패하면 `runtime.Stack` 파싱으로 폴백합니다("slower, and never wrong"). 리스크는 정확성이 아니라 성능 절벽입니다. 암묵 의존성 추적을 유지하는 한 goid나 전역 단일 스레드 가정 중 하나는 필요하고, 워커 고루틴이 UI의 listener를 오염시키지 않게 하려면 goid 쪽이 맞습니다. 대응은 (a) K1로 goid 의존 상태를 `listener`/`derivedDepth`로 축소, (b) gotip CI에서 `goid.Fast() == false`면 실패. (`goid.go` 본문은 정독하지 않았고 패키지 문서와 테스트만 확인했습니다.)
6. **T-3의 `InputDisabledKey` 누적은 올바른 의미론입니다**(HTML `fieldset[disabled]`). 유지합니다. `Italic`만 실제 결함입니다.
7. **T-4의 `Border(w, c)` 후 `BindBorderColor` 끊김은 규약대로입니다**(compound 세터, last-assignment-wins). 빠진 것은 `BorderWidth`뿐입니다.
8. **P-4의 "잘못된 URL에서 패닉"은 리터럴 경로에 대한 `MustCompile`식 관용입니다.** 유지하고 분석기로 리터럴을 검증합니다. `Active("/")`가 항상 true인 것이 진짜 버그입니다.
9. **U-6의 "0크기 형제 Dialog 나열"은 감내할 만합니다.** `Dialog`/`Sheet`는 `Vacant() == true`이고(`ui/dialog.go:147`), 선언 위치의 Env(테마, i18n)를 물려받는 이점이 있습니다. 결함은 Toaster의 침묵 실패와 Rect 정체성입니다.
10. **L-3의 `Expanded(If(false))` 슬롯 유지는 코드 주석상 의도**(`widget/layout.go:477-480`)지만, 문제 문서 쪽이 옳다고 봅니다.

(→ [4/4]로 이어집니다)

---

# [4/4] ggui 설계 검토 제안서 — 정적 검증·테스트·퍼징 + 로드맵

K1~K7은 [1/4], 항목별 해결안은 [2/4]·[3/4]에 있습니다.

## 3. 정적 검증·테스트·퍼징

### 3.1 `gglint` 분석기 (`go/analysis` multichecker, `cmd/gglint`)

타입으로 막은 항목(값 타입 Store, `Tween(0)`, Box arity, EnvKey comparable)은 분석기가 필요 없습니다. 남는 것만 둡니다.

| 분석기 | 규칙 | 대응 |
|---|---|---|
| `snapshotread` | 빌더 인자로 넘긴 func 리터럴 본문에서 `Readable.Get()`을 직접 호출(중첩된 `Derived`/`Effect`/`Watch`/`TextFunc` 리터럴 제외) | R-1, P-4 (K2 패닉의 컴파일 단계 보완) |
| `scopeescape` | `Scope` 값이 분기/행 빌더 리터럴에 캡처됨, 구조체/전역에 저장됨, 또는 `go` 문에서 `Post`/`Context` 외 메서드로 쓰임 | R-3 |
| `paintdirect` | `Canvas.Paint` 구현 밖에서 `Widget` 값의 `Paint(*Canvas, Rect)`를 호출 | C-1 |
| `offthread` | `go func` 리터럴 안에서 `s.Post` 없이 `Binding.Set`/`Update`/`Store.Update` | R-5 |
| `discardedfluent` | 값 리시버이고 리시버 타입을 반환하는 메서드의 결과를 버림 | U-1 잔여 |
| `ggfmt` | `Textf`/`Sprintf` 인자의 `Readable[T]`를 `T`로 풀어 printf 동사 검사 | R-4 |
| `rawsetter` | Widget 구현 타입의 exported 메서드가 `property`를 거치지 않고 리시버 필드에 대입 | M-1 (codegen 이행기의 안전망) |

현재 `gglint.toml`에는 ggui 전용 규칙이 없으므로(확인함), 위 분석기를 별도 multichecker로 두고 `task lint`에 연결합니다.

### 3.2 `Probe` 개선

- **`Probe.Strict()` — 차등 오라클.** ggui 자체 테스트의 기본값으로 둡니다. 매 프레임 (a) Window와 같은 skip/partial/contained 판정으로 그린 결과와 (b) 모든 캐시를 무효화하고 전체 레이아웃·페인트한 결과를 비교합니다. 픽셀, 히트 영역, 시맨틱 트리가 모두 같아야 합니다. M-1, M-2, M-3, T-1, T-3(env.rev)과 `damageReach` 초과 그리기가 이 하나로 드러납니다. `p.FramePaint()`(Skipped/Partial/Contained/Whole)도 노출합니다.
- **진단 채널.** `reactive.ReportOnce`의 `log.Printf`를 구조화된 `ggui.Diagnostic{Code, Origin, Msg}`로 바꿉니다. 저비용 검사는 빌드 태그 없이 항상 켜고, Probe는 진단이 나오면 테스트를 실패시킵니다(`p.Allow(code)`로 예외). `runtime.Callers` 기반 origin 캡처만 `ggui_debug`에 남깁니다. CI는 태그 유무 양쪽으로 돌립니다.
- **조회.** `p.Find`를 히트 영역(`foundIn`은 `r.role == ""`인 영역을 건너뜁니다 — `probe.go:459-470`) 대신 시맨틱 트리 기반으로 바꿔 일반 텍스트와 disabled 컨트롤을 포함합니다. `p.Get(t, ggui.ByRole(RoleButton, "Save"))`는 없으면 `t.Fatalf`합니다. `(Found, bool)`을 무시해서 통과하던 테스트가 없어집니다.
- **누수 오라클.** `p.Close()` 후 `rt.Live() == 0`(computation, 구독, 타이머, animator)을 확인합니다.
- **분리.** `ProbeWidget(w, size)`(loose 제약, 부모 아래에 놓인 것처럼)과 `ProbeApp(build, size)`(Window와 동일한 tight 루트).

### 3.3 API 적합성 테스트 (reflect 기반, `ui/api_test.go` 확장)

- exported 위젯 타입 `*W`에서 위젯 포인터를 반환하는 모든 메서드는 `*W`를 반환한다(U-4).
- `BindX`가 있으면 `X`가 있고 그 역도 성립한다(T-4).
- 폼 컨트롤은 `ui.FormControl`을 구현한다(U-3).
- `Binding`/`Readable` 인자를 받는 모든 생성자와 세터는 nil(typed-nil 포함)에 **호출 시점** 패닉한다(U-3, L-6).

커버리지가 아니라 "규약이 전 타입에 성립한다"는 성질을 검사하는 테스트입니다. 새 위젯이 추가될 때 자동으로 적용됩니다.

### 3.4 Fuzz 타깃 (`testing.F`)

기존 40여 개는 대부분 파서와 수치입니다(`FuzzParse*`, `FuzzWrapText`, `FuzzSpringStaysFinite`, `FuzzGraphAgreesWithRecomputation` 등). 아래는 **상태 전이와 불변식** 중심의 추가 타깃입니다.

| 타깃 | 입력 | 불변식 |
|---|---|---|
| `layout.FuzzFlow` | 항목(weight, shrink, absent, 크기 0/Inf/NaN), 제약, gap | NaN 없음. gap 수 = present−1. 부재는 공간과 gap을 쓰지 않음. bounded면 합 ≤ max. 두 번 실행해도 같은 결과. Hug 축에서 탐욕 자식이 형제를 0으로 만들지 않음 |
| `layout.FuzzStack` / `FuzzBox` | positioned/absent 조합, `Length`(Auto/0/값), 패딩, Max 캡 | in-flow 전부 부재 ⇒ Absent. Max 캡 ≥ 결과 크기. `Px(0)`은 0을 유지 |
| `widget.FuzzTreeLayout` (구조 인지) | 바이트열 → Column/Row/Stack/Box/Align/Scroll/If/Expanded/Text 문법 트리 | **메타모픽**: 임의 위치에 프록시 래퍼(Opacity/Tap/If(true)/Component)를 넣어도 모든 rect가 같음(L-3, L-4). 패닉 없음. 뷰포트 Extent가 항상 유한(L-1) |
| `widget.FuzzMountedSetters` (모델 기반) | 마운트 후 {세터 호출, 시그널 쓰기, 프레임, 포인터 이벤트, `Advance(dt)`} 시퀀스 | Strict 차등 오라클: 증분 결과 = 최종 설정으로 새로 만든 트리의 결과(M-1, M-2) |
| `reactive.FuzzScopeLifecycle` (`graph_fuzz_test.go` 확장) | {자식 scope 마운트, effect/derived/resource 생성, 쓰기, dispose, 타 고루틴 post, flush} | dispose 후 effect 실행 0회. cleanup은 역순으로 정확히 1회. 루트 dispose 후 `Live() == 0`. 봉인 후 등록은 패닉. 미관측 Derived는 상류 구독 0 |
| `widget.FuzzEachKeyed` | 리스트 변이(삽입/삭제/이동/**중복 키**)와 스크롤 오프셋 | 패닉 없음. 마운트된 행 수 ≤ f(extent). 키가 유지되는 동안 행 상태 보존. Retain 상한 준수 |
| `ggui.FuzzInputRouting` | 영역 목록(z, 불투명, key, trap, scope)과 이벤트 시퀀스 | 불투명 영역 아래나 trap 밖으로 포커스가 가지 않음(C-2). press/release 짝 맞음. 캡처 해제. 프레임 후 focused는 존재하거나 nil |
| `widget.FuzzPopupPlacement` | 화면, 앵커, 내용 크기 | 내용에 Unbounded를 넘기지 않음. rect가 화면 edge 안. 반대편이 더 클 때만 flip |
| `theme.FuzzResolve` | 임의 `Tokens` | `Resolve` 멱등. 명시적 `Px(0)` 보존. `New(t.Tokens())`가 `t`와 Equal. `recover()` 없이 Equal이 반사·대칭 |
| `equal.FuzzPolicy` | nil 포인터 + 포인터 리시버 `Equal`, 슬라이스를 담은 인터페이스 필드 | 패닉 없음. 대칭 |
| `ggui.FuzzEnvWith` | 비교 가능/불가 값의 `With` 시퀀스 | 같은 시퀀스 ⇒ 같은 `rev`. 패닉 없음 |
| `ggui.FuzzTimelineAdvance` | dt ∈ {0, 거대, 음수, NaN}, `Repeat < 0`, `OnDone` | step 횟수 상한. 값 유한. 프레임당 `OnDone` 호출 유한(P-3) |
| `router.FuzzActive` / `FuzzRedirect` | 경로, 패턴, 파라미터 | `Active`가 매처와 일관. redirect 치환 왕복 |

핵심은 두 가지 오라클입니다. **차등**(증분 = 처음부터)은 M축 전체를, **메타모픽**(투명 래퍼 삽입 불변)은 L-3/L-4를 개별 케이스 열거 없이 덮습니다.

### 3.5 즉시 추가할 회귀 테스트 (실제 동작 검증)

- 메인 윈도우를 닫은 뒤 보조 윈도우에서 `s.Post`가 실행되는지(P-1).
- 모달 scrim을 클릭해도 뒤의 TextField에 포커스가 가지 않는지(C-2).
- `Popup(Scroll(EachKeyed(10만 행)))`을 열 때 마운트 수가 상한 안인지(L-1).
- `App.Post`에서 `Box.Fill`을 바꾼 뒤 `FramePaint != Skipped`인지(M-1).
- `restorePlacement`가 첫 build보다 먼저 실행되는지(P-2).
- `Watch(src, fn)`의 `fn`이 읽은 다른 시그널이 바뀌어도 `fn`이 재실행되지 않는지(R-2).

---

## 4. 권장 실행 로드맵

**Phase 0 — 가드레일 먼저** (API는 그대로)
- `Diagnostic` 채널, `Probe.Strict()`, 시맨틱 기반 `Find`/`Get`.
- 분석기: `snapshotread`, `paintdirect`, `offthread`, `discardedfluent`.
- 적합성 테스트.
- fuzz: `FuzzFlow`/`Stack`/`Box`, `FuzzInputRouting`, `FuzzTimelineAdvance`, `equal.FuzzPolicy`.
- 설계 변경 없이 고칠 수 있는 버그: `Watch` untrack, `ComparableEqual`의 nil, `Wrap`/`Grid` gap, `restorePlacement` 순서, C-2 `focusTargetAt`, P-3 루프 상한, Popup 측정 `max(room, other)`, `Active("/")`.
- 이유: 이후 Phase의 대규모 기계적 재작성을 검증할 오라클이 먼저 있어야 합니다. Strict Probe를 켜면 M-1의 실제 규모도 드러납니다.

**Phase 1 — 프로퍼티·무효화 (K4)**
- `property.Layout[T]`/`Paint[T]`, `Owner.Repaint`, 세터 codegen, 단일 마운트 검사, 무효화 API 축소.
- 해소: M-1, M-2, M-3, T-4, U-4, 그리고 U-3의 nil/대칭.
- 의존: Phase 0의 Strict 오라클과 `FuzzMountedSetters`.

**Phase 2 — 레이아웃 프로토콜 (K3 + `Length`)**
- `Layout → Measure`, `Hug` 비트, `Unwrap`/`single`, 뷰포트 불변식, border-box, `Length`, `VirtualList` 분리, `Remount`/`.ID` 개명.
- 해소: L-1~L-6, C-1 일부.
- Phase 1과 같은 위젯 파일을 건드리므로 **연속 진행**해 이중 수정을 줄입니다.
- 의존: `FuzzTreeLayout` 메타모픽.

**Phase 3 — 반응성 코어 (K1 + K2)**
- 순서: 소유자 없는 `Derived` → `Get`/`Peek` 패닉 → 명시적 `Scope`와 봉인 → Env 운반 마운트 → `Effect`/`Watch` 정리 → 스레드 검사 상시화 → `Remember` 제거.
- 해소: R-1~R-6.
- 의존: `FuzzScopeLifecycle`. Phase 1, 2와는 독립이라 병행할 수 있습니다.
- 가장 깊은 변경이므로 `scheduler.go` 정독 후 상세 설계가 필요합니다.

**Phase 4 — App·Env·테마 (K6 + K5)**
- `App`≠`Window`, 서비스 계층, 오버레이 스택, 윈도우 상태 바인딩, `Tokens`/`Theme` 분리, EnvReader, `CurrentX`/`theme.Use` 삭제, reduced motion 배선.
- 해소: P-1, P-2, P-3, T-1, T-2, T-3.
- 의존: Phase 3의 `Scope.Post`와 world.

**Phase 5 — `ui` 표면·라우터·i18n (K7)**
- 모드별 타입 분리, 구조체 리터럴 설명값, `IconSource`/`FormControl`/`Variant`, Toaster 서비스, Table/Chart, `router.Of(env)`, i18n `Of` 변형.
- 해소: U-1~U-7, P-4, P-5.
- 의존: Phase 1(codegen), Phase 4(Env, 서비스).

**의존 관계 요약**
```
Phase 0 ──┬─> Phase 1 ──> Phase 2 ──┐
          │                          ├─> Phase 5
          └─> Phase 3 ──> Phase 4 ──┘
```

**우선순위 판단**
- 가치 대비 위험이 가장 좋은 것은 **Phase 0 + Phase 1**입니다. 침묵 실패 중 가장 넓은 M-1을 구조로 막고 회귀 오라클을 확보합니다.
- 가장 큰 구조적 이득은 **Phase 3**입니다. R 전체와 P-1의 뿌리이고, 호출부 이주량은 작습니다(비테스트 기준 Effect 4, Watch 6, OnCleanup 10, Component 9곳).

**결정이 필요한 지점**
1. 분기/행 빌더에도 `Scope`를 줄 것인가. 제 권고는 주지 않고 `Component` 중첩 + 봉인 규칙으로 가는 것입니다. 균일하게 다 주면 규칙은 더 단순하지만 `If`마다 `func(ggui.Scope) ggui.Widget`를 써야 합니다.
2. `Remember`를 완전히 삭제할 것인가. 사용처가 내부 4곳뿐이라 삭제를 권고하지만, 외부 사용자의 의존 여부는 확인하지 못했습니다.
3. `Theme` 필드를 접근자로 바꾸는 치환 비용을 받아들일 것인가. 대안(필드 유지 + 복사 강제)은 변조를 컴파일 타임에 막지 못합니다.

**한계**
- `scheduler.go`를 정독하지 않아 "소유자 없는 Derived"의 구현 난이도는 추정입니다.
- P-2, P-3, U-3, U-5, U-7의 세부 근거는 문제 문서를 신뢰했습니다.
- 제안한 API는 컴파일하거나 프로토타이핑하지 않았습니다. 특히 `Hug` 비트가 기존 `ui` 레이아웃에 미치는 영향은 Phase 0의 `FuzzFlow`와 스냅샷 테스트로 먼저 측정해야 합니다.

— 제안서 끝 (4/4) —
