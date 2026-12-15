# D1 제안 — 토큰은 "추적 읽기"와 "수명 소유"에만 둔다

작성: Fable · 기준 커밋 `00e7e71` · 입력: [ergonomics-issues.md](../ergonomics-issues.md) R-1~R-6, T-3, P-1, C-3

## 0. 결론

두 방식 사이의 딜레마는 `Get()` 하나가 세 가지 일을 하기 때문에 생긴다. 실제로 토큰이 필요한 일은 그중 하나뿐이다.

| `Get()`이 지금 하는 일 | 어디서 | 제안 | 토큰 |
| --- | --- | --- | --- |
| 추적 읽기(구독) | `Derived`·`Effect`·`Reactive` 콜백 | `x.Get(t)` | `t` 한 글자 |
| 의도한 스냅샷 | 핸들러, 모델의 액션 메서드 | `x.Peek()` | 없음 |
| 의도하지 않은 스냅샷(R-1) | 빌더 | 쓸 수 없음 | — |

여기에 두 가지를 더한다.

- 의존이 고정된 파생값은 `count.Map(fn)`, `ggui.Combine(a, b, fn)`처럼 값을 인자로 받는다. 토큰도 `Get`도 없고, 지금의 `Derived(func() T { return count.Get() * 2 })`보다 짧다.
- `Derived`는 관찰자가 있는 동안만 소스를 구독하게 바꾼다. 그러면 `State`·`Derived`·`Map`·`Combine`·`Lens`는 소유자가 필요 없고, `Scope` 토큰은 부수 효과가 있는 것(`Effect`·`Watch`·`Async`·`Resource`·`OnCleanup`·`Post`)에만 남는다.

결과: `examples/` 전체의 읽기·쓰기 약 480곳(`.Get()` 93줄, `ggui.Peek` 69곳, `Set`/`Update` 318곳) 가운데 토큰이 붙는 곳은 추적 계산 안의 읽기 약 36줄이다. 이 분류는 손으로 한 것이라 ±5줄의 오차가 있다. 나머지는 지금과 길이가 같거나 짧아진다.

컴파일러가 막는 것: 빌더 스냅샷 읽기(R-1), `Watch`의 부수 추적(R-2), 소유자 없는 `Effect`/`Watch`/`Async`/`Resource`/`OnCleanup`(R-3), 값 타입 `Store`, `Tween(0, d)`의 `int` 추론(R-5), 대상 없는 `Post`(P-1).

컴파일러가 못 막는 것: 오프스레드 **쓰기**, 바깥 `Scope` 포획, 토큰 위조·탈출. 4절에서 이유와 보완선(상시 켜진 포인터·플래그 비교 3종)을 적었다.

이 문서의 코드는 스텁 위젯을 둔 프로토타입(약 900줄)에서 go1.27.4로 컴파일했고, 3절의 에러는 컴파일러 출력 그대로다. 런타임 보완선은 `go test -race` 테스트 12개로 확인했다. 프로토타입은 이 저장소에 넣지 않았다(쓰기 허용 파일이 이 문서뿐이다). 검증하지 못한 것은 6절에 있다.

---

## 1. 핵심 아이디어와 타입 설계

### 1.1 규칙 네 개

1. **능력은 값이다.** 추적할 수 있다는 것(`Tracker`)과 수명을 소유한다는 것(`Scope`)은 프레임워크가 콜백에 넘겨주는 값으로만 얻는다. 값이 없으면 호출식을 쓸 수 없다. Go가 컴파일 타임에 강제할 수 있는 것은 이것 하나다.
2. **능력은 항상 첫 인자다.** `ggui.Effect(sc, …)`, `x.Get(t)`. `context.Context`와 같은 관용이라 새로 배울 규칙이 아니다.
3. **능력이 없어도 되는 일에는 능력을 요구하지 않는다.** 쓰기, 스냅샷 읽기, 순수 파생값 생성, 위젯 생성에는 토큰이 없다.
4. **인터페이스로 능력을 나눈다.** `Tracker` : `Scope` : `EffectScope`는 `io.Reader` : `io.Writer` : `io.ReadWriter`와 같은 관계다.

### 1.2 타입 정의

