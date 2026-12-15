# D1 설계 제안서 (Carbon): Zero-`goid` 권한 토큰과 무소유 Pull 조합기를 통한 컴파일 타임 반응성

> **설계 원칙 (`AGENTS.md` 준수)**
> - **근본 원인 해결 & 기술 부채 청산**: 암묵적 고루틴 로컬 저장소(`internal/reactive/goid`의 `runtime.g` 오프셋 스캐닝 및 `scopes sync.Map` 영구 누적)를 **완전히 제거**한다.
> - **과감한 브레이킹 체인지 수용**: `*StateValue[T]` 포인터 노출, `Effect`/`Watch`/`Observe`/`Follow` 4분할 구독, `App`의 `*Window` 임베딩(`P-1`), `CurrentHost()` 패닉(`T-3`)을 구조적으로 재설계한다.
> - **진정한 Idiomatic Go (Go 1.27+)**: 마법 같은 암묵적 전역 상태나 무거운 모나드 래퍼 대신, **Go 1.27 제네릭 메서드** + **1~2워드 값 핸들** + **무소유(Ownerless) Pull 조합기**로 일상 UI 코드의 90%에서 토큰 전달 자체를 없앤다.

---

## 1. 핵심 아이디어 & 타입 설계

### 1.1 왜 기존에는 "컴파일 안전성 vs 간결함"이 충돌했는가?

기존 딜레마는 **"모든 반응형 연산이 동일한 방식으로 문맥을 필요로 한다"**는 잘못된 전제에서 비롯되었다. 실제 GUI 코드를 분해하면 시그널 접근은 다음 두 계층으로 나뉜다.

1. **선언적 데이터 흐름 (일상 UI 코드의 ~85%)**: 위젯 속성 바인딩(`TextOf`, `Textf`, `TextField`, `BindDisabled`), 단일/다중 값 투영(`Map`, `Combine`, `Not`, `Or`, `Sprintf`), 분기·리스트(`If`, `View`, `EachKeyed`).
   - 여기서는 시그널을 직접 읽지 않고 **`Val[T]` 값 자체를 전달·합성**한다.
   - 특히 순수 투영(`Map`, `Combine`, `Sprintf`, `Not`, `Or`)을 업스트림 `subs` 맵에 역참조를 남기지 않는 **무소유 Pull `Formula[T]`**로 설계하면, **`Owner`(`*Scope`) 없이 어디서 생성해도 영구 누수가 원천 불가능(`R-3` 해소)**하며 추적 토큰도 전혀 등장하지 않는다.
2. **명령형 경계 (나머지 ~15%: 동적 파생 계산, 생명주기 부수효과, 이벤트 변이, 백그라운드 비동기)**:
   - 실수(`R-1`~`R-5`, `P-1`)는 **전부 이 경계에서 발생**한다.
   - 이 경계를 단 **3개의 직교 권한 타입(`*Scope`, `Rx`, `UI`)**과 **1개의 스레드 안전 디스패처(`Poster`)**로 분리하고, **Go 1.27 제네릭 메서드**를 `*Scope`와 `State[T]`, `*Store[M]`에 배치하면 `ggui.Watch(...)` → `cx.Watch(...)`처럼 패키지 접두사가 사라져 **기존 암묵적 API보다 오히려 글자 수가 줄어들면서 100% 컴파일 타임 검증**이 달성된다.

| 문맥 / 권한 타입 | 획득 경로 | 허용 연산 (컴파일 가능) | 금지 연산 (**컴파일 에러**) |
| :--- | :--- | :--- | :--- |
| **`*ggui.Scope`** (`cx`)<br>생명주기 소유자 | `Run`, `App.Setup`, `OpenWindow`, `Component`, `If`, `Keyed`, `EachKeyed` | `cx.Derived`, `cx.Watch`, `cx.Effect`, `cx.Async`, `cx.Resource`, `cx.OnCleanup`, 의도적 스냅샷 `val.Peek(cx)`, `cx.Poster()` | `val.Get(...)` 직접 호출 불가 (**빌더 스냅샷 읽기 `R-1` 차단**), `state.Set(...)` 불가 |
| **`ggui.Rx`** (`rx`)<br>의존성 추적 읽기 토큰 | `cx.Derived`, `cx.Effect`, `Reactive`, 커스텀 위젯 `Env.Rx()` | `val.Get(rx)` (자동 의존성 구독 / 레이아웃 버전 기록) | `state.Set(...)`, `cx.Effect(...)` 불가 (**`Derived`/`Effect` 내 상태 변이 차단**) |
| **`ggui.UI`** (`u`)<br>UI 스레드 변이 토큰 | 위젯 이벤트(`Action`), `cx.Watch`, `cx.Async` 완료 콜백, `Poster.Post` | `state.Set(u, v)`, `state.Update(u, fn)`, `val.Peek(u)`, `u.App()`, `u.Host()`, `u.Window()` | `val.Get(...)` 불가 (**`Watch` 내부 부수 추적 `R-2` 원천 차단**) |
| **`ggui.Poster`** (`p`)<br>고루틴 간 전송 핸들 | `app.Poster()`, `cx.Poster()`, `u.Poster()` | 백그라운드 고루틴에서 `p.Post(func(u ggui.UI) { ... })` 호출 | 시그널 직접 읽기(`Get`/`Peek`) 및 쓰기(`Set`/`Update`) 전부 불가 (**오프스레드 레이스 `R-5` 차단**) |

> **Zero-`goid` 달성**: 모든 추적(`Rx`), 소유(`*Scope`), 변이(`UI`), 레이아웃(`Env.Rx()`) 문맥이 레지스터에 실리는 1~2워드 값 인자로 전달되므로 `internal/reactive/goid`의 어셈블리/`runtime.g` 스캐닝과 `scopes sync.Map` 고루틴 누수가 **코드베이스에서 100% 삭제**된다.

---

### 1.2 핵심 타입·인터페이스·시그니처 (Go 1.27 컴파일 가능 정의)

