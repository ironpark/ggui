# D2 Astra · 선언 하나를 여러 자리에 마운트하는 위젯 프로토콜

**권고안**은 공개 구체 값 `Widget` 하나와 패키지 내부 공통 `node` 하나다. 커스텀 작성자는 `Custom(func(Build) Handlers, ...Widget)`에서 슬롯마다 한 번 실행할 함수를 쓴다. 상태는 그 함수의 지역 변수에 둔다. 부모는 자식을 측정해 배치 결과를 반환하고, 엔진이 그 결과를 따라 자식을 그린다. **공개 API에서 자식을 그리는 연산 자체를 없앤다.** 앱은 `Box(x, Pad(16))`처럼 선언을 완성해서 넘긴다.

이 선택의 비용은 기존 포인터 체인의 일괄 변경, 마운트당 상태와 배치 기록, 레이아웃 결과를 통한 그리기 순서 지정이다. 대신 위젯별 Spec/Node 쌍, 사용자 Mount/Adopt 메서드, 수동 hit 등록과 dirty 호출을 없앤다. D1 §5를 전제한다.

## 1. 실행 경계

아래 세 코드 블록은 Go 1.27.4에서 확인한 같은 패키지의 별도 파일이다. `panic(0)`은 서명 확인용 스텁이다. 마운트 테스트에 쓰인 최소 구현만 포함하며 실제 엔진의 검증·스케줄링은 아래 계약에 따른다. 좌표·색은 예제용 축약형이다.

### 1.1 선언, 마운트, 배치

```go
package ggui

type Widget struct{ spec *recipe }
type recipe struct {
	children []Widget
	setup    func(Build) Handlers
}
type node struct {
	spec                *recipe
	kids                []*node
	handlers            Handlers
	id, generation      uint64
	last                Measure
	layoutRev, paintRev uint64
}
type Slot struct {
	parent *node
	index  int
	turn   uint64
}
type token struct {
	owner *node
	turn  uint64
}
type Build struct{ t token }
type Read struct{ t token }
type UI struct{ t token }
type Port struct{ post func(func(UI)) bool }
type LayoutContext struct{ t token }
type PaintContext struct{ t token }

type Size struct{ W, H float64 }
type Point struct{ X, Y float64 }
type Constraints struct{ MinW, MaxW, MinH, MaxH float64 }
type Measure struct {
	size           Size
	baseline       float64
	present, based bool
	plan           *plan
}
type plan struct{ placements []placement }
type placement struct {
	child  *node
	at     Point
	result Measure
	clip   bool
}

func (m Measure) Size() Size { return m.size }
func (m Measure) Absent() bool { return !m.present }
func (m Measure) Baseline() (float64, bool) { return m.baseline, m.based }

type LeafLayout func(LayoutContext, Constraints) Size
type Layout func(LayoutContext, Constraints) Measure
type Draw func(PaintContext)
type Handlers struct {
	layout        Layout
	before, after Draw
	slider        *Slider
}

func Leaf(f LeafLayout, draw Draw) Handlers {
	return Handlers{layout: func(l LayoutContext, c Constraints) Measure {
		return Measure{size: f(l, c), present: true}
	}, before: draw}
}
func Container(f Layout, before, after Draw) Handlers {
	return Handlers{layout: f, before: before, after: after}
}
func Custom(setup func(Build) Handlers, children ...Widget) Widget {
	return Widget{&recipe{append([]Widget(nil), children...), setup}}
}
func mount(w Widget, b Build) *node {
	n := b.t.owner
	n.spec = w.spec
	n.handlers = w.spec.setup(b)
	return n
}
func (l LayoutContext) Child(i int) Slot { panic(0) }
func (l LayoutContext) Measure(s Slot, c Constraints) Measure { panic(0) }
func (l LayoutContext) Inset(c Constraints, d float64, clip bool, inner Layout) Measure { panic(0) }
func (l LayoutContext) Row(c Constraints, gap float64) Measure { panic(0) }

type Group struct {
	t    token
	plan *plan
}

func (l LayoutContext) Group() Group { panic(0) }
func (l LayoutContext) Len() int { panic(0) }
func (g Group) Place(m Measure, at Point) { panic(0) }
func (g Group) Finish(size Size) Measure { panic(0) }
func (g Group) FinishBased(size Size, baseline float64) Measure { panic(0) }
```