```go
package ggui

// Tracker 는 "지금 실행 중인 추적 계산"이라는 증거다. 봉인된 인터페이스라
// 바깥 패키지는 구현할 수 없다. Derived·Effect·Reactive 의 콜백만 받는다.
type Tracker interface{ tracking() *computation }

// Scope 는 "수명을 소유한다"는 증거이자 UI 스레드로 돌아오는 길이다.
// Post 와 Context 는 어느 고루틴에서 불러도 된다.
type Scope interface {
	OnCleanup(fn func())
	Post(fn func())           // Scope 가 끝났으면 fn 은 버려진다
	Context() context.Context // Scope 가 끝나면 취소된다
	owning() *owner
}

// EffectScope 는 Effect 의 한 번의 실행이다. 읽으면 추적되고(Tracker),
// 그 안에서 만든 것은 다음 실행 전에 정리된다(Scope).
type EffectScope interface {
	Tracker
	Scope
}

// ── 값 ──────────────────────────────────────────────
type Readable[T any] interface{ Get(t Tracker) T }
type Binding[T any]  interface{ Readable[T]; Set(v T) }
type Writable[T any] interface{ Binding[T]; Update(fn func(T) T) }

func State[T any](v T) *StateValue[T]                 // 소유자 없음
func (s *StateValue[T]) Get(t Tracker) T              // 추적 읽기
func (s *StateValue[T]) Peek() T                      // 스냅샷
func (s *StateValue[T]) Set(v T)
func (s *StateValue[T]) Update(fn func(T) T)
func (s *StateValue[T]) Map[U any](fn func(T) U) *DerivedValue[U]   // 제네릭 메서드
func (s *StateValue[T]) Field[U any](sel func(*T) *U) *Lens[U]

func Derived[T any](fn func(t Tracker) T) *DerivedValue[T]          // 소유자 없음
func Map[T, U any](r Readable[T], fn func(T) U) *DerivedValue[U]
func Combine[A, B, C any](a Readable[A], b Readable[B], fn func(A, B) C) *DerivedValue[C]
func Peek[T any](r Readable[T]) T                     // 임의의 Readable 의 스냅샷
func Untracked[T any](fn func(t Tracker) T) T         // 추적 함수의 스냅샷

// ── 수명이 있는 것: 전부 Scope 가 첫 인자 ───────────
func Effect(sc Scope, fn func(fx EffectScope)) (stop func())
func Watch[T any](sc Scope, src Readable[T], fn func(v T)) (stop func())
func Async[T any](sc Scope, work func(ctx context.Context) (T, error), done func(v T, err error)) (cancel func())
func Resource[I, T any](sc Scope, input Readable[I], load func(ctx context.Context, in I) (T, error)) *ResourceValue[T]

// ── 빌더 ────────────────────────────────────────────
func Component(setup func(sc Scope) Widget) *ComponentWidget        // 수명 경계
func Reactive[W Widget](build func(t Tracker) W) Widget             // 추적 빌더
func View[T any, W Widget](r Readable[T], build func(v T) W) Widget // 값만 받는다
func If(cond Readable[bool], then func() Widget) *IfWidget
func Keyed[K comparable](key Readable[K], build func(k K) Widget) Widget

// ── 루트: 창·앱·프로브가 Scope 다 ───────────────────
func New(cfg Config, build func(w *Window) Widget) *App
func (a *App) OpenWindow(cfg Config, build func(w *Window) Widget) (*Window, error)
var _ Scope = (*App)(nil)    // 앱 수명. Post 는 어느 창에도 묶이지 않는다
var _ Scope = (*Window)(nil) // 창 수명
var _ Scope = (*Probe)(nil)

// ── 모델은 포인터로만 ───────────────────────────────
func NewStore[M any](model *M) *Store[M]
func (s *Store[M]) Update(fn func(m *M))
func (s *Store[M]) Select[T any](fn func(m *M) T) *DerivedValue[T]

// ── 보간은 실수로만 ─────────────────────────────────
type Float interface{ ~float32 | ~float64 }
func Tween[T Float](v T, d time.Duration) *TweenValue[T]
```

인터페이스 메서드는 타입 매개변수를 가질 수 없다(go1.27.4: `interface method must have no type parameters`). 그래서 `Scope`를 쓰는 제네릭 연산은 `sc.Watch(…)`가 아니라 `ggui.Watch(sc, …)`다. 규칙 2와 같은 모양이라 손해가 아니다.

### 1.3 토큰은 어디서 나오는가

| 토큰 | 주는 곳 | 유효 기간 |
| --- | --- | --- |
| `Tracker` | `Derived`·`Reactive`·`Bind`의 getter 콜백 인자, `Effect`의 `fx` | 그 콜백이 실행되는 동안 |
| `Scope` | `Component`의 `sc`, 루트 빌더의 `*Window`, `*App`, `*Probe`, `Effect`의 `fx` | 끝날 때(dispose)까지. 클로저가 들고 있어도 된다 |

빌더(`Component` setup, `View`·`If`·`Keyed`·`EachKeyed`의 콜백)는 `Tracker`를 받지 않는다. R-1은 이것으로 끝난다. `Derived`는 `Scope`를 받지 않으므로 그 안에서 이펙트를 만들 수 없다.

`If`·`Keyed`·`View`·행 빌더는 `Scope`도 받지 않는다. 가지 안에서 `Effect`가 필요하면 `ggui.Component`로 감싸 그 가지의 `sc`를 받는다. 규칙을 "Scope는 Component와 루트에서만 나온다" 하나로 유지하기 위해서다. 예제 전체에서 `Effect`·`Watch`·`Observe`·`Follow` 호출이 6곳뿐이라 감싸는 비용은 작다.

### 1.4 소유자가 필요 없어지는 것: 관찰될 때만 구독하는 Derived

지금 `Derived`·`Map`·`Sprintf`는 소유자 밖에서 만들면 goroutine의 `Base` 런타임에 붙어 영구히 남는다(R-3). 소스가 구독자 맵으로 메모를 붙잡기 때문이다.

제안: 메모는 자기를 구독하는 계산이 하나라도 있을 때만 소스를 구독한다. 관찰자가 없을 때 읽으면 소스의 버전 번호를 비교해 필요할 때만 다시 계산한다. 마지막 관찰자가 떠나면 소스에서 떨어져 GC 대상이 된다. Preact Signals의 `computed`가 쓰는 방식이고, 지금의 `StateValue.version`과 `stateCheck` 상태가 이미 절반을 갖고 있다.

이 변경이 간결함의 핵심이다. `newModel()`이나 패키지 변수에서 `Derived`를 만드는 지금의 예제 코드가 토큰 없이 그대로 옳아진다. `Tween`·`Spring`처럼 (소스, 프레임 시계)의 순수 함수인 것도 같은 방식으로 소유자 없이 둘 수 있다. `Debounced`와 `Resource`는 실제 타이머와 고루틴을 띄우므로 `Scope`를 받는다.

### 1.5 바뀌는 API

| 지금 | 제안 |
| --- | --- |
| `x.Get()` (문맥에 따라 추적 또는 스냅샷) | `x.Get(t)` 또는 `x.Peek()` |
| `ggui.Peek(x)`, `ggui.Untrack(x.Get)` | `x.Peek()`. 임의의 `Readable`은 `ggui.Peek(r)`, 함수는 `ggui.Untracked(fn)` |
| `Derived(func() T)` | `Derived(func(t Tracker) T)` |
| `Effect(func() Cleanup)` | `Effect(sc, func(fx EffectScope))`, 정리는 `fx.OnCleanup(…)` |
| `Watch(src, fn)` (fn이 추적됨) | `Watch(sc, src, fn)` (fn은 `Tracker`가 없다) |
| `OnCleanup(fn)` | `sc.OnCleanup(fn)` |
| `Async(work, done)` (취소 없음) | `Async(sc, work(ctx), done) cancel` |
| `Resource(input func() I, load)` | `Resource(sc, input Readable[I], load)` |
| `UIThread()`, `CurrentHost().Post`, `app.Post` | `sc.Post`, `w.Post`, `app.Post` |
| `Component(func() Widget)` | `Component(func(sc Scope) Widget)` |
| `Reactive(func() W)` | `Reactive(func(t Tracker) W)` |
| `New(cfg, Builder)` + `WithHost` | `New(cfg, func(w *Window) Widget)` |
| `NewStore(M)`, `Select(store, fn)` | `NewStore(*M)`, `store.Select(fn)` |
| `Root(fn)` | 없앤다. 루트는 `App`·`Window`·`Probe`뿐이라 "프레임 루프 없는 Owner"가 존재하지 않는다 |
| `Tween[T Number]` | `Tween[T Float]` |
| `Bind(get func() T, set)` | `Bind(get func(t Tracker) T, set)` |
| 커스텀 `Readable`: `Get() T` | `Get(t Tracker) T` (안쪽 읽기에 `t`를 넘긴다) |

