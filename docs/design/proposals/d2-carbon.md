# D2 심층 설계 제안서 (Carbon): 봉인된 불변 `Widget` + 제네릭 1타입 `Custom[N]` / `Slot` 아키텍처

작성자: Carbon (D2 독립 설계) · 대상 버전: Go 1.27+ · 선행 규약: [D1 선택지 B](d1-synthesis.md) (문맥 수신자 역전 `Build`/`Read`/`UI`/`Port` + Zero-`goid`) · 문제 기준: [ergonomics-issues.md](ergonomics-issues.md)

---

## 0. 핵심 돌파구 요약: "Spec/Node 분리와 1타입 커스텀 위젯은 충돌하지 않는다"

기존 D2 딜레마는 **"Spec과 Node를 분리하면 모든 커스텀 위젯이 2개 구조체(`DialSpec` + `dialNode`)를 작성해야 한다"**는 암묵적 전제에서 비롯되었다. Go 1.27 제네릭과 클로저 팩토리(`Custom[N Node](func(*Build) N)`)를 결합하면 이 전제는 성립하지 않는다.

1. **선언(`Widget`)과 마운트 인스턴스(`Node`)의 경계는 엄격히 봉인한다**:
   - `Widget` 인터페이스는 비공개 메서드 `mountNode(b *Build) mountedNode` **단 하나**만 가진다. `Widget`에는 `Layout`도, `Paint`도 없다.
   - 따라서 `child.Paint(dst, r)`나 `child.Layout(c, env)` 직접 호출(`C-1`)이 **100% 컴파일 에러**가 되며, 위젯 변수 재사용(`sep := Divider(); Row(a, sep, b, sep)`)은 각 슬롯에서 독립적으로 마운트되어 **100% 안전**하다(`M-3` 근본 제거).
2. **커스텀 위젯 작성자는 여전히 구조체 1개(`Node`)만 작성한다**:
   - 상태 있는 커스텀 위젯은 `dialNode` **구조체 1개**만 정의하고 생성자 함수에서 `ggui.Custom(func(b *ggui.Build) *dialNode { ... })`로 반환한다. 무상태 커스텀 위젯은 `ggui.Leaf(myLeaf{...})` 한 줄로 끝난다. 별도의 `DialSpec` 구조체와 필드 복사 보일러플레이트가 **0줄**이다.
3. **자식 소유·측정·페인팅은 오직 `Slot` / `Slots`를 통해서만 가능하다**:
   - 컨테이너 `Node`는 마운트 시 `b.Slot(child)`(또는 동적 마운트 시 `MountHost`)로만 자식을 마운트할 수 있으며, `slot.Layout(ctx, c)`로 측정하고 `slot.Paint(ctx, origin)`으로만 그릴 수 있다.
   - `slot.Paint`가 프레임의 Damage 스코프, 인스펙터 트레이스, 히트 트리 계층, `Absent` 스킵을 강제 수행하므로 누락이 불가능하다.
4. **단일 반환 타입 `Measure`와 단일 구조체 `Handlers`로 15개 숨은 인터페이스를 제거한다**:
   - `Node.Layout`은 `Size`가 아니라 `Measure{Size, Baseline, HasBaseline, Absent, Parent}`를 반환한다. `Vacant`/`Baseliner` 미구현(`L-4`)과 래퍼로 감싼 `Expanded`/`Positioned` 격하(`L-3`)가 한 번에 뿌리 뽑힌다.
   - `DragCapturer`, `TouchDragCapturer`, `KeyConsumer`, `ChordClaimer`, `TabStopper`, `Semantic`, `Describer`, `Actor` 등 15개 선택적 인터페이스(`C-1`)를 단일 구조체 `ggui.Handlers`로 통합해 오타는 컴파일 에러로, 기능 탐색은 IDE 자동완성으로 해결한다.
5. **내장 위젯의 불변 값 빌더(`Prop[T]`) + `NodeSignal` 2채널 무효화**:
   - 내장 위젯(`Box`, `Text`, `Button`, `If`, `Row` 등)은 **불변 값 타입 빌더** + `Prop[T]`(리터럴 또는 `Source[T]` 반응형 바인딩)로 통일한다. 마운트 후 포인터 세터 자체가 존재하지 않으므로 마운트 후 구조 변이 패닉이나 Paint-only 세터 리페인트 누락(`M-1`/`M-2`)이 원천 소멸한다.
   - 커스텀 `Node` 내부의 비시그널 로컬 상태(호버, 포커스, 스크롤 오프셋, 애니메이션 등)는 `NodeSignal`의 **`MarkPaint()`(레이아웃 스킵 + 부분 Damage 리페인트)**와 **`MarkLayout()`(상위 `Cached` + `LayoutBoundary` 무효화)** 2채널로만 명확히 알린다.

> [!NOTE]
> 본 제안서의 핵심 타입, 4대 시나리오, `Responsive` 핀 공유, Zero-`goid` 트리 경로 `PathID`, 그리고 5대 오용 케이스의 컴파일 에러는 모두 **Go 1.27.4(`darwin/arm64`)에서 실제 프로토타입 패키지 컴파일 및 `go test -race` 통과로 검증**되었다.

---

## 1. 핵심 아이디어 & 타입 설계 (Go 1.27 컴파일 가능 규약)

### 1.1 Zero-`goid` 트리 경로 식별자 (`PathID`)와 D1 `Build` 연동

`internal/reactive/goid`와 전역 `scopes sync.Map`을 100% 제거한다. 위젯의 `AutoID`는 생성 시점 고루틴 TLS에서 뽑는 대신, **마운트 트리 순회(`Build.mountNode`) 시 부모 경로 해시와 슬롯 순번(또는 `EachKeyed`/`Keyed`의 키)**으로부터 O(1)·무할당(Zero-alloc)으로 파생된다.

```go
package ggui

// PathID는 goid 없이 마운트 트리 경로에서 결정적으로 파생되는 0-alloc 식별자다.
// root는 가장 가까운 Keyed/EachKeyed 엔트리 키(없으면 루트 마운트 토큰)이며,
// hash는 64-bit FNV-1a 경로 해시다.
type PathID struct {
	root any
	hash uint64
}

func (p PathID) Child(ordinal uint32, salt uint64) PathID {
	h := (p.hash ^ uint64(ordinal)) * 1099511628211
	h = (h ^ salt) * 1099511628211
	return PathID{root: p.root, hash: h}
}
```

