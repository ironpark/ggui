# GGUI 아키텍처·API 근본 개선 설계 제안서 (독립 아키텍처 검토)

본 제안서는 `mako/AGENTS.md`의 5대 원칙(**근본 원인 해결, 과감한 브레이킹 체인지 수용, Idiomatic Go, 기술 부채 최우선 해소, 의미 있는 불변식 테스트 및 퍼징**)에 입각하여 `ggui`(기준 커밋 `00e7e71`)의 실제 소스 코드와 34개 사용성·설계 결함(`R-1~R-6`, `L-1~L-6`, `M-1~M-3`, `T-1~T-4`, `U-1~U-7`, `P-1~P-5`, `C-1~C-3`)을 전수 검증한 뒤 도출한 통합 재설계안입니다.

---

## 1. 핵심 아키텍처 진단 (5가지 근본 원인 축)

34개의 개별 증상은 표면적으로 흩어져 보이지만, 실제 코드를 추적하면 **5가지 구조적 부채(Root Causes)**에서 파생됩니다.

### 축 1. 암묵적 고루틴-로컬(Ambient GLS) 마법과 Eager/Lazy 생명주기 분열
- **코드 근거**: `internal/reactive/goid/goid.go:32-49`, `internal/reactive/scope.go:46-85`, `internal/reactive/owner.go:241-263`, `widget.go:58-116`, `ui/theme/environment.go:29`
- **진단**: Go가 언어 차원에서 배제한 고루틴-로컬 저장소(GLS)를 `runtime.g` 오프셋 메모리 스캐닝(`goid.ID()`)과 삭제 없는 `scopes sync.Map`, 고루틴별 암묵적 `Base` 런타임/월드로 우회하고 있습니다.
  - `View`/`ViewOf`/`Reactive`는 생성자 호출 시점에 **즉시(Eager)** `Observe`/`Map`을 실행해 그 시점의 고루틴 `Base` 런타임에 달라붙는 반면, `Component`/`If`/`Keyed`/`Each`는 첫 `Layout`까지 **지연(Lazy)** 마운트됩니다.
  - 이 Eager/Lazy 분열 때문에 위젯을 변수로 먼저 조립하면 Owner 누락 패닉 또는 영구 메모리 누수가 발생하고(`R-3`), `Base` 런타임이 고루틴 종료 후에도 살아남아야 한다는 이유로 `scopes sync.Map`을 영구 보관하게 되었으며(`R-5`), `ui/theme`의 `func init() { Set(Default()) }`가 메인 고루틴의 `Base` 월드만 갱신하여 `t.Parallel()` 고루틴의 `Probe`에서는 기본 테마가 증발합니다(`T-2`). 또한 WASM에서는 모든 고루틴 ID를 `1`로 뭉개고 있어 비동기 고루틴 스케줄링 시 스코프 오염 위험을 안고 있습니다.

### 축 2. 레이아웃 의존성(`LayoutSource`)과 페인트 손상(`PaintDamage`)의 단일 채널 혼합
- **코드 근거**: `property/property.go:57-85`, `widget/box.go:58-69, 123-174`, `window_draw.go:19, 34, 67-77`, `probe.go:112`
- **진단**: `property.Owner`에는 레이아웃 재측정을 요청하는 `Changed()`(`reactive.RequestLayout()`) 하나만 존재하고, **"크기(Layout)는 변하지 않지만 픽셀(Paint)만 다시 그려야 함"**을 알리는 아키텍처 채널이 아예 없습니다.
  - `BoxWidget.Fill`의 `shownColor.set`(`widget/box.go:61-69`)을 보면 `EnvColor`일 때만 `b.props.Changed()`를 호출하고 일반 `color.RGBA`일 때는 불필요한 재레이아웃을 피하려 아무 무효화도 호출하지 않습니다. `Radius`/`Corners`/`Clip` 역시 마찬가지입니다.
  - 그러나 실제 `Window`는 `skipFrame`과 48px 반경 부분 리페인트(`drawPartial`) 최적화를 수행하므로, 레이아웃 버전도 안 오르고 damage 영역도 등록되지 않은 변경은 화면에 영원히 그려지지 않습니다(`M-1`). 반면 `Probe`는 항상 전체 프레임을 다시 그려 이 버그를 은폐합니다(`C-3`). 이 단일 결함이 `M-1`, `M-2`, `T-4`, `C-3`의 공통 뿌리입니다.

### 축 3. 구체 포인터 단언과 탐욕적 제약 전파에 의존하는 취약한 트리 합성 프로토콜
- **코드 근거**: `widget/layout.go:174, 525-534`, `layout/flow.go:151-152`, `layout/containers.go:193-206`, `canvas.go:389-426`, `input.go:720`
- **진단**:
  1. 부모가 `child.(*FlexWidget)`, `child.(*PositionedWidget)`처럼 **직계 구체 타입 포인터**만 단언하므로 `If`/`View`/`Padding`/`Opacity` 등 어떤 래퍼만 씌워도 레이아웃 메타데이터가 증발합니다(`L-3`). `Vacant()` 역시 모든 래퍼가 수동 위임해야만 동작해 유령 `Gap`을 양산합니다(`L-4`).
  2. `layout/flow.go:151-152`에서 `Row`/`Column`이 비-Flex(rigid) 자식을 측정할 때 주축 최대치를 `Unbounded`가 아닌 **`b.mainMax - used`(남은 부모 전체 공간)**로 넘깁니다. 이 때문에 첫 번째 자식이 `Align`/`Center`(`L-2`)이거나 `Expanded` 없는 `Scroll`이면 부모 공간 100%를 독식해 뒤따르는 형제 위젯들을 0px로 압사시키고, 반대로 `MaxH == Unbounded`가 들어오는 중첩 스크롤·팝업 측정 패스에서는 `Scroll`이 가상화를 해제해 수만 개 행을 즉시 마운트합니다(`L-1`).
  3. 커스텀 위젯은 2메서드 `Widget` 뒤에 숨은 15개 선택적 인터페이스와 `dst.Paint` 강제 규약에 노출되어 있으며(`C-1`), 히트/포커스 엔진은 페인트 스코프의 모달 차폐(occlusion/trap)를 클릭 포커스(`pointerDown` → `findKey`)에 반영하지 않습니다(`C-2`).

### 축 4. 공유 가변 포인터와 구조체 임베딩이 무너뜨린 Go 타입·불변성 경계
- **코드 근거**: `ui/theme/theme.go:150-165`, `ui/theme/environment.go:41-55`, `ui/toggle.go:31`, `ui/inputgroup.go:107-127`, `interactive.go:82-151`
- **진단**:
  - `*theme.Theme`를 읽기 전용 규약만 문서에 적고 가변 포인터로 공유하면서 `Equal` 첫 줄에 `if t == other { return true }` 포인터 단락을 두어, 인플레이스 수정 시 전역 캐시 오염과 리페인트 스킵이 동시에 터집니다(`T-1`).
  - `ToggleWidget`의 `*ButtonWidget` 임베딩, 커스텀 컨트롤의 `ggui.Interactive` 임베딩이 부모/내부 메서드를 그대로 승격시켜 플루언트 체이닝 타입을 깨뜨립니다(`U-4`).
  - `InputGroup`/`Menubar`가 인자로 받은 자식 위젯을 몰래 변조하고(`U-2`, `U-5`), 단일 구체 타입(`*SheetWidget`, `*DatePickerWidget`, `*chart.Widget`)에 상호 배타적 세터를 몰아넣었으며(`U-5`), `*Item`이 값/포인터로 분열되어 있습니다(`U-1`, `U-3`).

### 축 5. 메인 `*Window` 임베딩에 종속된 `App`과 위젯 트리 기생형 오버레이
- **코드 근거**: `app.go:26-28, 98, 222-232`, `reactivity.go:799`, `ui/toast.go:209, 237-251`
- **진단**: `type App struct { *Window ... }` 임베딩이 "앱 런타임"과 "첫 번째 창"의 생명주기를 뒤섞었습니다. 메인 창이 닫히면 보조 창이 살아있어도 `app.Post`, `Async`, `Dialogs`, `Clipboard`가 메인 창과 함께 무력화됩니다(`P-1`, `P-2`). 또한 윈도우 레벨에 속해야 할 오버레이·토스트·모달 레이어가 호스트 포털이 아닌 사용자 레이아웃 트리의 0px 더미 자식과 `Paint` 호출에 기생해 미마운트 침묵 실패를 유발합니다(`U-6`).

---

## 2. 영역별 근본 해결안 (전 항목 Before → After 및 반론/재분류)

---

### 영역 1. 반응성(Reactivity)과 소유권(Owner): `R-1 ~ R-6`