`Get`의 이름을 유지하고 시그니처만 바꾼 것은 이행을 위해서다. 기존 호출 93줄이 모두 `not enough arguments in call to x.Get`으로 멈추고, 줄마다 "추적인가 스냅샷인가"를 한 번 정하게 된다.

### 1.6 이슈별 대응

| 이슈 | 대응 | 강도 |
| --- | --- | --- |
| R-1 빌더 스냅샷 읽기 | 빌더에 `Tracker`가 없다 | 컴파일 |
| R-2 구독 API 4분할, `Watch` 부수 추적 | 공개 구독은 `Effect`(동적 의존)와 `Watch`(명시 의존, 본문 비추적) 둘. `Observe`·`Follow`의 "레이아웃 전 실행"은 `Keyed`와 커스텀 컨테이너의 마운트가 흡수한다(세부는 D1 밖) | 컴파일 |
| R-3 Owner 누락: 패닉·조용한 누수 | 부수 효과는 `Scope` 필수, 순수 값은 소유자 불필요, `Root` 제거 | 컴파일 + 구조 |
| R-3 Eager/Lazy 분열 | 주변(ambient) 소유자가 없으므로 위젯 생성은 순수 데이터가 되고, 모든 위젯이 마운트 때 부모 경계의 `Scope`를 받는다. 전부 lazy | 구조 |
| R-4 `Textf`/`Sprintf`의 `GetAny` | `Get(Tracker)` 메서드 하나만 있으면 읽는다(생성 때 리플렉션으로 한 번 확인). 사용자 정의 `Readable`도 동작 | 실수 자체를 제거 |
| R-5 값 타입 `Store` | `NewStore(*M)` | 컴파일 |
| R-5 포인터 상태 + `Field` | 변경을 부분(`U`)으로 판정하고 전체는 무조건 알린다 | 실수 자체를 제거 |
| R-5 `Tween(0, d)` | `Float` 제약 | 컴파일 |
| R-5 `Async` 언마운트 취소 | `sc.Context()`에서 파생한 `ctx`, 끝난 Scope의 `done`은 버림 | 구조 |
| R-5 오프스레드 쓰기, `scopes sync.Map` 누수 | 4절. `scopes`는 goroutine별 상태가 없어지며 함께 사라진다 | 런타임(상시) |
| R-6 `Remember` | `ggui.Remember(sc, key, init)`: 어느 경계의 메모리인지 인자로 드러난다. 빌더 밖에서 "조용히 잊는" 경로가 없다 | 컴파일(누락) |
| T-3 `Current*`/`Use*` | `CurrentScope`·`CurrentHost`·`CurrentWindow`는 토큰의 메서드가 된다(`w`, `sc`). 패닉·nil·기본값의 불일치가 사라진다. `UseEnv`는 `Layout`의 `env` 인자로 | 컴파일 |
| P-1 메인 창에 묶인 `Post`/`Async` | `Post`는 `App`·`Window`·`Scope`의 메서드뿐이고 대상이 호출식에 적힌다 | 컴파일 |
| C-3 goid | 추적·소유·`Post` 대상 결정에서 빠진다. 남는 곳은 4.3절 | 구조 |

---

## 2. 사용자 코드 네 가지

네 코드 모두 프로토타입에서 컴파일되고 마운트 테스트를 통과한다.

### ① 카운터 + 파생값 + 텍스트 바인딩

```go
func Counter() ggui.Widget {
	count := ggui.State(0)
	doubled := count.Map(func(n int) int { return n * 2 })
	parity := count.Map(func(n int) string {
		if n%2 == 0 {
			return "짝수"
		}
		return "홀수"
	})
	return widget.Column(
		widget.Textf("count %d · ×2 = %d · %s", count, doubled, parity),
		widget.Row(
			ui.Button("-", func() { ggui.Add(count, -1) }),
			ui.Button("+", func() { ggui.Add(count, 1) }),
			ui.Button("reset", func() { count.Set(0) }),
		),
	)
}
```

토큰이 없다. `Component`로 감쌀 필요도 없다. 상태와 파생값은 위젯이 사라지면 함께 GC된다.

### ② 폼 + 유효성 검증 + `Watch` + `Async` 저장(취소 포함)