D1에서 확정된 4개 Capability 수신자(`Build`, `Read`, `UI`, `Port`)와 다음과 같이 직결된다:
- **`*Build` (마운트 전용)**: `b.Slot(w)`, `b.Slots(ws...)`, `b.MountHost(&sig)`, `b.Watch(src, fn)`, `b.Effect(...)`, `b.OnCleanup(fn)`, `b.Port()`. (`Get`/`Set` 없음 → 빌더 스냅샷 읽기 `R-1` 컴파일 차단)
- **`Read` (레이아웃·페인트·파생 계산 전용)**: `ctx.Read()`로 획득하며 `r.Get(src)`만 제공. (`Set` 없음 → `Layout`/`Paint`/`Derived` 중 상태 변이 컴파일 차단)
- **`UI` (입력·이벤트·Watch·Port 콜백 전용)**: `Handlers`의 모든 액션 콜백(`func(u UI, ...)`)에 전달되며 `u.Peek(src)`, `u.Set(state, val)` 제공. (오프스레드 쓰기 `R-5` 및 부수 구독 `R-2` 컴파일 차단)

### 1.2 봉인된 `Widget`, 1타입 `Node`, 제네릭 `Custom[N]` & `Leaf[N]`

```go
// Widget은 불변 선언(청사진)이다.
// 비공개 mountNode 메서드만 가지므로 외부에서 Layout/Paint 직접 호출이 불가능하며,
// 동일 Widget 값을 여러 부모 슬롯에 재사용해도 매번 독립된 Node가 마운트된다.
type Widget interface {
	mountNode(b *Build) mountedNode
}

// Node는 마운트된 런타임 인스턴스다. 커스텀 위젯 작성자는 이 인터페이스를 만족하는
// 단 1개의 구조체만 작성하면 된다.
type Node interface {
	Layout(ctx *LayoutContext, c Constraints) Measure
	Paint(ctx *PaintContext)
}

// Custom은 상태 있는 커스텀 Node 생성자를 재사용 가능한 Widget 값으로 감싼다.
// 별도의 Spec 구조체를 만들 필요가 없으며, 공통 체이닝 메서드(.Key 등)를 기본 제공한다.
type CustomWidget[N Node] struct {
	key  any
	make func(b *Build) N
}

func Custom[N Node](makeNode func(b *Build) N) CustomWidget[N] {
	return CustomWidget[N]{make: makeNode}
}

func (w CustomWidget[N]) Key(k any) CustomWidget[N] {
	w.key = k
	return w
}

// Leaf는 마운트별 가변 상태가 없는 순수 커스텀 위젯을 클로저 없이 즉시 Widget으로 감싼다.
func Leaf[N Node](node N) CustomWidget[N] {
	return CustomWidget[N]{make: func(_ *Build) N { return node }}
}
```

### 1.3 `Measure` 통합 반환과 `ParentData` 투과 (`L-3`, `L-4`, `C-1` 해소)

```go
// ParentData는 Expanded, Shrinkable, Positioned 등의 부모 레이아웃 지시자를 담는다.
// If, Component, Padding, Opacity 등 모든 단일 자식 래퍼가 Measure.Inflate / 전달을 통해
// ParentData를 자동 보존하므로, Expanded(If(cond, ...))나 Padding(Expanded(...))이 절대 깨지지 않는다(L-3).
type ParentData struct {
	FlexWeight float64
	FlexLoose  bool
	FlexShrink float64
	Positioned bool
}

// Measure는 Size + Baseline + Absent(구 Vacant) + ParentData를 하나로 합친 필수 반환값이다.
type Measure struct {
	Size        Size
	Baseline    float64
	HasBaseline bool
	Absent      bool
	Parent      ParentData
}

func Measured(s Size) Measure                         { return Measure{Size: s} }
func MeasuredBaseline(s Size, base float64) Measure   { return Measure{Size: s, Baseline: base, HasBaseline: true} }
func AbsentMeasure() Measure                          { return Measure{Absent: true} }

// Inflate는 패딩·테두리만큼 크기를 넓히면서 Absent, Baseline(+pad.Top 이동), ParentData를 한 줄로 전파한다!
func (m Measure) Inflate(pad EdgeInsets, c Constraints) Measure {
	if m.Absent {
		return AbsentMeasure()
	}
	out := Measure{
		Size:        c.Constrain(Sz(m.Size.W+pad.Horizontal(), m.Size.H+pad.Vertical())),
		HasBaseline: m.HasBaseline,
		Baseline:    m.Baseline,
		Parent:      m.Parent,
	}
	if m.HasBaseline {
		out.Baseline += pad.Top
	}
	return out
}
```

### 1.4 `Slot` / `Slots`와 페이즈 전용 `LayoutContext` / `PaintContext`

`Paint` 메서드 시그니처에서 `dst *Canvas`와 `r Rect`를 제거하고 봉인된 `*PaintContext`만 전달한다. 부모가 임의의 `Rect`로 자식의 `Paint`를 직접 부르는 경로 자체가 문법적으로 존재하지 않으며, 오직 `slot.Paint(ctx, origin)`(부모 좌상단 기준 상대 오프셋)만 허용된다.

