# D2 제안 (Fable): 값인 선언, 복제되는 노드, 정체성을 운반하는 컨텍스트

기준 커밋 `00e7e71` · 선행 결정 [D1 선택지 B](../d1-synthesis.md) · 문제 목록 [ergonomics-issues.md](../ergonomics-issues.md) · Go 1.27.4에서 프로토타입 컴파일·테스트·퍼징 완료

요구사항: **"D2를 타입 시스템 차원에서 뿌리 뽑고 싶지만, 단순함을 유지하고 싶다."**

---

## 0. 결론

`WidgetSpec`/`Node` 전면 분리가 주는 안전성을, **커스텀 위젯 1타입**을 유지한 채 얻을 수 있다. 세 가지 결정이 전부다.

1. **`Widget`은 값인 선언이다.** 메서드는 `Blueprint() Blueprint` 하나뿐이고 `Layout`/`Paint`가 없다. 그래서 `child.Paint(...)`는 쓸 수 없는 문장이 된다.
2. **런타임 노드는 프레임워크가 프로토타입 값을 복제해서 만든다.** 작성자는 타입 하나를 쓰고 `ggui.New(Dial{...})` 한 줄로 선언을 만든다. 같은 값을 두 자리에 꽂으면 노드가 둘 생기므로 `Row(a, sep, b, sep)`는 그냥 안전하다. Spec→Node 필드 복사 코드도, `Update` 훅도 없다.
3. **정체성은 위젯이 아니라 컨텍스트가 운반한다.** `*Mount` ⊃ D1 `Build`, `*Layout`·`*Paint` ⊃ D1 `Read`, `*Input` ⊃ D1 `UI`. 어느 컨텍스트로 읽었는지가 곧 무효화 채널이고, 마운트 경로가 곧 `AutoID`다. `goid`가 설 자리가 없다.

이 구조에서 현행 문제는 다음처럼 사라진다.

| 문제 | 현행 원인 | 제안 후 |
|---|---|---|
| `C-1` `child.Paint` 직접 호출 | 자식이 `Layout`/`Paint`를 가진 인터페이스 | **컴파일 에러** (자식은 `Widget` 값 또는 불투명 `Slot`) |
| `M-3` 인스턴스 재사용 파괴 | 선언이 곧 가변 인스턴스 | **구조적으로 안전** (자리마다 복제) |
| `M-1`/`M-2` 세터 리페인트 누락, 5갈래 무효화 | 마운트 후 세터 + 수동 `Changed()` | **표현 불가** (마운트된 노드에 닿는 세터가 없음) + 읽은 패스가 채널 |
| `L-4` `Vacant`/`Baseliner` 전달 누락 | 래퍼마다 손으로 전달하는 선택적 인터페이스 | **쓸 코드가 없음** (측정·배치에서 프레임워크가 유도) |
| `C-1` 숨은 선택적 인터페이스 15종 | 핸들러 객체 타입 단언 | `Handlers` 구조체 1개: 오타·시그니처 불일치는 **컴파일 에러** |
| `U-4` 임베딩 체이닝 붕괴 | 승격된 세터가 임베드 타입을 반환 | 정의 지점에서 **컴파일 에러** (`fluent[W]` 단언) |
| `goid` 기반 `AutoID` | 생성 시점에 고루틴에서 소유자 조회 | 마운트 시점에 부모가 주어짐: **경로 기반 정체성** |

Go가 막지 못하는 것은 5장에 따로 모았다. 가장 큰 잔여 비용은 세 가지다: 값 타입 플루언트 결과를 버리는 문장(`b.Pad(16)`)은 컴파일된다(40줄 vet 규칙으로 마감), `Responsive` 양쪽 배치에서 상태를 잇려면 `ggui.Stable` 한 단어가 필요하다, 그리고 240개 `Layout` 구현의 이행이다.

---

## 1. 핵심 아이디어와 타입 설계

### 1.1 근본 원인

현행 `Widget`은 한 타입이 세 역할을 한다.

```go
type Widget interface {
	Layout(c Constraints, env Env) Size // ① 프레임워크가 구동하는 프로토콜
	Paint(dst *Canvas, r Rect)
}
// ② 사용자가 조립하는 선언  ③ 프레임별 상태를 담는 인스턴스 — 모두 같은 *BoxWidget
```

- ①과 ②가 같아서, 자식을 든 사람은 누구나 프로토콜을 직접 호출할 수 있다(`C-1`).
- ②와 ③이 같아서, 선언을 두 번 쓰면 인스턴스가 공유되고(`M-3`), 마운트 후에도 세터가 닿는다(`M-1`/`M-2`).
- 프로토콜이 `(Constraints, Env) Size`와 `(Canvas, Rect)`뿐이라, 그 밖의 모든 것(`Vacant`, `Baseline`, 입력 능력, 정체성, 테마·Rect 캐싱)이 선택적 인터페이스와 수동 훅으로 새어 나갔다(`L-4`, `C-1`).

전통적 Spec/Node 분리는 ②③을 타입 둘로 가른다. 이 제안은 **②③을 타입이 아니라 값과 주소로 가른다**: 선언은 값(`Dial`), 인스턴스는 프레임워크가 복제해 둔 주소(`*Dial`)다. Go의 메서드 집합 규칙이 나머지를 한다 — `Layout`/`Paint`는 포인터 리시버라 값인 선언에는 없다.

### 1.2 선언: `Widget`, `Blueprint`, `New`

```go
package ggui

// Widget은 선언이다: 무엇을 마운트할지 말하는 불변 값.
// Layout도 Paint도 없으므로, 이것을 든 쪽은 구동할 수 없다.
type Widget interface {
	Blueprint() Blueprint
}

// Blueprint는 모든 Widget이 환원되는 불투명한 레시피다. 제로값은 "없는 자식".
type Blueprint struct {
	spec  spec  // 비공개: 노드를 찍어내는 법
	key   any   // Key/Stable
	hints []any // 부모용 데이터: Flex, Positioned …
}

func (b Blueprint) Blueprint() Blueprint { return b }

// Node는 커스텀 위젯의 런타임 절반이다. 마운트마다 하나씩,
// New에 준 프로토타입을 복사해 만들어진다.
type Node interface {
	Mount(m *Mount)                        // 1회: 자식 마운트, 핸들러 등록, 수명 자원
	Layout(lc *Layout, c Constraints) Size // 자식 측정·배치 후 자기 크기
	Paint(pc *Paint)                       // pc.Rect()에 그리고 자식을 그린다
}

type NoMount struct{}        // 마운트 시 할 일이 없는 노드가 임베드
func (NoMount) Mount(*Mount) {}

type PaintsChildren struct{}  // 자기 그림이 없는 노드가 임베드
func (PaintsChildren) Paint(pc *Paint) { pc.Children() }

// New는 proto의 복사본을 노드로 갖는 위젯을 선언한다.
// proto에는 설정만 담는다. 마운트가 소유하는 것은 Mount에서 만든다.
func New[T any, P interface {
	*T
	Node
}](proto T) Blueprint
```

`New`의 구현은 리플렉션 없이 세 줄이다.

```go
func (s *protoSpec[T, P]) instantiate() Node {
	n := new(T)
	*n = s.proto // 값 복사: 자리마다 새 인스턴스
	return P(n)
}
```

- `P`는 제약 타입 추론으로 정해지므로 호출부는 `ggui.New(Dial{...})`다.
- `New`에 포인터를 넘기면 `**Dial`이 `Node`가 아니어서 컴파일되지 않는다(3장 ②). **공유 인스턴스를 프레임워크에 건넬 방법이 타입 수준에서 없다.**
- `Mount`는 필수 메서드다. 선택적 훅으로 두면 시그니처를 틀렸을 때 조용히 호출되지 않는 `C-1`이 재현된다. 필요 없으면 `NoMount`를 임베드한다. 임베드한 채 `Mount`를 틀린 시그니처로 정의하면 승격된 메서드가 가려져 컴파일 에러가 난다(`wrong type for method Mount: have Mount(ggui.Mount), want Mount(*ggui.Mount)`, 확인함). 빠져나가는 것은 이름 자체를 틀린 경우(`Mout`)뿐이다.

### 1.3 런타임: `Slot`과 세 컨텍스트

부모가 자식에 대해 갖는 것은 `Slot`뿐이다.

```go
// Slot은 마운트된 자식 하나에 대한 부모의 핸들이다. 불투명하다:
// 받아 주는 곳은 그 부모 자신의 Layout·Paint 컨텍스트뿐. 제로값은 없는 자식.
type Slot struct{ n *node }
func (s Slot) IsZero() bool
```

세 컨텍스트는 각각 D1의 Capability 하나를 임베드하고, 그 패스에서만 뜻이 있는 연산을 더한다.