```go
type Profile struct{ Name, Email string }

func ProfileForm(save func(ctx context.Context, p Profile) (Profile, error)) ggui.Widget {
	return ggui.Component(func(sc ggui.Scope) ggui.Widget {
		form := ggui.State(Profile{})
		name := form.Field(func(p *Profile) *string { return &p.Name })
		email := form.Field(func(p *Profile) *string { return &p.Email })

		emailErr := email.Map(func(s string) string {
			if s != "" && !strings.Contains(s, "@") {
				return "이메일 형식이 아닙니다"
			}
			return ""
		})
		saving := ggui.State(false)
		failed := ggui.State("")
		blocked := ggui.Combine3(form, emailErr, saving, func(p Profile, e string, busy bool) bool {
			return p.Name == "" || e != "" || busy
		})

		// 폼이 바뀌면 지난 저장 오류를 지운다. fn 은 값만 받는다.
		ggui.Watch(sc, form, func(Profile) { failed.Set("") })

		cancel := func() {}
		submit := func() {
			p := form.Peek() // 핸들러가 읽는 스냅샷
			saving.Set(true)
			cancel = ggui.Async(sc, func(ctx context.Context) (Profile, error) {
				return save(ctx, p)
			}, func(saved Profile, err error) {
				saving.Set(false)
				if err != nil {
					failed.Set(err.Error())
					return
				}
				form.Set(saved)
			})
		}
		abort := func() { cancel(); saving.Set(false) }

		return widget.Column(
			ui.Field("이름", ui.TextField(name)),
			ui.Field("이메일", ui.TextField(email)).BindError(emailErr),
			widget.TextOf(failed),
			ggui.If(saving, func() ggui.Widget {
				return widget.Row(ui.Spinner(), ui.Button("취소", abort))
			}).Else(func() ggui.Widget {
				return ui.Button("저장", submit).BindDisabled(blocked)
			}),
		)
	})
}
```

토큰은 `sc` 하나이고 `Watch`와 `Async`에 한 번씩 쓰인다. 취소 경로는 셋이며 모두 같은 `ctx`로 모인다: `abort`가 부르는 `cancel`, 폼이 언마운트될 때의 `sc` 종료, 창 닫힘. 취소되면 `done`은 불리지 않는다.

### ③ 조건부 `If` + `EachKeyed` 리스트 + 로컬 상태

```go
type Todo struct {
	ID    int
	Title *ggui.StateValue[string]
	Done  *ggui.StateValue[bool]
}

func TodoList(todos *ggui.StateValue[[]*Todo]) ggui.Widget {
	hideDone := ggui.State(false)
	// 의존이 데이터에 따라 달라지는 파생값만 Tracker 를 쓴다: 행마다 Done 을 읽는다.
	visible := ggui.Derived(func(t ggui.Tracker) []*Todo {
		all := todos.Get(t)
		if !hideDone.Get(t) {
			return all
		}
		var out []*Todo
		for _, td := range all {
			if !td.Done.Get(t) {
				out = append(out, td)
			}
		}
		return out
	})
	empty := visible.Map(func(v []*Todo) bool { return len(v) == 0 })

	return widget.Column(
		ui.Checkbox(hideDone, "완료 숨기기"),
		ggui.If(empty, func() ggui.Widget {
			return widget.Text("할 일이 없습니다")
		}).Else(func() ggui.Widget {
			return widget.EachKeyed(visible, func(td *Todo) int { return td.ID }, todoRow)
		}),
	)
}

func todoRow(it widget.Item[*Todo]) ggui.Widget {
	td := ggui.Peek(it.Value)    // 키가 같으면 같은 포인터: 이름이 말하는 스냅샷
	editing := ggui.State(false) // 행의 로컬 상태: 소유자 없이 행과 함께 사라진다
	return widget.Row(
		ui.Checkbox(td.Done, ""),
		ggui.If(editing, func() ggui.Widget {
			return ui.TextField(td.Title).OnSubmit(func(string) { editing.Set(false) })
		}).Else(func() ggui.Widget {
			return widget.Tap(widget.TextOf(td.Title), func() { editing.Set(true) })
		}),
	)
}
```

토큰은 동적 의존을 가진 `Derived` 하나에만 나온다. 지금 코드(`examples/todo/model.go:76-91`)와 비교해 늘어난 것은 클로저 시그니처의 `t ggui.Tracker`와 읽기마다 한 글자다. `EachItem.Initial()`의 stale 함정(L-5)은 `ggui.Peek(it.Value)`라는 이름으로 드러난다.

### ④ 멀티 윈도우 / 백그라운드 고루틴에서 UI 갱신

```go
type Market struct {
	Price *ggui.StateValue[float64]
	Log   *ggui.StateValue[[]string]
}

func RunMarket(feed func(ctx context.Context, emit func(float64)), tail func(ctx context.Context, emit func(string))) error {
	m := &Market{Price: ggui.State(0.0), Log: ggui.State([]string(nil))}

	app := ggui.New(ggui.Config{Title: "시세"}, func(w *ggui.Window) ggui.Widget {
		return widget.Column(
			widget.Textf("현재가 %.2f", m.Price),
			ui.Button("상세 창", func() {
				w.App().OpenWindow(ggui.Config{Title: "상세"}, func(w *ggui.Window) ggui.Widget {
					return detail(w, m, tail)
				})
			}),
		)
	})

	// 앱 수명의 작업: 메인 창이 닫혀도 다른 창이 남아 있으면 계속 전달된다.
	go feed(app.Context(), func(p float64) {
		app.Post(func() { m.Price.Set(p) })
	})
	return app.Run()
}

func detail(w *ggui.Window, m *Market, tail func(ctx context.Context, emit func(string))) ggui.Widget {
	// 이 창 수명의 작업: 창이 닫히면 ctx 가 취소되고 늦게 도착한 Post 는 버려진다.
	go tail(w.Context(), func(line string) {
		w.Post(func() { ggui.Append(m.Log, line) })
	})
	ggui.Watch(w, m.Price, func(p float64) { w.SetTitle(fmt.Sprintf("상세 · %.2f", p)) })

	last := m.Log.Map(func(lines []string) string {
		if len(lines) == 0 {
			return "-"
		}
		return lines[len(lines)-1]
	})
	return widget.Column(widget.Textf("현재가 %.2f", m.Price), widget.TextOf(last))
}
```

`Post`의 수신자가 곧 수명이다. `app.Post`는 앱이 끝날 때까지, `w.Post`는 그 창이 닫힐 때까지 유효하다. "메인 창이 닫히면 조용히 드롭"(P-1)은 `w.Post`를 고른 경우에만 일어나고, 그 선택이 코드에 적혀 있다. `WithHost`와 `CurrentHost()`는 필요 없다.

---

## 3. 컴파일 타임 차단 증명

에러 메시지는 go1.27.4의 출력이다.

### 오용 1 — 빌더 안의 스냅샷 읽기 (R-1)