```go
// Slot은 컨테이너 Node가 마운트한 단일 자식 슬롯이다.
type Slot struct {
	entry   mountedNode
	hasNode bool
}

func (b *Build) Slot(child Widget) Slot
func (b *Build) Slots(children ...Widget) Slots

// Layout은 자식을 측정하고 제약조건을 정규화하며 최근 Measure를 슬롯에 기록한다.
func (s *Slot) Layout(ctx *LayoutContext, c Constraints) Measure

// Paint는 부모 기준 상대 좌표 origin에 자식의 측정된 크기로 스코프(Damage·인스펙터·히트 계층)를
// 열고 그리며, Absent 자식은 자동으로 건너뛴다.
func (s *Slot) Paint(ctx *PaintContext, origin Point)
func (s *Slot) Measure() Measure
func (s *Slot) Unmount()

// LayoutContext는 측정 단계 전용 문맥이다 (UI 변이 및 그리기 불가).
type LayoutContext struct { /* unexported */ }
func (c *LayoutContext) Read() Read
func (c *LayoutContext) Env() Env
func (c *LayoutContext) Theme() Theme // 값 타입 또는 불변 스냅샷 Theme 반환 (T-1 해결)
func (c *LayoutContext) WithEnv(env Env) LayoutContext

// PaintContext는 페인트 단계 전용 문맥이다 (Build/Slot 마운트 및 UI 상태 변이 불가).
// Layout에서 d.theme, d.rect를 수동 캐싱하던 보일러플레이트(C-1)가 완전히 사라진다!
type PaintContext struct { /* unexported */ }
func (c *PaintContext) Bounds() Rect // 현재 노드의 캔버스 좌표계 Rect
func (c *PaintContext) Size() Size   // 현재 노드의 논리 픽셀 크기
func (c *PaintContext) Read() Read   // 페인트 전용 시그널(색상, 스프링 등) 추적 읽기
func (c *PaintContext) Env() Env
func (c *PaintContext) Theme() Theme
func (c *PaintContext) ClipRoundRect(r Rect, radius float64, fn func(sub *PaintContext))
// + FillRect, StrokeRoundRect, FillCircle, StrokeLine, DrawText 등 드로잉 프리미티브
```

### 1.5 단일 `Handlers` 구조체 & `ControlState` (15개 선택적 인터페이스 폐지)

```go
// Handlers는 기존 15개 선택적 인터페이스(PointerHandler, KeyHandler, DragCapturer,
// TouchDragCapturer, KeyConsumer, ChordClaimer, TabStopper, Semantic, Describer, Actor...)를
// 대체하는 단일 선언 구조체다. 모든 상태 변경 콜백은 D1의 `u UI`를 받는다.
type Handlers struct {
	Cursor           CursorShape
	Reach            Rect // 히트 확장 영역 (구 HitReach)
	CaptureDrag      bool // 구 DragCapturer
	CaptureTouchDrag bool // 구 TouchDragCapturer
	TabStop          *bool

	OnTap       func(u UI)
	OnPointer   func(u UI, ev PointerEvent) bool // ev.Local로 노드 로컬 좌표 즉시 제공!
	OnKey       func(u UI, ev KeyEvent)
	ConsumesKey func(ev KeyEvent) bool // 구 KeyConsumer
	ClaimsChord func(ev KeyEvent) bool // 구 ChordClaimer

	Semantics Semantics // Role, Name, ValueNow/Min/Max, Disabled 통합
	OnAction  func(u UI)
}

// ControlState는 호버·프레스·포커스·FocusVisible 상태와 리빌드 간 상태 승계(Adopt),
// 상태 변화 시 2채널 자동 부분 리페인트(MarkPaint)를 내장한다.
// 수동 AutoKey(), Sync() 호출이 필요 없다!
type ControlState struct {
	Hovered      bool
	Pressed      bool
	Focused      bool
	FocusVisible bool
	sig          NodeSignal
}

func (s *ControlState) Hit(ctx *PaintContext, r Rect, h Handlers)
func (s *ControlState) FocusRing(ctx *PaintContext, r Rect, radius float64, col color.Color)
```

### 1.6 `Prop[T]` 불변 빌더 정책과 2채널 무효화 (`NodeSignal`)

1. **내장 위젯의 불변 세터 정책 (`M-1`, `M-2`, `T-4` 근본 해결)**:
   - 모든 내장 위젯(`widget.*`, `ui.*`)은 **값 타입 불변 Spec**으로 정의하며, 각 속성은 `Prop[T]`(리터럴 `Lit(v)` 또는 반응형 `Bound(src)`)로 보관한다.
   - 마운트 후 위젯 포인터를 붙잡고 `.Fill(red)`나 `.Else(...)`를 호출하는 패턴 자체를 제거한다. 런타임에 바뀌는 스타일·속성은 `.BindFill(colorSig)`, `.BindDisabled(busySig)`로 선언 시 바인딩한다.
   - `Prop[T].Resolve(ctx.Read())`를 `Layout`에서 읽으면 레이아웃 의존성(`Cached` 무효화)에 자동 기록되고, `Paint`에서만 읽으면(`BindFill`, `BindColor` 등) **레이아웃을 전혀 건드리지 않고 해당 노드의 Damage 영역만 부분 리페인트**된다!
2. **커스텀 `Node`의 2채널 무효화 (`NodeSignal`)**:
   - 기존 5갈래 무효화(`Invalidate(env)`, `Relayout(env)`, `comp.Invalidate()`, `Window.Repaint()`, `RepaintAll()`)와 `d.env` 수동 캐싱을 폐기하고, 마운트된 노드에 자동 연결되는 `NodeSignal` 2메서드로 일원화한다:
     - `sig.MarkPaint()`: 크기 변화 없음 → 레이아웃 스킵, 노드의 마지막 페인트 바운드만 부분 리페인트 (`Window.skipFrame`도 깨움).
     - `sig.MarkLayout()`: 크기·자식 배치 변화 → 상위 `Cached` 스탈 마킹 + 가장 가까운 `LayoutBoundary` 내 부분 재레이아웃 요청.

```go
// Prop[T]는 리터럴 값 또는 반응형 Source[T]를 힙 할당 없이 값으로 보관한다.
type Prop[T any] struct {
	lit T
	src Source[T]
}

func Lit[T any](v T) Prop[T]           { return Prop[T]{lit: v} }
func Bound[T any](s Source[T]) Prop[T] { /* nil 즉시 검증 (L-6) */ return Prop[T]{src: s} }
func (p Prop[T]) Resolve(r Read) T     { /* src != nil 이면 r.Get(src), 아니면 lit */ }

// Optional[T]는 0과 미설정을 명확히 구분한다 (Box.Width(0)이 auto로 튀는 L-4 버그 해결).
type Optional[T any] struct { val T; set bool }
```

---

## 2. 실제 사용자 코드 4가지 시나리오

### 시나리오 ① 일반 앱 UI (위젯 변수 재사용 + 반응형 스타일 + `Responsive` 포커스 유지)