- **선언**은 읽기 전용 레시피의 핸들이다. 외부 구현, 포인터 수신자 승격, 런타임 타입 단언이 필요 없다. `Custom`은 자식 슬라이스를 복사한다. 내장 생성자는 스타일 슬라이스, 옵션이 받는 가변 데이터도 스냅샷으로 고정한다. 의도적으로 공유하는 모델은 Source로 받는다. 포인터 동일성은 선언 변경 감지에만 쓸 수 있다.
- **마운트**는 윈도우가 루트부터 각 간선마다 새 node와 소유 범위를 만들고 그 node를 넣은 Build로 위 mount를 호출하는 과정이다. setup은 마운트마다 한 번이다. 자식은 선언 순서대로 같은 규칙을 적용한다. 정적 트리는 최초에, 동적 경계는 선택된 하위 트리만 만든다. 노드별로 포커스, 캡처, 애니메이션, 두 구독 집합, 배치 캐시, cleanup을 소유한다. 스텁의 node는 이 중 일부만 보인다.
- **측정**에서 `l.Measure(l.Child(i), c)`는 그 자식의 측정치와 원점 배치 한 건을 감싼 결과를 돌려준다. 자식 내부 plan은 그 건의 result에 매단다. 따라서 부모가 그대로 반환해도 자식 경계가 살아 있다. 여러 제약으로 시험 측정해도 마지막 호출이 승자가 되지 않는다. 반환된 plan에 들어간 결과만 위치와 hit에 커밋한다. 부모의 분기 선택에 쓰인 시험 측정도 레이아웃 의존성으로 남긴다.
- **합성**에서 Group.Place는 전달된 plan의 직접 배치를 평행이동해 추가하고 Absent를 건너뛴다. Finish는 첫 유효 기준선에 y 이동을 더하며 FinishBased는 명시적 기준선을 쓴다. 유효 자식이 없으면 둘 다 Absent다. 단독 장식은 Leaf, 텍스트처럼 자체 기준선이 있는 리프에는 별도 `TextLeaf` 생성자를 둔다. 크기 0인 present와 absent는 다르다. 컨테이너가 임의의 Size만 반환할 길은 없다.
- **그리기**는 엔진이 노드의 before → 배치 순 자식 → after를 실행한다. 자식별 좌표 변환, clip, opacity, 레이어, 오버레이는 plan에 기록한다. 예시의 clip bool은 내부 영역으로 자르라는 축약이다. 실제 plan에는 클립 사각형과 변환이 필요하다. 형제 사이에 끼울 장식은 별도 리프를 배치한다. `canvas.go`의 trace, skips, clock.hide, openScope/closeScope는 이 순회 한 곳으로 이동한다. 공개 PaintContext에는 원시 Canvas, node, Child, Paint가 없다.
- **검사**는 슬롯의 부모·turn, 인덱스, plan의 생성 패스와 소유자, 동일 자식 중복 배치, 유한 좌표를 확인한다. Group은 반환 시 동결한다. 캐시에는 Slot을 저장하지 않고 엔진 내부 자식 참조와 세대를 둔다. 사용자가 이전 Measure를 재제출하면 거부한다. 미배치 자식은 화면·hit·접근성에서 제거하고 포커스와 캡처를 재검증한다. 숨김과 언마운트는 구분한다.

### 1.2 D1과 property

```go
package ggui

type AnyVal interface{ readAny(Read) any }
type Source[T any] interface {
	AnyVal
	read(Read) T
}
type StateValue[T any] struct{ v T }
type Action func(UI)

func State[T any](v T) *StateValue[T] { return &StateValue[T]{v} }
func (s *StateValue[T]) read(r Read) T { panic(0) }
func (s *StateValue[T]) readAny(r Read) any { return s.read(r) }
func (s *StateValue[T]) SetTo(v T) Action { return func(u UI) { u.Set(s, v) } }
func (s *StateValue[T]) Map[V any](f func(T) V) Source[V] { panic(0) }
func Derived[T any](f func(Read) T) Source[T] { panic(0) }
func Combine[A, B, V any](a Source[A], b Source[B], f func(A, B) V) Source[V] { panic(0) }
func AddBy(s *StateValue[int], d int) Action { panic(0) }
func (r Read) Get[T any](s Source[T]) T { return s.read(r) }
func (u UI) Peek[T any](s Source[T]) T { panic(0) }
func (u UI) Set[T any](s *StateValue[T], v T) { panic(0) }
func (b Build) Watch[T any](s Source[T], f func(UI, T)) { panic(0) }
func (b Build) OnCleanup(f func()) { panic(0) }
func (b Build) Port() Port { panic(0) }
func (p Port) Post(f func(UI)) bool { return p.post(f) }
func (b Build) AutoID() uint64 { return b.t.owner.id }
func (l LayoutContext) Get[T any](s Source[T]) T { panic(0) }
func (p PaintContext) Get[T any](s Source[T]) T { panic(0) }

type Property[T any] struct {
	literal T
	bound   Source[T]
}

func Fixed[T any](v T) Property[T] { return Property[T]{literal: v} }
func Bind[T any](s Source[T]) Property[T] { return Property[T]{bound: s} }
func (l LayoutContext) Resolve[T any](v Property[T]) T { panic(0) }
func (p PaintContext) Resolve[T any](v Property[T]) T { panic(0) }
```