```go
// ── 마운트: D1 Build + 구조 ────────────────────────────────────────────
type Mount struct {
	Build // b.Watch, b.Effect, b.OnCleanup, b.Port — 읽기·쓰기 없음
	// …
}
func (m *Mount) Child(w Widget) Slot          // nil Widget → 제로 Slot
func (m *Mount) Children(ws []Widget) []Slot
func (m *Mount) Handle(h Handlers)            // 입력 능력: 프레임마다가 아니라 여기서 1회
func (m *Mount) Keep[S any](init func() *S) *S // 정체성에 붙는 상태(재빌드·이동 승계)
func (m *Mount) Spring(target Source[float64]) Source[float64] // 마운트 수명 애니메이션
func (m *Mount) Provide(key *EnvKey, v any)   // 서브트리 Env
func (m *Mount) Transparent()                 // 힌트가 통과하는 래퍼임을 선언
func (m *Mount) Outlet() *Outlet              // 동적 자식 1개 (1.8)
func (m *Mount) Slots() *Slots                // 키 있는 동적 자식 N개 (1.8)

// ── 레이아웃: D1 Read(레이아웃 채널) + 측정·배치 ───────────────────────
type Layout struct {
	Read // lc.Get(src): 레이아웃 의존성
	// …
}
func (lc *Layout) Env() *Env
func (lc *Layout) Prop[T any](p property.Value[T]) T
func (lc *Layout) Measure(s Slot, c Constraints) Measure
func (lc *Layout) Place(s Slot, at Point)     // 노드 원점 기준. 생략하면 (0,0)
func (lc *Layout) Hint[H any](s Slot) (H, bool)
func (lc *Layout) Baseline(fromTop float64)   // 글자를 직접 그리는 리프만
func (lc *Layout) Absent()                    // 이번 레이아웃에 아무것도 안 보임
func (lc *Layout) Present()                   // 자식이 다 없어도 자기 그림이 있음

// ── 페인트: D1 Read(페인트 채널) + 그리기 ──────────────────────────────
type Paint struct {
	Read    // pc.Get(src): 페인트 의존성
	*Canvas // FillRect, StrokeLine, PushClip … 위젯을 모르는 순수 그리기 표면
	// …
}
func (pc *Paint) Env() *Env
func (pc *Paint) Rect() Rect                  // 부모가 배치한 자리 + Layout이 돌려준 크기
func (pc *Paint) Prop[T any](p property.Value[T]) T
func (pc *Paint) Child(s Slot)                // Layout이 배치한 자리에
func (pc *Paint) ChildAt(s Slot, origin Point) // 스크롤 오프셋·드래그처럼 페인트가 정하는 자리에
func (pc *Paint) Children()
func (pc *Paint) Hovered() bool               // 입력 상태는 윈도우가 정체성으로 보관
func (pc *Paint) Pressed() bool
func (pc *Paint) Focused() bool

// ── 입력: D1 UI + 대상 노드 ────────────────────────────────────────────
type Input struct {
	UI // in.Set, in.Peek, in.Update, in.Async — 추적 읽기 없음
	// …
}
func (in *Input) Rect() Rect // 마지막으로 그려진 자리
func (in *Input) Focus()
func (in *Input) Repaint()   // 소스 밖에 둔 상태를 위한 탈출구
func (in *Input) Relayout()
```

`Canvas.Paint(w Widget, r Rect)`는 삭제한다. `Canvas`는 위젯을 모르는 그리기 표면으로 남는다.

**커스텀 위젯이 더 이상 하지 않는 일** (`C-1`의 수동 훅 목록 그대로):

| 현행 수동 훅 | 제안 후 |
|---|---|
| `d.theme = theme.Of(env)`를 `Layout`에서 캐싱 | `theme.Of(pc.Env())`를 쓰는 자리에서 읽음 |
| `d.rect = r`을 `Paint`에서 캐싱 | `in.Rect()` |
| `d.Sync()`, `props.Layout().EndLayout()`, `props.Changed()` | 없음 (읽은 컨텍스트가 추적) |
| `d.AutoKey()`, `SetKey`, `HitID`, `Adopt(prev any)` | 없음 (정체성은 마운트가 부여) |
| `d.Hit(dst, r, d, cursor)`를 매 프레임 | `m.Handle(...)` 1회 |
| `Hovered`/`Pressed`/`Focused` 필드 유지 | `pc.Hovered()` … |
| `Baseline()`/`Vacant()` 전달 | 없음 (1.4) |
| `childRect`/`rects` 저장 후 `Paint`에서 더하기 | `lc.Place` → `pc.Child` |

### 1.4 `Measure`: `Absent`와 `Baseline`은 쓰는 코드가 없다

```go
type Measure struct {
	Size        Size
	Baseline    float64 // 자식 상단 기준, HasBaseline일 때
	HasBaseline bool
	Absent      bool // 아무것도 보이지 않음: 공간도 gap도 차지하지 않는다
}
```

`lc.Measure`가 이것을 돌려주고, 노드의 `Layout`은 `Size`만 반환한다. 노드 자신의 `Absent`/`Baseline`은 프레임워크가 **측정과 배치 기록에서 유도**한다.

```go
// 노드가 직접 말하지 않은 것을 유도한다(프로토타입 kernel 그대로).
func (n *node) finish(size Size) Measure {
	m := Measure{Size: size}
	measured, present := n.nilMeasured, 0 // nil 자식 측정도 "없는 자식을 측정함"
	n.eachKid(func(k *node) {
		if k.seen != n.seq { return } // 이번 Layout에서 측정한 자식만
		measured++
		if k.meas.Absent { return }
		present++
		if !m.HasBaseline && k.meas.HasBaseline {
			m.Baseline, m.HasBaseline = k.at.Y+k.meas.Baseline, true // 배치 오프셋만큼 이동
		}
	})
	if n.baselineSet { m.Baseline, m.HasBaseline = n.ownBaseline, true }
	if n.absentSet || (!n.presentSet && measured > 0 && present == 0) {
		return Measure{Absent: true}
	}
	return m
}
```

규칙은 두 줄이다.

- **Baseline** = 첫 번째로 보이는 자식의 baseline + 그 자식을 놓은 Y. 리프만 `lc.Baseline(y)`로 직접 말한다.
- **Absent** = 측정한 자식이 전부 Absent. 자식이 없는 리프는 보이는 것으로 본다. 자기 그림이 있는 컨테이너(채움·테두리·고정 크기가 있는 `Box`)만 `lc.Present()`로 뒤집는다. Absent인 노드는 크기 0으로 취급되고 그려지지 않는다.

현행에는 `Baseline()` 전달 구현이 59개, `Vacant()` 구현이 17개 있고 `Presence`·`Reveal`·`EachKeyed`·`Cached`·`Opacity`·`Transform`·`Pointer`·`Focus`가 `Vacant`를 빠뜨렸다(`L-4`). 제안 후에는 전달 코드가 0개이고 빠뜨릴 대상이 없다.

### 1.5 2채널 무효화: 읽은 컨텍스트가 채널이다

`property`는 리터럴 또는 빌린 소스를 담는 값 하나로 줄어든다.

```go
package property

type Value[T any] struct {
	lit T
	src reactive.Source[T]
}
func Lit[T any](v T) Value[T]
func Bind[T any](s reactive.Source[T], setter string) Value[T] // nil이면 세터 이름과 함께 패닉
func (v Value[T]) Get(r reactive.Read) T // Read 없이는 풀 수 없다
```

`Owner`, `Changed`, `Watch`, `Layout().EndLayout()`, `Equal`의 리플렉션 비교는 모두 사라진다. 채널은 선언하는 것이 아니라 **어디서 읽었는지로 결정**된다.

```go
func (n *textNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	s := lc.Prop(n.text) // Layout에서 읽음 → 문자열이 바뀌면 다시 측정
	...
}
func (n *textNode) Paint(pc *ggui.Paint) {
	pc.DrawText(pc.Rect(), pc.Prop(n.text), pc.Prop(n.color)) // 색은 Paint에서만 읽음 → 다시 그리기만
}
```

- `lc`로 읽은 소스가 바뀌면: 그 노드와 조상이 레이아웃 dirty. 깨끗한 형제·자손은 `lc.Measure`에서 캐시로 답한다(같은 제약 + clean ⇒ `Layout` 호출 없음).
- `pc`로 읽은 소스가 바뀌면: 그 노드의 Rect만 damage. 레이아웃은 0회.
- `*Mount`에는 `Get`이 없다: 마운트 시 스냅샷 읽기(`R-1`의 위젯판)는 컴파일 에러다.
- `*Input`에는 `Get`이 없다: 핸들러의 부수 구독(`R-2`의 위젯판)은 컴파일 에러다.

이것이 `M-1`을 구조적으로 닫는 이유다. `Layout`/`Paint`의 동적 입력은 (a) 불변 설정, (b) 컨텍스트로 읽은 소스 둘뿐이고, (a)는 바뀔 수 없으며 (b)는 읽은 패스가 추적한다. `Invalidate(env)`·`Relayout(env)`·`Component.Invalidate()`·`Window.Repaint()`·`RepaintAll()`(`M-2`)과 `Cached`·`LayoutBoundary.Begin/End`의 수동 프로토콜은 공개 API에서 사라지고, 노드별 측정 캐시와 dirty 전파라는 kernel 내부 구현이 된다. `Probe`도 같은 damage 계산을 쓰므로 `M-1`이 테스트에서 가려지던 문제(`Probe`의 항상-전체-페인트)가 함께 없어진다.

테마도 같은 길을 탄다. `Paint`에서 읽은 테마 색이 바뀌면 다시 그릴 뿐이라, 테마 전환이 트리를 재빌드하던 `T-4`의 절반이 사라진다.

### 1.6 `Handlers`: 능력은 필드다