#### [반론 및 재설계] R-1. 빌더 스냅샷 읽기 금지와 Eager/Lazy 통합 (`[Breaking]`)
- **기존 관점에 대한 반론**: R-1을 해결하겠다며 `Component`/`If`/`Keyed`/`Each` 빌더까지 `Reactive`처럼 자동 추적(auto-tracking)으로 바꾸면 **치명적인 역효과**가 납니다. 빌더 안에서 시그널 하나만 읽어도 하위 로컬 `State`와 서브트리 전체가 매번 파괴·재생성되어 Solid 스타일의 세밀한 반응성(fine-grained reactivity) 장점이 사라집니다.
- **근본 해법**:
  1. **"Once-run Setup 빌더(`Component`, `If`, `Keyed`, `Each`, `View`)"와 "Tracked 빌더(`Reactive`)"의 역할 구분은 유지**하되, Untracked `Build` 스코프 안에서 `StateValue.Get()` / `DerivedValue.Get()`을 직접 호출하면 `-tags ggui_debug` 여부와 무관하게 **기본 빌드에서 즉시 패닉**시킵니다. (`sc.building && sc.listener == nil` 검사는 이미 `signal.go:172`에 있는 1바이트 bool 분기이므로 런타임 오버헤드가 0입니다.)
  2. 의도적인 초기 스냅샷 읽기는 오직 `ggui.Peek(r)`(= `Untrack` 진입으로 `sc.building = false` 전환)만 허용합니다.
  3. 혼동을 부르는 `View(r, func(T) W)`는 `r` 변경 시에만 재실행되도록 유지하되 내부 빌더의 다른 시그널 `.Get()`은 동일하게 즉시 패닉으로 차단합니다.
- **시그니처 / 동작 변경**:
  ```go
  // Before: 기본 빌드에서 조용히 초기값만 읽고 영구 고정됨
  ggui.Component(func() ggui.Widget {
      return widget.Text(name.Get()) // silent bug!
  })

  // After: Build 스코프 내 직접 .Get()은 즉시 panic!
  // "ggui: Signal.Get() called inside untracked builder; bind with BindX/TextOf, wrap in Reactive, or call ggui.Peek(r) for an intentional snapshot"
  ggui.Component(func() ggui.Widget {
      initial := ggui.Peek(name)     // 의도적 스냅샷은 명시적 Peek만 허용
      _ = initial
      return widget.TextOf(name)     // 반응형 바인딩
  })
  ```

#### R-2. 구독 API 4분할(`Effect` / `Watch` / `Observe` / `Follow`)을 2원 구조로 통합 (`[Breaking]`)
- **근본 해법**:
  - 내부/레이아웃 전 동기 바인딩인 `Observe`는 공개 `ggui` 패키지에서 제거(또는 `internal/reactive.SyncEffect`로 격리)하여 사용자 혼란을 차단합니다.
  - 사용자 부수효과 API는 **자동 추적 `Effect`**와 **명시적 소스 구독 `Watch`(콜백 자동 `Untrack` + `Cleanup` 지원)** 딱 두 개로 통합합니다. `Follow`는 삭제하고 위젯 마운트용 내부 동기 구독은 커스텀 컨테이너 전용 `Scope.WatchSync`로 대체합니다.
- **Before → After**:
  ```go
  // Before: 4개 함수의 추적 여부·실행 페이즈·Owner 요구사항이 전부 제각각
  func Effect(fn func() Cleanup) Cleanup
  func Watch[T any](src Readable[T], fn func(T)) (dispose func()) // fn 내부 시그널까지 암묵 추적해 ErrCycle 유발!
  func Observe(fn func()) (dispose func())                        // Owner 없으면 전역 Base 영구 누수!
  func Follow[K comparable](key Readable[K], fn func(K)) (stop func())

  // After: 명확한 2개 공개 API (모두 활성 Owner 필수, 콜백 추적 규칙 일관화)
  // 1) 자동 의존성 수집 (Post-layout 실행)
  func Effect(fn func() Cleanup)

  // 2) 명시적 소스 구독: src.Get()만 추적하고 fn 본문은 항상 Untrack 실행! Cleanup 반환 지원.
  func Watch[T any](src Readable[T], fn func(val T) Cleanup)

  // 3) 커스텀 컨테이너가 첫 Layout 전에 서브트리를 동기 마운트할 때만 Scope 메서드로 제공
  func (s Scope) WatchSync[T any](src Readable[T], fn func(val T) Cleanup)
  ```
  *(수동 조기 해제가 필요한 드문 경우만 `childScope := scope.Sub()`의 `Dispose()`로 생명주기를 제어하여 "Owner 필수인데 `dispose` 반환값도 챙겨야 하나?"라는 이중 소유권 혼란까지 제거합니다.)*

#### R-3. 고루틴 `Base` 암묵 런타임 폐기, 전 위젯 Lazy 마운트 일원화, Owner 계약 통일 (`[Breaking]`)
- **근본 해법**:
  1. **전 위젯 생성자 Lazy화**: `Reactive`, `View`, `ViewOf`도 `Component`/`If`/`Keyed`와 동일하게 **생성 시점에는 설정 구조체만 반환하고, 첫 `Layout`(마운트) 시점에 부모 `Scope` 아래에서 `Observe`/`Derived`를 생성**하도록 통일합니다. 이제 빌더 밖 변수에서 `v := ggui.View(...)`를 미리 조립해도 누수나 패닉이 전혀 발생하지 않습니다.
  2. **고루틴 `Base` 런타임 폐기 및 명시적 소유권**:
     - `State(v)`는 순수 데이터 셀이므로 어디서든 생성 가능(구독자가 없으면 GC됨).
     - `Effect`, `Watch`, `OnCleanup`, `Tween`, `Spring`, `TweenOf`, `SpringOf`, `Resource`, `Debounced`, `UIThread`는 **모두 활성 `Owner`(마운트된 `Component`, `App.Setup`, `Probe.Setup`, 또는 `Runtime.Root`) 밖에서 호출 시 예외 없이 즉시 패닉**합니다.
     - `Derived`, `Map`, `Combine*`, `Sprintf`, `Select`, `SelectBind`는 활성 `Owner`가 있으면 해당 `Owner`에 자동 귀속되어 언마운트 시 해제되고, **활성 `Owner`가 없을 때는 백그라운드 그래프를 만들지 않는 Lazy Ref-Counted 모드(읽힐 때 계산하며, 하위 활성 구독자 `len(subs) >= 1`인 동안만 upstream을 구독하고 `len(subs) == 0`이 되면 upstream `subs`에서 자동 탈퇴!)**로 동작합니다.
- **내부 구조 변경 (Ref-counted Lazy Derived)**:
  - `DerivedValue`가 자신의 `subs`가 `0`이 되는 순간 upstream `sources`에서 `unsubscribe`하고 `stateCheck` 상태로 전환하면, **Owner 밖(전역/모델 생성자)에서 `Derived`나 `SelectBind`를 만들어도 전역 `Base` 런타임이 전혀 필요 없고 영구 메모리 누수가 원천 불가능**해집니다.

#### R-4. `Readable[T]`에 `AnyReader` 컴파일 타임 통합 + `ReaderFunc[T]` 도입 (`[Breaking]`)
- **근본 해법**: Go 표준 라이브러리의 `http.Handler` / `http.HandlerFunc` 패턴을 도입해 `Readable[T]` 인터페이스 자체가 `AnyReader`(`GetAny() any`)를 임베드하도록 변경합니다.
- **Before → After**:
  ```go
  // Before
  type Readable[T any] interface { Get() T }
  type AnyReader interface { GetAny() any } // Bind, Controlled, SelectBind, Resource, Interpolate 누락!

  // After
  type AnyReader interface {
      GetAny() any
  }

  type Readable[T any] interface {
      AnyReader
      Get() T
  }

  // 커스텀 리더 어댑터 (구조체 정의 없이 함수 하나로 Readable[T] 구현)
  type ReaderFunc[T any] func() T
  func (f ReaderFunc[T]) Get() T      { return f() }
  func (f ReaderFunc[T]) GetAny() any { return f() }
  ```
- **효과**: `StateValue`, `DerivedValue`, `Lens`, `Bind`, `Controlled`, `SelectBind`, `DraftValue`, `ResourceValue`, `DebouncedValue`, `TweenValue`, `SpringValue`, `Interpolate`, `Timeline.Interval`/`Stagger`, `i18n.Message`, 사용자 `ReaderFunc`까지 **컴파일러가 100% `GetAny()` 구현을 강제**합니다. `Textf`, `Sprintf`, `i18n.T`에 어떤 `Readable[T]`를 넘겨도 포인터 문자열이 찍히는 버그가 영원히 사라지며, `reactive.Format`에서 typed-nil `AnyReader` 수신 시 명확한 에러 메시지로 즉시 패닉(`property.Require` 재사용)시킵니다.