D1의 State는 생성 함수이므로 반환형 이름은 기존 StateValue를 썼다. Source는 AnyVal을 포함한다. Go의 제네릭 메서드는 구체 수신자에 둔다. Source 인터페이스에 새 타입 매개변수를 갖는 Map을 요구할 수 없다. StateValue.Map 이후에는 Derived나 자유 함수 Map을 쓴다. State·Map·Combine·Derived는 무소유이며 활성 관찰자가 사라지면 상류 구독을 해제한다. Build의 Effect·Store, UI의 Update·Edit·Async 등 나머지 D1 연산은 그대로 둔다.

LayoutContext.Get과 PaintContext.Get은 해당 패스가 만든 Read.Get의 전달 메서드다. 별도 쓰기 권한은 없다. Property는 기존 `property.Value`의 선언 부분만 담는다. Fixed는 상수, Bind는 Source를 저장하고 Resolve가 읽는 위치에서 구독한다. 실제 패키지 분리 시 Source와 Property의 정의를 하위 공통 패키지에 두고 루트에서 제네릭 별칭으로 노출하거나, 루트에 정의하고 property가 별칭을 가져간다. 양방향 import를 만들지 않는다. `property.Owner.Changed`와 공개 가변 Value.Set/Bind는 제거한다.

| 관찰 위치 | 예 | 변경 처리 |
|---|---|---|
| layout | 폭, 폰트, 테두리 두께, Absent, 분기, 자식 순서 | layoutRev 증가, 측정 캐시와 배치 무효화, paint도 예약 |
| paint | Fill, 테마 색, 바늘, disabled, 접근성 값 | paintRev 증가, 표시 목록·hit·semantics 갱신, 레이아웃 재사용 |

패스마다 동적 의존성 집합을 교체한다. 양쪽에서 읽힌 소스는 layout 우선으로 병합한다. If와 Each의 구조 추적은 내부 Read로 수행하고 layout 큐에 넣는다. disabled는 픽셀 생략과 무관하게 paint 채널의 상호작용 정보 수집 단계에서 읽는다. 이벤트 대상 결정 전에 최신 상태를 적용하며, 크기에 영향을 주는 disabled 스타일은 layout에서도 읽는다. 클립 밖 픽셀 생략 때문에 의미 정보 구독까지 끊어서는 안 된다.

노드별 dirty 비트의 최초 전환이 윈도우를 깨운다. Post·프레임 콜백·입력 모두 같은 경로를 탄다. 패스 시작에 처리할 버전을 잡고 그 뒤 도착한 변경은 다음 큐에 남긴다. 조상 캐시에는 하위 변경 표시를 전파한다. `boundary.go`의 비교에 제약, 환경 버전, Size, based와 baseline, present, 부모가 소비하는 배치 힌트를 포함한다. 외부 측정치가 같으면 상향 재측정을 멈춰도 내부 배치는 교체한다. `damage.go`는 이전과 새 그리기 범위의 합집합을 사용한다. 그림자·변환·제거 영역을 포함하고 새 범위를 알 수 없으면 표시 목록을 다시 기록하거나 전체를 그린다. 이벤트 주변 48px 추정에 의존하지 않는다.

### 1.3 생성자와 동작 묶음

```go
package ggui

type Color uint32
type Palette struct{ Ring, Primary Color }
type Slider struct {
	Name           string
	Min, Max, Step float64
	Value          Source[float64]
	Drag           func(UI, Point)
	Change         func(UI, float64)
}

func (h Handlers) WithSlider(s Slider) Handlers { h.slider = &s; return h }
func (b Build) Spring(target Source[float64]) Source[float64] { panic(0) }
func (p PaintContext) Theme() Palette { panic(0) }
func (p PaintContext) Size() Size { panic(0) }
func (p PaintContext) Circle(center Point, r, width float64, c Color) { panic(0) }
func (p PaintContext) Line(a, b Point, width float64, c Color) { panic(0) }
func (p PaintContext) Border(width float64, c Color) { panic(0) }

type BoxOption struct{ apply func(*box) }
type box struct {
	pad  float64
	fill Property[Color]
}
type ButtonOption struct{ disabled Property[bool] }

func Pad(d float64) BoxOption { return BoxOption{func(b *box) { b.pad = d }} }
func BindFill(v Source[Color]) BoxOption { return BoxOption{func(b *box) { b.fill = Bind(v) }} }
func BindDisabled(v Source[bool]) ButtonOption { return ButtonOption{Bind(v)} }
func Box(child Widget, opts ...BoxOption) Widget { panic(0) }
func Button(label string, a Action, opts ...ButtonOption) Widget { panic(0) }
func Text(s string) Widget { panic(0) }
func Textf(format string, args ...any) Widget { panic(0) }
func Input(s *StateValue[string]) Widget { panic(0) }
func Row(children ...Widget) Widget { panic(0) }
func Responsive(breakpoint float64, narrow, wide Layout, children ...Widget) Widget { panic(0) }
func Horizontal(l LayoutContext, c Constraints) Measure { return l.Row(c, 8) }
func Vertical(l LayoutContext, c Constraints) Measure { panic(0) }
func Component(f func(Build) Widget) Widget { panic(0) }
func If(cond Source[bool], yes, no Widget) Widget { panic(0) }
func Empty() Widget { panic(0) }
func EachKeyed[T any](items Source[[]T], key func(T) string, row func(Build, Source[T]) Widget) Widget {
	panic(0)
}
```