```go
// Handlers는 노드가 입력 시스템에서 받을 수 있는 전부다.
// 제로로 둔 필드는 갖지 않은 능력이다. 타입 단언으로 발견되는 인터페이스는 없다.
type Handlers struct {
	Pointer   func(in *Input, ev PointerEvent) bool // 누른 뒤에는 드래그·릴리스가 포인터 위치와 무관하게 온다
	Key       func(in *Input, ev KeyEvent) bool     // false면 단축키로 계속 간다. 있으면 포커스 가능
	Semantics func(r Read) SemanticsNode            // 추적됨: 소스가 바뀌면 다시 기술
	Action    func(in *Input, a SemanticAction) bool
	Disabled  property.Value[bool]                  // 위 전부를 끈다(BindDisabled가 그대로 꽂힘)
	Cursor    CursorShape

	CaptureDrag      bool                    // ← DragCapturer
	CaptureTouchDrag bool                    // ← TouchDragCapturer
	SkipTab          bool                    // ← TabStopper
	ClaimsChord      func(ev KeyEvent) bool  // ← ChordClaimer
	KeyRelease       func(in *Input, ev KeyEvent)       // ← KeyReleaseHandler
	Tick             func(in *Input) (consumed bool)    // ← TickHandler
	Within           WithinHandlers                     // ← Pointer/Key/FocusWithinHandler
	Reveal           func(r Rect)                       // ← Revealer
	Drag             DragSource                         // ← Draggable
	Drop             DropTarget                         // ← DropTarget/DropHandler
}
```

- `KeyConsumer`는 `Key`의 반환값으로 흡수된다(처리하지 않으면 `false` → 단축키 실행).
- `Adopter`·`Identified`·`Semantic`·`Describer`·`Control`은 정체성·`Semantics` 필드로 대체되어 사라진다.
- 핸들러는 마운트 때 한 번 등록하므로 메서드 값 클로저는 프레임마다가 아니라 노드당 1회 할당된다.
- 핸들러는 D1 규약대로 `UI`를 받는다(`*Input`이 임베드). 그래서 `ggui.Action`(`count.SetTo(0)`)을 `onTap(in.UI)`로 그대로 실행한다.

타입 시스템이 사 주는 것을 정확히 말하면: **능력 이름의 오타, 시그니처 불일치, 타입 불일치는 컴파일 에러**가 되고(3장 ④), 능력 목록은 한 구조체의 필드로 자동완성에 뜬다. 필요한 능력을 몰라서 안 적는 것은 여전히 가능하다 — 그것은 선택적 능력의 본성이다.

### 1.7 정체성: `goid` 없는 `AutoID`, `Key`, `Stable`, `Keep`

현행 `AutoID`는 **생성** 시점에 "지금 이 고루틴에서 실행 중인 소유자"를 물어야 해서 `goid`가 필요했다. 제안에서는 선언이 생성 시점에 아무것도 묻지 않는다. 정체성은 **마운트** 시점에 부여되고, 마운터는 부모를 인자로 받는다.

```go
// ident는 노드의 정체성이다: 부모 정체성 아래의 자리, 또는 키.
// 같은 자리·키에 다른 노드가 들어서도 살아남는다.
type ident struct {
	owner *ident
	k     any          // 슬롯 인덱스 또는 키
	kind  reflect.Type // 이 정체성을 만든 노드의 종류
	kids  map[any]*ident
	keys  map[any]*ident        // 키 경계일 때
	node  *node                 // 현재 주인
	cells map[reflect.Type]any  // Keep 셀
}

func (w *Window) claim(parent *node, kind reflect.Type, key, index any) *ident
```

- **자리 기반(기본)**: `parent.id.kids[슬롯 인덱스]`. 마운트 때 맵 조회 1회, 프레임당 비용 0.
- **키 기반**: `ggui.Key(w, k)` 또는 `.Key(k)` → 가장 가까운 **키 경계**(루트, `If`/`View` 분기, `EachKeyed`, `Responsive`)의 `keys[k]`. 같은 경계 안에서 같은 키가 동시에 두 번 마운트되면 즉시 패닉한다.
- **`ggui.Stable(w)`** = 아무도 갖지 않은 새 키를 붙인 `Key`. 반환된 값 하나가 경계 안 어디에 꽂히든 같은 정체성이다.
- **승계 규칙**: 서브트리가 교체되면(`View` 재빌드, `Responsive` 전환) 새 노드는 같은 자리·키의 정체성을 **종류가 같을 때만** 이어받는다(React의 위치+타입 규칙). 아무도 이어받지 않은 정체성은 교체 직후 sweep에서 사라진다.
- **정체성에 붙는 것**: 포커스·호버·프레스(윈도우가 `*ident`로 보관), 그리고 `m.Keep[S]`의 셀(캐럿, 스크롤 오프셋).

`Interactive.auto/id`, `HitID`, `Adopt`, 그리고 "ID가 없으면 Rect로 매칭"하는 히트 리전 입양(`canvas.go:990-1042`)은 이 하나로 대체된다. `Tooltip`/`HoverCard`가 Rect로 상태를 잡아 스크롤 시 초기화되던 문제(`U-6`)도 같은 이유로 없어진다.

이 프레임워크는 Solid식이다(컴포넌트 setup은 1회, 동적 값은 소스). 그래서 Flutter/React식 "새 Spec으로 기존 노드를 `Update`"가 필요 없다. **교체 + 정체성 승계**로 충분하고, 그 덕에 위젯마다 `Update` 훅을 요구하지 않는다. 이것이 1타입을 유지할 수 있는 두 번째 이유다.

### 1.8 동적 구조: `Outlet`과 `Slots`

`If`·`Keyed`·`View`·`EachKeyed`·`Responsive`는 특권 경로가 아니라 **커스텀 위젯과 같은 프로토콜**로 쓰였다.

```go
// Outlet: 분기 값으로 고르는 자식 최대 1개.
func (o *Outlet) Show(lc *Layout, branch any, build func(b Build) Widget) Slot

// Slots: 키 있는 자식 집합.
func (s *Slots) Ensure(lc *Layout, key any, build func(b Build) Widget) Slot
func (s *Slots) Commit(lc *Layout) // 이번에 Ensure하지 않은 자식을 dispose
```

`Keyed`의 전체 구현이다. 현행의 `Component` + `Derived` + `Follow` + `Scope.Mount` + `Invalidate` 조합이 이것으로 바뀐다.

```go
type keyed[K comparable] struct {
	PaintsChildren
	key   Source[K]
	build func(Build, K) Widget
	out   *Outlet
}

func (n *keyed[K]) Mount(m *Mount) { m.Transparent(); n.out = m.Outlet() }
func (n *keyed[K]) Layout(lc *Layout, c Constraints) Size {
	k := lc.Get(n.key) // 레이아웃 의존성: 키가 바뀌면 이 노드를 다시 레이아웃
	child := n.out.Show(lc, k, func(b Build) Widget { return n.build(b, k) })
	return lc.Measure(child, c).Size // 분기가 nil이면 Absent가 유도된다
}
```

분기 빌더는 D1 규약대로 `Build`를 받는다. 그 `Build`의 수명은 분기다: 분기가 바뀌면 분기의 노드를 dispose한 뒤 그 `OnCleanup`·`Watch`가 끝난다. `Component`/`View`/`Reactive`의 eager/lazy 분열(`R-3`)은 "모든 빌더는 마운트 때 실행"으로 통일된다.

### 1.9 부모용 데이터: `Hint`

`L-3`(`Expanded`/`Positioned`는 직계 자식이어야 함)의 원인은 부모가 `child.(*FlexWidget)`으로 타입 단언하는 것이다. 제안에서는 `Expanded`가 노드가 아니라 선언에 붙는 데이터다.

```go
func Hint[H any](w Widget, h H) Blueprint         // ggui
func Expanded(child ggui.Widget) ggui.Blueprint { // widget
	return ggui.Hint(child, Flex{1})
}
// Row의 Layout에서:
if f, ok := lc.Hint[Flex](s); ok { ... }
```

- `Expanded(ggui.If(cond, ...))`: 힌트는 `If` 슬롯에 붙고, `If`가 Absent면 Row가 몫과 gap을 주지 않는다(`L-3`의 유령 슬롯 해소).
- `m.Transparent()`를 선언한 래퍼(`Opacity`, `Component` …)는 힌트를 통과시킨다.
- 아무 부모도 읽지 않은 힌트(`Box(Expanded(x))`)는 첫 레이아웃에서 결정적으로 보고된다. 이것은 런타임 검출이다(3장 범위 밖, 5장 참고).

### 1.10 D1과의 대응

| D1 Capability | D2 컨텍스트 | 더해지는 것 | 그래서 컴파일 에러가 되는 것 |
|---|---|---|---|
| `Build` (수명 소유, 읽기·쓰기 없음) | `*Mount` | `Child`, `Handle`, `Keep`, `Outlet` | 마운트 시 스냅샷 읽기, 마운트 밖 자식 생성 |
| `Read` (추적 읽기) | `*Layout` | `Measure`, `Place`, `Hint` | 레이아웃에서 그리기·쓰기 |
| `Read` (추적 읽기) | `*Paint` | `Canvas`, `Child`, `Hovered` | 페인트에서 측정·배치·쓰기·마운트 |
| `UI` (쓰기·Peek) | `*Input` | `Rect`, `Focus` | 핸들러의 추적 읽기, 핸들러에서 측정 |
| `Port` | `m.Port()` (`Build` 경유) | — | 언마운트 후 전송은 `false` |

Go 1.27 제네릭 메서드는 임베드를 통해 승격된다(프로토타입에서 확인). 그래서 `lc.Get(src)`, `in.Set(state, v)`, `m.Watch(src, fn)`이 D1의 `r.Get`, `u.Set`, `b.Watch` 그대로다.

### 1.11 내장 위젯의 세터 정책: 전부 값, 마운트 후 세터 없음