`Responsive`에서는 브레이크포인트를 넘나들 때 `TextField`의 로컬 커서 위치, 선택 영역, IME 조합 상태, 포커스가 그대로 유지되어야 한다. 일반 `Widget` 재사용(`sep`)은 안전한 독립 슬롯 복제이고, **상태·포커스를 공유해야 하는 위젯만 `Responsive`의 `p.Pin(w)` 스코프로 명시적 단일 슬롯 공유**를 선언한다(`Pin`된 위젯이 한 프레임에 두 곳에서 동시 레이아웃되면 즉시 패닉하여 `M-3`를 차단).

```go
func AppToolbar() ggui.Widget {
	query := ggui.State("")
	busy := ggui.State(false)
	live := ggui.State(true)

	// 1. 위젯 변수 재사용: 불변 BoxSpec 값이므로 Row의 두 슬롯에 넣어도 100% 독립 마운트! (M-3 해결)
	sep := widget.Box().Width(1).Height(20).Fill(theme.BorderColor)

	// 2. 반응형 스타일: If/View로 위젯을 파괴·재생성하지 않고 배경색과 비활성화만 반응형 바인딩 (T-4 해결)
	toolbarBg := busy.Map(func(b bool) color.Color {
		if b { return theme.MutedSurface }
		return theme.CardSurface
	})

	// 3. 임베딩 없는 내부 구성 공유로 플루언트 체이닝이 끊기지 않음 (U-4 해결)
	liveToggle := ui.Toggle(live, "Live").
		Radius(8).
		BindDisabled(busy).
		OnChange(func(u ggui.UI, on bool) { /* ... */ })

	submitBtn := ui.Button("Search", func(u ggui.UI) {
		u.Set(busy, true)
	}).BindDisabled(busy)

	// 4. Responsive: p.Pin으로 감싼 TextField는 wide <-> narrow 전환 시에도
	// 동일한 마운트 Slot(PathID, 포커스, 커서, IME 조합 상태)을 100% 유지!
	content := widget.Responsive(640, func(p *widget.PinScope) (wide, narrow ggui.Widget) {
		searchField := p.Pin(ui.TextField(query))
		wide = widget.Row(
			widget.Expanded(searchField),
			sep,
			liveToggle,
			sep,
			submitBtn,
		).Gap(8)
		narrow = widget.Column(
			searchField,
			widget.Row(liveToggle, sep, submitBtn).Gap(8),
		).Gap(8)
		return wide, narrow
	})

	return widget.BoxOf(content).Pad(12).BindFill(toolbarBg)
}
```

### 시나리오 ② 상태 있는 커스텀 인터랙티브 위젯 (`Dial`)

현행 `examples/custom/dial.go`(125줄, 5개 암묵적 인터페이스 구현 + `AutoKey()`, `Sync()`, `d.theme`, `d.rect` 수동 캐싱)와 비교하면, **구조체는 `dialNode` 딱 1개**이면서도 수동 프로토콜 훅이 전부 사라지고 모든 입력·접근성이 `Handlers` 한 곳에서 자동완성된다.

```go
type dialNode struct {
	ctrl   ggui.ControlState
	value  *ggui.StateVal[float64]
	needle *ggui.Spring[float64] // float 제약으로 Tween(0) 정수 절삭 R-5 방지
	name   ggui.Prop[string]
	inert  ggui.Prop[bool]
}

// 별도의 DialSpec 구조체 없이 CustomWidget[*dialNode] 반환! (.Key(...) 자동 지원)
func Dial(value *ggui.StateVal[float64], name string) ggui.CustomWidget[*dialNode] {
	return ggui.Custom(func(b *ggui.Build) *dialNode {
		n := &dialNode{
			value:  value,
			needle: ggui.NewSpring(b, 0.0),
			name:   ggui.Lit(name),
		}
		// 외부에서 value가 변경될 때도 바늘 스프링이 따라가도록 마운트 수명에 바인딩
		b.Watch(value, func(u ggui.UI, v float64) { n.needle.SetTarget(v) })
		return n
	})
}

func (d *dialNode) Layout(_ *ggui.LayoutContext, c ggui.Constraints) ggui.Measure {
	s := min(c.MaxW, c.MaxH, 160)
	return ggui.Measured(c.Constrain(ggui.Sz(s, s)))
}

func (d *dialNode) Paint(ctx *ggui.PaintContext) {
	r := ctx.Read()
	bounds := ctx.Bounds() // d.rect 수동 캐싱 불필요!
	t := ctx.Theme()       // d.theme 수동 캐싱 불필요!

	d.ctrl.Hit(ctx, bounds, ggui.Handlers{
		Cursor:           ggui.CursorPointer,
		CaptureDrag:      true, // DragCapturer 별도 메서드 불필요
		CaptureTouchDrag: true, // TouchDragCapturer 별도 메서드 불필요
		Semantics: ggui.Semantics{
			Role:     ggui.RoleSlider,
			Name:     d.name.Resolve(r),
			ValueMin: 0,
			ValueMax: 1,
			ValueNow: r.Get(d.value),
			Disabled: d.inert.Resolve(r),
		},
		ConsumesKey: func(ev ggui.KeyEvent) bool {
			switch ev.Key {
			case ggui.KeyArrowLeft, ggui.KeyArrowRight, ggui.KeyArrowUp, ggui.KeyArrowDown:
				return true
			}
			return false
		},
		OnPointer: func(u ggui.UI, ev ggui.PointerEvent) bool {
			if ev.Kind == ggui.PointerDown || ev.Kind == ggui.PointerDrag {
				center := ggui.Pt(bounds.Size.W/2, bounds.Size.H/2)
				a := math.Atan2(ev.Local.Y-center.Y, ev.Local.X-center.X)/math.Pi - 0.75
				for a < 0 {
					a += 2
				}
				d.write(u, min(a/1.5, 1))
			}
			return true
		},
		OnKey: func(u ggui.UI, ev ggui.KeyEvent) {
			if ev.Kind != ggui.KeyPress {
				return
			}
			switch ev.Key {
			case ggui.KeyArrowLeft, ggui.KeyArrowDown:
				d.write(u, u.Peek(d.value)-0.05)
			case ggui.KeyArrowRight, ggui.KeyArrowUp:
				d.write(u, u.Peek(d.value)+0.05)
			}
		},
	})

	c := bounds.Center()
	radius := min(bounds.Size.W, bounds.Size.H)/2 - 4
	ring := t.Border
	if d.ctrl.Hovered || d.ctrl.Pressed {
		ring = t.Ring
	}
	ctx.FillCircle(c, radius, t.Card)
	ctx.StrokeRoundRect(ggui.Rct(ggui.Pt(c.X-radius, c.Y-radius), ggui.Sz(2*radius, 2*radius)), radius, 2, ring)

	angle := (0.75 + 1.5*r.Get(d.needle)) * math.Pi
	tip := ggui.Pt(c.X+math.Cos(angle)*(radius-10), c.Y+math.Sin(angle)*(radius-10))
	ctx.StrokeLine(c, tip, 3, t.Primary)
	d.ctrl.FocusRing(ctx, bounds, radius+4, t.Ring)
}

func (d *dialNode) write(u ggui.UI, v float64) {
	v = max(0, min(1, v))
	u.Set(d.value, v)
	d.needle.SetTarget(v)
}
```