```go
package ggui

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
	"unsafe"
)

// ── 1. 실행 문맥 & 권한 토큰 (Capabilities) ──────────────────────────────────

// Rx는 의존성 추적 계산(Derived, Effect, Reactive, Layout) 내부임을 증명하는 읽기 전용 토큰이다.
// 외부 패키지에서 유효한 토큰을 위조할 수 없으며, 2워드 값으로 힙 할당 없이 레지스터로 전달된다.
type Rx struct {
	ctx  *rxContext
	turn uint64
}

// Untrack은 Effect 내부에서 특정 시그널만 비추적으로 읽을 때 사용하는 Peeker 뷰를 반환한다.
// 전역 리스너를 껐다 켜는 기존 Untrack(func() T) 고차 함수가 더 이상 필요하지 않다.
func (rx Rx) Untrack() Peeker {
	rx.check()
	return untrackPeeker{rt: rx.ctx.rt, turn: rx.turn}
}

// UI는 UI 고루틴의 비추적 액션(이벤트 핸들러, Watch, Async 완료, Post) 내부임을 증명한다.
type UI struct {
	ctx  *uiContext
	turn uint64
}

func (u UI) App() *App               { u.check(); return u.ctx.app }
func (u UI) Host() Host              { u.check(); return u.ctx.host }
func (u UI) Window() (*Window, bool) { u.check(); return u.ctx.win, u.ctx.win != nil }
func (u UI) Poster() Poster          { u.check(); return u.ctx.poster }

// Action은 모든 위젯 이벤트 콜백의 표준 타입 별칭이다.
// 별칭(=)이므로 일반 func(u ggui.UI) 함수나 모델 메서드가 캐스팅 없이 그대로 전달된다.
type Action = func(UI)

// Peeker는 비추적 즉시 스냅샷 읽기(Peek)가 허용된 문맥(UI, *Scope, Rx.Untrack())만 만족하는 봉인 인터페이스다.
type Peeker interface {
	peekerRuntime() *runtimeCore
}

// Poster는 고루틴 경계를 건널 수 있는 유일한 디스패처 값 타입이다.
// App 단위 Poster는 첫 윈도우가 닫혀도 살아남고(P-1 해결), Scope 단위 Poster는 언마운트 시 자동 드롭된다.
type Poster struct {
	queue *postQueue
	guard *atomic.Bool // Scope.disposed 포인터 (App 전역 Poster는 &app.quit)
}

func (p Poster) Post(fn func(UI)) {
	if p.queue == nil || (p.guard != nil && p.guard.Load()) {
		return
	}
	p.queue.enqueue(p.guard, fn)
}

// Cleanup은 리소스·구독 해제 함수다.
type Cleanup = func()

// Scope는 App, Window, Component, If 분기, EachKeyed 행의 생명주기 소유자다.
type Scope struct {
	node *ownerNode
}

func (cx *Scope) OnCleanup(fn Cleanup) { cx.check(); cx.node.addCleanup(fn) }
func (cx *Scope) Poster() Poster       { cx.check(); return cx.node.poster() }
func (cx *Scope) peekerRuntime() *runtimeCore {
	cx.check()
	return cx.node.rt
}

// ── 2. Scope 위의 Go 1.27 제네릭 메서드 (패키지 접두사 없이 소유권 강제) ─────────

// Derived는 Scope에 귀속되는 메모이제이션 파생값(Memo[T])을 생성한다.
func (cx *Scope) Derived[T any](fn func(Rx) T) Memo[T] { ... }

// Distinct는 eq 기준으로 값이 달라질 때만 하위 구독자에 전파하는 소유된 Memo[T]를 생성한다.
func (cx *Scope) Distinct[T any](src Val[T], eq func(a, b T) bool) Memo[T] {
	return cx.Derived(src.Get).WithEqual(eq)
}

// Watch는 오직 src가 변경될 때만 레이아웃 이후 fn을 실행한다.
// 콜백이 Rx가 아닌 UI를 받으므로 fn 내부에서 다른 시그널을 실수로 구독하는 버그(R-2)가 컴파일 타임에 차단된다.
func (cx *Scope) Watch[T any](src Val[T], fn func(UI, T)) Cleanup { ... }

// Effect는 동적 시그널(Rx)을 구독하여 외부 시스템(타이머, 소켓 등)과 동기화한다.
// UI 토큰이 제공되지 않으므로 Effect 내부에서 시그널을 재변이하는 안티패턴이 컴파일 타임에 차단된다.
func (cx *Scope) Effect(fn func(Rx) Cleanup) Cleanup { ... }

// Async는 백그라운드 워커를 실행하고 결과를 UI 스레드로 전달한다.
// Scope 언마운트 시 또는 반환된 cancel 호출 시 ctx가 즉시 취소되며 완료 콜백은 드롭된다(R-5, P-1 해결).
func (cx *Scope) Async[T any](
	work func(context.Context) (T, error),
	done func(UI, T, error),
) (cancel Cleanup) { ... }

// Resource는 반응형 입력 I를 추적하여 취소 가능한 비동기 로더를 구동한다.
func (cx *Scope) Resource[I, T any](
	input func(Rx) I,
	load func(context.Context, I) (T, error),
	opts ...ResourceOption[I],
) Resource[T] { ... }

// Debounced는 src가 d 동안 유지된 값을 방출하는 Scope 소유 리더를 반환한다.
func (cx *Scope) Debounced[T any](src Val[T], d time.Duration) Debounced[T] { ... }

// TweenOf는 float64 소스를 보간 추종한다(정수 절삭 함정 R-5 원천 제거).
func (cx *Scope) TweenOf(src Val[float64], d time.Duration) TweenVal[float64] { ... }

// ── 3. 반응형 값 인터페이스 & 1워드 값 핸들 (R-4 포맷 누락 & typed-nil 제거) ───

// AnyVal을 Val[T] 자체에 내장하여 모든 반응형 값(내장·조합기·사용자 정의)이
// widget.Textf 및 ggui.Sprintf에서 100% 동일하게 언래핑된다(R-4 근본 해결).
type AnyVal interface {
	readAny(Rx) any
	peekAny(Peeker) any
}

// Val은 읽기 전용 반응형 값이다(기존 Readable[T] 대체).
type Val[T any] interface {
	AnyVal
	Get(Rx) T
	Peek(Peeker) T
}

// Binding은 양방향 컨트롤(TextField, Switch, Slider 등)이 바인딩하는 인터페이스다.
type Binding[T any] interface {
	Val[T]
	Set(UI, T)
}

// Writable은 즉시 읽기-수정-쓰기(Update)를 지원하는 상태/렌즈 인터페이스다.
type Writable[T any] interface {
	Binding[T]
	Update(UI, func(T) T)
}

// State는 가변 시그널의 1워드 값 핸들이다(*StateValue[T] 포인터 제거 → typed-nil 패닉 소멸).
type State[T any] struct {
	cell *stateCell[T]
}

func NewState[T any](initial T) State[T]                  { ... }
func (s State[T]) WithEqual(eq func(a, b T) bool) State[T] { ... }
func (s State[T]) Get(rx Rx) T                            { ... }
func (s State[T]) Peek(p Peeker) T                        { ... }
func (s State[T]) Set(u UI, v T)                          { ... }
func (s State[T]) Update(u UI, fn func(T) T)              { ... }

// SetTo는 클로저 보일러플레이트 없이 버튼·탭에 바로 넘기는 선언적 Action을 반환한다.
func (s State[T]) SetTo(v T) Action {
	return func(u UI) { s.Set(u, v) }
}

// Go 1.27 제네릭 메서드: 무소유 투영(Map)과 값 구조체 렌즈(Lens, Field)
func (s State[T]) Map[U any](fn func(T) U) Formula[U] { return Map(s, fn) }
func (s State[T]) Lens[U any](get func(T) U, set func(T, U) T) Lens[U] { ... }

// Field는 값 구조체 State[T]의 인라인 필드에 대한 양방향 렌즈를 생성한다.
// 생성 시 1회 포인터 경계 검사([&v, &v+Sizeof(T)))를 수행하여 중첩 포인터 역참조 실수도 즉시 잡아낸다.
func (s State[T]) Field[U any](sel func(*T) *U) Lens[U] {
	var probe T
	ptr := sel(&probe)
	base := uintptr(unsafe.Pointer(&probe))
	addr := uintptr(unsafe.Pointer(ptr))
	if addr < base || addr >= base+unsafe.Sizeof(probe) {
		panic("ggui: State.Field selector escaped value struct memory (pointer indirection); use Store.Field or State.Lens")
	}
	return newFieldLens(s, sel)
}

// Memo는 Scope.Derived가 반환하는 메모이제이션 값 핸들이다.
type Memo[T any] struct{ cell *memoCell[T] }

func (m Memo[T]) Get(rx Rx) T                            { ... }
func (m Memo[T]) Peek(p Peeker) T                        { ... }
func (m Memo[T]) WithEqual(eq func(a, b T) bool) Memo[T] { ... }
func (m Memo[T]) Map[U any](fn func(T) U) Formula[U]     { return Map(m, fn) }

// Lens는 State[T]의 부분 필드에 대한 2워드 양방향 바인딩 값 타입이다.
type Lens[U any] struct {
	get func(Rx) U
	pk  func(Peeker) U
	set func(UI, U)
}

func (l Lens[U]) Get(rx Rx) U                { ... }
func (l Lens[U]) Peek(p Peeker) U            { ... }
func (l Lens[U]) Set(u UI, v U)              { l.set(u, v) }
func (l Lens[U]) Update(u UI, fn func(U) U)  { l.set(u, fn(l.pk(u))) }
func (l Lens[U]) Map[V any](fn func(U) V) Formula[V] { return Map(l, fn) }

// ── 4. 무소유(Ownerless) Pull 조합기 Formula[T] (영구 누수 0%, 토큰 0개) ──────

// Formula는 업스트림 subs에 등록하지 않고 읽는 시점에 평가되는 가벼운 Pull 뷰다.
// Scope 밖(헬퍼 함수, 패키지 초기화, 리빌드 내부) 어디서 만들어도 GC가 즉시 수거한다.
type Formula[T any] struct {
	eval func(Rx) T
	peek func(Peeker) T
}

func (f Formula[T]) Get(rx Rx) T                        { rx.check(); return f.eval(rx) }
func (f Formula[T]) Peek(p Peeker) T                    { checkPeeker(p); return f.peek(p) }
func (f Formula[T]) Map[U any](fn func(T) U) Formula[U] { return Map(f, fn) }
func (f Formula[T]) readAny(rx Rx) any                  { return f.Get(rx) }
func (f Formula[T]) peekAny(p Peeker) any               { return f.Peek(p) }

func Computed[T any](fn func(Rx) T) Formula[T]                  { ... }
func Const[T any](v T) Formula[T]                               { ... }
func Map[T, U any](src Val[T], fn func(T) U) Formula[U]         { ... }
func Combine[A, B, C any](a Val[A], b Val[B], fn func(A, B) C) Formula[C] { ... }
func Not(r Val[bool]) Formula[bool]                             { return Map(r, func(b bool) bool { return !b }) }
func Or(rs ...Val[bool]) Formula[bool]                          { ... }
func Sprintf(format string, args ...any) Formula[string] {
	copied := append([]any(nil), args...)
	return Computed(func(rx Rx) string { return formatArgs(rx, format, copied) })
}

func Bind[T any](get func(Rx) T, set func(UI, T)) Binding[T] { ... }
func Controlled[T any](value T, set func(UI, T)) Binding[T]  { ... }

// 컬렉션·수치 변이 헬퍼 (즉시 실행형 + 선언적 Action 반환형)
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func Add[N Number](u UI, w Writable[N], d N)       { w.Update(u, func(n N) N { return n + d }) }
func AddBy[N Number](w Writable[N], d N) Action    { return func(u UI) { Add(u, w, d) } }
func Toggle(u UI, w Writable[bool])                { w.Update(u, func(b bool) bool { return !b }) }
func ToggleOn(w Writable[bool]) Action             { return func(u UI) { Toggle(u, w) } }
func Append[T any](u UI, w Writable[[]T], vs ...T) { ... }
func Remove[T any](u UI, w Writable[[]T], drop func(T) bool) { ... }

// ── 5. 포인터 전용 Store[M] (값 구조체 전달 시 컴파일 에러 강제: R-5 해결) ─────

type Store[M any] struct {
	model   *M
	version State[uint64]
	depth   int
}

// NewStore는 오직 포인터(*M)만 받는다. 값 구조체(Profile{})를 넘기면 컴파일 에러가 발생한다.
func NewStore[M any](model *M) *Store[M]                 { ... }
func (s *Store[M]) Model(p Peeker) *M                    { checkPeeker(p); return s.model }
func (s *Store[M]) Update(u UI, fn func(*M))             { ... }
func (s *Store[M]) Action(fn func(*M)) Action            { return func(u UI) { s.Update(u, fn) } }
func (s *Store[M]) Select[T any](cx *Scope, fn func(*M) T) Memo[T] { ... }
func (s *Store[M]) Field[T any](sel func(*M) *T) Binding[T] {
	// 내부에 Computation을 생성하지 않는 무소유 Pull/Update 바인딩 (SelectBind 누수 R-3 해결)
	return Bind(
		func(rx Rx) T { s.version.Get(rx); return *sel(s.model) },
		func(u UI, v T) { s.Update(u, func(m *M) { *sel(m) = v }) },
	)
}

// ── 6. 위젯 빌더 & 멀티 윈도우 App 분리 (P-1 해결) ────────────────────────────

type ScopeBuilder func(cx *Scope) Widget

func Component(setup ScopeBuilder) *ComponentWidget             { ... }
func Reactive[W Widget](build func(rx Rx) W) *ComponentWidget   { ... }
func View[T any, W Widget](src Val[T], build func(T) W) Widget  { ... } // 순수 뷰(Remember 슬롯 격리형은 ViewScoped)
func Keyed[K comparable](key Val[K], build func(cx *Scope, k K) Widget) *ComponentWidget { ... }
func If(cond Val[bool], then ScopeBuilder) *IfWidget            { ... }
func (w *IfWidget) ElseIf(cond Val[bool], then ScopeBuilder) *IfWidget { ... }
func (w *IfWidget) Else(other ScopeBuilder) *IfWidget           { ... }

// App은 더 이상 첫 번째 *Window를 임베딩하지 않는다(P-1 근본 해결).
type App struct{ ... }

func NewApp(cfg AppConfig) *App                                          { ... }
func (a *App) Setup(fn func(appCx *Scope)) *App                          { ... }
func (a *App) Poster() Poster                                            { ... }
func (a *App) OpenWindow(cfg WindowConfig, build ScopeBuilder) (*Window, error) { ... }
func (a *App) Run() error                                                { ... }

// 단일 윈도우 앱을 위한 간편 진입점
func Run(cfg WindowConfig, build ScopeBuilder) error {
	app := NewApp(AppConfig{ID: cfg.AppID, Title: cfg.Title})
	app.Setup(func(appCx *Scope) {
		if _, err := app.OpenWindow(cfg, build); err != nil {
			panic(fmt.Sprintf("ggui.Run: %v", err))
		}
	})
	return app.Run()
}
```