```go
// 공개 타입은 비공개 노드 프로토타입을 감싼 불변 값이다.
type BoxWidget struct {
	n   boxNode
	key any
}

type boxNode struct { // 설정 + 마운트 상태가 한 구조체
	content     ggui.Widget
	pad         ggui.EdgeInsets
	width       property.Value[float64]
	fill        property.Value[string]
	borderWidth float64
	// …
	child ggui.Slot // Mount에서 만든다
}

func Box(child ggui.Widget) BoxWidget { return BoxWidget{n: boxNode{content: child}} }

func (b BoxWidget) Pad(all float64) BoxWidget { b.n.pad = ggui.Insets(all); return b }
func (b BoxWidget) Fill(c string) BoxWidget   { b.n.fill = property.Lit(c); return b }
func (b BoxWidget) BindFill(s ggui.Source[string]) BoxWidget {
	b.n.fill = property.Bind(s, "BindFill")
	return b
}
func (b BoxWidget) Key(k any) BoxWidget       { b.key = k; return b }
func (b BoxWidget) Blueprint() ggui.Blueprint { return ggui.Key(ggui.New(b.n), b.key) }
```

정책은 한 줄이다: **위젯은 값이다. 세터는 바뀐 복사본을 돌려준다. 마운트 뒤에 바뀌어야 하는 것은 `BindX`에 소스를 준다.**

- `X(v)`와 `BindX(src)`는 같은 `property.Value[T]` 필드에 쓴다. 호출 순서에 따라 바인딩이 끊기던 `T-4`의 `Border`/`BindBorderColor` 문제는 "마지막 대입이 이긴다"로 정리된다.
- `*Item` 계열의 값/포인터 혼재(`U-1`)는 "전부 값"으로 끝난다.
- 구조 세터를 마운트 후 호출하면 조용히 깨지던 문제(`M-2`의 `Scroll.Horizontal`, `Within.OnHover`)는 호출할 대상이 없어 사라진다.
- 노드 타입이 비공개라 `BoxWidget`의 공개 메서드 집합에 `Mount`/`Layout`/`Paint`가 보이지 않는다. "2계층"의 실제 비용은 **래퍼 구조체 한 줄**이고 필드 중복·복사 코드는 없다.
- 명령형 조작(스크롤 이동, 포커스 주기)은 세터가 아니라 핸들 객체다: `ScrollController`, `FocusRef`를 선언에 넘기고 노드가 `Mount`에서 연결한다. 현행에도 있는 패턴이다.
- `nil`/typed-nil(`L-6`): 내장 위젯이 값이므로 `(*BoxWidget)(nil)`이 존재할 수 없다. `nil` 인터페이스는 `m.Child` 한 곳에서 "없는 자식"으로 통일된다. `Box(child ...Widget)`의 "2개 이상이면 런타임 패닉"은 `Box(child Widget)`로 시그니처가 막는다.

---

## 2. 사용자 코드 네 가지 시나리오

아래 코드는 모두 프로토타입에서 컴파일되고 테스트로 동작을 확인한 것이다(색은 프로토타입에서 문자열로 단순화했다). 상태 생성자는 D1이 `ggui.State(v)`로 적었지만 타입 `State[T]`와 이름이 겹쳐 프로토타입은 `ggui.NewState(v)`를 썼다. D2는 그 이름에 의존하지 않는다.

### ① 일반 앱 UI: 변수 재사용, 반응형 스타일, `Responsive`

```go
count, busy, danger := ggui.NewState(0), ggui.NewState(false), ggui.NewState(false)
fill := danger.Map(func(d bool) string {
	if d {
		return "red"
	}
	return "card"
})

sep := widget.Box(nil).Width(1).Height(24).Fill("border")
add := ui.Button("Add", ggui.AddBy(count, 1)).BindDisabled(busy)
reset := ui.Button("Reset", count.SetTo(0))
label := widget.TextOf(count.Map(strconv.Itoa))

root := widget.Box(widget.Row(add, sep, reset, sep, label).Gap(4)).Pad(8).BindFill(fill)
```

`sep`는 값이라 두 번 꽂으면 노드가 둘이다. 테스트가 확인한 것(`TestReuseAndTwoChannels`):

| 변경 | `Layout` 호출 | damage |
|---|---|---|
| 첫 프레임 | 7 (노드 전부) | 전체 |
| `count` 변경 → 라벨 문자열 | 3 (텍스트, Row, Box) — 버튼·구분선은 캐시 | 전체 (프로토타입은 레이아웃이 돌면 전체로 보고한다) |
| `danger` 변경 → `BindFill` | **0** | Box의 Rect |
| `busy` 변경 → `BindDisabled` | **0** | 버튼의 Rect, 그리고 입력이 꺼짐 |

`Responsive`에서 입력과 포커스를 잇는 법:

```go
name := ggui.NewState("")
field := ggui.Stable(ui.TextField(name)) // 두 배치에서 하나의 정체성
save := ui.Button("Save", nil)

widget.Responsive(300,
	widget.Row(widget.Expanded(field), save).Gap(8),
	widget.Column(save, field).Gap(8))
```

`TestResponsiveKeepsStableState`: 넓은 배치에서 필드를 클릭해 `"ab"`를 입력하고 캐럿을 한 칸 왼쪽으로 옮긴 뒤 창을 좁힌다. `Stable`이면 포커스가 유지되고 다음 입력 `"X"`가 `"aXb"`를 만든다(캐럿 승계). `Stable`이 없고 두 배치에서 자리가 다르면 필드는 새로 시작한다. 텍스트 내용은 어느 쪽이든 앱의 `State`라 유지된다. 이 비용에 대한 평가는 4.3에 있다.

`Responsive` 자체는 15줄이다.

```go
type responsiveNode struct {
	ggui.PaintsChildren
	breakpoint   float64
	wide, narrow ggui.Widget
	out          *ggui.Outlet
}

func (n *responsiveNode) Mount(m *ggui.Mount) { n.out = m.Outlet() }
func (n *responsiveNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	isNarrow := c.MaxW < n.breakpoint
	child := n.out.Show(lc, isNarrow, func(ggui.Build) ggui.Widget { return pick(isNarrow, n.narrow, n.wide) })
	return lc.Measure(child, c).Size
}
```

### ② 상태 있는 커스텀 인터랙티브 위젯: `Dial`

타입 하나, 생성자 한 줄. 드래그·키보드·애니메이션·테마·접근성 전부다.

```go
// Dial은 [0, 1] 범위의 회전 컨트롤이다.
// 공개 필드는 설정이다. 마운트가 소유하는 것(값을 따라가는 바늘)은 Mount에서 만든다:
// Dial을 꽂은 자리마다 자기 바늘이 있다.
type Dial struct {
	Value ggui.State[float64]
	Name  string

	needle ggui.Source[float64]
}

func NewDial(value ggui.State[float64], name string) ggui.Widget {
	return ggui.New(Dial{Value: value, Name: name})
}

func (d *Dial) Mount(m *ggui.Mount) {
	d.needle = m.Spring(d.Value) // 마운트 수명: 언마운트와 함께 끝난다
	m.Handle(ggui.Handlers{
		Pointer:     d.pointer,
		Key:         d.key,
		CaptureDrag: true,
		Semantics: func(r ggui.Read) ggui.SemanticsNode {
			return ggui.SemanticsNode{Role: "slider", Name: d.Name, Value: r.Get(d.Value)}
		},
	})
}

func (d *Dial) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	s := min(c.MaxW, c.MaxH, 160)
	return c.Constrain(ggui.Sz(s, s))
}

func (d *Dial) Paint(pc *ggui.Paint) {
	t, r := ui.ThemeOf(pc.Env()), pc.Rect() // 테마는 쓰는 자리에서 읽는다
	ring := t.Border
	if pc.Hovered() || pc.Pressed() {
		ring = t.Ring
	}
	pc.FillRect(r, t.Card)
	pc.StrokeRect(r, 2, ring)
	// Paint에서 읽음: 스프링의 매 스텝이 다이얼을 다시 그리고 레이아웃은 하지 않는다.
	c, radius := r.Center(), min(r.Size.W, r.Size.H)/2-4
	angle := angleOf(pc.Get(d.needle))
	pc.Line(c, ggui.Pt(c.X+math.Cos(angle)*radius, c.Y+math.Sin(angle)*radius), t.Primary)
	if pc.Focused() {
		pc.StrokeRect(r, 4, t.Ring)
	}
}

func (d *Dial) pointer(in *ggui.Input, ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerDown || ev.Kind == ggui.PointerDrag {
		c := in.Rect().Center() // Rect는 프레임워크가 기억한다
		a := math.Atan2(ev.Pos.Y-c.Y, ev.Pos.X-c.X)/math.Pi - 0.75
		for a < 0 {
			a += 2
		}
		in.Set(d.Value, min(a/1.5, 1))
	}
	return true
}

func (d *Dial) key(in *ggui.Input, ev ggui.KeyEvent) bool {
	step := 0.0
	switch ev.Key {
	case ggui.KeyLeft:
		step = -0.05
	case ggui.KeyRight:
		step = 0.05
	default:
		return false // 처리하지 않음: 이 키의 단축키는 그대로 실행된다
	}
	in.Update(d.Value, func(v float64) float64 { return max(0, min(v+step, 1)) })
	return true
}
```

현행 `examples/custom/dial.go`와 비교하면 사라진 것은 `Interactive` 임베드, `AutoKey()`, `Sync()`, `theme`/`rect` 필드 캐싱, `Hit(dst, r, d, cursor)`, `ConsumesKey`, `Describe`의 별도 인터페이스 구현, 그리고 값과 바늘을 함께 쓰는 `write()`다. **노드는 `Mount` 이후 필드를 한 번도 쓰지 않는다** — 변하는 것은 전부 소스이고, 쓰기는 `in.Set`, 읽기는 `pc.Get`이다.