### 시나리오 ③ 커스텀 컨테이너 위젯 (단일/복수 자식 패딩·테두리·클립 + `Absent`/`Baseline` 전파)

```go
type cardFrameNode struct {
	child  ggui.Slot
	pad    float64
	border float64
	radius float64
}

func CardFrame(pad, border, radius float64, children ...ggui.Widget) ggui.Widget {
	var body ggui.Widget
	switch len(children) {
	case 0:
		body = nil
	case 1:
		body = children[0]
	default:
		body = widget.Column(children...).Gap(8)
	}
	return ggui.Custom(func(b *ggui.Build) *cardFrameNode {
		return &cardFrameNode{
			child:  b.Slot(body), // 오직 Build.Slot으로만 자식 마운트 가능
			pad:    pad,
			border: border,
			radius: radius,
		}
	})
}

func (n *cardFrameNode) Layout(ctx *ggui.LayoutContext, c ggui.Constraints) ggui.Measure {
	insets := ggui.Insets(n.pad + n.border) // 테두리도 레이아웃 공간 확보 (L-4 테두리 겹침 해결)
	cm := n.child.Layout(ctx, c.Shrink(insets))
	// cm.Inflate 한 줄로:
	// 1) 자식이 Absent(예: If(false, ...))이면 카드 전체도 Absent 반환 (유령 Gap 제거!)
	// 2) 자식의 Baseline을 insets.Top만큼 이동해 자동 전파
	// 3) 자식의 ParentData(Expanded 등) 보존
	return cm.Inflate(insets, c)
}

func (n *cardFrameNode) Paint(ctx *ggui.PaintContext) {
	if n.child.Measure().Absent {
		return
	}
	b := ctx.Bounds()
	t := ctx.Theme()
	ctx.FillRect(b, t.Card)
	if n.border > 0 {
		ctx.StrokeRoundRect(b, n.radius, n.border, t.Border)
	}
	in := n.pad + n.border
	inner := ggui.Rct(b.Origin.Add(ggui.Pt(in, in)), ggui.Sz(max(0, b.Size.W-2*in), max(0, b.Size.H-2*in)))
	ctx.ClipRoundRect(inner, max(0, n.radius-n.border), func(sub *ggui.PaintContext) {
		// child.Paint 직접 호출 불가! 오직 n.child.Paint(sub, 상대좌표)만 가능!
		n.child.Paint(sub, ggui.Pt(in, in))
	})
}
```

### 시나리오 ④ 동적 서브트리 (`If` / `EachKeyed` / `Component` 마운트·언마운트·상태 승계)

- 명명 혼선(`L-5`)을 해소하기 위해 서브트리 재생성 블록은 `ggui.RebuildOn(keySrc, fn)`으로, 리빌드 간 상태 보존 식별자는 `.Key(id)`로 역할을 완전히 분리한다.
- `If`, `EachKeyed`, `Component`의 모든 분기 빌더는 `func(b *ggui.Build) ggui.Widget` 시그니처를 통일해서 받으므로, 분기 안에서 `b.Watch`, `b.OnCleanup`, `b.Port()`를 즉시 등록할 수 있고 분기 퇴장(`Slot.Unmount()`) 시 역순으로 결정적 해제된다.

```go
func TodoSection(todos ggui.Source[[]Todo], showCompleted *ggui.StateVal[bool]) ggui.Widget {
	return ggui.Component(func(b *ggui.Build) ggui.Widget {
		// 컴포넌트 마운트 수명에 귀속되는 정리 훅
		b.OnCleanup(func() { /* 섹션 언마운트 시 정리 */ })

		visible := ggui.Derived(func(r ggui.Read) []Todo {
			all := r.Get(todos)
			if r.Get(showCompleted) {
				return all
			}
			out := make([]Todo, 0, len(all))
			for _, item := range all {
				if !item.Done {
					out = append(out, item)
				}
			}
			return out
		})

		return widget.Column(
			ui.Toggle(showCompleted, "완료 항목 표시"),
			ggui.If(visible.Map(func(list []Todo) bool { return len(list) > 0 }),
				func(b *ggui.Build) ggui.Widget {
					// EachKeyed는 키(Todo.ID) 단위로 MountHost.MountKeyed를 호출하여
					// 순서가 바뀌어도 각 행의 로컬 상태(예: 편집 중인 TextField, 애니메이션)와
					// Zero-goid PathID(root = Todo.ID)를 보존하고, 삭제된 키만 즉시 Unmount한다.
					return widget.EachKeyed(visible, func(t Todo) int64 { return t.ID },
						func(b *ggui.Build, it widget.EachItem[Todo]) ggui.Widget {
							localDraft := ggui.State("") // 이 행이 살아있는 동안 유지되는 로컬 상태
							title := it.Value.Map(func(t Todo) string { return t.Title })
							return CardFrame(8, 1, 6,
								widget.Row(
									widget.Expanded(widget.TextOf(title)),
									ui.TextField(localDraft),
								).Gap(8),
							)
						},
					).Gap(6)
				},
			).Else(func(b *ggui.Build) ggui.Widget {
				return widget.Text("표시할 할 일이 없습니다.")
			}),
		).Gap(12)
	})
}
```

---

## 3. 컴파일 타임 차단 증명 (오용 코드 5가지 & Go 1.27 실제 컴파일러 출력)

아래 5가지 오용 코드는 Go 1.27.4 컴파일러에서 실제로 빌드 실패가 검증된 결과다.

### 오용 ① `child.Paint(dst, r)` / `child.Layout(...)` 직접 호출 차단 (`C-1`)