Box는 옵션을 생성 시 비공개 설정에 순서대로 적용하고 설정을 동결한다. 같은 필드는 마지막 지정이 이긴다. `Box(child)`는 단일 자식 전용이고 빈 장식은 별도 리프다. 폭 미지정과 0은 별도 설정 비트로 구분한다. Button과 Toggle은 비공개 공통 스타일 데이터를 합성하고 각자 옵션 타입을 받는다. 공통 옵션은 하위 패키지별 생성자 또는 명시적 변환으로 공유한다. 예컨대 Toggle 전용 OnChange를 ButtonOption으로 전달할 수 없다. 내장/외부 모두 Widget에 가변 세터는 없다.

Handlers에는 제스처·키 맵·포커스·의미 정보의 조합을 명시적으로 등록한다. 예제는 Slider 한 종류만 보인다. 실제 구현에서 커스텀 역할은 동일한 내부 등록 테이블에 포인터 단계별 콜백, 키별 Action, Role·이름·상태·지원 동작을 등록한다. 키 소비 여부와 접근성 동작 목록은 등록된 동작에서 도출한다. 임의 메서드 이름을 검사하지 않는다. 역할별 생성자는 필수 값과 범위를 마운트 때 검증한다. WithSlider 결과를 버리는 문제는 남으므로 릴리스 API에서는 `SliderLeaf(layout, draw, slider)`로 합쳐도 된다.

## 2. 사용자 코드 네 가지

스크래치 모듈 이름은 astra이고 루트 패키지명은 ggui다. 다음 블록을 순서대로 한 외부 패키지 파일에 넣었다. 짧은 예시를 위해 dot import를 사용했다. 실제 저장소에서는 ggui, widget, ui 한정자를 권한다.

### ① 일반 앱과 Responsive

```go
package app

import (
	. "astra"
	"math"
)

func Form() Widget {
	query := State("")
	disabled := query.Map(func(s string) bool { return s == "" })
	fill := Derived(func(r Read) Color {
		if r.Get(disabled) {
			return 0xddddddff
		}
		return 0x2463ebff
	})
	a, sep, b := Text("파일"), Text("|"), Text("편집")
	bar := Row(a, sep, b, sep)
	clear := Button("지우기", query.SetTo(""), BindDisabled(disabled))
	return Responsive(560, Vertical, Horizontal,
		bar, Input(query), Box(clear, Pad(8), BindFill(fill)))
}
```

sep의 두 출현은 서로 다른 경로와 node를 갖는다. Responsive는 MaxW가 560 미만이면 Vertical, 그 외에는 Horizontal을 선택한다. **분기 대상은 Layout 함수다.** 자식 집합과 순서는 고정되고 배치만 달라지므로 Input의 편집 버퍼, 선택 영역, IME 조합, 포커스, 스크롤 상태가 그대로 남는다. 한 화면에 두 입력을 만들어 같은 State를 주면 텍스트만 공유된다. 서로 다른 트리를 If로 교체하면서 같은 선언을 넣어도 포커스가 이전되지 않는다. 복잡한 반응형 화면은 공통 컨트롤을 고정 슬롯으로 올리고 두 Layout에서 Group으로 재배치한다. 실제로 제거되는 컨트롤의 모델은 상위 State로 올린다.

### ② Dial

```go
func Dial(v *StateValue[float64], name string) Widget {
	return Custom(func(b Build) Handlers {
		needle := b.Spring(v)
		set := func(u UI, x float64) { u.Set(v, max(0, min(1, x))) }
		drag := func(u UI, d Point) {
			if d.X == 0 && d.Y == 0 {
				return
			}
			a := math.Atan2(d.Y, d.X)/math.Pi - 0.75
			if a < 0 {
				a += 2
			}
			if a > 1.75 {
				a = 0
			}
			set(u, a/1.5)
		}
		return Leaf(func(_ LayoutContext, c Constraints) Size {
			s := min(160, c.MaxW, c.MaxH)
			return Size{W: max(c.MinW, s), H: max(c.MinH, s)}
		}, func(p PaintContext) {
			t, s := p.Theme(), p.Size()
			o := Point{X: s.W / 2, Y: s.H / 2}
			r := max(0, min(o.X, o.Y)-4)
			a := (0.75 + 1.5*p.Get(needle)) * math.Pi
			tip := Point{X: o.X + r*math.Cos(a), Y: o.Y + r*math.Sin(a)}
			p.Circle(o, r, 2, t.Ring)
			p.Line(o, tip, 3, t.Primary)
		}).WithSlider(Slider{Name: name, Min: 0, Max: 1, Step: 0.05,
			Value: v, Drag: drag, Change: set})
	})
}
```