`TestDial`: 같은 `dial` 값을 `Row(dial, dial)`로 두 번 꽂으면 다이얼 둘, 바늘 둘. 12시를 누르면 값 0.5, 다이얼 밖 3시 방향으로 끌면(포인터 캡처) 5/6. 스프링 4스텝 동안 매 프레임 `Layout` 0회, damage는 다이얼 두 개의 Rect. 화살표 키는 처리하고 Enter는 처리하지 않는다. 다른 다이얼로 호버를 옮기면 그 다이얼만 damage.

### ③ 커스텀 컨테이너: 패딩·테두리·클립 + `Absent`/`Baseline`

```go
// Frame은 자식 하나를 패딩과 테두리로 감싸고 클립한다.
// Absent와 Baseline에 대해 아무 말도 하지 않는다.
type Frame struct {
	Content ggui.Widget
	Pad     float64
	Border  string

	child ggui.Slot
}

func NewFrame(content ggui.Widget, pad float64, border string) ggui.Widget {
	return ggui.New(Frame{Content: content, Pad: pad, Border: border})
}

func (f *Frame) Mount(m *ggui.Mount) { f.child = m.Child(f.Content) }

func (f *Frame) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	in := ggui.Insets(f.Pad + 1)
	size := lc.Measure(f.child, c.Loosen().Shrink(in)).Size
	lc.Place(f.child, ggui.Pt(in.Left, in.Top))
	return c.Constrain(size.Inflate(in))
}

func (f *Frame) Paint(pc *ggui.Paint) {
	pc.StrokeRect(pc.Rect(), 1, f.Border)
	pc.PushClip(pc.Rect().Inset(ggui.Insets(1)))
	pc.Child(f.child)
	pc.PopClip()
}

// Pile은 자식 여럿을 위에서 아래로 쌓는다.
type Pile struct {
	ggui.PaintsChildren
	Content []ggui.Widget

	children []ggui.Slot
}

func NewPile(content ...ggui.Widget) ggui.Widget { return ggui.New(Pile{Content: content}) }

func (p *Pile) Mount(m *ggui.Mount) { p.children = m.Children(p.Content) }

func (p *Pile) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	var size ggui.Size
	for _, s := range p.children {
		m := lc.Measure(s, ggui.Constraints{MaxW: c.MaxW, MaxH: ggui.Unbounded})
		if m.Absent {
			continue
		}
		lc.Place(s, ggui.Pt(0, size.H))
		size = ggui.Sz(max(size.W, m.Size.W), size.H+m.Size.H)
	}
	return c.Constrain(size)
}
```

`TestContainersPropagate`는 세 겹의 커스텀/내장 래퍼를 통과시킨다.

```go
wrapped := custom.NewPile(widget.Opacity(custom.NewFrame(ggui.If(show, mid), 4, "border"), 0.5))
row := widget.Row(widget.Text("big").Size(20), wrapped, widget.Text("b")).Gap(10).Align(widget.AlignBaseline)
```

- `show == false`: `If` → `Frame` → `Opacity` → `Pile`이 차례로 Absent가 되어 Row가 gap을 하나만 둔다. `Frame`은 그려지지 않는다.
- `show == true`: 안쪽 텍스트의 baseline이 `Frame`의 패딩(5)만큼 이동해 올라오고, Row가 큰 글자의 baseline에 맞춘다.

세 컨테이너 어디에도 `Vacant`/`Baseline` 코드는 없다.

### ④ 동적 서브트리: `If` / `EachKeyed` / `Component`

```go
// Component: 마운트마다 setup 1회. b가 setup이 시작한 것의 수명이다.
panel := ggui.Component(func(b ggui.Build) ggui.Widget {
	b.OnCleanup(func() { log.Print("panel gone") })
	b.Watch(ticks, func(u ggui.UI, n int) { /* 언마운트되면 더 오지 않는다 */ })
	return widget.Text("panel")
})

// If: 분기 빌더도 Build를 받는다. 그 수명은 분기다.
widget.Column(
	ggui.If(on, func(b ggui.Build) ggui.Widget { return panel }),
	widget.Text("below"))

// EachKeyed: 행은 키다. 키가 남는 한 같은 노드이고, 어디로 옮겨져도 그렇다.
ggui.EachKeyed(items, func(id string) string { return id },
	func(b ggui.Build, id string) ggui.Widget { return ui.TextField(texts[id]) })

// View: 값이 바뀌면 서브트리를 다시 짓는다. 새 노드가 같은 자리·키의 정체성을 이어받는다.
ggui.View(title, func(b ggui.Build, s string) ggui.Widget {
	return widget.Column(widget.Text(s), ui.TextField(name))
})
```

테스트가 확인한 생명주기:

| 테스트 | 확인한 것 |
|---|---|
| `TestIfMountsAndCleansUp` | `on=false`: 노드 5→3, 컴포넌트와 분기의 `OnCleanup` 각 1회, 이후 `Watch` 콜백 없음, 아래 텍스트가 맨 위로(Absent). `on=true`: **같은 `panel` 값**이 두 번째로 마운트됨 |
| `TestEachKeyedRowsFollowKeys` | 행 b에 포커스·캐럿을 둔 뒤 `[a b c]→[c b a]`: 행 빌더 재실행 0회, 입력이 캐럿 자리에 들어감. b 제거: 노드 dispose, 포커스 해제 |
| `TestViewRebuildSucceedsState` | 재빌드로 노드 3개가 전부 새로 만들어져도 포커스와 캐럿(`Keep`)이 유지됨. 위젯은 **다른 고루틴에서 생성**해 채널로 넘겼다 — 정체성이 고루틴 상태와 무관함 |

---

## 3. 컴파일 타임 차단 증명

아래 출력은 모두 `go build`(go1.27.4)의 실제 메시지다.

### ① `child.Paint` / `child.Layout` 직접 호출

```go
type panel struct {
	Content ggui.Widget
	child   ggui.Slot
}

func (p *panel) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	_ = p.Content.Layout(lc, c)  // 선언(Widget)에는 Layout이 없다
	return p.child.Layout(lc, c) // 핸들(Slot)에도 없다
}

func (p *panel) Paint(pc *ggui.Paint) {
	p.Content.Paint(pc)
	p.child.Paint(pc)
	p.Content.Blueprint().Paint(pc) // Blueprint는 불투명하다
}
```

```
m1.go:13:16: p.Content.Layout undefined (type ggui.Widget has no field or method Layout)
m1.go:14:17: p.child.Layout undefined (type ggui.Slot has no field or method Layout)
m1.go:18:12: p.Content.Paint undefined (type ggui.Widget has no field or method Paint)
m1.go:19:10: p.child.Paint undefined (type ggui.Slot has no field or method Paint)
m1.go:20:24: p.Content.Blueprint().Paint undefined (type ggui.Blueprint has no field or method Paint)
```

자식을 그리는 유일한 문장은 `pc.Child(slot)`이고, 그 구현이 damage·히트·인스펙터 기록을 한다.

### ② 위젯 재사용

재사용은 막는 것이 아니라 **안전하다**: `Row(a, sep, b, sep)`와 `Row(dial, dial)`은 2장 ①②의 테스트가 노드 둘을 확인했다. 컴파일러가 막는 것은 반대 방향, 즉 인스턴스 하나를 공유시키려는 시도다.

```go
shared := &custom.Dial{Value: v} // 인스턴스 하나를 두 자리에 꽂으려는 시도
_ = widget.Row(shared, shared)   // *Dial은 Widget이 아니다
return ggui.New(shared)          // 프로토타입은 값이어야 한다
```

```
m2.go:11:17: cannot use shared (variable of type *custom.Dial) as ggui.Widget value in argument to widget.Row: *custom.Dial does not implement ggui.Widget (missing method Blueprint)
m2.go:12:17: **custom.Dial does not satisfy interface{**custom.Dial; ggui.Node} (missing method Layout)
```

### ③ `Vacant`/`Baseliner` 누락, 마운트 후 세터·무효화 누락

`Vacant`/`Baseliner`는 구현할 인터페이스가 없다(2장 ③이 전달 코드 0줄로 통과). `M-1`/`M-2`의 문장들은 쓸 수 없다.

```go
func (b *badge) Mount(m *ggui.Mount) {
	_ = m.Get(b.label)  // 마운트 시 스냅샷 읽기
	_ = m.Prop(b.fill)
	_ = b.fill.Get()    // 패스(Read) 없이 속성 풀기
	b.child = m.Child(b.box)
	b.child.Fill("red") // 마운트된 자식의 세터
}

func (b *badge) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	ggui.Invalidate(lc.Env()) // 수동 무효화
	return ggui.Size{}
}

var _ ggui.Vacant = (*badge)(nil)
var _ ggui.Baseliner = (*badge)(nil)
```

```
m3.go:17:8: m.Get undefined (type *ggui.Mount has no field or method Get)
m3.go:18:8: m.Prop undefined (type *ggui.Mount has no field or method Prop)
m3.go:19:6: not enough arguments in call to b.fill.Get
	have ()
	want (reactive.Read)
m3.go:21:10: b.child.Fill undefined (type ggui.Slot has no field or method Fill)
m3.go:25:7: undefined: ggui.Invalidate
m3.go:32:12: undefined: ggui.Vacant
m3.go:33:12: undefined: ggui.Baseliner
```

### ④ 임베딩 체이닝 붕괴(`U-4`)와 숨은 선택적 인터페이스(`C-1`)

(a) 임베드로 세터를 물려받은 위젯은 **정의 지점**에서 걸린다. 각 패키지가 자기 위젯에 대해 단언 한 줄을 둔다(codegen이 생성).