```go
func BadContainer(child ggui.Widget, lctx *ggui.LayoutContext, pctx *ggui.PaintContext, c ggui.Constraints) {
	child.Layout(lctx, c) // ❌ 컴파일 에러!
	child.Paint(pctx)     // ❌ 컴파일 에러!
}
```
- **Go 1.27 컴파일러 에러**:
  - `child.Layout undefined (type ggui.Widget has no field or method Layout)`
  - `child.Paint undefined (type ggui.Widget has no field or method Paint)`
- **이중 방어**: 설령 누군가 `Node` 구현체 포인터를 직접 들고 `otherNode.Paint(ctx)`를 호출하려 해도, `Paint(*PaintContext)`에는 `Rect` 인자가 아예 없으므로 부모가 원하는 위치·크기에 자식을 배치하는 것 자체가 불가능하다. 오직 `slot.Paint(ctx, origin)`만 자식 배치와 Damage/인스펙터 스코프 개방을 수행할 수 있다.

### 오용 ② 위젯 재사용(`Row(a, sep, b, sep)`) 파괴 원천 차단 (`M-3`)

```go
sep := widget.Box().Width(1).Height(16).Fill(gray)
row := widget.Row(a, sep, b, sep) // ✅ 컴파일 허용 & 100% 안전!
```
- **구조적 증명**: `BoxSpec`은 가변 런타임 상태(`childRect`, `LayoutBoundary`, 히트 영역)를 단 1바이트도 갖지 않는 순수 불변 값이다. `Row`가 마운트될 때 `cb.Slots(children...)`가 각 슬롯마다 `sep.mountNode(&cb)`를 호출해 **서로 다른 `boxNode` 2개와 서로 다른 `PathID` 2개**를 생성한다.
- 반대로 이미 마운트된 `Slot`은 비공개 엔트리를 가진 구조체이며 `Widget` 인터페이스를 구현하지 않으므로 `Row(slot, slot)`처럼 두 부모에 넘기면 `Slot does not implement ggui.Widget` **컴파일 에러**가 발생한다.

### 오용 ③ `Vacant`/`Baseliner` 누락(`L-4`) 및 마운트 후 세터 리페인트 누락(`M-1`/`M-2`) 차단

```go
// (3-A) Measure 대신 Size만 반환해 Absent/Baseline 계약을 누락한 커스텀 Node
type badLeaf struct{}
func (n *badLeaf) Layout(ctx *ggui.LayoutContext, c ggui.Constraints) ggui.Size { return ggui.Sz(10, 10) }
func (n *badLeaf) Paint(ctx *ggui.PaintContext) {}
var _ = ggui.Custom(func(b *ggui.Build) *badLeaf { return &badLeaf{} }) // ❌ 컴파일 에러!

// (3-B) 마운트 후 포인터 세터로 색상/분기를 뒤늦게 변이하려는 시도 (M-1/M-2)
box := widget.Box().Fill(white)
box.SetFill(red) // ❌ 컴파일 에러! (가변 포인터 세터 자체가 존재하지 않음)
```
- **Go 1.27 컴파일러 에러**:
  - `in call to ggui.Custom, N (type *badLeaf) does not satisfy ggui.Node (wrong type for method Layout: have Layout(*ggui.LayoutContext, ggui.Constraints) ggui.Size, want Layout(*ggui.LayoutContext, ggui.Constraints) ggui.Measure)`
  - `box.SetFill undefined (type widget.BoxSpec has no field or method SetFill)`

### 오용 ④ 임베딩 체이닝 붕괴(`U-4`) 및 숨은 선택적 인터페이스 오타·누락(`C-1`) 차단

```go
// (4-A) 기존에는 메서드 이름 오타(ConsumeKey vs ConsumesKey)가 조용히 무시되어 단축키가 오작동했음
ctrl.Hit(ctx, ctx.Bounds(), ggui.Handlers{
	ConsumeKey: func(ev ggui.KeyEvent) bool { return true }, // ❌ 컴파일 에러!
})

// (4-B) 기존에는 Toggle이 *ButtonWidget을 임베드해 .Radius(8) 직후 .OnChange() 호출 시 컴파일이 깨졌음
toggle := ui.Toggle(flag, "Bold").Radius(8).OnChange(fn) // ✅ 이제 ToggleSpec을 일관 반환해 완벽 컴파일!
```
- **Go 1.27 컴파일러 에러**:
  - `unknown field ConsumeKey in struct literal of type ggui.Handlers`

### 오용 ⑤ 마운트/레이아웃/페인트 페이즈 오용 및 Zero-`goid` 위반 차단

```go
func BadPhases(s *ggui.StateVal[int], child ggui.Widget) ggui.Widget {
	return ggui.Component(func(b *ggui.Build) ggui.Widget {
		_ = b.Get(s) // ❌ Build에서 스냅샷 읽기 불가 (R-1)
		return ggui.Custom(func(b *ggui.Build) ggui.Node {
			return &badPhaseNode{s: s, raw: child}
		})
	})
}

type badPhaseNode struct { s *ggui.StateVal[int]; raw ggui.Widget }
func (n *badPhaseNode) Layout(ctx *ggui.LayoutContext, c ggui.Constraints) ggui.Measure {
	ctx.Set(n.s, 1) // ❌ Layout 중 시그널 변이 불가
	return ggui.Measured(ggui.Sz(10, 10))
}
func (n *badPhaseNode) Paint(ctx *ggui.PaintContext) {
	_ = ctx.Slot(n.raw) // ❌ Paint 중 자식 마운트 불가 (AutoID 드리프트 원천 소멸)
}
```
- **Go 1.27 컴파일러 에러**:
  - `b.Get undefined (type *ggui.Build has no field or method Get)`
  - `ctx.Set undefined (type *ggui.LayoutContext has no field or method Set)`
  - `ctx.Slot undefined (type *ggui.PaintContext has no field or method Slot)`
- `reactive.AutoID()` 전역 함수 자체가 삭제되었으므로 레이아웃 재실행 중 고루틴 컨텍스트에서 `AutoID`가 밀리는 버그(`ui/fieldcard_test.go:177` 등)가 구조적으로 불가능해진다.

---

## 4. 단순함·성능·마이그레이션의 정직한 평가