Slider 계약에서 Drag는 down과 캡처 중 move에 중심 기준 로컬 벡터를 받는다. 터치와 마우스 모두 지원하고 up·cancel·비활성화·언마운트에서 캡처를 해제한다. 중심점은 무시하며 270도 밖은 가까운 끝으로 보낸다. 포커스 중 좌·하/우·상 키와 접근성 감소/증가는 Value의 최신 값을 UI.Peek으로 읽어 ±Step을 적용하고 Change를 호출한다. Home/End와 접근성 값 지정도 같은 경로를 쓴다. 탭 정지, 포커스 링, RoleSlider, 이름, 최솟값·최댓값·현재값, disabled는 프리셋이 책임진다. 현재값은 애니메이션 목표값이다.

Spring은 마운트별로 첫 관찰 시 목표값으로 초기화하고 외부 쓰기에도 목표를 갱신한다. 활성·가시 상태에서만 프레임을 요청하고 reduced motion에서는 즉시 목표로 이동하며 해제 시 구독과 시계를 정리한다. Theme는 해당 노드의 환경에서 추적하는 불변 팔레트다. 기존 `examples/custom/dial.go`의 theme/rect 캐시, Sync, Hit, AutoKey, 중복 키 판정 메서드가 사라진다. 같은 v로 만든 두 Dial은 값만 공유하고 드래그와 스프링은 별개다.

### ③ 단일·복수 자식을 위한 Frame

```go
func Frame(children ...Widget) Widget {
	return Custom(func(Build) Handlers {
		return Container(func(l LayoutContext, c Constraints) Measure {
			return l.Inset(c, 10, true, func(inner LayoutContext, k Constraints) Measure {
				if len(children) == 1 {
					return inner.Measure(inner.Child(0), k)
				}
				return inner.Row(k, 6)
			})
		}, nil, func(p PaintContext) { p.Border(2, p.Theme().Ring) })
	}, children...)
}
```

Inset은 각 축의 min/max에서 양쪽 20을 빼고 0에서 제한한다. 무한 상한은 유지한다. 내부 결과가 absent면 패딩·테두리·배치 없이 그대로 absent를 반환한다. present면 각 축에 20을 더해 외부 제약에 맞추고 내부 plan을 (10,10)만큼 옮긴다. 기준선이 있으면 10을 더한다. 내부 사각형으로 자식을 자른 뒤 클립을 복구하고 바깥 테두리 2를 안쪽으로 그린다. 남은 여백은 8이다. Row는 present만 세어 간격을 넣고 첫 유효 기준선에 실제 y 오프셋을 더한다. 예컨대 기준선 12인 자식 하나와 Empty 둘이면 간격 0, 최종 기준선 22다.

L-3의 flex·position 정보는 자식 구체 타입 단언에서 부모의 슬롯 설정으로 옮긴다. 예를 들어 Row의 별도 생성자가 `Cell{Child: Frame(x), Weight: 1}`을 받는다. 슬롯의 Measure가 absent면 가중치와 간격에서 제외한다. 자식 수가 많은 경우에는 존재 여부를 먼저 얻는 구조 패스 또는 시험 측정이 필요하다. 가용 폭에 따라 임의로 absent를 바꾸는 컨테이너는 순환을 만들 수 있어 분배 전 존재 판정을 고정한다.

### ④ 동적 서브트리

```go
type Item struct{ ID, Title string }

func List(open Source[bool], items Source[[]Item]) Widget {
	return Component(func(b Build) Widget {
		count := State(0)
		rows := EachKeyed(items, func(it Item) string { return it.ID },
			func(b Build, it Source[Item]) Widget {
				note := State("")
				label := Derived(func(r Read) string { return r.Get(it).Title })
				return Row(Textf("%s", label), Input(note), Button("+", AddBy(count, 1)))
			})
		return Row(Textf("%d", count), If(open, rows, Empty()))
	})
}
```

- Component.setup은 해당 마운트에서 한 번 호출된다. count가 바뀌면 Textf가 AnyVal을 추적해 갱신한다. setup은 재실행하지 않는다.
- If는 양쪽 선언만 받고 활성 가지를 지연 마운트한다. false 전환에서 rows를 해제하고 Empty는 absent가 된다. 다시 열면 count는 남고 행별 note는 새로 생긴다. 접어도 남겨야 하는 note는 Component의 ID별 모델로 올리고 삭제 정책도 함께 둔다.
- EachKeyed는 같은 부모의 ID별 행 마운트를 유지한다. 재정렬은 순서만 바꾸고 같은 ID의 내용 변경은 내부 행 Source에 새 값을 공급한다. 행 setup에서 초기값을 캡처하지 않는다. 삭제 시 cleanup하고 재삽입은 새 세대다. 문자열 키는 비어 있지 않아야 한다. 중복은 전체 새 목록을 커밋하기 전에 거부하며 기존 정상 트리를 유지하고 경로와 인덱스를 오류로 보고한다. 가상화의 화면 밖 보존은 명시적 유한 예산으로 제한하고 퇴출 시 정리한다.