```go
func Header(count *ggui.StateValue[int]) ggui.Widget {
	return ggui.Component(func(sc ggui.Scope) ggui.Widget {
		a := widget.Text(fmt.Sprint("count: ", count.Get()))   // (a) 예전 습관
		b := widget.Text(fmt.Sprint("count: ", count.Get(sc))) // (b) Scope 를 Tracker 로
		return widget.Column(a, b)
	})
}

func Label(count, step *ggui.StateValue[int]) ggui.Widget {
	return ggui.View(count, func(n int) ggui.Widget {
		return widget.Text(fmt.Sprint(n, "/", step.Get())) // (c) View 가 따르지 않는 값
	})
}
```

```
(a) not enough arguments in call to count.Get
        have ()
        want (ggui.Tracker)
(b) cannot use sc (variable of interface type ggui.Scope) as ggui.Tracker value in argument to count.Get:
    ggui.Scope does not implement ggui.Tracker (missing method tracking)
(c) not enough arguments in call to step.Get
```

빌더의 유효 범위에 `Tracker` 값이 없으므로 추적 읽기를 쓸 방법이 없다. 올바른 코드는 `widget.Textf("count: %d", count)`와 `ggui.Combine(count, step, …)`이다.

### 오용 2 — 소유자 없는 `Effect` / `Watch` / `Async` / `Resource` / `OnCleanup` (R-3)

```go
var count = ggui.State(0)
var stop = ggui.Watch(count, func(n int) { println(n) })                        // (a) 패키지 수준

func NewModel() {
	ggui.Effect(func(fx ggui.EffectScope) { println(count.Get(fx)) })           // (b)
	ggui.Async(func(ctx context.Context) (int, error) { return 1, nil }, nil)    // (c)
	ggui.OnCleanup(func() {})                                                    // (d)
	ggui.Resource(count, func(ctx context.Context, n int) (int, error) { return n, nil }) // (e)
}

var bad = ggui.Derived(func(t ggui.Tracker) int {
	ggui.Watch(t, count, func(int) {})                                           // (f) Derived 안의 이펙트
	return count.Get(t)
})
```

```
(a) not enough arguments in call to ggui.Watch
        have (*ggui.StateValue[int], func(n int))
        want (ggui.Scope, ggui.Readable[T], func(v T))
(b) not enough arguments in call to ggui.Effect
(c) not enough arguments in call to ggui.Async
(d) undefined: ggui.OnCleanup
(e) not enough arguments in call to ggui.Resource
(f) cannot use t (variable of interface type ggui.Tracker) as ggui.Scope value in argument to ggui.Watch:
    ggui.Tracker does not implement ggui.Scope (missing method Context)
```

패키지 수준이나 `main`의 `Run` 이전에는 넘길 `Scope` 값이 존재하지 않는다. "패닉하는 것"과 "조용히 `Base`에 새는 것"의 구분이 사라지고 하나의 컴파일 에러가 된다. `Scope`가 있으면 프레임 루프도 있으므로 `Resource`·`Debounced`가 "`Root` 안인데 루프가 없어서" 패닉하는 경로도 없다.

### 오용 3 — `Watch` 콜백의 부수 추적 (R-2)

```go
func Autosave(sc ggui.Scope, draft *ggui.StateValue[string], enabled *ggui.StateValue[bool], write func(string)) {
	ggui.Watch(sc, draft, func(text string) {
		if enabled.Get() { // 지금은 여기서 enabled 까지 구독되어 토글만 해도 저장이 돈다
			write(text)
		}
	})
}
```

```
not enough arguments in call to enabled.Get
        have ()
        want (ggui.Tracker)
```

`Watch`의 `fn`은 `func(v T)`라 `Tracker`를 받지 않는다. 쓸 수 있는 읽기는 `enabled.Peek()`뿐이고, 그것은 구독하지 않는다. `enabled`도 따르고 싶다면 `ggui.Effect(sc, func(fx ggui.EffectScope) { … enabled.Get(fx) … })`로 의도를 적는다. 프로토타입 테스트 `TestWatchFollowsOnlyItsSource`가 `fn`이 읽은 값의 변경으로 다시 돌지 않음을 확인한다.

### 오용 4 — 워커 고루틴: 추적 읽기, 대상 없는 `Post`, 결과를 버리는 `Async` (R-5, P-1)

```go
func Load(sc ggui.Scope, query *ggui.StateValue[string], result *ggui.StateValue[[]string],
	search func(context.Context, string) ([]string, error)) {
	go func() {
		rows, _ := search(context.Background(), query.Get()) // (a) 워커의 추적 읽기
		ggui.Post(func() { result.Set(rows) })                // (b) 대상 없는 Post
		ggui.CurrentHost().Post(func() { result.Set(rows) })  // (c) 암묵 호스트
	}()
	ggui.Async(sc, func(ctx context.Context) ([]string, error) { return search(ctx, query.Peek()) }) // (d)
	ggui.Async(sc, func(ctx context.Context) ([]string, error) { return search(ctx, query.Peek()) },
		func(n int, err error) {})                                                                   // (e)
}
```

```
(a) not enough arguments in call to query.Get
(b) undefined: ggui.Post
(c) undefined: ggui.CurrentHost
(d) not enough arguments in call to ggui.Async
        have (ggui.Scope, func(ctx context.Context) ([]string, error))
        want (ggui.Scope, func(ctx context.Context) (T, error), func(v T, err error))
(e) in call to ggui.Async, type func(n int, err error) of func(n int, err error) {} does not match
    inferred type func(v []string, err error) for func(v T, err error)
```

워커는 `Tracker`를 얻을 길이 없어 구독할 수 없고, UI로 돌아가려면 수명이 정해진 대상(`sc`·`w`·`app`)을 지목해야 하며, `Async`의 결과는 반환값으로만 나가 타입이 맞는 `done`에 UI 스레드에서 전달된다.

**여기까지가 타입의 한계다.** 워커 클로저가 `result`를 붙잡아 `result.Set(rows)`를 직접 부르는 코드는 컴파일된다. 4.2절에서 다룬다.