---

## 2. 실제 사용자 코드 4가지 시나리오

### 시나리오 ①: 카운터 + 파생값 + 텍스트 바인딩

단순 투영(`Map`)과 텍스트 포맷(`Textf`), 버튼 액션(`AddBy`, `SetTo`)에서는 토큰(`rx`, `u`, `cx`)이 아예 등장하지 않으며, 다중 시그널 동적 분기가 필요한 `cx.Derived`에서만 읽기 전용 `rx`가 명시된다.

```go
package main

import (
	"log"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

func Counter() ggui.Widget {
	return ggui.Component(func(cx *ggui.Scope) ggui.Widget {
		count := ggui.NewState(0)
		step := ggui.NewState(1)

		// 1) 단일 시그널 투영: 무소유 Formula[int] — 토큰 불필요, 누수 불가능
		doubled := count.Map(func(n int) int { return n * 2 })

		// 2) 다중 시그널 메모이제이션 파생값: cx가 소유, rx로만 추적 읽기 가능
		badge := cx.Derived(func(rx ggui.Rx) string {
			n, s := count.Get(rx), step.Get(rx)
			if n == 0 {
				return "Ready"
			}
			return ggui.Sprintf("Step %+d · Current %d", s, n).Get(rx)
		})

		return widget.Column(
			widget.Textf("Count: %d (x2 = %d)", count, doubled), // Val[T]는 모두 Textf 직접 지원
			ui.CaptionOf(badge),
			widget.Row(
				ui.Button("+1", ggui.AddBy(count, 1)),
				ui.Button("+Step", func(u ggui.UI) {
					ggui.Add(u, count, step.Peek(u))
				}),
				ui.Button("Reset", count.SetTo(0)).Outline(),
			).Space(1),
		).Space(1.5)
	})
}

func main() {
	err := ggui.Run(ggui.WindowConfig{Title: "Counter", Width: 360, Height: 240}, func(cx *ggui.Scope) ggui.Widget {
		return widget.Center(Counter())
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

---

### 시나리오 ②: 폼 + 유효성 검증 + `Watch` + `Async` 저장(취소 포함)

- `State[Profile]` 값 구조체에 `.Field(...)` 렌즈로 각 입력 컨트롤을 연결한다.
- `cx.Watch` 콜백은 `ggui.UI`만 받으므로 `serverErr.Peek(u)`를 읽어도 `serverErr`가 역구독되어 루프(`ErrCycle`)에 빠지는 사고(`R-2`)가 원천 차단된다.
- `cx.Async`는 취소 함수를 반환하며, 사용자가 **Cancel**을 누르거나 컴포넌트가 언마운트되면 진행 중인 `ctx`가 즉시 취소되고 뒤늦은 응답은 자동 폐기된다.

```go
package profile