#### R-5. Go 타입 안전성·비교·UI 스레드 상시 검증 및 `Async` 컨텍스트 취소 (`[Breaking]`)
- **근본 해법 (5대 하위 결함 일괄 해소)**:
  1. **`Store[*M]` 포인터 타입 강제 & 제네릭 메서드 제거**:
     ```go
     // Before: 값 구조체 NewStore(Editor{}) 전달 시 Update 복사본 수정 증발
     func NewStore[M any](model M) *Store[M]
     func (s *StateValue[T]) Field[U any](sel func(*T) *U) *Lens[U] // T가 *Form이면 포인터 동일성으로 알림 드롭!

     // After: 포인터 모델 강제 (*M), 패키지 함수 Lens/Field로 정규화
     type Store[M any] struct { model *M; ... }
     func NewStore[M any](model *M) *Store[M]
     func (s *Store[M]) Update(fn func(*M))

     // Field는 값 타입 구조체 StateValue[S]용임을 명확히 하고, T가 포인터 종류일 경우 생성 시 즉시 panic (gglint에서 컴파일 전 차단)
     func Lens[T, U any](s *StateValue[T], get func(T) U, set func(T, U) T) *Lens[U]
     func Field[T, U any](s *StateValue[T], sel func(*T) *U) *Lens[U]
     ```
  2. **`ComparableEqual`의 `b == nil` 방어**: `signal.go:114-120`에서 `av.IsNil()`뿐 아니라 `bv := reflect.ValueOf(&b).Elem(); if av.IsNil() || bv.IsNil() { return av.IsNil() && bv.IsNil() }`로 양쪽 nil을 방어해 포인터 리시버 `Equal` 패닉을 제거합니다.
  3. **`Tween` / `Spring` 실수형 기본화**:
     ```go
     // Before: Tween(0, d) → T=int 추론되어 보간이 0→1로 뚝 끊김
     func Tween[T Animatable](initial T, d time.Duration) *TweenValue[T]

     // After: 기본 생성자는 float64 전용, 커스텀 벡터/색상만 TweenWith[T] 사용
     func Tween(initial float64, d time.Duration) *TweenValue[float64]
     func Spring(initial float64) *SpringValue[float64]
     ```
  4. **릴리즈 빌드 상시 UI 스레드 검증 & `StateValue.mu` 제거 & `scopes` 정리**:
     - 반쪽짜리 `StateValue.mu sync.Mutex`(값만 잠그고 `subs`/`Computation` 그래프는 잠그지 않아 레이스를 숨기면서 매 `Get()`마다 락 비용만 지불함)를 제거합니다.
     - 대신 `Runtime`에 `uiGoroutineID atomic.Int64`를 두고 **릴리즈 빌드에서도 상시 UI 스레드 위반 시 즉시 패닉**(1 atomic load ≈ 0.5ns, `Mutex`보다 오히려 더 빠름)시킵니다.
     - `Base` 런타임 폐기에 따라 프레임 루프/테스트 종료 시 `scopes.Delete(id)`로 종료된 고루틴 스코프를 즉시 회수합니다.
  5. **컴포넌트 수명 연동 `Async`**:
     ```go
     // Before: context 미지원, 언마운트 후에도 done 실행됨, 메인 윈도우 닫히면 드롭
     func Async[T any](work func() (T, error), done func(T, error))

     // After: 현재 Owner(Component/Setup) 언마운트 시 ctx 자동 취소 및 done 실행 억제!
     func Async[T any](work func(ctx context.Context) (T, error), done func(T, error)) Cleanup
     ```

#### R-6. `Remember` / `Keep` / `Config.Remember` 명명 분리 및 `Remember` 스코프 격리 (`[Breaking]`)
- **Before → After**:
  - 리빌드 간 메모리 보존: `ggui.Remember[K, T](key K, init func() T) T` (유지하되 빌더 밖 호출 시 조용히 `init()`만 실행하는 대신 **패닉** 처리, 각 `View`/`Reactive` 인스턴스별 고유 `boundaryID`를 `memoKey{boundaryID, key, typ}`에 포함해 형제 `View` 간 키 충돌 원천 차단)
  - `ggui dev` 핫리로드 프로세스 재시작 상태 보존: `State(v).DevPersist(key)` / `Router.DevPersist(key)` (`Keep` 폐기)
  - OS 디스크 창 위치·크기 영속화: `Config.PersistPlacement: string` (`Config.Remember` 폐기)

---

### 영역 2. 레이아웃과 위젯 트리: `L-1 ~ L-6`

#### L-1 & L-2. `Flow` 주축 제약 정상화, Unbounded `Scroll` 가드 및 `Popup` 뷰포트 상한 부여 (`[Breaking]`)
- **근본 원인**:
  1. `layout/flow.go:151-152`가 비-Flex(rigid) 자식에게 `MaxMain = b.mainMax - used`를 넘기기 때문에 `Column(widget.Center(header), body)`에서 `Center`가 100% 높이를 삼켜 `body`를 0px로 압사시킵니다(`L-2`).
  2. 반대로 `Scroll`은 `MaxMain == Unbounded`일 때 스크롤바를 포기하고 내용물 전체 크기로 팽창하며 `vp.Extent = +Inf`를 전파해 `EachKeyed` 가상화를 파괴합니다(`L-1`). `Popup` 역시 자연 크기 측정을 위해 `MaxH = Unbounded`로 자식을 측정하므로 팝업 안의 `Scroll(EachKeyed)`가 폭발합니다.
- **근본 해법**:
  1. **`Flow`(`Row`/`Column`) 비-Flex 자식 주축 제약 변경**: 비-Flex(rigid) 자식은 주축으로 `Unbounded`(내용물 고유 크기 측정)를 받도록 변경합니다(단, 줄바꿈 텍스트처럼 축소가 필요한 자식은 기존 `Flexible`/`Shrinkable`로 명시). 이제 `Column(widget.Center(header), body)`에서 `Center(header)`는 가로(`MaxW` bounded)는 중앙 정렬하되 세로(`MaxH` unbounded)는 `header` 높이에 딱 맞춰지므로 **`body`가 0px로 압사하는 현상이 `.ShrinkHeight()` 없이도 원천 소멸**합니다.
  2. **`Popup` 뷰포트 상한 부여**: `Popup`이 컨텐츠를 측정할 때 `MaxH: Unbounded` 대신 **`MaxH: windowViewportHeight - 2*CollisionPadding`**(실제 화면에 표시 가능한 최대 높이)을 전달합니다. 팝업이 윈도우 뷰포트보다 클 수 없으므로 의미론적으로 정확하며 `Popup(Scroll(EachKeyed))` 가상화가 즉시 정상 동작합니다.
  3. **Unbounded `Scroll` 즉시 실패(Fail-fast)**: 일반 트리에서 `Scroll`이 명시적 `.ShrinkContent()` 또는 `.MaxHeight(px)` 없이 `MaxMain == Unbounded`를 받으면 조용히 가상화를 깨뜨리는 대신 **즉시 패닉**(`"widget.Scroll: unbounded vertical constraint; wrap in widget.Expanded, set .MaxHeight, or opt into .ShrinkContent()"`)하여 수만 개 행 마운트 사고를 개발 즉시 잡아냅니다.

#### L-3. 직계 포인터 단언 폐기 → 래퍼 투과형 `ChildWrapper` & `LayoutMeta` 프로토콜 (`[Structural]`)
- **근본 해법**: `child.(*FlexWidget)` / `child.(*PositionedWidget)` 직접 타입 단언을 전면 제거하고, 단일 자식 래퍼(`If`, `Component`, `View`, `Reactive`, `Cached`, `Opacity`, `Padding`, `Transform`, `Presence`, `Reveal`, `Focus`, `Tap` 등)를 투과해 레이아웃 메타데이터를 조회하는 인터페이스를 도입합니다.
- **Before → After**:
  ```go
  // Before (widget/layout.go:174, 525)
  if fw, ok := child.(*FlexWidget); ok { ... } // If나 Opacity로 감싸면 즉시 증발!

  // After
  type ChildWrapper interface {
      UnwrapChild() Widget // 활성 단일 자식 반환 (If가 false면 nil)
  }
  type FlexMeta interface {
      FlexItem() layout.Item
  }
  type StackMeta interface {
      StackPositioned() bool
  }
  // Flow와 Stack은 resolveMeta[FlexMeta](child)로 ChildWrapper 체인을 끝까지 투과해 메타데이터 추출
  // 또한 FlexWidget.Vacant()는 f.flex > 0 이어도 IsVacant(f.child)이면 true를 반환하도록 수정!
  ```
- **효과**: `Expanded(ggui.If(show, panel))`, `Opacity(Positioned(badge), a)`, `View(w, Expanded)`가 모두 직계 자식과 완벽히 동일하게 동작하며, `If(false)`일 때 빈 슬롯과 유령 `Gap`도 즉시 사라집니다.

#### L-4. `Box` 크기 `0` 의미론 분리, `Border` 박스 모델 정합성, `Gap`/`Space` 단일화, `Vacant` 자동 전파 (`[Breaking]`)
- **반론 및 재분류 (`Column.Stretch()` vs `Box.MaxWidth`)**:
  - 단일 패스 제약 레이아웃에서 부모가 `Tight` 제약(`MinW == MaxW == 800`)을 내렸는데 자식 `Box.MaxWidth(640)`가 `640`을 반환하면 `MinW <= Size.W <= MaxW` 불변식이 깨져 부모 좌표 계산 전체가 오염됩니다. 즉 `Box`가 `c.MinW`를 어기게 고치는 것은 오답입니다.
  - 진짜 해결책은 `Column`에 강제 늘림(`Stretch()`: `MinW = MaxW`) 외에 **`FillCross()`(자식에게 `MinW = 0, MaxW = colW`를 전달해 자식 `Box.MaxWidth`를 존중하면서 채움)**를 제공하거나 `Box` 외부 정렬로 푸는 것입니다.