### 오용 5 — 값 타입 `Store`, 포인터 상태의 `Field` (R-5)

```go
type Editor struct{ Title string }

func Value() {
	store := ggui.NewStore(Editor{}) // (a) 값 타입 모델
	_ = store
}

func Pointer() {
	store := ggui.NewStore(&Editor{})
	store.Update(func(e Editor) { e.Title = "x" })             // (b) 복사본을 고치는 Update
	_ = store.Select(func(e Editor) string { return e.Title }) // (c)
}
```

```
(a) in call to ggui.NewStore, type Editor of Editor{} does not match *M (cannot infer M)
(b) cannot use func(e Editor) {…} (value of type func(e Editor)) as func(m *Editor) value in argument to store.Update
(c) in call to store.Select, type func(e Editor) string of func(e Editor) string {…} does not match func(m *Editor) T
```

`Store[M]`이 `*M`만 받으므로 수정이 복사본에 떨어지는 코드를 쓸 수 없다.

포인터 상태의 `Field`(`ggui.State(&Form{}).Field(func(f **Form) *string { return &(*f).Name })`)는 컴파일 에러로 만들 수 없다. Go의 제약은 "포인터가 아닌 타입"을 표현하지 못한다(부정 제약이 없다). 대신 실수 자체를 없앤다. 렌즈의 쓰기는 부분(`U`)의 옛 값과 새 값을 비교하고, 다르면 전체의 동등성 검사를 거치지 않고 알린다. 지금은 전체를 `oldPtr == newPtr`로 비교해서 알림이 버려진다. 프로토타입 테스트 `TestFieldOnPointerStateNotifies`가 포인터 상태에서도 알림이 가는 것을 확인한다.

### 덤 — `Tween(0, d)`와 토큰 위조

```go
var progress = ggui.Tween(0, 300*time.Millisecond)
// int does not satisfy ggui.Float (int missing in ~float32 | ~float64)

type fakeTracker struct{}
func (fakeTracker) tracking() *int { return nil }
func Forge(count *ggui.StateValue[int]) int { return count.Get(fakeTracker{}) }
// fakeTracker does not implement ggui.Tracker (unexported method tracking)
```

---

## 4. Go 타입 시스템의 한계와 보완선

### 4.1 Go가 표현하지 못하는 것

컴파일러가 강제하는 것은 "값이 없으면 호출할 수 없다"뿐이다. 다음 네 가지는 Go에 없고, 남는 실수는 전부 여기서 나온다.

| Go에 없는 것 | 그래서 못 막는 것 |
| --- | --- |
| 수명·영역 타입(Rust의 lifetime, Haskell의 `ST s`) | 토큰을 콜백 밖으로 들고 나가기, 안쪽 경계에서 바깥 `Scope` 쓰기 |
| 제로값 없는 타입 | `count.Get(nil)`, `struct{ ggui.Tracker }{}`로 토큰 위조 |
| 클로저 캡처 제한(`Send`/`Sync`), 고루틴 친화성 | 워커가 붙잡은 시그널에 쓰기 |
| 순수성·불변성 타입, 부정 제약 | `Derived` 안의 쓰기, `items.Peek()[0].Name = …`, 포인터 `T` 금지 |

### 4.2 남는 실수와 보완선

아래 다섯 코드는 모두 컴파일된다(프로토타입에서 `go vet` 통과를 확인했다).

```go
func Limits(sc ggui.Scope, count *ggui.StateValue[int], on *ggui.StateValue[bool]) ggui.Widget {
	_ = count.Get(nil)                                                    // 1
	go func() { count.Set(1) }()                                          // 2
	_ = ggui.Derived(func(t ggui.Tracker) int { count.Set(2); return 0 }) // 3
	return ggui.If(on, func() ggui.Widget {
		ggui.Watch(sc, count, func(int) {})                               // 4
		return widget.Text(fmt.Sprint(count.Peek()))                      // 5
	})
}
```

| # | 실수 | 보완선 | 비용 | 프로토타입 |
| --- | --- | --- | --- | --- |
| 1 | 위조한 토큰(`nil`, 임베딩) | `Get`이 nil을 검사해 첫 실행에서 패닉. 메시지가 고칠 방법을 말한다. gglint: 능력 인자에 `nil` 리터럴(staticcheck SA1012가 `nil` context를 잡는 것과 같은 모양) | nil 비교 1회 | 검증 |
| 1' | 탈출한 `Tracker`(끝난 계산의 토큰으로 읽기) | 토큰의 계산이 실행 중인지(`running`) 검사해 패닉 | 불리언 1회 | 검증 |
| 2 | 오프스레드 쓰기 | **턴 검사**: 쓰기가 이펙트에 닿을 때 그 런타임이 "루프가 돌고 있고 UI 턴 밖"이면 패닉. goid 없이 상시 켜진다. 프레임과 정확히 겹친 쓰기는 `-race`가 잡는다. gglint: `go` 문의 함수 리터럴과 `Async`의 `work` 안에 어휘적으로 있는 `Set`/`Update` | atomic load 2회 | 검증 |
| 3 | `Derived` 안의 쓰기 | 지금처럼 런타임 패닉(런타임의 `deriving` 카운터) | 정수 비교 1회 | 미검증 |
| 4 | 바깥 `Scope` 포획 | 런타임이 "지금 빌드 중인 경계"를 포인터 하나로 들고, `Effect`·`Watch`·`Async`·`OnCleanup`이 받은 `Scope`가 그것과 다르면 패닉. 그 코드 경로의 첫 실행에서 결정적으로 잡힌다 | 포인터 비교 1회 | 검증 |
| 5 | 빌더의 `Peek()` | 막지 않는다. 지금은 `Get()`이라는 기본 동작이 조용히 틀렸고, 이제는 스냅샷이라고 적어야만 스냅샷이 된다. 원하면 gglint: 빌더 리터럴 안의 `Peek()` 경고 | 0 | — |
| 6 | 얕은 변경, 순환 의존 | 지금과 같다(D1 밖) | — | — |
| 7 | 끝난 `Scope` 사용 | 실수로 치지 않는다. 취소된 `context`처럼 무동작: `Effect`는 돌지 않고 `Post`는 버려진다 | — | 검증 |