import (
	"context"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type Profile struct {
	Name      string
	Email     string
	Marketing bool
}

type Backend interface {
	SaveProfile(ctx context.Context, p Profile) error
}

func validateEmail(email string) string {
	if email != "" && !strings.Contains(email, "@") {
		return "유효한 이메일 주소(@ 포함)를 입력하세요"
	}
	return ""
}

func ProfileForm(api Backend, initial Profile) ggui.Widget {
	return ggui.Component(func(cx *ggui.Scope) ggui.Widget {
		draft := ggui.NewState(initial)
		saved := ggui.NewState(initial)
		saving := ggui.NewState(false)
		serverErr := ggui.NewState("")

		var cancelSave ggui.Cleanup

		// 구조체 값 필드에 대한 양방향 렌즈
		name := draft.Field(func(p *Profile) *string { return &p.Name })
		email := draft.Field(func(p *Profile) *string { return &p.Email })
		marketing := draft.Field(func(p *Profile) *bool { return &p.Marketing })

		// 선언적 유효성 및 버튼 비활성 조건
		emailErr := email.Map(validateEmail)
		dirty := ggui.Combine(draft, saved, func(d, s Profile) bool { return d != s })
		cannotSave := cx.Derived(func(rx ggui.Rx) bool {
			return !dirty.Get(rx) || emailErr.Get(rx) != "" || saving.Get(rx)
		})

		// 사용자가 입력을 수정하면 이전 서버 에러 배너를 지운다.
		// serverErr.Peek(u)는 비추적 읽기이므로 serverErr 변경에 재반응하지 않는다(R-2 해결).
		cx.Watch(draft, func(u ggui.UI, _ Profile) {
			if serverErr.Peek(u) != "" {
				serverErr.Set(u, "")
			}
		})

		onSave := func(u ggui.UI) {
			snapshot := draft.Peek(u)
			if validateEmail(snapshot.Email) != "" || saving.Peek(u) {
				return
			}
			saving.Set(u, true)
			serverErr.Set(u, "")

			cancelSave = cx.Async(
				func(ctx context.Context) (struct{}, error) {
					return struct{}{}, api.SaveProfile(ctx, snapshot)
				},
				func(u ggui.UI, _ struct{}, err error) {
					saving.Set(u, false)
					cancelSave = nil
					if err != nil {
						serverErr.Set(u, "저장 실패: "+err.Error())
						return
					}
					saved.Set(u, snapshot)
				},
			)
		}

		onCancel := func(u ggui.UI) {
			if cancelSave != nil {
				cancelSave() // ctx 취소 + 완료 콜백 드롭
				cancelSave = nil
			}
			saving.Set(u, false)
		}

		return widget.Column(
			ui.Title("프로필 설정"),
			ui.Field("이름", ui.TextField(name)),
			ui.Field("이메일", ui.TextField(email)).BindError(emailErr),
			ui.Switch(marketing, "마케팅 알림 수신"),
			ggui.If(serverErr.Map(func(s string) bool { return s != "" }), func(*ggui.Scope) ggui.Widget {
				return ui.CaptionOf(serverErr)
			}),
			widget.Row(
				ui.Button("저장", onSave).BindDisabled(cannotSave),
				ggui.If(saving, func(*ggui.Scope) ggui.Widget {
					return ui.Button("취소", onCancel).Outline()
				}),
			).Space(1),
		).Space(1.5)
	})
}
```

---

### 시나리오 ③: 조건부 `If` + `EachKeyed` 리스트 + 로컬 상태

`widget.EachKeyed`의 각 행은 고유 키(`row.Key`)와 반응형 아이템(`row.Item ggui.Val[T]`), 그리고 행 전용 `rowCx *ggui.Scope`를 받는다. 기존 `it.Initial()` 스냅샷 남용 함정(`L-5`)이 사라지고, 각 행의 인라인 편집 로컬 상태(`editing`, `editDraft`)는 필터링·재정렬 중에도 보존되며 행 삭제 시 `rowCx`와 함께 정리된다.

```go
package todo

import (
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type Item struct {
	ID    int
	Title string
	Done  bool
}

// widget.EachRow[T, K]는 불변 Key K와 반응형 Item Val[T], Index Val[int]를 제공한다.
func TodoListView() ggui.Widget {
	return ggui.Component(func(cx *ggui.Scope) ggui.Widget {
		items := ggui.NewState([]Item{
			{ID: 1, Title: "D1 권한 토큰 설계", Done: true},
			{ID: 2, Title: "goid 의존성 제거", Done: false},
		})
		hideDone := ggui.NewState(false)

		visible := cx.Derived(func(rx ggui.Rx) []Item {
			all := items.Get(rx)
			if !hideDone.Get(rx) {
				return all
			}
			out := make([]Item, 0, len(all))
			for _, it := range all {
				if !it.Done {
					out = append(out, it)
				}
			}
			return out
		})

		updateItem := func(u ggui.UI, id int, fn func(*Item)) {
			items.Update(u, func(prev []Item) []Item {
				next := append([]Item(nil), prev...)
				for i := range next {
					if next[i].ID == id {
						fn(&next[i])
						break
					}
				}
				return next
			})
		}

		return widget.Column(
			ui.Switch(hideDone, "완료 항목 숨기기"),
			widget.Expanded(widget.Scroll(
				widget.EachKeyed(
					visible,
					func(it Item) int { return it.ID },
					func(rowCx *ggui.Scope, row widget.EachRow[Item, int]) ggui.Widget {
						// 행 단위 로컬 상태: 행이 살아있는 동안 유지되고 행 제거 시 소멸
						editing := ggui.NewState(false)
						editDraft := ggui.NewState("")

						title := row.Item.Map(func(it Item) string { return it.Title })
						doneBind := ggui.Bind(
							func(rx ggui.Rx) bool { return row.Item.Get(rx).Done },
							func(u ggui.UI, v bool) {
								updateItem(u, row.Key, func(it *Item) { it.Done = v })
							},
						)

						startEdit := func(u ggui.UI) {
							editDraft.Set(u, row.Item.Peek(u).Title)
							editing.Set(u, true)
						}
						commitEdit := func(u ggui.UI, text string) {
							if trimmed := strings.TrimSpace(text); trimmed != "" {
								updateItem(u, row.Key, func(it *Item) { it.Title = trimmed })
							}
							editing.Set(u, false)
						}

						return widget.Row(
							ui.Checkbox(doneBind, ""),
							widget.Expanded(
								ggui.If(editing, func(*ggui.Scope) ggui.Widget {
									return ui.TextField(editDraft).OnSubmit(commitEdit)
								}).Else(func(*ggui.Scope) ggui.Widget {
									return widget.Tap(widget.TextOf(title), startEdit)
								}),
							),
						).Space(1)
					},
				).Else(func(*ggui.Scope) ggui.Widget {
					return ui.EmptyState("항목 없음", "표시할 할 일이 없습니다.")
				}),
			)),
		).Space(1)
	})
}
```

---

### 시나리오 ④: 멀티 윈도우 / 백그라운드 고루틴에서 UI 갱신(`Post`)

`App`이 더 이상 첫 번째 `*Window`를 임베딩하지 않으므로(`P-1` 해결):
- `app.Setup`에서 얻은 `appCx.Poster()`는 **메인(첫 번째) 윈도우가 닫히더라도 보조 윈도우가 열려 있는 한 계속 정상 디스패치**된다.
- 반면 특정 보조 윈도우의 `winCx.Poster()`에 게시된 작업은 해당 보조 윈도우가 닫히는 즉시 안전하게 드롭된다.
- 백그라운드 워커는 `ggui.Poster`만 보유하므로 시그널을 직접 건드릴 수 없고 반드시 `poster.Post(func(u ggui.UI) { ... })`를 거쳐야 한다.

```go
package main

import (
	"context"
	"log"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/widget"
)

type ClusterStats struct {
	CPU    float64
	Nodes  int
	Polled time.Time
}

// 백그라운드 폴러: ggui.UI나 *ggui.Scope가 없으므로 stats에 직접 Set하는 코드 자체가 불가능하다.
func pollCluster(ctx context.Context, poster ggui.Poster, stats ggui.State[ClusterStats]) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case t := <-ticker.C:
			sample := ClusterStats{CPU: 42.5, Nodes: 8, Polled: t} // 워커 스레드에서 수집한 불변 값
			poster.Post(func(u ggui.UI) {
				stats.Set(u, sample) // UI 스레드에서만 발급되는 u 토큰으로 안전하게 갱신
			})
		}
	}
}