- **나머지 L-4 항목의 근본 해법**:
  1. **`Box` 크기 `0`과 "미설정" 분리**: 내부 필드를 `widthOpt optional[float64]`로 변경하여 `Width(0)` 및 `BindWidth`가 `0.0`에 도달했을 때 정확히 `0px`로 수렴하도록 수정(`AutoWidth()`로 해제).
  2. **`Box.Border` 레이아웃 인셋 반영 (CSS `border-box` 정합)**: `layout.BoxStyle`에 `BorderWidth float64`를 추가해 자식 측정 및 배치 시 `effectiveInset = Padding + BorderWidth`를 적용합니다. `Pad(0).Border(2, c)`에서도 테두리와 자식이 절대 겹치지 않습니다.
  3. **`Gap` vs `Space` 이중 필드 제거**: `gap float64`와 `space float64` 두 필드를 따로 두어 `Wrap.Space(2).RunGap(16)`이 무시되던 버그를 없애고, 축별 단일 `axisGap` 값으로 통합해 **항상 마지막 호출이 이기도록(last-assignment-wins)** 수정합니다.
  4. **`Vacant` 자동 전파 및 `Stack` Positioned 폴백 수정**: 모든 단일 자식 래퍼가 `ChildWrapper`를 구현하면 `ggui.IsVacant(w)` 함수 하나가 `ChildWrapper` 체인을 자동 순회해 `Vacant`를 판정합니다(개별 래퍼마다 `Vacant()` 보일러플레이트 누락 불가능). 또한 `Stack`에 non-positioned 자식이 선언되어 있으나 현재 모두 `Vacant`일 때는 `Stack` 전체 크기를 `0`으로 수렴시켜 `Positioned` 배지가 부모 전체로 폭발하는 버그(`layout/containers.go:132`)를 제거합니다.

#### L-5. `Keyed` → `RecreateOn` 개명 및 `EachKeyed` 운영 안전성 확보 (`[Breaking]`)
- **근본 해법**:
  1. **명명 반전 해소**: 서브트리를 파괴·재생성하는 `ggui.Keyed(src, build)`를 **`ggui.RecreateOn(src, build)`**로 개명합니다. 이제 `.Key(id)`는 언제나 "상태 보존 식별자"라는 단일 의미만 갖습니다. `Reveal`의 `.Key` 역시 `Remember` 의존성을 제거하고 `Interactive`와 동일한 트리 `HitID`/`AutoID` 기반 상태 보존으로 통일합니다. 비교 불가능(`!Comparable()`) 키를 `.Key(k)`에 넘기면 즉시 패닉합니다.
  2. **`EachKeyed` 구조 개선**:
     - `EachItem.Initial()` 제거 (`[Breaking]`): stale 버그의 온상인 `Initial()`을 삭제하고, 불변 키는 `build func(key K, item EachItem[T]) Widget` 시그니처로 `key K`를 첫 인자로 직접 전달합니다.
     - 가상화 모드(`ItemExtent` / `EstimatedExtent` 활성)에서는 기본 보존 한도를 무제한(`0`)이 아닌 **기본 LRU 캐시 상한(예: `DefaultRetain = 64`, 무제한이 필요할 때만 `.RetainAll()`)**으로 변경해 무한 스크롤 메모리 누수를 원천 차단합니다.
     - 상호 배타적 기능 조합(`ItemExtent` + `Transition`, `Horizontal` + `StickyHeaders`) 호출 시 침묵 무시 대신 **설정 시점 즉시 패닉**시킵니다.
     - 중복 키 발생 시 기본은 명확한 에러 리포트 + 첫 번째 키 우선(또는 `StrictKeys()`/디버그 패닉)으로 외부 데이터 오염 한 번에 프로덕션 앱 전체가 크래시하지 않도록 격리합니다.

#### L-6. 생성 시점 `nil` / typed-nil 검증 전수 통일 및 `Box` 시그니처 분리 (`[Breaking]`)
- **Before → After**:
  ```go
  // Before: Box(a, b)가 컴파일되고 런타임 패닉; 단일 자식 래퍼들이 nil을 받아 Layout 시 raw nil-deref
  func Box(child ...ggui.Widget) *BoxWidget

  // After: 0-인자 EmptyBox와 1-인자 Box(child)로 정적 분리
  func Box(child ggui.Widget) *BoxWidget
  func EmptyBox() *BoxWidget
  ```
- 모든 단일 자식 컨테이너(`Box`, `Align`, `Center`, `Padding`, `Contain`, `Scroll`, `Popup`, `Cached`, `Reveal`, `Presence`, `Opacity`, `Transform`)와 `Property`/`Binding`을 받는 모든 컨트롤 생성자 내부에서 공통 헬퍼 `ggui.RequireWidget(child, "widget.Box")` / `property.Require(binding, "ui.Slider")`를 호출해 생성 즉시 정확한 호출 스택으로 패닉합니다.

---

### 영역 3. 마운트 후 변경(Mutation)과 리페인트·캐시 모델: `M-1 ~ M-3`

#### M-1. `property.Owner`의 Layout vs Paint 무효화 2단계 분리 (`[Structural / Core Fix]`)
- **근본 해법**: `property.Owner`가 자신이 마지막으로 페인트된 윈도우의 리페인트 훅(위젯 `visualBounds` damage 콜백)을 추적하도록 확장하여 **`LayoutChanged()`**와 **`PaintChanged()`**를 분리합니다.
- **Before → After**:
  ```go
  // property/property.go
  type Owner struct {
      layoutVer uint64
      paintVer  uint64
      mounted   bool
      repaint   func() // Canvas.Paint의 openScope에서 현재 위젯의 window bounds 리페인트 핸들 자동 바인딩
  }

  // 크기·배치에 영향을 주는 프로퍼티 변경 (Width, Height, Padding, Gap, Text.Size, Content 등)
  func (o *Owner) LayoutChanged()
  func SetLayout[T any](o *Owner, p *Value[T], v T) bool
  func BindLayout[T any](o *Owner, p *Value[T], r Reader[T], name string) bool

  // 픽셀 표현만 바꾸는 프로퍼티 변경 (Box.Fill, BorderColor, Radius, Shadow, Gradient, Clip, Text.Color, Scroll.FadeEdges 등)
  // → CachedWidget 재측정은 건너뛰되, 해당 위젯의 마지막 페인트 영역(damage rect)을 Window에 등록해 skipFrame을 깨우고 정확히 그 위젯 영역만 부분 리페인트!
  func (o *Owner) PaintChanged()
  func SetPaint[T any](o *Owner, p *Value[T], v T) bool
  func BindPaint[T any](o *Owner, p *Value[T], r Reader[T], name string) bool
  ```
- **효과**:
  1. `Box.Fill`, `Radius`, `Corners`, `Shadow`, `Gradient`, `Clip`, `Text.Color`, `Scroll.FadeEdges` 및 `ui` 세터들의 누락 문제가 **재레이아웃 비용 0**으로 완벽히 해결됩니다.
  2. `App.Post`나 멀리 떨어진 버튼의 `OnClick`에서 다른 패널의 `box.Fill(red)`만 바꿔도 `PaintChanged()`가 `box`의 실제 페인트 영역을 `Window`의 `asked` damage 리스트에 넣으므로 48px `damageReach` 한계와 `skipFrame` 문제가 동시에 사라집니다.

#### M-2. 5갈래 무효화 API를 2개로 통합 및 마운트 후 구조 세터 가드 표준화 (`[Breaking]`)
- **근본 해법**:
  1. 5개로 흩어진 무효화 API(`Invalidate(env)`, `Relayout(env)`, `Component.Invalidate()`, `Window.Repaint()`, `RepaintAll()`)를 `property.Owner` 메서드로 일원화합니다:
     - `props.MarkNeedsLayout()`: 레이아웃 중 호출되든(`c.again = true` 자동 예약), 외부 핸들러에서 호출되든, `LayoutBoundary` 내부이든(`LayoutBoundary`가 크기 변경 여부를 `End`에서 자동 검증해 승격하므로 사용자가 `Invalidate` vs `Relayout`을 구분할 필요가 없음) **단 하나의 메서드**가 모든 페이즈에서 유실 없이 동작합니다.
     - `props.MarkNeedsPaint()`: 레이아웃 없이 해당 위젯의 페인트 영역만 손상 등록합니다(`Window.Repaint()`는 호스트 전체 강제 갱신용으로만 유지, 입력 핸들러 밖에서 증발하던 `RepaintAll()` 폐기).
  2. `property.Owner.CheckPreMount(op string)` 헬퍼를 추가해 마운트 전에만 설정 가능한 모든 구조 세터(`If.Else`, `Each.Horizontal`, `Scroll.Horizontal`, `Popup` 모드 등)가 마운트 후 호출 시 일관되게 패닉하도록 통일합니다.

#### [재분류] M-3. 위젯 인스턴스 재사용 — "참조 금지"가 아니라 "동일 프레임 중복 마운트 금지" (`[Behavioral Breaking]`)
- **재분류**: `docs/layout.md:159-168`의 `widget.Responsive(760, wide, narrow)`처럼 **한 프레임에 둘 중 한 분기만 활성화되는 트리 간 위젯 공유**는 입력 포커스와 커서 상태를 보존하는 핵심 기능입니다. 따라서 생성자 수준에서 두 번 참조를 막으면 안 됩니다.
- **근본 해법**: `Canvas.Paint`(`openScope`) 및 `measureWidget`에서 위젯 포인터별 `lastFrameSeq uint64`를 검사하여, **동일 프레임(`settleSeq` / `paintSeq`) 안에서 동일 위젯 포인터가 두 슬롯에 동시에 Layout 또는 Paint될 때 즉시 패닉**(`"ggui: widget instance %T mounted in multiple active slots in the same frame"`)시킵니다. `Responsive`는 완벽히 동작하면서 실수로 두 슬롯에 재사용한 버그는 첫 프레임에 100% 잡힙니다.