## 3. Zero-goid와 수명

1. 윈도우의 마운트 테이블은 부모 node별로 자식 주소를 관리한다. 정적 자식은 고정 인덱스, If는 가지 번호, Each는 행 키를 서로 다른 태그로 구분한다. 윈도우 루트에서 이 주소를 따라가면 경로가 된다. 문자열 경로를 매 프레임 만들지 않는다. 경로의 동일성은 같은 부모 수명 안에서만 성립한다.
2. 새 주소에 윈도우별 단조 증가 ID를 발급한다. 실제 이벤트 식별자는 윈도우와 ID 쌍이다. Build.AutoID는 현재 슬롯의 ID를 반환하고 반복 호출도 같다. 여러 내부 컨트롤은 하위 슬롯을 만든다. 포인터 주소, 생성 순번, 호출 스택, 전역 CurrentScope가 필요 없다. 동일 선언의 다른 출현에는 ID를 공유하지 않는다.
3. 정적 레시피는 한 수명 안에서 바꾸지 않는다. 동적 경계에서 같은 주소에 다른 레시피를 넣으면 기본적으로 교체한다. Each가 보존하는 대상은 안정된 행 호스트와 그 Source다. 키 일치만으로 새 클로저에 이전 클로저의 임의 상태를 복사하지 않는다. 강제 재생성은 ResetOn 같은 별도 이름으로 노출한다.
4. 제거 시 입력 라우팅에서 분리하고 캡처 취소·포커스 정리 후 세대를 폐기한다. 하위부터 역순 cleanup, 구독·시계 해제, 이전 영역 damage를 수행한다. Port는 소유 범위와 세대를 저장하고 Post 시점 및 큐 실행 직전에 유효성을 확인한다. App.Port와 마운트 Port의 종료 기준은 다르다.
5. C-2는 포인터 전달과 포커스가 동일한 최상위 hit 경로와 활성 모달 범위를 사용하게 한다. 불투명 scrim은 비포커스여도 뒤쪽 탐색을 끝낸다. 트리 커밋 시 포커스를 재검증하고 필요한 스타일 갱신까지 같은 프레임에 처리한다.
6. `internal/reactive/goid`와 `scopes sync.Map` 및 암묵적 소유자 조회를 삭제한다. 모든 진입점에서 런타임이 명시적 owner, 단계, turn을 발급한다. 콜백 종료 시 토큰을 만료하고 중첩 호출은 이전 활성 토큰을 복원한다. O(1) 검사는 제로값·종료 후 사용·잘못된 단계에 유효하다. 살아 있는 토큰을 다른 고루틴이 동시에 쓰는 경우에는 turn만으로 호출자를 판별할 수 없다. 경계 메타데이터의 동시 접근은 원자적으로 처리하고 gguivet의 캡처·저장 검사와 race 테스트로 보완한다. 고루틴으로 보내는 공개 수단은 Port다.

## 4. 오용 다섯 부류와 증명 범위

Go 1.27.4 darwin/arm64의 외부 패키지에서 다음 10개 문장이 모두 거부되었다. 주석은 진단의 핵심이다.

```go
package app
import . "astra"

func bad(w Widget,s Slot,l LayoutContext,p PaintContext,b Build,v *StateValue[int]) {
    // ① 자식 직접 호출
    w.Paint(p,Size{}) // w.Paint undefined
    w.Layout(Constraints{}) // w.Layout undefined
    s.Paint(p,Size{}) // s.Paint undefined

    // ② 마운트 포인터를 끼워 넣을 공개 자리가 없다
    Row(&w) // cannot use &w ... as ggui.Widget

    // ③ 측정 메타데이터 생략과 사후 변경
    Container(func(LayoutContext,Constraints) Size{return Size{}},nil,nil) // cannot use ... as ggui.Layout
    w.Pad(16) // w.Pad undefined

    // ④ 옵션 타입 혼동
    Box(w,BindDisabled(State(false))) // cannot use ... ButtonOption as ... BoxOption

    // ⑤ 단계 혼동
    p.Measure(s,Constraints{}) // p.Measure undefined
    l.Line(Point{},Point{},1,0) // l.Line undefined
    b.Get(v) // b.Get undefined
}
```

②의 핵심은 정상 코드 `Row(a, sep, b, sep)`가 컴파일된다는 점이다. &w 거부만으로 격리가 증명되지는 않는다. 다음 내부 테스트는 같은 레시피에 두 개의 node를 공급한 뒤 첫 슬롯만 한 번 더 측정해 클로저와 버전이 분리됨을 확인했다. 실제 Row 스케줄러나 히트 트리까지 실행한 테스트는 아니다.