func openInspectorWindow(app *ggui.App, stats ggui.State[ClusterStats]) {
	_, _ = app.OpenWindow(ggui.WindowConfig{Title: "Cluster Inspector", Width: 320, Height: 200}, func(winCx *ggui.Scope) ggui.Widget {
		cpu := stats.Map(func(s ClusterStats) float64 { return s.CPU })
		nodes := stats.Map(func(s ClusterStats) int { return s.Nodes })
		return widget.Column(
			ui.Title("실시간 상세 모니터"),
			widget.Textf("CPU 사용률: %.1f%% (%d nodes)", cpu, nodes),
		).Space(1)
	})
}

func main() {
	app := ggui.NewApp(ggui.AppConfig{ID: "io.ggui.cluster-monitor", Title: "Cluster Monitor"})
	stats := ggui.NewState(ClusterStats{})

	app.Setup(func(appCx *ggui.Scope) {
		ctx, cancel := context.WithCancel(context.Background())
		appCx.OnCleanup(cancel) // 모든 창이 닫히고 App이 종료될 때만 폴러 종료

		// appCx.Poster()는 App 수명에 귀속되어 첫 번째 창이 닫혀도 살아남는다(P-1 해결).
		go pollCluster(ctx, appCx.Poster(), stats)

		// 대시보드 창 오픈 (이 창을 닫아도 Inspector 창이 열려 있으면 백그라운드 갱신 지속)
		_, _ = app.OpenWindow(ggui.WindowConfig{Title: "Dashboard", Width: 480, Height: 300}, func(winCx *ggui.Scope) ggui.Widget {
			return widget.Column(
				widget.Textf("Nodes Online: %d", stats.Map(func(s ClusterStats) int { return s.Nodes })),
				ui.Button("보조 인스펙터 창 열기", func(u ggui.UI) {
					openInspectorWindow(u.App(), stats)
				}),
			).Space(1)
		})
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

---

## 3. 컴파일 타임 차단 증명 (오용 코드 5가지)

### 오용 ①: 비추적 빌더 내부의 무경고 스냅샷 읽기 (`R-1`)

```go
func BrokenBuilder(count ggui.State[int], dark ggui.State[bool]) ggui.Widget {
	return ggui.Component(func(cx *ggui.Scope) ggui.Widget {
		// ❌ 실수 1: 인자 없이 읽기 시도
		if dark.Get() { // COMPILER ERROR!
			// not enough arguments in call to dark.Get
			//     have ()
			//     want (ggui.Rx)
		}

		// ❌ 실수 2: 빌더의 *ggui.Scope를 넘겨 읽기 시도
		label := fmt.Sprintf("Count: %d", count.Get(cx)) // COMPILER ERROR!
		// cannot use cx (variable of type *ggui.Scope) as ggui.Rx value in argument to count.Get

		return widget.Text(label)
	})
}
```
- **차단 원리**: `Val[T].Get(ggui.Rx)`은 오직 추적 문맥(`cx.Derived`, `cx.Effect`, `ggui.Reactive`)에서만 발급되는 `ggui.Rx`를 요구한다. 비추적 빌더는 `*ggui.Scope`만 받으므로 실수로 스냅샷을 읽는 코드 자체가 타입 검사에서 거부된다(의도적 초기값 스냅샷은 반드시 `count.Peek(cx)`로 명시해야 한다).

---

### 오용 ②: Owner(`*Scope`) 없는 `Effect` / `Watch` / `Async` / `Derived` 호출 (`R-3`)

```go
var globalTick = ggui.NewState(0)

func init() {
	// ❌ 실수 1: 패키지 전역 / 빌더 외부에서 구독·비동기 생성 시도
	ggui.Watch(globalTick, func(u ggui.UI, n int) {}) // COMPILER ERROR!
	// undefined: ggui.Watch
}

func onButtonClick(u ggui.UI) {
	// ❌ 실수 2: 수명 소유자(*Scope)가 없는 일회성 이벤트 토큰(UI)에서 영구 Effect 등록 시도
	u.Effect(func(rx ggui.Rx) ggui.Cleanup { return nil }) // COMPILER ERROR!
	// u.Effect undefined (type ggui.UI has no field or method Effect)
}
```
- **차단 원리**: 패키지 전역 함수 `ggui.Effect`, `ggui.Watch`, `ggui.Async`, `ggui.Derived`를 제거하고 **전부 `*ggui.Scope`의 메서드(`cx.Effect`, `cx.Watch`, `cx.Async`, `cx.Derived`)로만 노출**했다. 따라서 유효한 `*ggui.Scope`가 없는 곳에서는 호출 구문조차 작성할 수 없다. 반대로 `Map`, `Combine`, `Sprintf`는 업스트림 구독을 만들지 않는 무소유 `Formula[T]`이므로 빌더 밖에서 만들어도 누수가 0이다.

---

### 오용 ③: `Watch` 콜백 내부의 부수 시그널 추적 및 `Derived` 내부의 상태 변이 (`R-2`)

```go
func BrokenSubscriptions(cx *ggui.Scope, query ggui.State[string], limit ggui.State[int]) {
	// ❌ 실수 1: Watch 콜백 안에서 다른 시그널을 추적 읽기(.Get)하여 의도치 않은 재실행/사이클 유발
	cx.Watch(query, func(u ggui.UI, q string) {
		max := limit.Get(u) // COMPILER ERROR!
		// cannot use u (variable of type ggui.UI) as ggui.Rx value in argument to limit.Get
		_ = max
	})

	// ❌ 실수 2: 순수 파생 계산(Derived) 또는 Effect 수집 도중 시그널에 쓰기(.Set)
	_ = cx.Derived(func(rx ggui.Rx) int {
		limit.Set(rx, 10) // COMPILER ERROR!
		// cannot use rx (variable of type ggui.Rx) as ggui.UI value in argument to limit.Set
		return len(query.Get(rx))
	})
}
```
- **차단 원리**: `Rx`(추적 읽기 전용)와 `UI`(비추적 읽기 + 상태 쓰기)의 역할이 타입 수준에서 완전히 분리되어 있다. `Watch` 콜백에서는 반드시 `limit.Peek(u)`만 호출할 수 있어 `limit`이 구독 목록에 끼어드는 `R-2` 버그가 불가능하고, `Derived` 내부에서는 런타임 패닉(`panic("state write inside Derived")`)까지 갈 것도 없이 컴파일 타임에 상태 변이가 차단된다.

---

### 오용 ④: 백그라운드 고루틴(`Async` 워커·외부 고루틴)에서 오프스레드 직접 쓰기 (`R-5`)

```go
func BrokenAsyncWorker(cx *ggui.Scope, poster ggui.Poster, status ggui.State[string]) {
	// ❌ 실수 1: cx.Async 백그라운드 work 클로저에서 시그널 직접 변이
	cx.Async(
		func(ctx context.Context) (string, error) {
			status.Set("loading...") // COMPILER ERROR!
			// not enough arguments in call to status.Set
			//     have (string)
			//     want (ggui.UI, string)

			status.Set(cx, "loading...") // COMPILER ERROR!
			// cannot use cx (variable of type *ggui.Scope) as ggui.UI value in argument to status.Set
			return "ok", nil
		},
		func(u ggui.UI, res string, err error) {
			status.Set(u, res) // ✅ 완료 콜백에만 u ggui.UI가 주어짐
		},
	)

	// ❌ 실수 2: Poster만 전달받은 백그라운드 워커 함수에서 직접 쓰기
	go func(p ggui.Poster) {
		status.Set(p, "done") // COMPILER ERROR!
		// cannot use p (variable of type ggui.Poster) as ggui.UI value in argument to status.Set
	}(poster)
}
```
- **차단 원리**: `State[T].Set`과 `Update`는 `ggui.UI`를 첫 번째 인자로 요구한다. 백그라운드 워커에 전달되는 `context.Context`, `*ggui.Scope`, `ggui.Poster` 중 어느 것도 `ggui.UI`가 아니며, 오직 `poster.Post(func(u ggui.UI) { ... })` 또는 `Async`의 `done(u ggui.UI, ...)` 콜백을 통해서만 UI 스레드 위에서 `ggui.UI`를 획득할 수 있다.

---

### 오용 ⑤: 값 타입 `NewStore(Model{})` 및 포인터 상태 `NewState(&Form{}).Field(...)` (`R-5`)

```go
type Form struct {
	Name string
}

func BrokenStoreAndField() {
	// ❌ 실수 1: NewStore에 포인터가 아닌 값 구조체를 넘겨 Update 수정분이 복사본에서 증발
	store := ggui.NewStore(Form{Name: "Ada"}) // COMPILER ERROR!
	// cannot use Form{…} (value of struct type Form) as *M value in argument to ggui.NewStore
	_ = store

	// ❌ 실수 2: 포인터 상태 State[*Form]에 값 구조체용 Field 셀렉터 func(*Form) *string 적용
	ptrState := ggui.NewState(&Form{Name: "Ada"})
	nameBind := ptrState.Field(func(f *Form) *string { return &f.Name }) // COMPILER ERROR!
	// cannot use func(f *Form) *string {…} (value of type func(f *Form) *string)
	// as func(**Form) *string value in argument to ptrState.Field
	_ = nameBind
}
```
- **차단 원리**:
  1. `NewStore[M any](model *M) *Store[M]`는 타입 매개변수를 포인터(`*M`)로 고정하여 값 구조체 전달 자체를 거부한다.
  2. `ptrState`의 타입이 `State[*Form]`이면 `Field`의 셀렉터 인자는 `func(**Form) *U`를 요구하므로 일반적인 `func(f *Form) *string`이 즉시 컴파일 에러가 나며, 개발자는 값 복사 모델(`ggui.NewState(Form{})`) 또는 포인터 스토어(`ggui.NewStore(&Form{}).Field(...)`) 중 올바른 쪽을 선택하게 된다.

---

## 4. Go 타입 시스템의 한계와 최소 비용 보완선

Go는 Rust의 라이프타임(`'a`), 선형/어파인 타입(Affine Types), `Send`/`Sync` 마커 트레이트, 부정 타입 제약(`!Pointer`), 읽기 전용 슬라이스 뷰(`[]const T`)를 갖지 않는다. 따라서 **Go 컴파일러만으로 막을 수 없는 정확한 경계 4가지**와 이를 **`goid` 없이 최소 비용으로 완결하는 보완선**을 명확히 구분한다.

| 남은 실수 (Go 타입 시스템의 구조적 한계) | 왜 Go 타입만으로는 불가능한가? | 최소 비용 보완선 (런타임 O(1) + 정적 분석 `gglint`) |
| :--- | :--- | :--- |
| **1. 상위 클로저의 `u ggui.UI` / `rx ggui.Rx`를 중첩 `go func()`에서 캡처하거나 제로값 `ggui.UI{}` 위조** | Go 클로저는 바깥 렉시컬 스코프의 모든 지역 변수를 제약 없이 캡처할 수 있고, 모든 Go 구조체는 제로값(`ggui.UI{}`) 리터럴 생성이 허용된다. | **① 0.5ns `turn` 스탬프 검증 (릴리스 상시 활성, `goid` 불필요)**: `UI`와 `Rx`에 `(ctx, turn uint64)`를 두고 콜백 종료 시 `defer ctx.endTurn()`으로 세대를 무효화한다. 제로값(`turn == 0`)이나 콜백 반환 후 백그라운드 고루틴에서 재사용된 토큰은 첫 명령어(`atomic.LoadUint64(&ctx.activeTurn) != u.turn`)에서 100% 결정론적으로 패닉한다.<br>**② `gglint` AST 규칙 (~40줄)**: `go` 문이 실행하는 함수 리터럴의 자유 변수나 구조체 필드에 `ggui.UI`, `ggui.Rx`, `*ggui.Scope`가 포함되면 빌드/린트 단계에서 즉시 거부한다(`ggui.Poster`만 허용). |
| **2. `State[T].Field` 내부에서 중첩 포인터 역참조 (`&f.Meta.Author` 또는 억지 `**Form` 역참조)** | Go 제네릭은 임의의 함수 본문 `sel func(*T) *U` 내부에서 포인터를 몇 번 역참조했는지 타입으로 추적할 수 없다. | **생성 시 1회 포인터 경계 검사 (~1ns)**: §1.2의 `Field` 구현처럼 `Field` 생성 시 `probe` 구조체 주소 구간 `[&probe, &probe + unsafe.Sizeof(T))` 바깥을 가리키는 포인터가 반환되면 첫 프레임도 가기 전에 즉시 패닉하여 `Store.Field`나 `State.Lens`로 안내한다. |
| **3. 슬라이스/맵 시그널 내부 원소의 제자리 변이 (`items.Peek(u)[0].Done = true`)** | Go에는 불변 슬라이스/맵 타입(`readonly []T`)이 없어 반환된 슬라이스 백킹 배열의 인플레이스 수정을 컴파일러가 막지 못한다. | `Append`/`Remove`/`SetKeys` 불변 헬퍼를 기본 제공하고, `-tags ggui_debug`에서 프레임 전후 해시/스냅샷 비교(기존 `Store` 감시 확장)로 미발행 인플레이스 변이를 검출한다. |
| **4. 인터페이스 필드를 포함한 구조체의 `==` 런타임 패닉 및 `EachKeyed` 런타임 중복 키** | Go의 `comparable` 제약은 동적 비비교 값(슬라이스 등)을 담은 인터페이스를 통과시키며, 슬라이스 원소들의 키 유일성은 런타임 데이터에 의존한다. | 제네릭 타입 `T`당 최초 1회 `reflect.TypeFor[T]()` 기반 `safeComparable` 캐시로 안전성을 검증하고, 비비교 타입의 과잉 알림은 `-tags ggui_debug` 인스펙터와 `gglint`(`WithEqual` 미지정 슬라이스 함유 구조체 경고)로 안내한다. |

> **의미 있는 테스트 & 퍼징(`AGENTS.md`)에 주는 이점**: `goid`와 전역 `scopes sync.Map`이 사라지고 모든 상태 전이가 명시적 토큰(`*Scope`, `Rx`, `UI`)으로 구동되므로, 임의의 `(NewState / Map / Derived / Watch / Set / Mount / Dispose / Post)` 연산 시퀀스를 수천 개 병렬 고루틴에서 충돌 없이 실행하는 결정론적 상태 전이 퍼저(`FuzzReactiveLifecycle`)로 참조 모델 대비 동치성과 누수 제로(`liveComputations == 0`)를 완벽히 검증할 수 있다.

---

## 5. 대안 설계와의 비교

| 평가 항목 | 대안 A: 현행 암묵적 `.Get()`/`.Set()` + `goid` | 대안 B: 고전적 완전 명시적 토큰 (`Read(tr)` + 모든 곳에 `Owner` 전파) | **본 제안 (D1-Carbon): 3-권한 토큰 + 무소유 `Formula` + Go 1.27 제네릭 메서드** |
| :--- | :--- | :--- | :--- |
| **일상 코드 장황함** | **낮음** (`count.Get()`, `ggui.Watch(...)`) | **높음** (`ggui.Read(tr, count)`, 순수 뷰 헬퍼와 `Map`/`Sprintf`마다 `own Owner` 전달) | **매우 낮음** (위젯 바인딩·`Map`·`Combine`·`Textf`는 토큰 **0개**; `cx.Watch`/`cx.Async`는 `ggui.*`보다 오히려 짧고, `Action` 헬퍼로 버튼 클로저 제거) |
| **빌더 스냅샷 읽기 (`R-1`)** | 런타임 무경고 (디버그 태그에서만 로그 1회) | **컴파일 에러** | **컴파일 에러** (`*Scope`에는 `Rx`가 없음) |
| **`Watch` 부수 추적 (`R-2`) & `Derived` 내 쓰기** | 런타임 버그 / `ErrCycle` 패닉 | `Read(tr)`만으로는 `Watch` 부수 추적 분리 불가 (별도 타입 필요) | **컴파일 에러** (`Watch`는 `UI`만, `Derived`/`Effect`는 `Rx`만 제공) |
| **Owner 누락·영구 누수 (`R-3`)** | 함수마다 제각각 (패닉 vs 전역 `Base` 영구 누수) | **컴파일 에러** (단, 순수 `Map`/`Sprintf`까지 `Owner` 강제) | **컴파일 에러 + 무누수** (소유 대상은 `*Scope` 메서드로 강제, 순수 투영은 무소유 Pull `Formula`로 GC 자동 수거) |
| **`Textf` / `Sprintf` 누락 (`R-4`)** | `GetAny()` 미구현 리더에서 구조체 문자열 출력 버그 | 별도 해결 필요 | **구조적 완전 해결** (`Val[T]`가 `AnyVal`을 내장 + 1워드 값 핸들로 typed-nil 소멸) |
| **오프스레드 쓰기·값 `Store` (`R-5`) & 멀티 윈도우 (`P-1`)** | 릴리스 빌드 무방비, 값 `Store` 증발, 메인 창 종료 시 `Post` 드롭 | 오프스레드 쓰기 일부 방어 (변이 토큰 분리 시) | **컴파일 에러 + 수명 분리** (`Poster.Post` 외 `UI` 획득 불가, `NewStore(*M)` 강제, `App`과 `*Window` 완전 분리) |
| **`goid` (`runtime.g` `unsafe` 스캐닝) 의존성** | **필수 의존** (Go 런타임 내부 오프셋 스캐닝 + WASM 단일 ID 한계 + `scopes sync.Map` 누수) | 없음 | **완전 제거 (0%)** — 순수 표준 Go만으로 모든 아키텍처·WASM·병렬 `Probe` 완벽 동작 |
| **학습 곡선** | 처음엔 쉬워 보이나 숨은 규칙(4종 구독 차이, `Untrack`, 누수 조건)에서 높은 인지 부하 | 모든 함수에 컨텍스트를 끌고 다녀야 해 피로도 높음 | **낮고 명확함** — *"위젯엔 `Val`을 그대로 넘기고, 계산은 `rx`, 변경은 `u`, 수명은 `cx`"* 한 줄 규칙과 직관적인 컴파일러 타입 에러로 즉시 학습 가능 |