---

### 영역 4. 테마(`ui/theme`)와 환경(`Env`): `T-1 ~ T-4`

#### T-1 & T-2. 불변 스냅샷 `*theme.Theme`와 가변 `Tokens` 빌더 분리, `init()` 부작용 제거 (`[Breaking]`)
- **근본 해법**:
  1. **`Theme`(완전 불변) vs `Tokens`(편집용 값/빌더) 분리**:
     ```go
     // Before: *theme.Theme 필드가 전부 공개 가변이고 Use()/Of()가 공유 포인터를 그대로 노출!
     t := theme.Use()
     t.Primary = red // 전역 싱글톤 오염 + t == other 단락으로 theme.Set(t) 무효화 스킵!

     // After: *Theme은 불변 접근자(또는 값 복사 Tokens 스냅샷)만 노출, 편집은 Edit으로만 수행
     type Tokens struct {
         Bg, Fg, Primary, Secondary, Destructive, Border color.Color
         Radius   float64
         RadiusLg OptionalFloat // 0.0 명시 설정과 미설정(Auto)을 타입으로 완벽 구분! (T-2 해결)
         ...
     }
     type Theme struct { /* unexported resolved fields, menu *Theme deep-cloned & immutable */ }

     func (t *Theme) Tokens() Tokens // 값 복사본 반환 (수정해도 원본 오염 불가)
     func (t *Theme) Edit(fn func(*Tokens, *ExtensionMap)) *Theme // 새 불변 *Theme 생성 및 Resolve

     // 전역 적용 함수 이름 충돌 해소: theme.ApplyGlobal(t) vs (*Theme).WithToken(key, val)
     ```
  2. **`theme.Override`의 반응형 추적 복구**: `Override(fn func(*Tokens), child Widget)`는 매 레이아웃 시 `reactive.Measure`로 `fn` 내부 시그널 읽기를 기록하여, `fn` 안에서 읽은 시그널 버전이 변경되면 파생 테마 캐시를 자동 갱신합니다.
  3. **`ui/theme`의 `func init()` 제거**: 고루틴-로컬 `Base` 월드를 건드리던 `init()`을 삭제합니다. 대신 `theme.Of(env)`가 `env`에 테마 키가 없을 때 프로세스 전역 불변 `defaultResolvedTheme`(`sync.OnceValue`)을 반환하고, 기본 `Env` 폴백 자체가 이 불변 기본값을 참조합니다. `t.Parallel()` 서브테스트 어느 고루틴에서 `Probe`를 만들어도 100% 동일한 기본 테마가 보장됩니다.

#### T-3. `Use` / `Current` / `Lookup` 규약 엄격화 및 `NewEnvKey[T comparable]` 강제 (`[Breaking]`)
- **근본 해법**:
  1. `docs/api-conventions.md` 규약 그대로 동작을 일치시킵니다:
     - `UseRootEnv()` / `theme.UseRoot()`: 루트 환경 반응형 구독 전용임을 명명으로 명확히 표현.
     - `CurrentEnv()`: **절대 구독하지 않음(`Untrack`)**. 레이아웃/페인트 중에는 현재 서브트리의 `Env`, 그 외에는 루트 `Env` 스냅샷 반환.
     - `CurrentHost()` / `CurrentWindow()` / `LookupHost()` / `LookupWindow()`: 모든 컨텍스트 조회 함수에 `(v, ok)`를 반환하는 `LookupX()` 쌍을 완비하고, `CurrentX()`는 없을 때 일관되게 패닉합니다.
  2. **`TextStyle.Italic` 및 `InputDisabled` 하위 오버라이드 허용**: 누적 OR 대신 `WithItalic(bool)` / `WithDisabled(bool)`이 하위 서브트리에서 명시적으로 `false`로 덮어쓸 수 있도록 수정합니다.
  3. **`NewEnvKey` 컴파일 타임 비교성 강제**:
     ```go
     // Before: NewEnvKey[[]string]("tags")가 컴파일되고 매 프레임 env.rev를 증가시켜 CachedWidget을 파괴!
     func NewEnvKey[T any](name string) EnvKey[T]

     // After: T comparable 제약 강제! 슬라이스/함수 등은 반드시 NewEnvKeyFunc(name, eq) 사용 강제
     func NewEnvKey[T comparable](name string) EnvKey[T]
     func NewEnvKeyFunc[T any](name string, eq func(a, b T) bool) EnvKey[T]
     ```

#### T-4. 핵심 시각 프로퍼티에 `Bind*` 확충 및 무재빌드 테마 전환 (`[Non-Breaking + Breaking in AnimatedBox]`)
- **근본 해법**:
  - `M-1`의 `SetPaint`/`BindPaint` 인프라 위에 `Box.BindFill`, `Box.BindBorderColor`, `Box.BindBorderWidth`, `Box.BindRadius`, `Box.BindPadding`, `Text.BindColor`, `Text.BindSize`, `ui.Button.BindVariant`를 표준 추가합니다.
  - `AnimatedBoxWidget`에도 `BorderWidth(w)` / `BindBorderWidth(r)` / `BorderColor(c)` / `BindBorderColor(r)`를 독립 프로퍼티로 분리해 호출 순서 의존성을 제거합니다.

---

### 영역 5. `ui` 컴포넌트 API와 `widget` 경계: `U-1 ~ U-7`

#### U-1. `*Item` 계열 값/포인터 혼재 해소 (`[Breaking]`)
- **근본 해법**: 모든 구성 항목을 **포인터 체이닝 빌더(`*XItem`, `Disabled`/`BindDisabled`/`Key`/`Name` 공통 지원)**로 통일합니다. 값 복사로 인해 `item.Disabled(true)` 호출이 증발하는 함정을 원천 제거합니다.

#### U-2. `ui.InputGroup` 정적 타입 강제 및 무변조 컨텍스트 스타일링, `ui` vs `widget` 경계 정립 (`[Breaking]`)
- **Before → After**:
  ```go
  // Before: InputGroup(ui.TextField(s))가 컴파일되어 이중 테두리로 깨지고, 넘긴 ButtonPrimary를 몰래 변조함!
  func InputGroup(input ggui.Widget) *InputGroupWidget
  func PopoverWith(trigger, content ggui.Widget) *PopoverWidget // trigger를 또 Button으로 감싸 중첩 버튼 생성!

  // After:
  // 1) InputGroup은 베어 에디터 인터페이스(BareEditor: *widget.TextInputWidget 등)만 수용! ui.TextField 전달 시 컴파일 에러!
  type BareEditor interface {
      ggui.Widget
      ggui.Named
      bareEditor()
  }
  func InputGroup(editor BareEditor) *InputGroupWidget

  // 2) Addon 버튼은 인플레이스 변조 대신 addonEnv에 buttonDefaultStyleKey(Ghost + ExtraSmall)를 주입!
  //    사용자가 명시적으로 .Variant(ButtonPrimary)를 지정하지 않은 기본 버튼만 Env 기본값을 따르고 원본 위젯 필드는 절대 변조하지 않음.

  // 3) PopoverTrigger(customTrigger, content)와 PopoverButton(label, content) 분리 (중첩 버튼 원천 방지)
  // 4) ui.FormLabel(폼 연결 인터랙티브 라벨) vs ui.LabelText(theme.Label 타이포그래피 텍스트) 명명 분리
  // 5) ui.Card에 Width / Height / MaxWidth / Size 직접 제공
  ```

#### U-3. 컨트롤 시그니처 전수 정규화 (`Icon`, `Invalid`, `nil` 검증, bool 세터, `Optional` 클리어) (`[Breaking]`)
- **표준 규약 확립**:
  1. **아이콘 타입 단일화**: 모든 `.Icon(...)` / `.TrailingIcon(...)`은 `ui.IconSpec` 인터페이스(`icons.Role`과 `*icons.Widget` 모두 구현)를 수용하도록 통일합니다.
  2. **폼 검증 인터페이스 통일**: `TextField`, `Combobox`, `NumberInput`, `DatePicker`, `Select`, `Textarea` 전 컨트롤이 `Validatable`(`.Invalid(bool)`, `.BindInvalid(Readable[bool])`)을 구현합니다.
  3. **생성자 `nil` 바인딩 즉시 패닉**: `property.Require`를 모든 바인딩 컨트롤 생성자 첫 줄에 강제합니다.
  4. **세터 인자 규칙 일원화**: 토글 가능한 모든 불리언 속성은 `bool` 인자를 받도록 통일(`.Clip(bool)`, `.Compact(bool)`, `.Dismissible(bool)`). 크기/변형 프리셋은 열거형 값 세터(`.Size(SizeSmall)`, `.Variant(VariantGhost)`)로 통일합니다.
  5. **`Combobox` 클리어 시 제로값 충돌 해소**: 클리어 가능한 선택 컨트롤은 `ComboboxOptional[T](selected Binding[Option[T]])`로 유효한 `0`/enum 제로값과 "미선택"을 타입 수준에서 분리합니다.
  6. **`Field.Error` / `Field.Errors` last-assignment-wins 준수**: 둘은 같은 내부 슬롯을 덮어쓰도록 수정합니다.