```go
type ToggleWidget struct {
	ui.ButtonWidget
	on ggui.State[bool]
}

type fluent[W any] interface {
	ggui.Widget
	Key(k any) W
	Disabled(v bool) W
}

var _ fluent[ToggleWidget] = ToggleWidget{}
```

```
m4.go:22:30: cannot use ToggleWidget{} (value of struct type ToggleWidget) as fluent[ToggleWidget] value in variable declaration: ToggleWidget does not implement fluent[ToggleWidget] (wrong type for method Disabled)
		have Disabled(bool) ui.ButtonWidget
		want Disabled(bool) ToggleWidget
```

현행에서는 이 오류를 위젯 **사용자**가 `.OnChange` 호출부에서 만났다(또는 `.Outline()`이 버튼 메서드로 조용히 바뀌었다). 제안에서는 위젯 작성자의 빌드가 깨진다. `Interactive`의 `void` 메서드 승격(`BindName`, `SetInert`)은 `Interactive` 임베드 자체가 없어져 사라진다.

(b) `Handlers`와 `Node`.

```go
m.Handle(ggui.Handlers{
	Pointer:      func(ev ggui.PointerEvent) bool { return true }, // 시그니처 불일치
	ConsumesKeys: true,                                            // 없는 능력(오타)
	CaptureDrag:  func() bool { return true },                     // 타입 불일치
})

var _ = ggui.New(knob{}) // Paint를 빠뜨린 Node
```

```
m4.go:31:17: cannot use func(ev ggui.PointerEvent) bool {…} (value of type func(ev ggui.PointerEvent) bool) as func(in *ggui.Input, ev ggui.PointerEvent) bool value in struct literal
m4.go:32:3: unknown field ConsumesKeys in struct literal of type ggui.Handlers
m4.go:33:17: cannot use func() bool {…} (value of type func() bool) as bool value in struct literal
m4.go:37:17: *knob does not satisfy interface{*knob; ggui.Node} (missing method Paint)
```

현행에서 같은 실수(`ConsumeKey`로 오타, 리시버 타입 실수)는 컴파일되고 조용히 무시된다.

### ⑤ 컨텍스트 오용과 `goid` 없는 `AutoID`

```go
func (n *meter) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
	lc.FillRect(ggui.Rect{}, "red") // 레이아웃에서 그리기
	lc.Child(n.child)               // 레이아웃에서 자식 페인트
	lc.Set(n.level, 1)              // 레이아웃에서 상태 쓰기
	_ = lc.Hovered()                // 레이아웃에서 입력 상태 읽기
	return ggui.Size{}
}

func (n *meter) Paint(pc *ggui.Paint) {
	_ = pc.Measure(n.child, ggui.Constraints{}) // 페인트에서 측정
	pc.Place(n.child, ggui.Point{})             // 페인트에서 배치
	pc.Set(n.level, 1)                          // 페인트에서 상태 쓰기
	n.child = pc.Mount(n.extra)                 // 페인트에서 마운트
}

func (n *meter) pointer(in *ggui.Input, ev ggui.PointerEvent) bool {
	_ = in.Get(n.level)                         // 핸들러에서 추적 읽기
	_ = in.Measure(n.child, ggui.Constraints{}) // 핸들러에서 측정
	return true
}

func identity() {
	_ = ggui.AutoID()                   // goroutine-local 정체성
	var s ggui.Slot = ggui.Slot{n: nil} // 핸들 위조
}
```

```
m5.go:14:5: lc.FillRect undefined (type *ggui.Layout has no field or method FillRect)
m5.go:15:5: lc.Child undefined (type *ggui.Layout has no field or method Child)
m5.go:16:5: lc.Set undefined (type *ggui.Layout has no field or method Set)
m5.go:17:9: lc.Hovered undefined (type *ggui.Layout has no field or method Hovered)
m5.go:22:9: pc.Measure undefined (type *ggui.Paint has no field or method Measure)
m5.go:23:5: pc.Place undefined (type *ggui.Paint has no field or method Place)
m5.go:24:5: pc.Set undefined (type *ggui.Paint has no field or method Set)
m5.go:25:15: pc.Mount undefined (type *ggui.Paint has no field or method Mount)
m5.go:29:9: in.Get undefined (type *ggui.Input has no field or method Get)
m5.go:30:9: in.Measure undefined (type *ggui.Input has no field or method Measure)
m5.go:35:11: undefined: ggui.AutoID
m5.go:36:30: cannot refer to unexported field n in struct literal of type ggui.Slot
```

`AutoID`는 호출할 함수가 아니라 마운트의 부산물이다. 위젯 생성자는 정체성에 대해 아무것도 하지 않으며(`AutoKey()` 호출 43개 파일분 삭제), `internal/reactive/goid`와 `scopes sync.Map`을 참조할 코드가 D2 쪽에 남지 않는다.

---

## 4. 단순함·성능·마이그레이션의 정직한 평가

### 4.1 커스텀 위젯 보일러플레이트

| | 현행 1타입 | 전통적 Spec/Node 분리 | **제안** |
|---|---|---|---|
| 타입 수 | 1 | 2 (+ 필드 복사, 보통 `Update`) | **1** |
| 선언 만들기 | `&dial{...}` | `DialSpec{...}` + `CreateNode()` | `ggui.New(Dial{...})` |
| 필수 메서드 | 2 (`Layout`, `Paint`) | Spec 1~2 + Node 2~3 | 3 (`Mount`, `Layout`, `Paint`), 필요 없으면 임베드로 2 |
| 알아야 할 선택적 프로토콜 | 15+ 인터페이스, 수동 훅 6종 | 설계에 따라 다름 | `Handlers` 필드 |
| `Dial` 줄 수 | 125 | — | 90 |
| 컨테이너의 자식 필드 | 1 (`child Widget`) | Spec 1 + Node 1 | **2** (`Content Widget` + `child Slot`) |

늘어나는 것은 두 가지다.

- **컨테이너는 자식당 필드가 둘이고 `Mount` 한 줄이 필요하다** (`f.child = m.Child(f.Content)`). 프레임워크가 필드를 찾아 주려면 리플렉션이나 공유 포인터가 필요한데, 전자는 Go답지 않고 후자는 `M-3`을 되살린다. 명시적 한 줄을 택했다.
- **프로토타입 규율**: 프로토타입에는 설정만 두고 마운트 상태는 `Mount`에서 만든다. 어기면(프로토타입에 맵·포인터 상태를 넣으면) 복제본들이 그것을 공유한다. 이것은 Go가 막지 못한다(5장). 완화: 마운트 상태를 만드는 길이 전부 `*Mount`를 요구한다(`Slot`, `Spring`, `Keep`, `Outlet`) — 프로토타입 생성 시점에는 만들 수가 없다. `go vet`의 copylocks가 잠금을 잡는다.

합성만 하는 위젯은 노드가 필요 없다. 설정에서 다른 위젯으로 가는 함수 하나다.

```go
type CardWidget struct {
	title string
	body  ggui.Widget
	pad   float64
}

func (c CardWidget) Pad(v float64) CardWidget { c.pad = v; return c }
func (c CardWidget) Blueprint() ggui.Blueprint {
	return widget.Box(widget.Column(widget.Text(c.title), c.body)).Pad(c.pad).Blueprint()
}
```

### 4.2 값 타입 플루언트 결과 폐기

```go
b := widget.Box(x)
b.Pad(16) // 컴파일된다. 아무것도 바뀌지 않는다.
```

이것은 **컴파일 에러로 만들 수 없다**. Go에는 `must_use`가 없고 호출 문장은 항상 유효하다. 대안인 포인터 빌더는 이 문장을 살리지만, `base := Box().Pad(8); a := base.Fill(red); b := base.Fill(blue)`가 서로를 덮어쓰는 별칭 문제를 들이고, 마운트 후 세터를 다시 표현 가능하게 만들어 런타임 동결 패닉에 의존하게 된다. 값 정책의 실패는 "아무 일도 안 일어남" 하나로 좁고, 그 하나는 타입만으로 정확히 잡힌다.

보완: `gguivet`의 규칙 하나. 조건은 타입 정보뿐이다 — **문장으로 쓰인 메서드 호출이고, 리시버 타입이 `ggui.Widget`을 구현하며, 반환 타입이 리시버 타입과 같다.** 프로토타입 구현은 표준 라이브러리만으로 40줄이고 오탐이 구조적으로 없다.

```
vet.go:10:2: result of proto/widget.BoxWidget.Pad is discarded; a widget is a value (assign it, or chain)
vet.go:12:2: result of proto/widget.TextWidget.Color is discarded; a widget is a value (assign it, or chain)
```

같은 파일의 `b = b.Fill("card")`는 보고되지 않는다. 필드에 재대입하는 `p.box = p.box.Fill(red)`(마운트 후 변경 의도)는 이 규칙에 걸리지 않는다. 그 코드는 효과가 없고, 올바른 형태는 `BindFill`이다 — 이행 문서와 `gguifix`가 다룰 패턴이다.

부수 비용: 세터 체인마다 구조체가 복사된다(프로토타입의 `BoxWidget`은 200바이트). 빌드 시점 스택 복사이고 프레임당 비용이 아니다.

### 4.3 `Responsive` 상태 공유

현행은 같은 포인터를 두 배치에 넣으면 상태가 공유된다. 이것은 편리하지만 `M-3`과 **같은 성질의 양면**이다: "같은 변수 = 같은 인스턴스"가 `Responsive`에서는 기능이고 `Row(sep, sep)`에서는 파괴다. 둘을 타입으로 구분할 수 없어서 현행은 후자를 조용히 깨뜨린다.