"UI 턴"은 프레임 루프가 사용자 콜백(입력 핸들러, 이펙트, 레이아웃·페인트, `Post`된 함수)을 실행하는 구간이다. 앱의 모든 정상적인 쓰기는 그 안에서 일어난다. 턴 검사는 워커가 UI가 쉬는 동안 쓰는 경우를 잡는데, UI는 대부분의 시간을 쉬므로 실제 버그의 대부분이 여기에 해당한다. `Probe`는 테스트 고루틴이 프레임 사이에 직접 쓰는 것이 정상이라 턴 검사에서 빠지고, 테스트에서는 `-race`가 그 자리를 맡는다.

4번에 대해: 가지(`If`·`Keyed`·`View`·행)는 수명 경계인데 `Scope`를 주지 않으므로, 바깥 `sc`를 붙잡아 쓰면 가지가 바뀔 때마다 `Watch`가 쌓인다. 주변 소유자 방식에는 없던 실수이고, 이 제안이 새로 만드는 유일한 함정이다. 그래서 디버그 빌드가 아니라 상시 검사로 두었다. 패닉 메시지는 "`ggui.Component`로 감싸 이 경계의 Scope를 받으라"고 말한다. 핸들러에서 `ggui.Watch(sc, …)`를 부르는 것은 빌드 중이 아니므로 허용된다.

린트 세 개는 모두 함수 리터럴 하나 안에서 끝나는 어휘적 규칙이다. 토큰이 문맥을 시그니처에 드러냈기 때문에 가능하다. 지금 구조에서 "이 `Get()`이 빌더 안인가"를 린트로 판정하려면 호출 그래프를 따라가야 하고, 헬퍼 함수 한 단계만 거쳐도 놓친다.

### 4.3 goid는 어디까지 빠지는가

`internal/reactive/scope.go`의 goroutine별 상태 가운데 의미론을 담는 것은 `listener`(누가 구독하는가), `owner`(누가 소유하는가), `building`(빌더 안인가), `measuring`(어느 레이아웃이 읽는가)이다.

- `listener` → `Tracker` 인자. `Get(t)`는 `t`의 계산을 직접 구독시킨다.
- `owner`, `memory` → `Scope` 인자.
- `building` → 필요 없다. 빌더는 읽을 수 없다.
- `measuring` → `Layout(c, env)`의 `env`와 `Paint(dst, r)`의 `dst`가 `Tracker`를 구현하게 하면 `prop.Get(env)`로 대체된다. 커스텀 위젯의 `d.needle.Get()`(`examples/custom/dial.go:53`)은 `d.needle.Get(env)`가 된다. **이 부분은 프로토타입에 없다.**
- `stateGen`·`layoutGen`·`onWrite` 등 → 쓰기가 닿는 구독자의 런타임에서 얻는다.
- UI 스레드 검사 → 턴 검사로 대체.

남는 걸림돌은 하나다. `reactive.AutoID()`는 위젯 **생성자**가 주변 소유자에서 "몇 번째로 만들어졌는가"를 얻어 위치 기반 identity를 만든다. 생성자는 토큰을 받지 않으므로 이것만은 goroutine별 상태(또는 마운트 때 `Env` 경로로 identity를 주는 재설계)가 필요하다. 이는 위젯 identity의 결정(L-5와 같은 영역)이라 D1에서 정하지 않는다. 그때까지 goid는 "빌드 중 AutoID" 한 곳에만 남고, 추적·소유·스레드 판정에서는 빠진다. wasm처럼 goid가 프로세스 전체에 하나인 플랫폼에서도 의미론이 같아진다.

---

## 5. 대안과의 비교

- **대안 A — 전면 토큰.** 모든 읽기·쓰기가 토큰을 받는다: `count.Read(tr)`, `count.Set(ui, v)`. 핸들러와 모든 빌더가 토큰을 받는다(`ui.Button("+", func(ui ggui.UI) { … })`).
- **대안 B — 암묵 `Get()` + 런타임 패닉 + gglint.** 지금 구조를 유지하고, 빌더 안의 `Get()`을 상시 패닉으로 올리고 분석기를 쓴다.

| | 본 제안 | 대안 A: 전면 토큰 | 대안 B: 암묵 + 패닉 + 린트 |
| --- | --- | --- | --- |
| **장황함** | 토큰은 `Derived`·`Effect`·`Reactive` 콜백 안의 읽기와 `Effect`/`Watch`/`Async` 호출, `Component` 시그니처에만. 예제 기준 읽기·쓰기 약 480곳 중 약 36줄. 고정 의존 파생값은 지금보다 짧다 | 약 480곳 전부 + 모든 핸들러·빌더 시그니처 | 0 (지금과 같다) |
| **컴파일 안전성** | R-1, R-2, R-3, 값 `Store`, `Tween` 추론, 대상 없는 `Post`는 컴파일 에러. 오프스레드 쓰기·바깥 Scope 포획·토큰 위조/탈출은 상시 런타임 검사 | 본 제안 + 오프스레드 **쓰기**까지 컴파일 에러. 포획·위조·탈출은 A도 못 막는다(4.1절의 이유가 같다) | 없음. 전부 런타임 또는 린트. 린트는 호출 그래프가 필요해 헬퍼 너머를 놓치고, 패닉은 그 코드 경로가 실행돼야 난다 |
| **goid 의존성** | 추적·소유·스레드 판정에서 제거. 생성 시점 AutoID 한 곳에 남음(4.3절) | 같다. AutoID 문제는 그대로 | 필수. 의미론 전체가 goroutine별 상태 위에 있고, `runtime.g` 오프셋 스캔과 `scopes sync.Map` 누수(C-3, R-5)가 남는다 |
| **학습 곡선** | 개념 둘(`Tracker`, `Scope`)과 규칙 하나("능력이 첫 인자", `context`와 같다). "어디서 읽기가 추적되는가"를 외울 필요가 없다. 타입이 말한다 | 개념 셋, 규칙은 가장 단순하지만 첫 화면부터 모든 줄에 토큰이 있다 | 시작은 가장 쉽다. 대신 "`Reactive`는 추적, `View(r, build)`는 `r`만, `Component`/`If`/`Keyed`는 비추적, `Watch`의 `fn`은 추적, `Follow`의 `fn`은 비추적"을 외워야 하고, 틀리면 조용히 멈춘 UI로 배운다 |
| **상시 런타임 비용** | 읽기당 인터페이스 호출 1회 + 불리언 1회(대신 goid 조회와 `sync.Map`/`atomic` 조회가 빠진다). 측정하지 않았다 | 같다 | goid 조회(읽기·쓰기·생성마다) |