#### U-4. 구조체 임베딩 제거를 통한 플루언트 체이닝 타입 보존 (`[Breaking]`)
- **근본 해법**:
  - `ToggleWidget`에서 익명 `*ButtonWidget` 임베딩을 비공개 필드 `btn *ButtonWidget`으로 전환하고, 필요한 플루언트 메서드(`Shortcut`, `Pad`, `Radius` 포함)가 정확히 `*ToggleWidget`을 반환하도록 작성합니다.
  - 커스텀/내장 위젯에서 `ggui.Interactive` 역시 익명 임베딩 대신 **`ctrl ggui.ControlBox` 비공개 필드**로 전환합니다. 이제 `void` 메서드인 `SetInert`/`BindName`이 공개 위젯 타입으로 잘못 승격되어 플루언트 체이닝을 끊는 문제가 완전히 사라집니다.

#### U-5. 모드별 반환 타입 분리로 무효 설정의 컴파일 타임 차단 (`[Breaking]`)
- **Before → After**:
  ```go
  // Before: Drawer가 *SheetWidget을 반환해 Drawer(...).Left()가 컴파일되고 드로어를 망가뜨림
  func Drawer(open Binding[bool], content Widget) *SheetWidget
  func DateRangePicker(start, end Binding[time.Time]) *DatePickerWidget // .WithTime() 호출 시 무시됨!

  // After: 유효한 메서드만 가진 전용 타입 반환
  func Drawer(open Binding[bool], content Widget) *DrawerWidget        // Top/Bottom만 보유, Left/Right 컴파일 에러!
  func DateRangePicker(start, end Binding[time.Time]) *DateRangeWidget // 미지원 세터 노출 없음!
  // chart 역시 chart.Cartesian(...) -> *CartesianChart vs chart.Pie(...) -> *PieChart 분리!
  // Menubar는 전달받은 *MenuWidget을 변조하지 않고 MenuSpec 설정 스냅샷을 읽어 렌더링.
  ```

#### U-6. 호스트 내장 오버레이 포털(`OverlayRoot`)로 `Toaster`·`Dialog`·`Sheet` 수동 마운트 제거 (`[Breaking]`)
- **근본 해법**:
  - 모든 `Window`와 `Probe`의 루트 프레임 파이프라인에 **호스트 기본 오버레이 레이어(`HostOverlay`)**를 내장합니다.
  - `ui.Toast(host).Push(msg)`는 사용자가 루트 `Column` 끝에 0px 형제로 `toasts`를 끼워 넣지 않아도 즉시 렌더링되며, 만료 타이머도 `Paint`가 아닌 호스트의 `world.clockTimer`(`Probe.Advance`와 완벽 연동)로 구동됩니다.
  - `Tooltip`/`HoverCard`는 `Interactive.AutoKey()`와 동일하게 생성 시 `reactive.AutoID()`를 부여받아 스크롤로 `Rect`가 이동해도 호버 상태가 끊기지 않습니다.

#### U-7. `ui/table`, `ui/chart`, `ui/chat` 단위·바인딩·스키마 정규화 (`[Breaking]`)
- **근본 해법**:
  - **`ui/chart`**: `Series.ColorIndex`를 `0-based` Optional로 통일; 모든 각도 단위를 표준 `ggui.Angle`(`ggui.Deg(90)`, `ggui.Rad(...)` 명시적 값 타입)로 통합해 도/라디안 및 방향 혼선을 제거; `BindSeries(Readable[[]Series])`를 추가해 리빌드 및 입장 애니메이션 재실행 없이 데이터만 갱신.
  - **`ui/table`**: 3개로 파편화된 선택 API를 단일 모델 `TableSelection[K]`(`ui.SingleSelection(binding)`, `ui.MultiSelection(setBinding)`)로 통합; 고정 37px 기본 행 높이를 `MinRowHeight(37)`(컨텐츠가 더 크면 자동 확장, 고정 높이는 가상화 명시 시에만 `FixedRowHeight(px)`)로 변경; `BindColumns(Readable[[]TableColumn[T]])`와 `.ColumnDividers(bool)`를 정식 지원해 `examples/sqlite`의 이중 `FromFuncs` 해킹을 제거.
  - **`ui/chat`**: `Questionnaire.Items(...)` 플루언트 체이닝 통일 및 `Trace` 생성 시 `nil` 즉시 검증.

---

### 영역 6. 멀티 윈도우, 라우터, `i18n`, 플랫폼 API: `P-1 ~ P-5`

#### P-1. `App`에서 `*Window` 임베딩 완전 제거 (`[Breaking — 최고 우선순위 아키텍처 부채 해소]`)
- **근본 해법**: "앱은 윈도우가 아니다(App IS-NOT-A Window)". `App`에서 `*Window` 임베딩을 제거하고 앱 수명 서비스와 개별 창 수명 서비스를 명확히 분리합니다.
- **Before → After**:
  ```go
  // Before
  type App struct {
      *Window // 메인 창 닫히면 app.Post, Async, Dialogs, Clipboard 전부 사망!
      ...
  }
  app := ggui.New(cfg, build)

  // After
  type App struct { /* no *Window embedding! */ }

  app := ggui.NewApp(ggui.AppConfig{
      ID:   "com.example.editor", // 창 배치 저장 디렉토리의 불변 식별자 (Title 변경에 무관! P-2 해결)
      Menu: menuSpec,
  })
  mainWin := app.NewWindow(winCfg, build) // 모든 Window는 동등한 1급 시민!

  // 생명주기 스코프 일치
  app.Post(fn)            // App 큐에 적재 — 어떤 창이 닫혀도 앱이 종료되기 전까지 절대 드롭되지 않음!
  mainWin.Post(fn)        // 해당 창이 열려 있는 동안만 실행되는 창 스코프 디스패치
  app.SetClipboard(...)   // 앱 전역 기본값 (창별 오버라이드 가능)
  app.SetDialogs(...)     // 앱 전역 기본값 (모달 부모 창은 포커스 창 자동 지정)
  ```
- `GlobalShortcut`, `SingleInstance`, `OnOpenURL`, 앱 메뉴 액션은 `ws[0]` 하드코딩 대신 **`app.FocusedWindow()`(포커스 창이 없으면 마지막 활성 창, 모든 창이 닫혀 있으면 `*Window == nil`인 앱 레벨 컨텍스트)**로 일관되게 디스패치하여 창이 모두 닫힌 macOS 메뉴바 상태에서도 액션이 드롭되지 않습니다.

#### P-2. `Run()` 전/후 선언적 상태 큐잉, 구독 해제 `Cleanup` 반환, 동적 메뉴 및 오버레이 합성 (`[Breaking]`)
- **근본 해법**:
  1. **`Run()` 전/후 순서 무관화**: `GlobalShortcut`, `Window.Minimize/Focus/SetFullscreen`, `HideToTray`를 `Run()` 전에 호출하면 실패하거나 무시하는 대신 목표 상태로 기록해 네이티브 루프 시작 시 즉시 적용합니다. `Window.Setup`은 창 오픈 후 호출 시 즉시 패닉해 실수를 알립니다.
  2. **모든 이벤트 등록 메서드가 `Cleanup` 반환 + 활성 Owner 자동 연동**:
     ```go
     func (a *App) OnQuitRequest(fn func() bool) Cleanup
     func (w *Window) OnKey(fn func(KeyEvent) bool) Cleanup
     ```
  3. **창 배치 복원 순서 수정**: `restorePlacement`를 초기 `build` 및 첫 `Layout` **이전**에 실행하여 첫 프레임부터 복원된 정확한 창 크기로 빌드합니다.
  4. **동적 메뉴 바인딩 & 크로스플랫폼 `EditMenu` 포커스 라우팅**: `app.BindMenu(Readable[[]Menu])`를 지원하고, `ui.AppMenubar`가 Windows/Linux에서도 현재 포커스된 `EditTarget`(`Cut`/`Copy`/`Paste`/`SelectAll`/`Undo`/`Redo`)으로 표준 편집 명령을 동일하게 디스패치하며 빈 서브메뉴는 disabled 서브메뉴로 렌더링합니다.
  5. **`Inspector`와 사용자 `SetOverlay` 레이어 분리**: 단일 슬롯 덮어쓰기 대신 `[UserOverlays..., InspectorOverlay]` 스택으로 합성합니다.

#### P-3. OS Reduced Motion 자동 연결 및 전 애니메이션 엔진 준수 (`[Behavioral Fix]`)
- **근본 해법**:
  - `App`과 `Probe`의 루트 `Env` 초기화 시 `SystemReducedMotion()` 시그널을 `ReducedMotionKey`에 기본 바인딩합니다(사용자가 서브트리 `Provide(ReducedMotionKey, false)`로 오버라이드 가능).
  - `TweenValue`, `SpringValue`, `Motion.MoveTo`/`Toggle`, `TimelineValue` 모두가 서브트리 `CurrentEnv().ReducedMotion()`이 `true`일 때 보간 루프를 건너뛰고 즉시 목표값으로 스냅합니다.
  - `Tween.Target()` / `Spring.Target()` / `Timeline.Running()`을 반응형 `Readable`로 노출하고, `Timeline`의 `Repeat < 0`에서 `dt` 점프 시 루프 반복 대신 `elapsed % cycleDuration` 모듈러 연산(`O(1)`)으로 처리하고 `OnCycle`을 프레임당 최대 1회만 호출하여 무한 동기 루프를 원천 제거합니다.