제안은 기본을 "자리마다 새 노드"로 뒤집고 공유를 명시한다.

- 두 배치에서 **자리와 종류가 같으면** 키 없이도 이어진다(위치+종류 승계).
- 자리가 다르면 `ggui.Stable(w)` 또는 `.Key(k)`가 필요하다. 빠뜨리면 브레이크포인트를 넘을 때 포커스·캐럿·스크롤 위치가 초기화된다. **조용한 실패이고 컴파일러가 잡지 못한다.**
- 앱 데이터(입력한 텍스트 등)는 `State`에 있으므로 어느 경우에도 유지된다. 잃는 것은 일시적 UI 상태뿐이다.
- `Stable` 위젯을 한 경계에 동시에 두 번 꽂으면 마운트 시 결정적으로 패닉한다.

자동 정체성(생성 시 토큰 부여)을 검토했으나 기각했다. 값 파생(`base.Fill(red)`, `base.Fill(blue)`)이 같은 토큰을 물려받아 서로 다른 위젯의 상태가 뒤바뀐다. 정체성은 설정이 끝난 뒤 명시적으로 찍는 편이 건전하다.

### 4.4 기존 `widget/`·`ui/` 이행 전략

실측 규모(테스트 제외):

| 항목 | 개수 | 이행 방법 |
|---|---|---|
| `Layout` 구현 | 약 240 | 시그니처·본문 기계적 재작성 |
| 플루언트 세터 (`widget/`+`ui/`) | 1,079 | **codegen** |
| `BindX` 세터 | 156 | **codegen** |
| `property.Watch` / `.Changed()` | 429 / 163 | 삭제 |
| `dst.Paint(child, r)` 류 호출 | 343 | `pc.Child` / `pc.ChildAt`으로 재작성 |
| `Baseline()` 전달 / `Vacant()` | 59 / 17 | 삭제 (리프 텍스트만 `lc.Baseline`) |
| `Adopt(prev any)` | 30 | 삭제 또는 `m.Keep`으로 |
| `AutoKey()` 호출 파일 | 43 | 삭제 |
| `env`/`theme` 캐싱 필드 | 52 | 삭제, 쓰는 자리에서 읽기 |
| `Invalidate`/`Relayout` 호출 | 35 | 삭제, 소스로 전환 |

도구 두 개를 먼저 만든다.

**`gguigen`** — 노드 구조체의 태그에서 공개 값 래퍼, `X`/`BindX` 세터, `Key`, `Blueprint()`, `fluent[W]` 단언을 생성한다.

```go
//ggui:widget Box
type boxNode struct {
	content ggui.Widget
	pad     ggui.EdgeInsets          `ggui:"Padding"`
	width   property.Value[float64]  `ggui:"Width,bind"`
	fill    property.Value[color.Color] `ggui:"Fill,bind"`
	// …
	child ggui.Slot
}
```

세터 1,235개가 손으로 쓴 코드에서 생성물로 바뀐다. 이것이 `U-4`(반환 타입은 항상 자기 자신), `U-3`의 일부(세터 형태 통일), `T-4`(`bind` 태그 하나로 `BindX` 추가)를 구조로 고정한다. `Pad(sides ...float64)`처럼 인자 형태가 특수한 세터는 손으로 쓰고 단언이 검사한다.

**`gguifix`** — `go/analysis` 기반 재작성기. 기계적인 부분:

| 패턴 | 재작성 |
|---|---|
| `Layout(c Constraints, env Env) Size` | `Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size`, `env` → `lc.Env()` |
| `child.Layout(c, env)` | `lc.Measure(slot, c).Size` |
| `Paint(dst *Canvas, r Rect)` | `Paint(pc *ggui.Paint)` + `r := pc.Rect()`, `dst.X` → `pc.X` |
| `dst.Paint(child, Rct(r.Origin.Add(o), s))` | `lc.Place(slot, o)`(Layout 쪽) + `pc.Child(slot)` |
| `prop.Get()` | `lc.Prop(prop)` / `pc.Prop(prop)` (호출 위치의 패스) |

기계적이지 않은 부분(손으로 옮겨야 하는 위젯, 대략 15~20개): `TextInput`(IME·캐럿·선택 → `Keep`), `Scroll`(오프셋·경계·물리), `EachKeyed`(가상화·sticky → `Slots`), `Popup`/오버레이, 드래그 앤 드롭, `RichText`, `Transition`/`Presence`, 그리고 한 `Paint`에서 핸들러 객체를 여러 개 등록하는 위젯(캘린더 셀, 테이블 행)이다. 마지막 부류는 자식 노드로 쪼개거나 `ev.Pos`로 분기하도록 구조를 바꿔야 한다.

순서: kernel → `widget/` 컨테이너와 리프 → `ui/` → `examples/`. `AGENTS.md`에 따라 구 프로토콜과의 장기 공존 계층은 두지 않는다. 이행 브랜치 안에서만 쓰는 임시 어댑터 노드(구 `Widget`을 감싸는 `Node`)로 테스트를 살려 두고, 병합 전에 삭제한다.

이행과 함께 상시 퍼징 타깃을 둔다: **"상태 변경 시퀀스를 겪은 창은 같은 위젯 값으로 새로 마운트한 창과 같은 것을 그린다."** 프로토타입의 `FuzzIncrementalEqualsFresh`가 이것이다. 측정 캐시, 두 dirty 채널, 동적 블록을 오라클 하나로 덮는다. 내장 위젯 전체로 확장하면 `M-1`류 버그는 이 타깃에서 걸린다.

### 4.5 프레임당 할당과 성능

프로토타입 측정(Apple Silicon, 1,000행 × 6노드 = 6,001노드 트리, 그리기 기록은 끔):

| 벤치마크 | 시간 | 할당 | `Layout` 호출 |
|---|---|---|---|
| 마운트 + 첫 프레임 | 2.34 ms | 77,737회 (노드당 약 13) | 6,001 |
| 변화 없는 프레임 | 0.10 ms | 2회 (컨텍스트, 상수) | 0 |
| 라벨 1개 변경 | 0.12 ms | 4회 | **4** (텍스트 → Row → Box → Column) |
| 1,000개 Box의 바인딩된 채움 변경 | 0.14 ms | 14회 | **0** |

읽는 법:

- **프레임당**: 정상 상태에서 노드 수에 비례하는 할당이 없다. 컨텍스트는 패스당 하나를 노드를 바꿔 끼우며 재사용하고, 핸들러 클로저는 마운트 때 만든다. 프로토타입의 프레임 시간은 "매번 전체 페인트"하는 stand-in의 것이라 실제 부분 페인트보다 비관적이다.
- **레이아웃**: 측정 캐시가 노드마다 있다. 현행은 `Cached`/`Component` 경계에서만 캐시하고 나머지는 루트부터 다시 잰다. 라벨 하나에 6,001이 아니라 4.
- **마운트**: 여기가 비용이다. 구조상 피할 수 없는 할당은 위젯 하나당 4회다(값을 `Widget` 인터페이스에 담는 박싱, spec, 복제된 노드 구현, 프레임워크 노드). 현행은 1회다. 프로토타입의 13회 중 나머지는 최적화하지 않은 부분이다(트래커 2개와 그 콜백, 정체성 맵, 핸들러 복사). 트래커를 노드에 임베드하고 정체성을 인덱스 배열로 바꾸면 줄지만, **현행보다 마운트당 할당이 많다는 사실은 남는다.** 가상화되지 않은 큰 목록과, `View`로 큰 서브트리를 자주 재빌드하는 코드가 영향을 받는다. 후자는 `BindX`로 옮기는 것이 이 설계가 권하는 방향이다.
- **현행과의 직접 비교 수치는 없다.** 프로토타입은 텍스트 셰이핑·실제 래스터를 하지 않는다. 위 표는 kernel의 스케일링 특성을 보여 줄 뿐 실제 프레임 시간을 예측하지 않는다.

---

## 5. Go 타입 시스템의 한계와 보완선

### 5.1 막을 수 없는 것

| # | 컴파일되는 오용 | 왜 못 막나 | 보완선 |
|---|---|---|---|
| 1 | `b.Pad(16)` — 값 세터 결과 폐기 | `must_use` 없음 | `gguivet` 타입 기반 규칙(오탐 없음, 프로토타입 40줄) |
| 2 | 노드가 핸들러에서 일반 필드를 바꾸고 `Paint`에서 읽음 (`M-1`의 잔여) | 구조체 필드 쓰기는 막을 수 없음 | 관용구는 "변하는 것은 `State`" (`Dial`은 `Mount` 후 필드 쓰기 0회). 탈출구 `in.Repaint()`/`in.Relayout()`. vet: `*ggui.Input`을 받는 메서드에서 리시버 필드 대입 경고. 퍼징 오라클(4.4) |
| 3 | 프로토타입에 맵·포인터·슬라이스 상태를 넣어 복제본이 공유 | 얕은 복사는 언어 의미 | 마운트 상태 생성자는 전부 `*Mount` 요구. copylocks. vet: 프로토타입 리터럴의 비공개 참조 필드 초기화 경고 |
| 4 | `Stable`/`Key` 없이 자리가 달라져 상태 초기화 | 정체성은 값이 아니라 의도 | 위치+종류 승계가 기본 방어. 문서화된 한 단어 |
| 5 | 남의 `Slot`을 내 `lc`/`pc`에 사용 | 브랜드 타입(생성적 타입) 없음 | **상시** 포인터 비교 1회 → 결정적 패닉 |
| 6 | `*Mount`/`*Layout`/`*Paint`를 필드에 저장해 나중에 사용 | 라이프타임 없음 | `*Mount`는 상시 live 플래그 → 패닉. vet: 컨텍스트 포인터를 필드·클로저에 저장 금지(D1의 토큰 캡처 규칙과 같은 분석기) |
| 7 | 한 프레임에 자식을 두 번 페인트, 한 경계에 같은 키 두 번 | 호출 횟수는 타입이 아님 | **상시** 패스 번호·맵 검사 → 결정적 패닉 |
| 8 | 아무 부모도 읽지 않는 `Hint` (`Box(Expanded(x))`) | 부모 타입을 자식 선언이 알 수 없음. 인터페이스 유니온으로 `Row`의 인자 타입을 좁힐 수 없음 | 첫 레이아웃에서 결정적 보고 (`L-3`은 컴파일 타임이 아니라 여기서 마감) |
| 9 | `UI{}`·`Read{}` 제로값 위조, `go func() { in.Set(...) }()` | D1과 동일 | D1의 상시 turn 검사와 vet 규칙을 그대로 공유 |
| 10 | 구체 노드 타입을 직접 만들어 내 컨텍스트로 `(&x).Paint(pc)` 호출 | 메서드는 공개되어야 다른 패키지가 `Node`를 구현 | 막을 필요가 없다. 아래 참고 |