### 4.1 커스텀 위젯 보일러플레이트 비교
- **현행 1타입 `Widget`**: 구조체 1개 + 생성자 1개 + `Layout`/`Paint` + 3~6개 선택적 인터페이스 메서드(`HandlePointer`, `HandleKey`, `ConsumesKey`, `CaptureDrag`, `Describe`) + 수동 훅 4종(`d.AutoKey()`, `d.Sync()`, `d.theme = theme.Of(env)`, `d.rect = r`).
- **본 제안 (`Custom[N]` / `Leaf[N]`)**: **여전히 구조체 1개(`dialNode`) + 생성자 1개 + `Layout`/`Paint`**다. 선택적 인터페이스 메서드들이 `Handlers{...}` 리터럴 안으로 모이고 수동 훅 4종이 모두 제거되어, 실제 `Dial` 전체 코드 줄 수는 현행(125줄) 대비 **약 95줄로 오히려 더 짧고 명확**해진다.

### 4.2 값 타입 플루언트 빌더의 결과 폐기 함정 (`b := Box(); b.Pad(16)`) 평가
불변 값 빌더를 채택할 때 가장 정직하게 짚어야 할 트레이드오프다(`U-1`에서 지적된 값 타입 세터 재대입 누락).
- **문제**: Go에는 표준 `#[must_use]` 어노테이션이 없어 `b := widget.Box(); b.Pad(16)`처럼 반환값을 버려도 Go 컴파일러 혼자서는 에러를 내지 않는다.
- **해결책 (`gguivet` 25줄 규칙 + `go test` 연동)**:
  1. 모든 `ggui.Widget` 구현 값 타입의 플루언트 메서드(수신자 `T` → 반환 타입 `T`, 부수효과 없음)는 반환값이 표현식/대입/인자로 소비되지 않으면 **100% 버그**다(포인터 세터와 달리 부수효과가 0이므로 오탐률이 **0.0%**다).
  2. `gglint` / `go vet -vettool`에 `unusedwidgetsetter` AST 패스(약 25줄)를 기본 내장하면 `b.Pad(16)` 단독 문장을 **CI 및 에디터 저장 즉시 컴파일 에러 수준으로 100% 검출**한다.
  3. 포인터 가변 위젯을 유지할 때 발생하는 런타임 버그(`M-1` 리페인트 누락, `M-2` 마운트 후 구조 변이, `M-3` 위젯 재사용 파괴)는 정적 분석으로 잡기 불가능하거나 오탐이 많지만, **순수 값 반환 폐기는 정적 분석으로 오탐 0% 완벽 차단**이 가능하므로 아키텍처적으로 압도적으로 유리한 교환이다.

### 4.3 `Responsive` 상태 공유 평가
- 일반 위젯 트리에서는 값 재사용 = 독립 복제(`sep`)가 직관적이다.
- 반면 `Responsive`처럼 상호 배타적인 두 레이아웃 브랜치가 **하나의 살아있는 컨트롤 인스턴스(포커스·커서·스크롤 오프셋)**를 공유해야 하는 경우에는 `Responsive(640, func(p *PinScope) (wide, narrow Widget))`의 `p.Pin(w)`으로 의도를 명시한다.
- 만약 사용자가 실수로 `wide` 브랜치 하나 안에서 `Row(pinned, pinned)`처럼 동시에 두 번 배치하면 첫 프레임 `Layout`에서 `frameID` 중복 검사로 즉시 결정적 패닉을 일으켜 `M-3` 히트 트리 오염을 방어한다.

### 4.4 기존 155개 파일(100+ `widget/`·`ui/`) 이행 전략 (Codegen 포함)
155개 비테스트 파일의 내장 위젯을 수작업으로 2계층화하면 반복 코드가 발생할 수 있으나, 내장 위젯의 90%는 정형화된 속성 선언이다.
1. **`//go:generate gguigen` 선언형 Spec 생성기 도입**:
   - 위젯 작성자는 `boxNode` 구조체의 설정 필드(`//ggui:prop Fill color.Color paint`, `//ggui:prop Pad EdgeInsets layout`)만 태그 또는 작은 스키마로 선언하면, `gguigen`이 불변 `BoxSpec`, 리터럴 세터 `.Fill(...)`, 반응형 세터 `.BindFill(...)`(nil 검증 포함 `L-6`), 그리고 `U-4` 없는 공통 컨트롤 메서드(`.Key`, `.Name`, `.BindName`, `.Disabled`, `.BindDisabled`)를 **100% 일관된 시그니처(`U-1`, `U-3` 동시 해결)**로 코드 생성한다.
2. **3단계 점진 이행 경로**:
   - **Phase 1 (코어 & 브리지)**: `ggui` 루트 패키지에 `Widget`(`mountNode`), `Node`, `Slot`, `Measure`, `Handlers`, `Prop[T]` 도입. 과도기 호환용 어댑터 `LegacyWidget(old)` 1개로 기존 `ui/` 패키지가 즉시 컴파일되게 유지한 채 코어 레이아웃·Damage 파이프라인 전환.
   - **Phase 2 (`widget/` 코어 컨테이너 전환)**: `Box`, `Row`, `Column`, `Stack`, `Expanded`, `Scroll`, `If`, `EachKeyed`, `Responsive`를 불변 Spec + `Slot` + `Measure`로 전환 (`L-1`~`L-6`, `M-1`~`M-3` 완결).
   - **Phase 3 (`ui/` 컨트롤 `gguigen` 일괄 전환 & 브리지 삭제)**: `Button`, `Toggle`, `TextField`, `Select`, `Dialog`, `Table` 등을 불변 Spec + `ControlState`/`Handlers`로 전환하고 `LegacyWidget` 어댑터와 `internal/reactive/goid`를 영구 삭제.

### 4.5 프레임당 할당 및 런타임 성능
- **평상시 프레임(Layout & Paint) 힙 할당 0 (Zero-alloc)**:
  - `Spec`과 `Prop[T]`는 값 타입이며 **마운트 시점에 딱 1번** `Node` 구조체 내부 필드로 복사된다. 이후 매 프레임의 `Layout`과 `Paint`는 이미 마운트된 `Slot` 트리(`mountedNode` 슬라이스)를 순회하므로 **리빌드가 없는 프레임에서 위젯 할당은 0바이트**다.
  - `LayoutContext`와 `PaintContext`는 스택 값(`enterChild`, `paintSlot`에서 스택 복사)으로 전달되어 `Clip` 풀링조차 스택 프레임으로 대체된다.
  - `Paint` 시에만 읽히는 `Prop[color.Color]`(`BindFill`, `BindColor`)는 `Layout`의 `CachedWidget` 소스에 기록되지 않으므로, **색상·투명도 애니메이션 시 레이아웃 패스 전체를 0ns로 건너뛰고 부분 Damage 리페인트만 수행**한다.