#### P-4. `router`의 `Env` 통합, 반응형 `Context`, 불변 `RouteRef` 및 URL 안전성 (`[Breaking]`)
- **Before → After**:
  ```go
  // 1) Router.View()가 자동으로 Env에 Router를 Provide → 하위 어디서든 조회 가능!
  func CurrentRouter() *Router
  func LookupRouter() (*Router, bool)

  // 2) PageFunc의 Context에서 스냅샷 함정 제거: 직접 string을 반환하던 c.Query("q")를 Readable 반환으로 일원화!
  //    (일회성 읽기는 ggui.Peek(c.Query("q")) 사용 — R-1 규칙과 100% 일관!)
  func (c *Context) Query(name string) ggui.Readable[string]
  func (c *Context) Location() ggui.Readable[Location]

  // 3) Active 매칭 명확화 및 잘못된 URL 무패닉 처리
  func (r *Router) ActiveExact(path string) ggui.Readable[bool]  // "/"에 대해서도 정확히 "/"일 때만 true
  func (r *Router) ActivePrefix(prefix string) ggui.Readable[bool]

  // 4) Redirect의 :param 치환 및 쿼리/프래그먼트 보존 기본 지원 ("/old/:id" -> "/new/:id")
  // 5) 불변 RouteRef 분리: Page(...) 정의 노드는 순수 값 디스크립터로 두고 재사용 가능하게 변경,
  //    Target.Navigate(params, opts...)에 WithReplace(), WithQuery(url.Values) 지원.
  // 6) 경로 없는 다중 Layout("", ...)도 트리 노드 포인터별로 독립된 NotFound 스코프를 보유.
  // 7) router.Browser() / router.Hash()를 전 플랫폼에 노출(네이티브에서는 MemoryHistory로 안전 폴백)해 WASM 빌드 태그 보일러플레이트 제거.
  ```

#### P-5. `i18n`의 반응형 인자 수용, 값 동등성 보장 및 가상 시계(`Clock`) 통합 (`[Breaking]`)
- **근본 해법**:
  1. `i18n.N`, `Bytes`, `Number`, `Date`, `Since`가 리터럴뿐 아니라 반응형 리더(`NOf(count Readable[int], ...)`, `BytesOf`, `NumberOf`, `DateOf`, `SinceOf`)를 지원합니다.
  2. `i18n.Message`의 `args *[]any` 포인터 비교 결함을 해결하기 위해 `property.RegisterEqual[i18n.Message]` 및 `Message.Equal(Message) bool`을 구현합니다.
  3. `i18n.Since` / `SinceOf`가 `time.Now()` 대신 `ggui.ClockTime()`(프레임/테스트 가상 시계)과 `world.clockTimer`(분/초 경계마다 자동 웨이크업)를 사용해 `Probe.Advance(1 * time.Minute)`만 호출해도 `"1 minute ago"`로 정확히 자동 갱신됩니다.

---

### 영역 7. 커스텀 위젯 프로토콜, 포커스, 테스트 및 정적 검증: `C-1 ~ C-3`

#### C-1. 커스텀 위젯 베이스 `ControlBox` 도입 및 `dst.Paint` 우회 런타임 차단 (`[Breaking]`)
- **근본 해법**:
  1. **15개 암묵적 인터페이스를 합성 빌딩 블록으로 압축**:
     - `ggui.ControlBox`: `Interactive`의 수동 훅(`AutoKey`, `Sync`, `Hit`, `Adopt`, `Semantics`, `TabStop`, `KeyConsumer`)을 프레임워크가 `Canvas.PaintControl(ctrl, rect, handler)` 한 번으로 일괄 실행하도록 캡슐화합니다.
     - `ggui.PointerCapturer`: `DragCapturer`와 `TouchDragCapturer`로 나뉘어 있던 마우스/터치 드래그를 단일 포인터 캡처 인터페이스로 통합합니다.
  2. **`child.Paint(dst, r)` 직접 호출 시 즉시 감지**:
     - `Canvas`가 현재 열려 있는 `paintScope` 깊이와 호출 대상을 검증하여 `dst.Paint(child, r)`를 거치지 않고 자식 위젯이 히트 영역이나 서브 드로우를 등록하면 즉시 패닉하며, `gguilint`의 `directpaint` 규칙으로 컴파일 전에 차단합니다.

#### C-2. 히트/포커스 엔진의 모달 차폐(Occlusion) 반영 및 동일 프레임 포커스 수렴 (`[Behavioral Fix]`)
- **근본 해법**:
  1. **`pointerDown`의 클릭-포커스 모달 관통 차단**:
     - `input.go:720`의 `in.setFocus(in.findKey(ev.pos))`를 수정합니다. `ev.pos`에서 최상단 히트 영역(`topPointer := in.findTopPointer(ev.pos)`)이 존재할 때, 그보다 **아래 레이어(paint order가 더 낮은 인덱스)**에 있는 `key` 영역이나 현재 활성 `FocusScope`(`in.activeScope()`) 바깥의 `key` 영역은 `findKey` 후보에서 **완전히 제외**합니다.
     - 이제 모달 scrim이나 비포커스 오버레이 카드를 클릭해도 그 뒤의 `TextField`로 포커스가 절대 관통하지 않습니다.
  2. **동일 프레임 포커스 트랩 정착**:
     - 페인트 종료 직후(`endPaintRegions`) 그 프레임의 히트/스코프 트리가 확정되는 즉시 `in.updateTrap()` 및 사라진 포커스 대상 정리를 실행하여, `FocusTrap` 진입이나 라우트 이탈 시 2프레임 지연 없이 **당해 프레임 완료 시점에 포커스가 즉시 이동·복원**되게 합니다.

#### C-3. `Probe` 정밀화 및 `gglint` 전용 분석기 구축 (상세 전략은 아래 3장 참조)
- *(참고 — `go 1.27.0` 관련 재분류)*: 2026년 현재 시점 기준 `go 1.27.0` 툴체인 자체는 유효하나, `StateValue.Lens[U]` / `Field[U]` 제네릭 메서드는 인터페이스(`Binding[T]`)에 담을 수 없고 정적 분석기 호환성을 저해하므로 `R-5`에서 제안한 패키지 함수 `ggui.Lens(s, ...)` / `ggui.Field(s, ...)`로 전환하고, `runtime.g` 오프셋을 스캔하는 `goid` 의존성은 루프 진입 스레드 검증 위주로 축소하여 런타임 내부 구조 변경 취약성을 제거합니다.

---

## 3. 정적 검증 / 테스트 / 퍼징 전략

### 3.1 `go/analysis` 기반 `ggui` 전용 정적 분석기 (`internal/lint/gguilint` → `gglint` 통합)
런타임에야 발견되던 실수들을 컴파일/린트 타임에 즉시 차단하는 7개 AST/SSA 패스를 추가합니다:
1. **`snapshotread`**: `Component`, `View`, `If`, `RecreateOn`, `Each*`, `NewWindow`의 빌더 함수 리터럴 본문(중첩 `Reactive`/`Derived`/`Effect`/이벤트 핸들러 제외)에서 `Readable.Get()` 직접 호출을 에러로 보고(`ggui.Peek` 자동 수정 제안).
2. **`directpaint`**: `Paint(dst *ggui.Canvas, r ggui.Rect)` 메서드 안에서 `w.Paint(dst, ...)` 직접 호출 시 에러 보고(`dst.Paint(w, ...)` 강제).
3. **`pointerlens`**: 타입 인자 `T`가 포인터(`*S`)인 `*StateValue[*S]`에 대해 `ggui.Field`를 호출해 인플레이스 포인터 동일성 버그를 유발하는 코드 차단.
4. **`threadescape`**: `ggui.Async`의 `work` 클로저, `ggui.Resource`의 `load` 클로저, 또는 `go func()` 내부에서 `*StateValue` / `*DerivedValue` / `Widget` 세터를 호출하는 오프스레드 접근 정적 탐지.
5. **`unmountedoverlay`**: 지역 변수로 생성된 `NewToaster()`가 반환 위젯 트리에 전달되지 않고 `Push`만 호출되는 패턴 탐지.
6. **`discardfluent`**: 부수효과 없는 빌더 값(`i18n.Message.Context`, `Theme.WithToken`, `Theme.Edit`)의 반환값 미사용 탐지.
7. **`nilwidget`**: 컨테이너 및 컨트롤 생성자에 리터럴 `nil` 또는 typed-nil 변수를 전달하는 호출 탐지.

### 3.2 `Probe` 테스트 하네스 구조 개선
1. **시맨틱·텍스트·컨트롤 쿼리 분리**:
   - `p.FindControl(role, label)` (활성 인터랙티브 히트 영역)
   - `p.FindSemantics(role, label)` (**disabled 컨트롤 포함** 시맨틱 노드 검색, `Found.Disabled` 필드 제공)
   - `p.FindText(text)` / `p.HasText(substr)` (`widget.Text` 등 role 없는 일반 렌더링 텍스트 검색 — `examples/router/main_test.go:34` 같은 허위 통과 테스트 원천 방지)