```go
package ggui

import "testing"

func TestReuse(t *testing.T) {
	sep := Custom(func(Build) Handlers {
		calls := 0
		return Leaf(func(LayoutContext, Constraints) Size {
			calls++
			return Size{W: float64(calls)}
		}, nil)
	})
	first := mount(sep, Build{token{&node{id: 1}, 1}})
	second := mount(sep, Build{token{&node{id: 2}, 1}})
	first.layoutRev++
	for _, n := range []*node{first, second, first} {
		n.last = n.handlers.layout(LayoutContext{}, Constraints{})
	}
	if second.layoutRev != 0 || first.last.size.W != 2 || second.last.size.W != 1 {
		t.Fatal("shared state")
	}
}
```

| 문제 | 타입 또는 구조가 보장하는 부분 | 남는 한계와 보완 |
|---|---|---|
| M-3 | 런타임 인스턴스를 자식 인자로 전달할 수 없고 각 출현에서 setup 실행 | setup 밖의 포인터, 슬라이스, 미리 만든 Handlers를 공유할 수 있다. 내부 상태는 setup 안에서 만들고 공유 모델은 명시한다 |
| L-4 | Container에는 Measure가 필요하고 표준 합성 연산은 존재와 기준선을 함께 전달 | Measure{}, 잘못된 기준선, 자식 누락도 작성 가능하다. 디버그 배치 검사와 합성 속성 테스트가 필요하다 |
| M-1/M-2 | Widget의 마운트 후 세터와 수동 dirty 선택을 제거하고 추적 읽기로 자동 구독 | 일반 변수 대입, 내부 포인터 변이, 잘못 구현한 테마·파생 값까지 추적할 수 없다 |
| U-4/C-1 | 공개 Widget에 승격될 내장 세터가 없고 역할을 등록하는 단일 경로를 제공 | 사용자가 역할을 빼거나 빈 Handlers를 반환할 수 있다. 필수 layout·역할 필드는 등록 시 확인한다 |
| L-6 | 구체 Widget은 nil과 typed-nil을 자식으로 받지 않는다 | Widget{}과 제로 옵션, nil 함수, 인터페이스 Source의 typed-nil은 생성 경계에서 일관되게 거부한다. Empty만 의도적 공백이다 |
| 문맥 | 단계별 메서드 집합이 다르다 | 컨텍스트 복사·저장·제로값·바깥 UI 캡처에는 선형 타입 보장이 없다 |

## 5. 단순함과 성능

**값 체인 결과 폐기**는 Go에서 일반적으로 막을 수 없다. `b := Box(x); b.Pad(16)`은 이 안에서 메서드가 없어 실패한다. 단독 `Pad(16)`이나 `h.WithSlider(s)` 결과를 버리는 코드는 여전히 합법이다. 순수 설정 생성자의 결과 폐기만 gguivet로 진단한다. 옵션 함수 이름이 많아지는 비용은 widget/ui 패키지와 설정 구조체로 나눈다. 동일 이름의 BindDisabled를 여러 컨트롤이 공유하려면 공통 옵션 타입을 설계하거나 패키지를 한정한다. 무타입 `...any` 옵션은 피한다.

커스텀 리프는 setup, 측정, 그리기 세 콜백이 기본이다. 정적 리프는 이 세 함수를 묶는 편의 생성자를 제공할 수 있다. Dial처럼 상호작용이 있으면 역할 하나를 더 작성한다. 큰 컨트롤에서는 setup 내부에서 비공개 상태 구조체 하나를 만들고 그 메서드 값을 넘겨도 된다. 컨테이너는 자식별 Paint 루프를 작성하지 않는다. 대신 비표준 배치, 임의의 합성 순서와 오프스크린 효과를 plan으로 표현하는 비용이 있다.

- 선언 시 레시피, 자식 복사, 옵션 클로저가 할당될 수 있다. 마운트 시 출현당 node, 상태·콜백 환경, 구독이 필요하다. 재사용은 선언 메모리를 절약하지만 런타임 비용은 출현 수에 비례한다. 드문 역할 데이터는 필요할 때만 할당한다.
- 정상 프레임에서는 setup과 옵션을 재실행하지 않는다. plan은 노드별 재사용 버퍼에 두고 시험 측정은 패스별 임시 버퍼에서 처리한다. 커밋한 결과가 반환된 임시 메모리를 참조하지 않도록 소유권을 이전한다. 부모는 자식 결과 참조만 저장하고 후손 전체를 복사하지 않는다. 캐시 퇴출 시 참조를 지운다.
- 고정 트리의 무변경 및 단일 색상 변경에서 프로토콜 자체의 추가 할당 0을 목표로 한다. 실제 수치는 미측정이다. 함수 값 탈출, interface boxing, Textf, 구독 재구성, 다중 측정에서 할당될 수 있다. 1천/1만 노드의 최초 마운트, 정지, 단일 paint, baseline 변동, 전체 resize, keyed reorder를 분리해 `go test -bench . -benchmem`과 escape 분석으로 기존 구현과 비교한다. 프레임 시간과 함께 재측정 수, damage 면적, 유지 힙도 기록한다.