5·6·7·9의 패닉은 `TestRuntimeGuards`가 메시지까지 확인한다. 전부 O(1)이고 디버그 빌드가 아니라 상시 켜져 있다. 현행의 "조용히 깨짐"이 "첫 실행에서 그 자리의 패닉"으로 바뀌는 것이 이 줄들의 목적이다.

10번이 문제가 아닌 이유: 컨텍스트가 정체성을 운반하므로, 내 컨텍스트로 남의 메서드를 부르면 그 그림·히트·의존성이 **내 노드**에 귀속된다. 이것은 프레임워크 불변식을 깨지 않는 위임 합성이고(현행의 `child.Paint(dst, r)`는 자식 인스턴스의 장부를 건너뛰어 불변식을 깼다), 원하면 `widget.boxNode`를 임베드해 "박스 + 추가 동작"을 만드는 데 쓸 수 있다. 막힌 것은 **트리의 자식**(`Widget`, `Slot`)을 직접 구동하는 것이다.

### 5.2 `gguivet` 규칙 요약

D1이 이미 요구하는 분석기에 D2가 더하는 것은 세 규칙이다.

| 규칙 | 조건 | 오탐 |
|---|---|---|
| `discardedwidget` | 문장인 메서드 호출, 리시버가 `ggui.Widget` 구현, 반환 타입 = 리시버 타입 | 없음 |
| `ctxescape` | `*ggui.Mount`/`*ggui.Layout`/`*ggui.Paint`/`*ggui.Input`을 필드에 대입하거나 `go` 클로저가 캡처 | 없음 (D1 토큰 규칙과 동일 구현) |
| `nodefieldwrite` | `*ggui.Input` 매개변수를 가진 메서드에서 리시버 필드에 대입하고 `in.Repaint`/`in.Relayout` 호출이 없음 | 있을 수 있음 (경고 등급) |

### 5.3 대안 비교

| | **A. 현행 1타입 + 린트·패닉** | **B. 전통적 Spec/Node 분리** | **C. 포인터 빌더 + 마운트 시 동결** | **D. 제안: 값 선언 + 복제 노드 + 컨텍스트** |
|---|---|---|---|---|
| 커스텀 위젯 타입 수 | 1 | 2 | 1 | **1** |
| `child.Paint` 직접 호출 | 린트 | 컴파일 에러 | 린트 | **컴파일 에러** |
| `Row(a, sep, b, sep)` | 런타임 검출(추가 장부) | 안전 | 복제하면 안전 | **안전** |
| 마운트 후 세터 리페인트 누락 | 린트 + 세터마다 수동 | 구조적 차단 | 런타임 패닉 | **구조적 차단** |
| 2채널 무효화 | 세터마다 채널 선언 | 속성 타입으로 선언 | 세터마다 채널 선언 | **읽은 컨텍스트 = 채널** (선언 없음) |
| `Vacant`/`Baseline` 전달 | 래퍼마다 수동 | 설계에 따라 | 래퍼마다 수동 | **쓸 코드 없음** |
| 선택적 인터페이스 | 15+ 유지 | 설계에 따라 | 15+ 유지 | **`Handlers` 1개** |
| Zero-`goid` `AutoID` | 생성 시 문맥이 필요 → 별도 장치 | 마운트 경로 | 마운트 경로 | **마운트 경로** |
| 재빌드 시 상태 | `Adopt` + Rect 매칭 | `Update(newSpec)` 훅 | `Adopt` 유사 | **정체성 승계 + `Keep`** (훅 없음) |
| `b.Pad(16)` 폐기 | 해당 없음(제자리 변경) | 해당 없음 또는 동일 | 해당 없음 | **vet 규칙 필요** |
| `base.Fill(red)` / `base.Fill(blue)` 별칭 | 서로 덮어씀 | 설계에 따라 | 서로 덮어씀 | **안전** |
| `Responsive` 상태 공유 | 자동(포인터 공유) | 키 필요 | 키 필요 | **`Stable`/키 필요** |
| 마운트당 할당 | 1 | 2+ | 2 | **4 (구조상 하한)** |
| 내장 100+ 이행 | 없음 | 타입 2배, 전부 수작업 | 세터 유지, 프로토콜 재작성 | **세터 codegen + 프로토콜 기계 재작성 + 15~20개 수작업** |
| 남는 조용한 실패 | 다수 (현 문제 목록) | 키 누락 | 키 누락, 별칭 | **키 누락, 노드 일반 필드 쓰기, 프로토타입 참조 공유** |

A는 요구사항("타입 시스템 차원에서 뿌리 뽑기")을 충족하지 못한다. B는 안전하지만 요구사항의 뒷절("단순함")을 내준다. C는 런타임 패닉에 기대면서 별칭 문제를 추가한다. D는 B의 차단 범위를 대부분 가지면서 커스텀 위젯을 1타입으로 두는데, 그 대가는 **마운트당 할당 증가, vet 규칙 하나, 그리고 한 번의 큰 이행**이다.

---

## 부록 A. 검증 내역

Go 1.27.4 (darwin/arm64). 프로토타입 약 2,700줄: D1 stand-in(`reactive` 122줄, `property` 31줄), kernel(`ggui` 1,355줄), 내장 위젯(`widget` 332줄, `ui` 163줄), 커스텀 위젯(`custom` 149줄), 테스트 550줄.

| 검증 | 결과 |
|---|---|
| `go vet ./...` | 통과 |
| 시나리오 테스트 8개 + 런타임 가드 1개, `-race` | 통과 |
| `FuzzIncrementalEqualsFresh` | kernel을 고칠 때마다 세 차례(25초·10초·15초). 25초 구간에서 997,975회 실행. 불일치 0 |
| 변이 검사 3종 (캐시가 제약 무시 / Absent 유도 제거 / 페인트 채널 무효) | 각각 퍼징·컨테이너 테스트·채널 테스트가 실패로 검출 |
| 오용 5종 | 3장의 컴파일 에러 31개 (실제 출력) |
| `gguivet` `discardedwidget` | 폐기 2건 보고, 정상 대입 0건 보고 |

프로토타입은 세션 스크래치 디렉터리 `/private/tmp/claude-501/s/927156406564/scratchpad/d2/proto`에 있다. 임시 위치라 정리될 수 있으므로, 설계의 근거가 되는 코드는 이 문서에 실었다.

프로토타입이 **다루지 않은 것**: D1 전체(`Build`는 `OnCleanup`·`Watch`만, `Derived`는 캐시 없는 재계산, `Port`·`Effect`·`Async` 없음), 실제 텍스트 측정과 래스터, 부분 페인트(damage는 계산·보고만 하고 전체를 그린다), relayout 경계 최적화, 오버레이·포커스 트랩·IME·드래그 앤 드롭, `Env` 값의 반응형 변경, `EachKeyed` 가상화. `Handlers`의 필드 중 프로토타입에 구현한 것은 `Pointer`·`Key`·`Semantics`·`Disabled`·`CaptureDrag`·`SkipTab`이고 나머지는 시그니처 제안이다.

## 부록 B. 결정이 필요한 것

1. **이름**: `ggui.New`(대안 `ggui.Custom`), `Blueprint`(대안 `Spec`), `Stable`, `Outlet`/`Slots`. 동작과 무관하다.
2. **Absent의 기본값**: "측정한 자식이 전부 Absent면 Absent"를 기본으로 하고 `lc.Present()`로 뒤집는 안을 택했다. 반대 기본(명시적으로 `lc.Absent()`를 불러야 함)은 `L-4`를 되살리므로 권하지 않는다. 다만 패딩만 있는 `Box`가 빈 자식과 함께 사라지는 것이 기존 화면을 바꾸는 곳이 있는지 이행 중 확인이 필요하다.
3. **키 경계의 범위**: 루트와 동적 블록만 경계로 두었다. `Component`도 경계로 삼으면 키 충돌 범위는 줄지만, `Responsive` 양쪽에 걸친 컴포넌트 안쪽의 `Stable`이 이어지지 않게 된다(컴포넌트 자체에 `Stable`을 붙이면 해결).
4. **한 노드의 다중 히트 영역**: 프로토타입은 노드당 입력 대상 하나다. 셀·행 단위 핸들러를 자식 노드로 쪼갤지, `pc.Part(key, r)` 같은 가상 자식을 둘지는 `ui/calendar`·`ui/table` 이행 때 정하는 것이 좋다.