2. **실제 `Window` 부분 리페인트·`skipFrame` 파이프라인 통합**:
   - `Probe`가 매 프레임 무조건 전체 트리를 그리지 않고 `Window.draw`와 동일한 `skipFrame` + `drawPartial`(damage rect 교차 검증) 로직을 실행하도록 통합합니다.
   - `p.LastFramePaint()`가 `FrameSkipped` / `FramePartial` / `FrameWhole`을 반환하고, `PaintChanged()`를 누락한 위젯 세터는 `Probe` 픽셀 버퍼 및 페인트 카운트 테스트에서 **즉시 실패**합니다.

### 3.3 의미 있는 불변식 테스트 및 `testing.F` 퍼징 타겟 (6종)
커버리지 수치용 단위 테스트가 아니라 상태 전이·기하 불변식·메모리 수명을 깨뜨리는 엣지케이스 발굴에 집중합니다:

1. **`FuzzLayoutInvariants(f *testing.F)`** (`layout/`, `widget/`):
   - 바이트 스트림으로 임의의 위젯 트리(`Row`, `Column`, `Flex`, `Shrinkable`, `Wrap`, `Grid`, `Stack`, `Positioned`, `Align`, `Box`, `If(Vacant)`)와 극단적 `Constraints`(`0`, 서브픽셀 float, `Min == Max`, `+Inf`)를 생성.
   - **검증 불변식**: (a) 모든 노드 반환 크기가 `c.Min <= Size <= c.Max` 및 유한 실수(`!IsNaN && !IsInf`), (b) 임의 위치에 `If(Const(false), ...)`(래퍼 중첩 포함)를 삽입해도 모든 형제의 `Rect`와 부모 `Size`가 1비트까지 동일(유령 `Gap` 0), (c) `Box.Border(w)`에서 자식 `Rect`가 항상 보더 안쪽에 위치.
2. **`FuzzEachKeyedVirtualization(f *testing.F)`** (`widget/each.go`, `widget/scroll.go`):
   - 무작위 슬라이스 변이(삽입, 삭제, 역순, 대량 삭제 후 복귀), 가변 행 높이, 급격한 스크롤 점프 시퀀스 실행.
   - **검증 불변식**: 마운트된 엔트리 수 `<= visibleRows + overscan + retainLimit`, 제거된 모든 키의 `OnCleanup` 정확히 1회 실행, 마지막에 빈 슬라이스 세팅 시 살아있는 child computation 0개.
3. **`FuzzReactiveDAGAndLifecycle(f *testing.F)`** (`internal/reactive/`):
   - 다이아몬드 의존성 그래프, 동적 분기 `Derived`, 중첩 `Scope` 마운트/해제, 의도적 순환 참조 주입.
   - **검증 불변식**: 글리치 프리(하위 `Derived`/`Effect`가 오래된 분기 값을 관측하는 횟수 0), 순환 시 패닉/데드락 없이 `ErrCycle` 반환, 모든 루트 `Dispose` 후 모든 `StateValue.subs` 길이 0(구독 누수 0).
4. **`FuzzHitOcclusionAndFocusTrap(f *testing.F)`** (`input.go`, `focus.go`):
   - 중첩 모달(`FocusTrap`) push/pop, 불투명 오버레이, `Clip`/`Transform` 회전/스케일 상태에서 무작위 좌표 `PointerDown`/`PointerUp`/`KeyTab` 주입.
   - **검증 불변식**: 최상단 활성 `FocusTrap`이 존재할 때 그 외부의 `KeyHandler`가 포커스를 얻는 횟수 **절대 0**, 모달 전부 종료 후 최초 포커스 복원 일치.
5. **`FuzzRouterNavigation(f *testing.F)`** (`router/`):
   - 기형 퍼센트 인코딩(`%ZZ`, `%2F`), 유니코드, 다중 슬래시, 쿼리/프래그먼트, `:param` 리다이렉트 체인 입력.
   - **검증 불변식**: 패닉 0건, 무한 루프 없이 `maxChain` 이내에 `ErrRedirectLoop` 또는 유효 라우트/`NotFound`로 결정적 수렴.
6. **`FuzzThemeCSSAndEquality(f *testing.F)`** (`ui/theme/`):
   - 임의 CSS 토큰 문자열(`FromCSS`) 및 `Theme.Edit` 변이 시퀀스.
   - **검증 불변식**: 패닉 0건, `a.Equal(a) == true`, `a.Edit(noop).Equal(a) == true`, `RadiusLg = 0` 설정 시 `0` 보존 확인.

---

## 4. 권장 실행 로드맵 (Phase별 우선순위와 의존관계)

하위 레이어의 계약 변경이 상위 레이어의 버그 수십 개를 자동 소멸시키므로, 반드시 **코어 불변식 → 레이아웃/페인트 프로토콜 → 플랫폼/테마 → UI 컴포넌트 → 린터/퍼징** 순서로 진행해야 재작업이 없습니다.

### Phase 1. 반응성·소유권 코어 및 `property` 2채널 무효화 (기반 공사)
- **대상**: `R-1, R-2, R-3, R-4, R-5, R-6`, `M-1, M-2, M-3`
- **핵심 작업**:
  1. `Readable[T]`에 `AnyReader` 통합 + `ReaderFunc[T]` 추가 (`R-4`).
  2. `Base` 런타임 폐기, `View`/`Reactive` Lazy 마운트 일원화, Ref-counted Lazy `Derived`, 빌더 내 `.Get()` 즉시 패닉 + 상시 UI 스레드 ID 검증 (`R-1, R-3, R-5`).
  3. 구독 API `Effect` / `Watch`(자동 `Untrack`) 2원화 및 `Remember`/`DevPersist`/`PersistPlacement` 분리 (`R-2, R-6`).
  4. `property.Owner`를 `LayoutChanged()` / `PaintChanged()`로 분리하고 동일 프레임 중복 마운트 감지 추가 (`M-1, M-2, M-3`).
- **의존성 근거**: `M-1`과 `R-3, R-4`가 먼저 확립되어야 이후 모든 `widget`/`ui`/`theme`/`i18n` 작업이 새 프로퍼티·리더 계약 위에 한 번에 작성됩니다.

### Phase 2. 레이아웃 합성 프로토콜, 히트/포커스 차폐 및 `Probe` 정밀화
- **대상**: `L-1, L-2, L-3, L-4, L-5, L-6`, `C-1, C-2`, `C-3(Probe)`
- **핵심 작업**:
  1. `ChildWrapper` 투과형 `FlexMeta`/`StackMeta`/`IsVacant` 도입 (`L-3, L-4`).
  2. `Flow` 비-Flex 주축 제약 정상화, `Popup` 뷰포트 상한 전달 및 Unbounded `Scroll` 가드 (`L-1, L-2`).
  3. `Box(child)` / `EmptyBox()` 분리, `Box` 크기 `0` Optional 처리 및 `Border` 인셋 반영, 전 위젯 생성자 `nil` 검증 (`L-4, L-6`).
  4. `ggui.RecreateOn` 개명 및 `EachKeyed`(`Initial` 제거, 기본 LRU `Retain`, 배타 옵션 패닉) 정비 (`L-5`).
  5. `pointerDown` 모달 포커스 차폐, 동일 프레임 트랩 수렴, `ControlBox` 베이스 및 `Probe`의 부분 리페인트/텍스트 쿼리 통합 (`C-1, C-2, C-3`).

### Phase 3. 멀티 윈도우 `App` 분리, 불변 `Theme`/`Env`, `router` & `i18n`
- **대상**: `P-1, P-2, P-3, P-4, P-5`, `T-1, T-2, T-3, T-4`
- **핵심 작업**:
  1. `App`에서 `*Window` 임베딩 제거, `AppConfig.ID`, `Cleanup` 반환 콜백, `restorePlacement` 순서 교정, Reduced Motion 자동 바인딩 (`P-1, P-2, P-3`).
  2. 불변 `*theme.Theme` + `Edit(*Tokens)` 분리, `theme.init()` 제거, 반응형 `theme.Override`, `NewEnvKey[T comparable]` 제약, `Box`/`Text`/`Button`의 `Bind*` 확충 (`T-1 ~ T-4`).
  3. `router`의 `Env` 통합/반응형 `Context`/불변 `RouteRef` 및 `i18n`의 반응형 리더/`ClockTime` 연동 (`P-4, P-5`).

### Phase 4. `ui` 컴포넌트 API 정규화, 호스트 오버레이 포털 및 `gglint` + 퍼징 안착
- **대상**: `U-1 ~ U-7`, `C-3(gglint & Fuzz)`
- **핵심 작업**:
  1. 호스트 내장 `OverlayRoot`(`Toaster`/`Dialog`/`Sheet` 수동 0px 트리 마운트 해소) (`U-6`).
  2. `InputGroup(BareEditor)`, 임베딩 제거(`Toggle`, `ControlBox`), 모드별 전용 반환 타입(`DrawerWidget`, `DateRangeWidget`, `CartesianChart`/`PieChart`), `*Item` 포인터 빌더 통일, `IconSpec`/`Validatable`/`TableSelection`/`ggui.Angle` 정규화 (`U-1 ~ U-5, U-7`).
  3. `gguilint` 7대 정적 분석 패스 활성화(`gglint.toml` 등록) 및 6대 `testing.F` 퍼징 타겟 CI 상시 구동 (`C-3`).