## 6. 이행과 검증

1. 현재 실제 창의 skipFrame·부분 damage 경로를 쓰는 회귀 하네스를 먼저 만든다. Probe 전체 렌더와 동일한 입력·시계로 픽셀, hit 순서, 접근성, 포커스를 대조한다. 먼 위치의 BindFill을 Post로 바꾸기, 폭 0, 그림자 축소, 테두리 변경, 기준선만 바뀌는 경우를 포함한다.
2. D1 문맥과 내부 node, plan 순회, 두 채널을 한 수직 경로로 연결한다. Text·Box·Row·Input·Dial·If부터 변환하고 첫 실제 창에서 검증한다. 기존 Canvas.Paint 직접 호출과 Owner.Changed를 새 공개 API로 보존하지 않는다.
3. 100개 이상 widget/ui는 go/packages와 go/types로 생성자, 수신자 변경, 임베딩 승격, 선택적 인터페이스, 자식 호출을 목록화한다. 선언 필드·Source 지원·공통 옵션·이벤트 매핑을 명시한 작은 스키마에서 go generate로 타입별 옵션, Bind 함수, 문서와 컴파일 예제를 생성한다. 무효화 채널은 실제 읽기 위치가 결정한다. 기존 변경 메서드 이름만 보고 채널이나 가변 상태 소유권을 자동 추론하지 않는다.
4. go/ast 변환기로 한 표현식의 `Box(x).Pad(16).BindFill(c)`를 `Box(x, Pad(16), BindFill(c))`로 바꾼다. 평가 순서가 달라질 수 있는 부수 효과, 별칭, 저장 후 호출, 외부 공개 포인터, 승격된 메서드는 수동 검토 목록으로 보낸다. 입력·스크롤·오버레이·가상화·차트의 가변 캐시는 setup 소유로 옮기고 외부 명령은 모델이나 명시적 컨트롤러로 전환한다.
5. 공개 전환 시 구 Widget 인터페이스와 선택적 탐색, 전역 scope 경로, goid 패키지와 관련 빌드 태그를 삭제한다. 구 API 어댑터를 상시 유지하면 직접 호출과 인스턴스 공유가 되살아난다. 외부 패키지 음성 테스트는 go/types로 실패 지점과 원인을 각각 검사한다.
6. 상태 전이 퍼징은 삽입·삭제·재정렬·중복·토글·전송 지연·resize를 섞는다. 참조 모델과 비교할 불변식은 살아 있는 ID의 유일성, 키별 note 보존, 세대 폐기 후 Post 무효, cleanup 정확히 한 번, 모달 뒤 포커스 금지다. 레이아웃 퍼징은 중첩 Inset/Row/Empty에서 간격 개수, 기준선 이동, present인 0 크기, 무한 상한을 확인한다. 별도로 IME 조합 중 Responsive 왕복과 포인터 캡처 중 삭제를 실제 백엔드에서 검증한다.

## 7. 대안 비교와 결론

| 기준 | 현행 가변 Widget | 공개 Spec + Node | 구체 Widget + 내부 공통 node |
|---|---|---|---|
| 자식 우회 호출 | 가능 | Node 노출 범위에 따라 다름 | 부모 API에 호출 대상 없음 |
| 같은 선언 반복 | 가변 필드 충돌 | 출현별 Mount | 출현별 setup |
| 작성 비용 | 한 타입, 암묵적 훅 다수 | 보통 두 타입과 연결 코드 | 함수 하나와 콜백, 필요 시 상태 한 타입 |
| 사후 변경 | 수동 무효화 | Node API 설계에 좌우 | 옵션 고정, Source 관찰 |
| 기준선·공백 | 선택적 인터페이스 | Measure 채택 시 통합 가능 | Measure와 표준 합성에 포함 |
| 자유도와 비용 | 직접 그리기 자유, 계약 취약 | 세밀한 구현 제어, 위젯별 프로토콜 비용 | plan 저장과 옵션 전환 비용, 직접 순회 제한 |
| 상태 승계 | 사후 Adopt에 의존 | 명시적 Update 설계 가능 | 안정된 슬롯·행 Source 유지, 임의 레시피 교체는 초기화 |

D2의 핵심 결정은 사용자에게 공개할 연산의 범위다. 선언은 복사할 수 있고, 마운트 상태는 엔진만 만들며, 자식 순회는 배치 결과로 한 번만 결정한다. 컴파일러는 직접 호출과 단계 혼동을 거부한다. 클로저 소유권, 의미 있는 배치, 실제 렌더링 일치는 런타임 계약과 동작 테스트로 검증한다.