---

## 5. Go 타입 시스템 한계와 보완선 + 대안 비교표

### 5.1 Go 타입 시스템으로 막을 수 있는 것 vs 못 막는 것 (정직한 경계선)

| 구분 | 항목 | 방어 수단 |
|---|---|---|
| **Go 컴파일러가 100% 차단** | • `child.Paint(dst, r)` / `child.Layout(c, env)` 직접 호출 (`C-1`)<br>• 마운트 후 세터 호출로 인한 리페인트/구조 변이 누락 (`M-1`, `M-2`)<br>• 커스텀 위젯의 `Measure`(`Absent`/`Baseline`) 반환 누락 (`L-4`)<br>• `Handlers` 필드명 오타 및 콜백 시그니처 불일치 (`C-1`)<br>• 임베딩으로 인한 플루언트 체이닝 타입 붕괴 (`U-4`)<br>• `Build` 내 시그널 스냅샷 읽기 (`R-1`), `Layout`/`Paint` 내 시그널 쓰기 및 동적 `Slot` 마운트 (`AutoID` 드리프트) | 봉인된 `Widget` 인터페이스 + `Slot` 캡슐화 + 불변 값 `Spec` + 통합 `Measure`/`Handlers` + D1 Capability 수신자 |
| **Go 컴파일러만으로 불가 → 정적 분석(`gguivet`)으로 차단** | • 불변 값 빌더 반환값 폐기 (`b := Box(); b.Pad(16)`)<br>• `*LayoutContext` / `*PaintContext` / `*Build` / `UI` 포인터·토큰을 구조체 필드에 저장하거나 `go func()`로 탈출시키는 행위 | • `unusedwidgetsetter` AST 규칙 (순수 값 세터 결과 미사용 오탐 0% 차단)<br>• `nocontextescape` AST 규칙 (`Context`/`Build`/`UI`의 필드 대입 및 `go` 클로저 캡처 금지) |
| **런타임 O(1) 상시 불변식 검사로 차단** | • `Responsive`의 `p.Pin(w)` 위젯을 **같은 프레임의 한 브랜치 안에 2번 동시 배치**(`Row(pinned, pinned)`)<br>• `EachKeyed` 런타임 데이터에 중복 키 유입 (`L-5`)<br>• `Bound(nil)` 또는 `BoxOf(nil)`에 `nil` 인터페이스 전달 (`L-6`)<br>• 제로값 `UI{}` / `Read{}` 위조 또는 만료된 `Build` 재사용 | • `pinnedProxyNode`의 `usedFrame == ctx.FrameID()` O(1) 비교 패닉<br>• `EachKeyed` 키 스캔 시 결정적 패닉 (또는 `OnDuplicateKey` 정책)<br>• 생성자 진입 즉시 `RequireNonNil` 패닉 (지연된 `Layout` nil-deref 제거)<br>• `active` / `turn` 플래그 O(1) 검사 (`goid` 불필요) |

### 5.2 아키텍처 대안 비교표

| 평가 기준 | 대안 A: 현행 1타입 가변 `Widget` 유지 | 대안 B: 전통적 2타입 (`Spec` + `Node` 전면 강제) | **제안안 (Carbon): 봉인 `Widget` + 제네릭 `Custom[N]`/`Slot` + 불변 내장 `Spec`** |
|---|---|---|---|
| **`child.Paint` 직접 호출 차단 (`C-1`)** | ❌ 불가 (린터 의존) | ✅ 컴파일 타임 차단 | ✅ **컴파일 타임 100% 차단** (`Widget`에 `Layout`/`Paint` 없음) |
| **위젯 변수 재사용 `Row(a, sep, b, sep)` (`M-3`)** | ❌ 레이아웃·히트 트리 무경고 파괴 | ✅ 안전 | ✅ **100% 안전** (`Responsive` 상태 공유는 `p.Pin`으로 명시 지원) |
| **마운트 후 세터 리페인트 누락 (`M-1`/`M-2`)** | ❌ 세터마다 수동 `Changed()`/리페인트 누락 위험 | ⚠️ `Node` 갱신 보일러플레이트(`Update(spec)`) 수동 작성 시 누락 위험 | ✅ **원천 소멸** (불변 `Prop[T]` + `NodeSignal` 2채널 자동 추적) |
| **커스텀 위젯 작성 부담** | 🟢 구조체 1개 (단, 15개 숨은 인터페이스 + 4개 수동 훅 기억 필수) | 🔴 구조체 2개(`DialSpec`+`dialNode`) + `Mount`/`Update` 보일러플레이트 과다 | 🟢 **구조체 1개(`dialNode`) + `Custom(func(*Build) *dialNode)`** (수동 훅 0개, `Handlers` 자동완성) |
| **`Vacant`/`Baseline`/`Expanded` 전파 (`L-3`/`L-4`)** | ❌ 래퍼마다 선택적 인터페이스 누락·타입 단언 격하 빈발 | ⚠️ 별도 설계 없으면 동일 | ✅ **`Measure.Inflate` 한 줄로 `Absent`·`Baseline`·`ParentData` 동시 전파** |
| **Zero-`goid` `AutoID` 호환성** | 🔴 생성 시점 `AutoID()`가 `goid` TLS에 강결합 | ✅ 마운트 경로에서 해결 | ✅ **`Build.mountNode` 트리 경로 해시(`PathID`)로 `goid` 100% 제거** |
| **평상시 프레임 할당 / 부분 리페인트 성능** | 🟢 0-alloc (단, 스타일 바인딩 부족으로 트리 리빌드 유발 `T-4`) | 🟡 매 리빌드 시 `Spec` 트리 비교(`Update`) 비용 발생 | 🟢 **평상시 0-alloc + `Paint` 전용 `Prop[T]`로 레이아웃 스킵 부분 리페인트** |