A를 고르지 않은 이유는 수치다. 쓰기(318곳)는 읽기(93줄)의 3배가 넘고 대부분 핸들러 안에 있다. A는 그 전부와 모든 핸들러 시그니처에 토큰을 물리고, 본 제안보다 더 얻는 것은 오프스레드 쓰기의 컴파일 타임 차단 하나다. 그 실수는 턴 검사가 UI가 쉬는 동안의 쓰기를 상시 잡고, 프레임과 겹친 쓰기는 `-race`가 잡는다. 요구사항("장황하지 않게")에 비추어 이 교환은 맞지 않는다고 판단했다. 다만 A의 쓰기 토큰은 본 제안 위에 나중에 덧붙일 수 있는 방향이라, 오프스레드 쓰기를 반드시 컴파일 타임에 막아야 한다고 판단되면 그때 추가할 수 있다.

B를 고르지 않은 이유: B는 실수를 컴파일 타임에 하나도 막지 못하므로 요구사항의 절반을 포기한다. 그리고 R-3의 누수와 C-3의 goid 취약성은 주변 상태라는 구조에서 나오는 것이라 패닉을 더해도 남는다.

---

## 6. 검증 상태와 결정이 필요한 것

**프로토타입으로 확인한 것** (go1.27.4, `go test -race`, 테스트 12개)

- 1.2절의 타입과 2절의 네 시나리오가 컴파일된다. 제네릭 메서드(`count.Map`, `store.Select`, `form.Field`, `email.Map`) 포함.
- 3절의 오용이 적힌 에러로 컴파일에 실패한다.
- 소유자 없이 만든 `Derived`는 마운트된 위젯이 읽는 동안만 소스를 구독하고, 그 위젯의 Scope가 끝나면 구독을 놓으며, 그 뒤에 읽어도 최신 값을 준다.
- nil·탈출 `Tracker`, 바깥 `Scope` 포획, UI 턴 밖 쓰기가 각각 패닉한다. `Post`로 넘긴 쓰기는 통과한다.
- `Async`의 `ctx`가 언마운트로 취소되고 `done`이 불리지 않는다. 끝난 `Scope`에 건 `Effect`와 `Post`는 실행되지 않는다.
- 추적·소유·턴 판정에 goroutine id를 쓰지 않는다(프로토타입에 goid가 없다).

프로토타입 위치: `/private/tmp/claude-501/s/087123042699/scratchpad/d1` (임시 디렉터리라 정리될 수 있다).

**확인하지 못한 것**

- 실제 `internal/reactive`의 스케줄러(`stateCheck`, 프레임 페이즈, `Runtime.Related`)에 관찰 기반 `Derived`를 넣는 작업. 프로토타입의 알고리즘은 버전 비교만 쓰는 단순한 것이다.
- `Env`·`Canvas`를 `Tracker`로 쓰는 레이아웃·페인트 경로, `property` 패키지의 `BindX`.
- 성능. `Get(t)`가 goid 조회보다 싸리라고 예상하지만 재지 않았다.
- `Derived` 안의 쓰기 검사, `Debounced`, `Remember(sc, …)`, `Tween`/`Spring`의 소유자 없는 구현.
- `examples/` 전체의 이행. 약 36줄이라는 수는 `.Get()` 93줄을 손으로 분류한 추정이다(핸들러·액션 약 55줄, 추적 계산 약 36줄, 빌더 2~3줄).

**결정이 필요한 것**

1. **가지 빌더에 `Scope`를 줄 것인가.** 제안은 "주지 않는다, `Component`로 감싼다, 바깥 포획은 상시 패닉"이다. 반대 선택(`If(cond, func(sc ggui.Scope) ggui.Widget)`)은 이름 가리기(shadowing)로 바깥 포획이 자연히 줄지만 모든 가지 클로저에 13자가 붙고 `ggui.View(label, widget.Text)` 같은 포인트 프리 호출이 깨진다. 권고는 제안대로다.
2. **AutoID를 어디서 줄 것인가**(4.3절). goid를 완전히 없앨지를 정한다.
3. **오프스레드 쓰기를 컴파일 타임에 막아야 하는가.** 그렇다면 대안 A의 쓰기 토큰을 추가해야 하고, 핸들러 시그니처가 전부 바뀐다. 권고는 턴 검사 + `-race`로 두는 것이다.

**이행 순서 제안**

1. `internal/reactive`: 관찰 기반 `Derived`, `Get(Tracker)`/`Peek()`, 턴 검사. 기존 `graph_fuzz_test.go`를 새 API로 옮겨 구독·해제·재계산의 상태 전이를 퍼징한다(누수 검사는 "모든 관찰자가 사라진 뒤 소스의 구독자 맵이 비어 있다"는 불변식으로 넣는다).
2. `Scope` 인터페이스와 `Effect`/`Watch`/`Async`/`Resource`, 루트 빌더 시그니처. `Root`, `CurrentScope`, `CurrentHost`, `UIThread`, `WithHost` 삭제.
3. 위젯 마운트를 전부 lazy로(R-3), `Env`/`Canvas`의 `Tracker` 구현.
4. 예제·문서 이행. `.Get()` 컴파일 에러를 따라가며 `Get(t)`/`Peek()`를 정하고, 그 과정에서 드러나는 빌더 안의 읽기(`examples/create/main.go:395, 400` 등)가 실제 R-1 버그인지 확인한다.
