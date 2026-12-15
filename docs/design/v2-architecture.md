# GGUI v2 통합 아키텍처 설계서 (최종안)

> **문서 성격**: `ggui` v2 리디자인 최종 통합 아키텍처 규격서
> **대상 툴체인**: Go 1.27+ (제네릭 메서드 활용)
> **선행 기반**: Phase 0 완료 (`b7531b1`) · 문제 정의 기준: [ergonomics-issues.md](ergonomics-issues.md)

---

## 1. 설계 목표 및 아키텍처 원칙

`ggui` v2는 사용 중 발생하는 실수를 문서나 관례에 의존하지 않고 **Go 타입 시스템·불변 값 모델·엔진 불변식·정적 분석**의 4중 방어선으로 구조적 차단한다.

1. **문맥별 능력 격리 (Capability-Based Context)**: 읽기·쓰기·수명 소유·고루틴 경계 전송을 서로 다른 수신자 타입(`Build`, `Read`, `UI`, `Port`)으로 분리해 잘못된 문맥의 연산을 컴파일 에러로 차단한다.
2. **Zero-`goid` 런타임**: `runtime.g` 오프셋 스캐닝과 고루틴 로컬 저장소(`scopes sync.Map`, `Base` 런타임, `CurrentEnv`)를 완전히 제거한다. 모든 의존성과 정체성은 명시적 문맥과 마운트 트리 경로로만 흐른다.
3. **선언과 마운트의 완전 분리**: `Widget`은 불변 값 청사진(`Blueprint`)이며 `Layout`/`Paint`를 갖지 않는다. 마운트 상태·레이아웃·페인트·이벤트 핸들러는 엔진이 관리하는 내부 노드와 불투명 `Slot`에 캡슐화한다.
4. **읽은 패스 = 무효화 채널**: 별도 dirty 마킹 API 대신, `Layout` 패스에서 읽은 값은 레이아웃 무효화로, `Paint` 패스에서 읽은 값은 레이아웃 0회 + 부분 damage 리페인트로 자동 귀결시킨다.
5. **일상 코드의 간결함 유지**: 무소유 순수 파생(`State`, `Map`, `Combine`, `Derived`), 선언적 `Action` 헬퍼, 래핑 없는 `Textf`/`i18n`, 불변 값 플루언트 체이닝으로 일반적인 앱 코드의 토큰 수를 최소화한다.

---

## 2. 핵심 아키텍처 (8대 기둥)

```
┌──────────────────────────────────────────────────────────────────────┐
│  1. 반응성·실행 문맥 (Build / Read / UI / Port · Ownerless Derived)   │
├──────────────────────────────────────────────────────────────────────┤
│  2. 불변 Widget & 불투명 Slot (Custom / Handlers / 2채널 자동 무효화)  │
├──────────────────────────────────────────────────────────────────────┤
│  3. 레이아웃 계약 (Constraints.Hug · Length · 2층 불변식 · Role[D])   │
├──────────────────────────────────────────────────────────────────────┤
│  4. 포맷·지역화 (Sealed Source · Lift · r.Env() · Clock-driven i18n) │
├──────────────────────────────────────────────────────────────────────┤
│  5. 불변 Theme/Tokens · Env · OverlayHost (b.Present / u.Present)    │
├──────────────────────────────────────────────────────────────────────┤
│  6. App/Window 생명주기 분리 · Reduced Motion · Router · ui Entry     │
└──────────────────────────────────────────────────────────────────────┘
```

### 2.1 실행 문맥과 반응성 코어 (`R-1 ~ R-6`)

#### 2.1.1 문맥 수신자 역전 (4대 Capability)
`State[T]`, `Derived[T]`, `Source[T]` 자체에는 `Get`/`Set`/`Peek` 메서드를 두지 않는다. 모든 반응성 연산은 현재 실행 문맥이 부여한 Capability 수신자를 통해서만 호출한다.

```go
// 읽기 전용 반응성 소스 (패키지 외부 구현은 ggui.Lift 로만 확장)
type Source[T any] interface {
    readIn(Read) T
    readAny(Read) any // Textf / Sprintf / i18n 자동 언래핑용 내장 계약
    sealedSource()
}

// 1. Build: 마운트·수명 소유 (Component, If, EachKeyed, Window 빌더)
//    추적 읽기(Get) 및 쓰기(Set) 불가 -> 비추적 빌더 스냅샷 읽기(R-1) 컴파일 차단
type Build struct { /* opaque, unexported fields */ }
func (b Build) Effect(fn func(r Read) Cleanup)
func (b Build) Watch[T any](src Source[T], fn func(u UI, v T) Cleanup)
func (b Build) OnCleanup(fn func())
func (b Build) Port() Port
func (b Build) Present(open State[bool], o Overlay)
func (b Build) Store[M any](initial M) Store[M]

// 2. Read: 추적 계산 (Derived, Effect, Bind*, Layout/Paint 읽기)
//    쓰기(Set) 불가 -> Derived 내부 상태 변이 컴파일 차단
type Read struct { /* opaque */ }
func (r Read) Get[T any](src Source[T]) T
func (r Read) Env() Env

// 3. UI: UI 스레드 액션 (이벤트 콜백, Watch 콜백, Async 완료, Port.Post 콜백)
//    추적 읽기(Get) 불가 -> Watch 콜백 부수 구독(R-2) 컴파일 차단
type UI struct { /* opaque */ }
func (u UI) Peek[T any](src Source[T]) T
func (u UI) Set[T any](dst State[T], v T)
func (u UI) Update[T any](dst State[T], fn func(T) T)
func (u UI) Edit[M any](st Store[M], fn func(*M))
func (u UI) Async[In, Out any](in In, work func(context.Context, In) (Out, error), done func(UI, Out, error))
func (u UI) Present(o Overlay)
func (u UI) Post(fn func(UI))

// 4. Port: 고루틴 안전 UI 스레드 진입 핸들
//    App.Port()는 앱 수명, b.Port()는 마운트 수명 (소유자 종료 시 false 반환)
type Port struct { /* opaque */ }
func (p Port) Post(fn func(UI)) bool
```

#### 2.1.2 무소유 순수 파생 & 선언적 `Action` 헬퍼
`State`, `Map`, `Combine`, `Derived`는 `Build` 소유자 없이 어디서나 생성할 수 있다. 파생 노드는 하류 구독자(마운트된 위젯·`Effect`·`Watch`)가 존재할 때만 상류에 구독하고, 구독자가 0이 되면 즉시 상류 링크를 해제하는 **관찰 기반 Pull 모델**로 동작해 메모리 누수를 원천 제거한다.

```go
type Action func(UI)

// 순수 상태·파생 (Build 불필요)
count := ggui.State(0)
doubled := count.Map(func(n int) int { return n * 2 })
summary := ggui.Derived(func(r ggui.Read) string {
    return fmt.Sprintf("%d × %d", r.Get(count), r.Get(step))
})

// 단순 이벤트용 선언적 Action 헬퍼
ui.Button("+1", ggui.AddBy(count, 1))
ui.Button("초기화", count.SetTo(0))
ui.Button("토글", ggui.ToggleOn(open))
ui.Button("할 일 추가", store.Action(func(m *TodoModel) { m.Add() }))
```

#### 2.1.3 구독 API 2원화 및 전 빌더 Lazy 마운트
- 공개 구독 API는 **`b.Effect`**(자동 추적, 레이아웃 후 실행)와 **`b.Watch`**(지정 소스만 추적, 콜백은 `UI` 문맥으로 비추적, `Cleanup` 반환) 2개로 통합한다. `Observe`와 `Follow`는 공개 API에서 제거한다.
- `View`/`Reactive`/`Component`/`If`/`Remount`/`EachKeyed`를 포함한 **모든 빌더는 첫 마운트 시점에 구독을 시작**하고 언마운트 시 자동 해제한다.
- 고루틴 로컬 암묵 `Base` 런타임과 `internal/reactive/goid` 패키지를 완전 삭제한다.

#### 2.1.4 타입 안전성·경계 검증 및 명명 정비
- **상시 O(1) 턴/경계 검증**: 제로값 위조(`UI{}`), 닫힌 턴에서 캡처된 토큰 재사용(`go func() { u.Set(...) }()`), 만료된 `Build` 사용은 모든 빌드에서 O(1) `turn` 검증으로 즉시 패닉한다.
- **`ComparableEqual`**: 포인터·인터페이스(`typed-nil` 포함)의 양쪽 피연산자 `nil`을 대칭 방어한다(Phase 0 적용 완료).
- **`Store[M]`**: 값 복사 수정 소실을 막기 위해 `u.Edit(store, func(m *M) { ... })`로 포인터 기반 트랜잭션 변이만 허용한다.
- **`Tween`/`Spring`**: `float64`(또는 `~float64`)로 타입을 제약해 `Tween(0, d)` 정수 추론 오류를 컴파일 차단한다. 커스텀 타입 보간은 `TweenWith[T]`로 분리한다.
- **`Async`**: 작업 함수에 `context.Context`를 전달하고, 소유 마운트가 언마운트되면 컨텍스트를 자동 취소하며 완료 콜백(`done`) 실행을 억제한다.
- **명명 분리**: 개발용 핫-리로드 상태 유지는 `DevKeep`/`DevPersist`, 창 위치 복원은 `RestorePlacement`/`PlacementKey`로 분리한다.

---

### 2.2 불변 `Widget`, 불투명 `Slot`, `Custom` 및 2채널 무효화 (`M-1 ~ M-3`, `C-1`)

#### 2.2.1 선언(`Widget`)과 마운트(`Slot`) 분리
`Widget`은 불변 값 청사진이며 `Layout`/`Paint` 메서드를 갖지 않는다. 자식은 마운트 시 불투명 `Slot` 핸들로만 관리하며, 엔진 컨텍스트(`*ggui.Layout`, `*ggui.Paint`)를 통해서만 측정·배치·페인트한다.

```go
type Widget interface {
    Blueprint() Blueprint // 패키지 내부 봉인
}

type Slot struct { /* opaque node handle */ }

// 커스텀 위젯: 1타입 + 2메서드
type CustomNode interface {
    Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size
    Paint(pc *ggui.Paint)
}

func Custom[N CustomNode](mount func(m *ggui.Mount) N) ggui.Widget
func Leaf(layout func(lc *ggui.Layout, c ggui.Constraints) ggui.Size, paint func(pc *ggui.Paint)) ggui.Widget
```

- `child.Paint(dst, r)` / `child.Layout(c, env)` 직접 호출은 메서드 자체가 없어 **컴파일 에러**다.
- 같은 `Widget` 값을 여러 위치에 배치(`Row(a, sep, b, sep)`)해도 슬롯마다 독립 노드가 마운트되어 상태 충돌이 원천 불가능하다(`M-3`).
- `Box(child Widget)`(단일 자식 필수)와 `EmptyBox()`(자식 없음)를 분리하고, 모든 위젯 생성자는 `nil`/typed-nil 자식 전달 시 생성 시점에 즉시 패닉한다(`L-6`).

#### 2.2.2 컨텍스트 자동 유도 레이아웃 & 2채널 무효화
- **`Absent`와 `Baseline` 자동 유도**: `Layout(lc *ggui.Layout, c Constraints) Size`는 `Size`만 반환한다. 엔진이 해당 호출 중 실행된 `lc.Measure(slot, c)`와 `lc.Place(slot, pt)` 기록으로부터 `Absent`(모든 자식이 absent이고 자체 표시 없음)와 첫 번째 유효 자식의 `Baseline`을 자동 유도한다. 비어 있어도 공간을 차지해야 하는 리프는 `lc.Present()`, 명시적 기준선이 필요한 위젯은 `lc.Baseline(y)`만 호출한다. 래퍼 위젯의 수동 전달 코드는 0줄이다.
- **읽은 패스 = 무효화 채널 (`M-1`, `M-2`)**:
  - `lc.Get(src)` / `lc.Prop(...)`로 읽은 소스가 변경되면 **Layout + Paint 채널**이 dirty 마킹된다.
  - `pc.Get(src)` / `pc.Prop(...)`로 읽은 소스가 변경되면 **Paint 채널만** dirty 마킹되어 레이아웃 0회 + 해당 노드 `Rect` 영역만 부분 damage 리페인트된다.
  - `Box.Fill`/`BorderColor`/`Radius`/`Shadow`/`Gradient`/`Clip`, `Text.Color`, `Scroll.FadeEdges` 등 시각 속성은 모두 Paint 패스에서 읽어 `skipFrame`/`drawPartial` 누락을 원천 제거한다.
- **단일 핸들러 등록 (`C-1`)**: 15개 이상의 선택적 인터페이스를 단일 `ggui.Handlers` 레코드로 통합해 마운트 시 `m.Handle(ggui.Handlers{...})`로 1회 등록한다(프레임당 힙 할당 0, 메서드명 오타·시그니처 불일치 컴파일 에러).

```go
func Dial(value ggui.State[float64], name string) ggui.Widget {
    return ggui.Custom(func(m *ggui.Mount) *dialNode {
        d := &dialNode{val: value, name: name, needle: m.Spring(value)}
        m.Handle(ggui.Handlers{
            Pointer:     d.onPointer,
            Key:         d.onKey,
            CaptureDrag: true,
            Describe:    d.describe,
        })
        return d
    })
}

func (d *dialNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
    lc.Present()
    return c.Constrain(ggui.Sz(64, 64))
}

func (d *dialNode) Paint(pc *ggui.Paint) {
    angle := pc.Get(d.needle) // Paint 채널 구독 -> 값 변경 시 레이아웃 0회, 부분 damage만 리페인트
    pc.DrawDial(angle)
}
```

#### 2.2.3 Zero-`goid` 마운트 정체성, `Keep` 및 `Stable`
- 모든 마운트 노드의 정체성(`ident`)은 생성 시점이 아니라 **마운트 트리 경로(부모 정체성 + 슬롯 인덱스 또는 명시적 `.Key(k)`)**로 결정된다.
- 포커스·IME·스크롤 위치·애니메이션 등 리빌드 간 보존 상태는 `m.Keep[S](init)`으로 마운트 노드에 보관한다.
- `Responsive` 전환처럼 트리 중첩 깊이가 달라지는 분기에서도 포커스·상태를 유지해야 하는 하위 트리는 `ggui.Stable(w)` 또는 `.Key(k)`로 글로벌 슬롯 정체성을 부여한다.
- `ggui.Keyed`는 **`ggui.Remount(key, build)`**로 개명해 "키 변경 시 의도적 리마운트"와 `.Key(k)`("위치 변경 시 상태 보존")의 의미 충돌을 해소한다(`L-5`).

#### 2.2.4 내장 위젯 불변 값 플루언트 + `gguigen`
- 모든 내장 위젯(`widget.*`, `ui.*`)은 불변 값 타입 플루언트 세터(`widget.Box(x).Pad(8).BindFill(f)`)로 통일한다. 마운트 후 외부에서 가변 구조 세터를 호출해 트리를 오염시키는 경로 자체가 존재하지 않는다(`M-2`).
- `cmd/gguigen`이 공통 속성 세터의 `X`/`BindX` 대칭을 생성하고, `fluent[W]` 제네릭 컴파일 단언으로 모든 세터가 자기 구체 타입 `W`를 반환함을 컴파일 타임에 보장한다(`U-4`, `T-4`).
- 값 리시버 체이닝 결과 폐기(`b := widget.Box(x); b.Pad(16)`)는 `gguivet`의 `discardedwidget` 규칙이 오탐 0%로 차단한다.

---

### 2.3 레이아웃 계약: `Constraints.Hug`, `Length`, 2층 불변식 & 부모 계약 (`L-1 ~ L-5`)

#### 2.3.1 `Constraints.Hug` (2비트) & `widget.Hug` 프록시 (`D3`, `L-1`, `L-2`)
`Constraints`에 축별 수축 의도를 전달하는 `Hug Axes`(2비트: `AxisX`, `AxisY`) 필드를 둔다.

```go
type Axes uint8
const (
    AxisNone Axes = 0
    AxisX    Axes = 1 << iota
    AxisY
    AxisBoth = AxisX | AxisY
)

type Constraints struct {
    MinW, MaxW float64
    MinH, MaxH float64
    Hug        Axes
}

func (c Constraints) Hugging(a Axes) Constraints
func (c Constraints) Expanding(a Axes) Constraints
func (c Constraints) Expand(content Size) Size // Hug 축은 content에 수축, 비-Hug 유한 축은 Max로 확장
```

- `Column`은 주축(Y)에 `Hugging(AxisY)`를, `Row`는 주축(X)에 `Hugging(AxisX)`를 전달한다. `Expanded`는 주축에서 `Expanding`으로 풀어 할당된 공간을 채운다.
- `Align`/`Center`는 `c.Expand(childSize)`를 사용해, `Column(Center(header), body)`에서는 세로로 압사하지 않고 `Expanded(Center(empty))`나 `Scroll(Align(page))`에서는 확정 공간 전체를 기준으로 정중앙 배치한다.
- 기존 `Align.Shrink`/`ShrinkWidth`/`ShrinkHeight`와 `Scroll.ShrinkWidth`/`ShrinkHeight` 5종 세터를 삭제하고, 범용 프록시 **`widget.Hug(w)` / `HugX(w)` / `HugY(w)`**로 통일한다.
- `Popup`은 `Loose(room).Hugging(AxisBoth)`로 측정해 자연 크기에 수축하면서도 `Viewport.Extent`의 유한 상한 불변식을 항상 보장한다(`L-1`).

#### 2.3.2 `layout.Length`, `Limits.Resolve` & 2층 불변식 (`D8`, `L-4`)
- 치수 미설정(`Auto`)과 명시적 `0px`(`Px(0)`)을 `layout.Length`로 분리한다. `Box.Width(v)`/`MaxWidth(v)`/`BindWidth(src)` 등의 공개 표면은 `float64`를 유지하며 호출 즉시 `Px(v)`로 기록한다(미호출 시 `Auto`).
- `Limits.Resolve(c Constraints)`가 명시적 `Width`/`Height`/`Min*`/`Max*`를 일관된 우선순위로 계산한다.
- **엔진 2층 불변식**: `lc.Measure(slot, c)`는 부모에게 항상 `c.Min <= slotSize <= c.Max`를 반환해 `Stretch`·`Grid`·고정 `Box` 등 모든 부모의 레이아웃 불변식을 지키는 동시에, 자식 `Box`의 실제 렌더링·배치 박스는 명시적 `MaxWidth`/`Size`를 존중한다. 이에 따라 `Column(Box(form).MaxWidth(640)).Stretch()`는 1200px 창에서 640px, 480px 창에서 480px로 일관되게 동작한다.
- **`Box.Border` 인셋**: `Border` 두께를 CSS `border-box`처럼 내부 인셋에 포함시켜 테두리가 자식을 침범하지 않게 한다. 공간을 차지하지 않는 포커스 링 등은 `Outline`으로 분리한다.
- **축별 `axisGap` 단일화**: `Gap`/`RunGap`/`RowGap`/`Space`는 축별 단일 값으로 저장해 호출 순서에 따른 last-assignment-wins를 보장한다(Phase 0 적용 완료).

#### 2.3.3 `Stack.Over`/`.Under` & `Row`/`Column` `Role[D]` (`D4`, `L-3`)
- **`Stack` 부모 메서드화**: `Positioned` 타입을 완전 삭제하고 `Stack` 메서드로 오버레이 배치를 선언한다. 오배치와 빈 `Stack`의 팽창 버그가 컴파일·구조 차원에서 소멸한다.
  ```go
  widget.Stack(base).
      Under(background).
      Over(badge, widget.Insets{Top: 8, Right: 8})
  ```
- **`Row`/`Column`의 `Role[D]` + 프록시 자동 투과**:
  - `Expanded(w)` / `Flexible(w)` / `Flex(w, weight)` / `Shrinkable(w, factor)`는 `ggui.Role[FlexData]`를 부여한 무플루언트 래퍼(`FlexItem`)를 반환한다(`Expanded(x).Pad(8)`은 컴파일 에러).
  - `If`/`Opacity`/`Tap`/`Component` 등 투명 프록시 노드는 자식의 `Role`을 엔진 수준에서 자동 투과해 `Column(a, widget.If(show, widget.Expanded(nav)), b)`를 지원한다.
  - `Flow`(`Row`/`Column`) 외부에 `Expanded`/`Flex`를 배치하면 `gguivet misplacedrole`(오탐 0%)이 정적 차단하고, 동적 경로에서는 첫 마운트 시 즉시 패닉한다.

#### 2.3.4 `EachKeyed` & `VirtualList` 정비 (`L-5`)
- `EachItem.Initial()`을 삭제하고 불변 키를 빌더 첫 인자로 전달한다: `EachKeyed(src, keyFn, func(b Build, key K, item Source[T]) Widget)`.
- 대용량 가상화 리스트는 전용 타입 **`widget.VirtualList`**(`ItemExtent` 또는 `EstimatedExtent` 필수)로 분리해 `Transition`/`StickyHeaders`와의 상호 배타 조합을 컴파일 차단한다.
- 가상화 `Retain` 기본값을 무제한(`0`)에서 유한 LRU로 변경한다(무제한 유지는 `RetainAll()` 명시).
- 중복 키가 입력되면 프로세스 패닉 대신 결정적 격리 + 구조화된 `ggui.Diagnostic` 보고로 처리하며, `Probe` 테스트에서는 즉시 실패한다.

---

### 2.4 봉인 `Source`, `Lift` 및 반응형 `i18n` (`D5`, `R-4`, `P-5`)

- `widget.Textf`와 `ggui.Sprintf`는 D1의 봉인된 `Source[T]`(내장 `readAny(Read) any`)를 직접 인식한다. 별도 `From`/`Literal` 래퍼 없이 모든 반응형 값을 그대로 전달한다.
  ```go
  widget.Textf("항목 %d개 · %s", count, i18n.T("status.ready"))
  ```
- **외부 패키지 확장점 (`ggui.Lift` + `r.Env()`)**: `i18n.Message` 등 외부 타입은 `ggui.Lift[T, V comparable]`과 `r.Env()`를 통해 읽는 자리의 `(Read, Env)`에서 현재 로케일·번역 시그널을 구독한다. `CurrentEnv()`의 `goid` 의존성과 서브트리 간 캐시 오염이 0이 된다.
- **생성 시점 검증 & 정적 검사**: `Textf`/`Sprintf`에 `nil`/제로값 `Source`나 비포맷 타입(`Store`, `Widget`, `Resource`)을 넘기면 생성 시점에 즉시 패닉한다. `gguivet sourcefmt`가 `Source[T]`를 `T`로 언래핑해 Go 표준 `printf` 동사 불일치(`Textf("%d", strState)`)와 능력 토큰 전달을 컴파일 전 차단한다.
- **`i18n` 반응형 변형 & 시계 연동**: `i18n.NOf`, `BytesOf`, `NumberOf`, `DateOf`, `SinceOf`를 제공하고, `Message.Equal`을 구현한다. `Since`/`SinceOf`는 `FrameClock`의 다음 경계 시각(초→분→시간)에 맞춰 자동 웨이크업을 등록해 `Probe.Advance`와 완벽히 연동한다.

---

### 2.5 불변 `Theme`/`Tokens`, `Env` & `Bind*` 대칭 (`T-1 ~ T-4`)

- **불변 `Theme` vs 값 편집 `Tokens` (`T-1`)**:
  - `theme.Of(env)`는 읽기 전용 불변 `*theme.Theme` 핸들만 반환한다(가변 세터 삭제, `Menu()` 전역 캐시 포인터 노출 제거).
  - 테마 커스터마이징은 값 구조체 `Tokens` 편집 또는 `base.Derive(func(tk *theme.Tokens) { ... })`로 새 불변 `Theme`을 생성한다. `Theme.Equal`은 불변 ID/값 비교를 수행해 포인터 단락 오염을 제거한다.
- **`theme.init()` 제거 & 반응형 `Override` (`T-2`)**:
  - 패키지 `init()`의 고루틴 로컬 부작용을 삭제한다. 테마는 `AppConfig.Theme` 또는 `theme.Provide(src, child)`로 명시 주입한다.
  - `theme.Override`는 내부 시그널 읽기를 추적하며, `RadiusLg = 0`과 미설정을 `layout.Length`로 구분해 `0px` 직각 테마가 덮어씌워지지 않게 보존한다.
- **`Env` 규약 (`T-3`)**:
  - `NewEnvKey[T comparable]()`로 기본 타입 안전성을 확보하고, 비비교 타입은 `NewEnvKeyFunc[T](eq)`를 명시한다.
  - `Inert`(강제 입력 비활성, 누적 OR)와 `Disabled`(시각·컨트롤 비활성)를 명확히 분리한다.
  - `TextStyle.Italic`을 3상태(`ItalicInherit`, `ItalicNormal`, `ItalicOn`)로 변경한다.
  - `LookupWindow(env)`를 제공해 창 없는 컨텍스트에서 안전하게 조회한다.
- **핵심 시각 프로퍼티 `Bind*` 대칭 (`T-4`)**: `gguigen`을 통해 `Box.BindFill`/`BindBorderColor`/`BindBorderWidth`/`BindRadius`/`BindPadding`, `Text.BindColor`/`BindSize`, `Button.BindVariant`, `AnimatedBox.BorderWidth`를 빠짐없이 제공한다.

---

### 2.6 불변 `…Entry` 설명값 & `ui` 컨트롤 정규화 (`D6`, `U-1 ~ U-5`, `U-7`)

#### 2.6.1 비-`Widget` 불변 값 플루언트 `…Entry` (`D6`, `U-1`)
목록·메뉴·탭·커맨드·테이블 컬럼 등 설명값 항목은 모두 **`ggui.Widget`을 구현하지 않는 불변 값 플루언트 `…Entry` 타입**으로 통일한다.

| 생성자 | 반환 타입 (비-`Widget`) | 사용처 |
|---|---|---|
| `ui.Tab(id, label)` | `ui.TabEntry` | `ui.Tabs(sel, ...)` |
| `ui.MenuItem(label, action)` / `ui.MenuSeparator()` / `ui.Submenu(label, ...)` | `ui.MenuEntry` (봉인 합타입) | `ui.Menu(...)`, `ui.Menubar(...)` |
| `ui.CommandItem(id, label, action)` | `ui.CommandEntry` | `ui.CommandPalette(...)` |
| `ui.SidebarItem(id, label)` | `ui.SidebarEntry` | `ui.Sidebar(...)` |
| `ui.AccordionItem(id, title, body)` | `ui.AccordionEntry` | `ui.Accordion(...)` |
| `ui.Column[T](title, cell)` | `ui.ColumnEntry[T]` | `ui.Table(...)` |
| `ui.Toast(title, body)` | `ui.ToastEntry` | `ui.Toast(...).Show(u)` |

- `widget.Column(ui.Tab(...))` 또는 `ui.Tabs(sel, widget.Text(...))`은 **컴파일 에러**다.
- `gguigen`이 `X`/`BindX` 대칭을 생성하고 `gguivet discardedfluent`가 반환값 폐기를 차단한다.
- 순수 데이터·콜백 레코드(`ggui.Handlers`, `ggui.WindowConfig`, `theme.Tokens`, `ggui.OverlaySpec`)만 구조체 리터럴을 유지한다.

#### 2.6.2 `ui` 컴포넌트 타입 안전화 및 정규화 (`U-2 ~ U-5`, `U-7`)
- **`InputGroup` 타입 안전화 (`U-2`)**: `InputGroup`은 bare input 인터페이스(`ui.GroupInput`)만 수용해 외곽선 있는 `ui.TextField` 전달을 컴파일 차단한다. Addon 버튼과 `Menubar`의 자식 인플레이스 변조를 제거하고 `Env` 스타일 토큰으로 전달한다. `ui.Label`을 `ui.FormLabel`로 개명하고 `PopoverWith`의 중첩 버튼을 제거한다.
- **컨트롤 공통 규약 (`U-3`)**:
  - `.Icon(icons.Spec)` 단일 타입 수용(임의 위젯 장식은 `.Leading(w)`/`.Trailing(w)`로 분리).
  - 모든 입력 컨트롤(`TextField`, `TextArea`, `Select`, `Combobox`, `DatePicker`, `NumberInput`, `Slider`, `Checkbox`, `Switch`, `RadioGroup`)이 `Invalid(bool)` / `BindInvalid(Source[bool])`를 공통 구현한다.
  - `nil` 바인딩·소스는 생성 시 즉시 패닉한다.
  - 토글 가능한 불린 속성은 `Disabled(bool)`/`BindDisabled(Source[bool])` 형태로 통일한다(0-인자 단방향 금지).
  - `Combobox` 클리어는 `Option[T]` 또는 `ClearTo(v)`로 제로값 충돌을 해소한다.
  - `Field.Error`/`Errors`를 단일 슬롯으로 통합한다.
- **구조체 임베딩 제거 (`U-4`)**: `ToggleWidget`의 `*ButtonWidget` 임베딩과 컨트롤의 `Interactive` 공개 임베딩을 비공개 합성으로 전환하고 `fluent[W]`로 반환 타입 보존을 검증한다.
- **모드별 반환 타입 분리 (`U-5`)**: `Drawer` vs `Sheet`, `DatePicker` vs `DateRangePicker`, `CartesianChart` vs `RadialChart`를 독립 타입으로 분리해 무효 세터를 컴파일 차단한다.
- **단위·테이블·채팅 정규화 (`U-7`)**: `ColorIndex` 0-based 통일, `ggui.Angle`(`Deg`/`Rad`) 도입, `chart.BindData`, `Table` 단일 선택 API + 자동 행 높이 기본값 + `BindColumns`/수직 구분선 지원, `chat.Questionnaire` 플루언트화 및 `chat.Trace` 생성 시 검증.

---

### 2.7 Window/Probe 내장 `OverlayHost` (`D7`, `U-6`, `C-2`, `P-2`)

모든 창형 모달(`Dialog`, `Sheet`, `Drawer`, `AlertDialog`)과 `Toast`는 **`ggui.Widget`을 구현하지 않는 `ggui.Overlay` 값**이다. `widget.Column(page, dialog, toasts)` 같은 0px 가짜 형제 배치는 컴파일 에러가 된다.

#### 계층 격리 레이어 (단일 내장 `OverlayHost`)
모든 `Window`와 `Probe`는 5계층으로 정렬된 내장 `OverlayHost`를 기본 보유한다:

```
LayerPopover  (10) < LayerSheet (20) < LayerModal (30) < LayerNotice (40) < LayerInspector (50)
```

- 클릭-포커스 차폐(`C-2`): `PointerDown`은 최상단 포인터 불투명 레이어 아래나 활성 `FocusTrap` 밖의 위젯에 포커스를 주지 않는다(Phase 0 적용 완료). 트랩 진입·복귀·이탈 포커스 정리는 페인트 직후 **같은 프레임**에서 수렴한다.
- `Inspector`는 최상위 `LayerInspector`에 격리되어 사용자 오버레이와 충돌하지 않는다(`P-2`).

#### D1 Capability에 1:1 대응하는 두 진입점
1. **선언형 — `b.Present(open, overlay)` (`Build` 수명)**:
   ```go
   b.Present(m.Confirm,
       ui.AlertDialog("삭제할까요?", "되돌릴 수 없습니다.").
           Confirm("삭제", onDelete).
           Destructive(),
   )
   ```
   - `b`의 살아 있는 `Env`(테마·언어·라우터)를 자동 상속한다.
   - `b`가 언마운트되면 즉시 닫히고, Esc/배경 클릭 시 `m.Confirm`을 `false`로 갱신한다.
2. **명령형 — `u.Present(overlay)` & `ui.Toast(...).Show(u)` (`UI` 액션)**:
   ```go
   // 일회성 모달 (임시 State[bool] 불필요)
   u.Present(ui.AlertDialog("삭제할까요?", "...").Confirm("삭제", onDelete))

   // 토스트 (NewToaster / OnCleanup / 트리 마운트 0줄, FrameClock 기반 만료)
   ui.Toast("저장 완료", "설정이 반영되었습니다.").Show(u)
   ```
   - 토스트 만료 타이머는 `Paint`가 아닌 `FrameClock`이 구동하므로 창이 최소화·비활성 상태이거나 리페인트가 없어도 정확히 만료된다.
- **앵커형 오버레이(`Tooltip`, `HoverCard`, `Popover`)**는 트리거를 감싸는 `Widget`으로 유지하되, 상태 키를 `Anchor{Rect}` 대신 **D2 마운트 정체성**으로 관리한다.

---

### 2.8 플랫폼, 멀티 윈도우, 애니메이션 및 라우터 (`P-1 ~ P-4`)

#### 2.8.1 `App`과 `*Window` 생명주기 분리 (`P-1`, `P-2`)
- `App`에서 `*Window` 임베딩을 제거한다.
- **2계층 포트/수명 분리**: `app.Port()`는 앱 종료 시까지 살아 있는 앱 수명 큐이며, `b.Port()`/`win.Port()`는 해당 창·마운트 수명 큐다. 메인 창이 닫혀도 백그라운드 작업·보조 창·트레이 메뉴가 정상 유지된다.
- **`Dialogs` / `Clipboard` / `Keychain` / `IdleMotion`**: 앱 기본값 + 창 단위 재정의 모델로 통일한다.
- **`SingleInstance` / `GlobalShortcut` / `OnOpenURL` / 앱 메뉴**: 포커스 창 기준으로 일원화하며, 열린 창이 없어도 앱 레벨 핸들러가 동작한다.
- **선언적 `AppConfig` & `WindowConfig`**: `AppConfig.ID`를 명시 필드로 분리(`Title` 폴백 제거)하고, `Run()` 전 설정(`GlobalShortcut`, `HideToTray`, 초기 상태, 동적 `BindMenu`)을 구성 객체로 통합한다.
- **`restorePlacement` 순서**: `prepareStart`에서 `Setup`/초기 빌더 실행 이전에 창 배치 복원 및 `Viewport`/`State` 시그널 동기화를 완료한다(Phase 0 적용 완료).
- **이벤트 리스너 정리**: `OnFrame`/`OnKey`/`OnDrop`/`OnCloseRequest`/`OnQuitRequest`/`OnReopen`은 모두 `Cleanup`을 반환하거나 `Build` 수명에 자동 귀속된다.
- **크로스플랫폼 `EditMenu`**: Windows/Linux의 `AppMenubar`도 macOS와 동일하게 현재 포커스된 텍스트 컨트롤로 Cut/Copy/Paste/Undo를 라우팅한다.

#### 2.8.2 Reduced Motion 자동화 & `Timeline` (`P-3`)
- `SystemReducedMotion()`을 `App`과 `Probe`의 기본 `Env`에 자동 배선하고 `Tween`/`Spring`/`Motion`/`Timeline` 전 엔진이 준수한다.
- `Target()`과 `Running()`을 반응형 `Source`로 제공한다.
- `Timeline`의 무한/장기 반복 + 큰 `dt` 점프는 O(1) 모듈러 패스트포워드로 처리해 콜백 폭주와 UI 스레드 정지를 차단한다(Phase 0 적용 완료).

#### 2.8.3 `router` 정비 (`P-4`)
- 라우터를 `Env`를 통해 제공해 하위 트리 어디서나 `router.Of(r.Env())`로 접근한다.
- `ActiveExact(path)`와 `ActivePrefix(path)`를 분리해 루트 `"/"`가 모든 경로에서 활성화되는 문제를 제거한다.
- `Context.Query`/`Location`을 `Source`로 일원화하고, `Redirect`가 `:param` 치환과 쿼리 보존을 지원한다.
- `Target`과 `RouteID`를 불변 값으로 설계해 다중 라우터·테스트 간 라우트 테이블 재사용을 안전하게 보장한다.
- 레이아웃 노드별 `NotFound` 핸들러와 플랫폼 무관 `Browser`/`Hash`/`Auto` 히스토리를 제공한다.

---

## 3. 정적 분석 · 코드생성 · 테스트 및 퍼징 전략

### 3.1 `cmd/gguivet` 정적 분석기 (CI 필수 게이트)

타입 시스템으로 차단할 수 없는 Go 언어 경계 실수만 선별해 컴파일·CI 단계에서 차단한다.

| 규칙 | 검사 대상 | 차단하는 실수 | 도입 시점 |
|---|---|---|---|
| `paintdirect` | `Paint` 메서드 내 `child.Paint(dst, ...)` 직접 호출 | 히트 영역·클립·변환·damage 누락 | Phase 0 (완료) |
| `snapshotread` | 비추적 빌더 내 `.Get()` 직접 호출 | 초기값 스냅샷 고정(`R-1`) | Phase 0 (완료) |
| `offthread` | `go func()` 내 `Post` 없는 `.Set`/`.Update` | 오프스레드 상태 변이(`R-5`) | Phase 0 (완료) |
| `ctxescape` | `go func()`·필드·전역에 `Build`/`Read`/`UI`/`Layout`/`Paint` 캡처 | Capability 토큰 탈출 | Phase 1 |
| `discardedwidget` | `Widget` 반환 값 플루언트 메서드 결과 미사용 | `b.Pad(16)` 무효 호출 | Phase 2 |
| `misplacedrole` | `Row`/`Column` 외부 자식에 `Expanded`/`Flex` 배치 | `Role[FlexData]` 오배치(`L-3`) | Phase 2 |
| `sourcefmt` | `Textf`/`Sprintf`의 `Source[T]` 동사 불일치·토큰 전달 | 포맷 런타임 오출력(`R-4`) | Phase 1 |
| `discardedfluent` | `…Entry`·`Tokens`·`i18n.Message` 값 세터 결과 미사용 | 불변 값 세터 폐기(`U-1`) | Phase 4 |

### 3.2 `cmd/gguigen` 및 API 적합성 자동 테스트
- `gguigen`이 내장 위젯과 `…Entry`의 `X`/`BindX` 대칭 세터 및 `fluent[W]` 단언을 생성한다.
- `ui/api_test.go`(reflect/`go/types` 기반)가 모든 위젯·컨트롤에 대해:
  1. 모든 플루언트 메서드의 반환 타입이 수신자 구체 타입과 일치하는지(`U-4`),
  2. 모든 입력 컨트롤이 `Invalid`/`BindInvalid`를 구현하는지(`U-3`),
  3. 모든 `Source`/`State`/`Widget` 생성자·세터가 `nil`/typed-nil 입력 시 즉시 패닉하는지(`L-6`, `U-3`)를 자동 검증한다.

### 3.3 `Probe` / `WindowProbe` 차등 오라클 (`C-3`)
- **차등 렌더링 오라클 (`Probe.Strict()`)**: 증분 프레임(`skipFrame` + `drawPartial`)의 결과와 전체 캐시 무효화 후 처음부터 다시 그린 결과를 **픽셀·히트 영역·시맨틱 트리** 단위로 비교해 `M-1`/`M-2`/`T-1`/damage 누락을 자동 적발한다.
- **쿼리 API 분리**:
  - `Find` / `FindRole`: 활성 히트 영역이 있는 인터랙티브 컨트롤 조회.
  - `FindSemantics(role, name)`: 비활성 컨트롤을 포함한 시맨틱 트리 조회 (Phase 0 완료).
  - `FindText(text)`: 일반 텍스트·제목·알림 노드 조회 (Phase 0 완료).
- **제약 역할 분리**: `ProbeApp`(Window와 동일한 `Tight` 루트) vs `ProbeWidget`(단일 위젯 배치용 `Loose` 제약).
- **누수 & 진단 오라클**: `Close()` 후 활성 computation/구독/타이머 `Live() == 0` 검증, 구조화된 `ggui.Diagnostic` 발생 시 테스트 기본 실패.

### 3.4 핵심 `testing.F` 퍼징 매트릭스 (8종)

| 퍼즈 타깃 | 입력 공간 | 핵심 검증 불변식 |
|---|---|---|
| `FuzzComparableEqualNilSafety` | `nil`/non-nil 포인터·인터페이스 쌍 | 반사성·대칭성·무패닉 (Phase 0 완료) |
| `FuzzReactiveLifecycle` | mount/set/batch/dispose/post/cycle 연산 시퀀스 | 글리치 프리, dispose 후 실행 0회, cleanup 1회, 종료 후 `Live() == 0`, 순환 시 `ErrCycle` |
| `FuzzFlowAndBoxConstraints` | 임의 weight/shrink/absent/`Length`(Auto,0,값)/border/`0`/`+Inf`/`NaN` | `Min <= slot <= Max`, 유한 좌표, 유령 gap 0, `Px(0)` 보존, border 인셋 준수 |
| `FuzzTreeLayoutMetamorphic` | 임의 위젯 트리 + 임의 위치 투명 프록시(`If(true)`/`Opacity`/`Tap`/`Component`) 삽입 | **메타모픽**: 프록시 삽입 전후 모든 rect 동일(`L-3`), `Viewport.Extent` 항상 유한(`L-1`) |
| `FuzzEachKeyedVirtualization` | 슬라이스 삽입·삭제·이동·중복 키 + 스크롤 점프 | 패닉 0, 마운트 수 `<= visible + overscan + retain`, 삭제 키 cleanup 1회, 빈 목록 후 잔존 0 |
| `FuzzMountedSettersAndDamage` | 마운트 후 시그널 변경·포인터·`Advance(dt)` 시퀀스 | **차등 오라클**: 증분/스킵 렌더 결과 == 전체 리빌드·리페인트 결과(`M-1`, `M-2`) |
| `FuzzInputOcclusionAndFocusTrap` | 중첩 trap, 불투명 오버레이, 스크롤, press 중 언마운트 | 불투명 영역 아래·trap 밖 포커스 이동 0회(`C-2`, Phase 0 착수), press/release 짝 일치 |
| `FuzzRouteAndClockJump` | `%2F`/유니코드/중복 query/`:param` redirect 체인 + `dt ∈ {0, 거대, 음수, NaN}`/`Repeat(-1)`/reduced motion | 패닉 0, `ErrRedirectLoop` 수렴, 콜백 횟수 상한(Phase 0 착수), `Theme.Resolve` 멱등·`Radius=0` 보존 |

---

## 4. 34개 이슈 해결 매핑표

| 영역 | 이슈 ID | 해결 메커니즘 | 적용 단계 |
|---|---|---|---|
| **반응성 (`R`)** | `R-1` | `Build`에서 추적 읽기 제거(컴파일 차단) + `gguivet snapshotread` | Phase 0, 1 |
| | `R-2` | `Effect`/`Watch` 2원화, `Watch` 콜백 `UI` 문맥 비추적 + `Untrack` | Phase 0, 1 |
| | `R-3` | 전 빌더 Lazy 마운트, 관찰 기반 무소유 `Derived`, `Base` 런타임 제거 | Phase 1 |
| | `R-4` | 봉인 `Source` 내장 `AnyVal` + `ggui.Lift` + `r.Env()` + `gguivet sourcefmt` | Phase 1 |
| | `R-5` | `ComparableEqual` 양쪽 nil/typed-nil 방어, `Store.Edit`, `Tween` float 제약, `Async` context 취소, Zero-`goid` + 상시 `turn` 검사 | Phase 0, 1 |
| | `R-6` | `DevKeep`/`DevPersist`, `RestorePlacement`/`PlacementKey` 명명 분리 | Phase 1 |
| **레이아웃 (`L`)** | `L-1` | `Popup` 유한 `Hug` 측정(`max(room, other)`) + `VirtualList` 유한 뷰포트 불변식 | Phase 0, 2 |
| | `L-2` | `Constraints.Hug` 2비트 + `c.Expand(content)` + `widget.Hug` 프록시 (`Align`/`Scroll.Shrink*` 삭제) | Phase 2 |
| | `L-3` | `Stack.Over`/`.Under`(`Positioned` 삭제) + `Row`/`Column` `Role[D]`·프록시 투과 + `gguivet misplacedrole` | Phase 2 |
| | `L-4` | `axisGap` 축별 단일화, `layout.Length`(`Auto` vs `Px(0)`), `Limits.Resolve` + 2층 불변식, `Border` 인셋 | Phase 0, 2 |
| | `L-5` | `Remount` 개명, `EachItem.Initial` 삭제, `VirtualList` 분리, LRU `Retain`, 중복 키 결정적 격리 | Phase 2 |
| | `L-6` | `Box(child)`/`EmptyBox()` 분리, 전 생성자 `nil`/typed-nil 즉시 패닉 | Phase 2 |
| **무효화 (`M`)** | `M-1` | 읽은 패스(`lc` vs `pc`) 기반 Layout/Paint 2채널 자동 무효화 | Phase 2 |
| | `M-2` | 불변 `Widget` 값으로 마운트 후 구조 변이 제거, `Window.Repaint()` 단일화 | Phase 2 |
| | `M-3` | 불변 `Widget` 청사진 + 슬롯별 독립 마운트 노드로 다중 배치 완전 안전화 | Phase 2 |
| **테마·환경 (`T`)** | `T-1` | 불변 `Theme` 핸들 + 값 편집 `Tokens`/`Derive` 분리 | Phase 3 |
| | `T-2` | `theme.init()` 제거, 반응형 `Override`, `Length`로 `Radius = 0` 보존 | Phase 3 |
| | `T-3` | `NewEnvKey[T comparable]`, `Inert` vs `Disabled` 분리, 3상태 `Italic`, `LookupWindow`, `CurrentEnv` 제거 | Phase 1, 3 |
| | `T-4` | `gguigen` 기반 `Box`/`Text`/`Button`/`AnimatedBox` `Bind*` 대칭 완비 | Phase 3 |
| **`ui` (`U`)** | `U-1` | 전 항목을 비-`Widget` 불변 값 플루언트 `…Entry`로 통일 + `gguivet discardedfluent` | Phase 4 |
| | `U-2` | `InputGroup` `GroupInput` 인터페이스 제약, Addon/`Menubar` 무변조 `Env` 스타일링, `FormLabel` 개명 | Phase 4 |
| | `U-3` | `.Icon(icons.Spec)`, 전 컨트롤 `Invalid`/`BindInvalid`, `nil` 바인딩 패닉, `bool` 인자 통일, `Combobox` `Option`/`ClearTo` | Phase 4 |
| | `U-4` | `Toggle`/`Interactive` 공개 임베딩 제거 + `fluent[W]` 컴파일 단언 | Phase 4 |
| | `U-5` | `Drawer`/`Sheet`, `DatePicker`/`DateRangePicker`, `CartesianChart`/`RadialChart` 타입 분리 | Phase 4 |
| | `U-6` | 비-`Widget` `Overlay` + 내장 `OverlayHost`(`b.Present`, `u.Present`, `Toast.Show(u)`) + 마운트 정체성 기반 `Tooltip`/`HoverCard` | Phase 3 |
| | `U-7` | `ColorIndex` 0-based, `ggui.Angle`, `chart.BindData`, `Table` 단일 선택·자동 행 높이·`BindColumns`, `chat` 플루언트·검증 | Phase 4 |
| **플랫폼 (`P`)** | `P-1` | `App`에서 `*Window` 임베딩 제거, `App.Port()` vs `Window.Port()` 분리, 포커스 창 기준 라우팅 | Phase 1 |
| | `P-2` | `prepareStart` 배치 선복원, `AppConfig.ID` 분리, 이벤트 `Cleanup`/수명 귀속, `LayerInspector` 분리, 크로스플랫폼 `EditMenu` | Phase 0, 1, 3 |
| | `P-3` | `SystemReducedMotion` 자동 배선, `Target`/`Running` 반응형화, `Timeline` O(1) 패스트포워드 | Phase 0, 3 |
| | `P-4` | `Env` 기반 `router`, `ActiveExact`/`ActivePrefix`, `Source` 쿼리, `:param` `Redirect`, 불변 `Target`, 노드별 `NotFound` | Phase 4 |
| | `P-5` | `i18n` `NOf`/`BytesOf`/`NumberOf`/`DateOf`/`SinceOf`, `Message.Equal`, `FrameClock` 경계 웨이크업 | Phase 1, 4 |
| **입력·검증 (`C`)** | `C-1` | 불투명 `Slot`(`pc.Child`) + `m.Handle(Handlers{...})` 1회 등록 | Phase 2 |
| | `C-2` | `PointerDown` 불투명 오버레이·`FocusTrap` 차폐 + 동일 프레임 포커스 수렴 | Phase 0, 3 |
| | `C-3` | Zero-`goid` 완결, `Probe.Strict()` 차등 오라클, `FindText`/`FindSemantics`, `ProbeApp`/`ProbeWidget`, 8종 `testing.F` 퍼징 | Phase 0~4 |

---

## 5. 단계별 실행 로드맵

```
[완료] Phase 0 (b7531b1) — 무파괴 치명 버그 7종 + Probe 쿼리 + gguivet 초기 + 퍼즈 4종
   │
   ├──> Phase 1 — 반응성 코어 (D1, D5) · Zero-goid · App/Window 수명 분리 (R-1~R-6, P-1~P-2)
   │
   ├──> Phase 2 — 불변 Widget/Slot (D2) · 2채널 무효화 · 레이아웃 계약 (D3, D4, D8) (M-1~M-3, L-1~L-6, C-1)
   │
   ├──> Phase 3 — 불변 Theme/Tokens · Env · 내장 OverlayHost (D7) · Reduced Motion (T-1~T-4, U-6, P-3, C-2)
   │
   └──> Phase 4 — ui Entry (D6) & 컴포넌트 정규화 · router · i18n · CI 게이트 고정 (U-1~U-5, U-7, P-4~P-5, C-3)
```

### Phase 0 — 무파괴 치명 버그 수정 및 초기 검증 기반 *(완료: `b7531b1`)*
- `Watch` 콜백 `Untrack`(`R-2`), `ComparableEqual` 양쪽 `nil`/typed-nil 방어(`R-5`), `Wrap`/`Grid`/`Flow` 축별 `axisGap`(`L-4`), `Popup` 유한 세로 측정(`L-1`), `prepareStart` 배치 복원 선행(`P-2`), `Timeline` 무한 반복 O(1) 패스트포워드(`P-3`), `PointerDown` 모달 차폐(`C-2`) 수정 완료.
- `Probe.FindText`/`FindSemantics` 추가, `examples/router` 허위 통과 테스트 수정, `cmd/gguivet` 초기 패스(`paintdirect`, `snapshotread`, `offthread`) 및 4종 `testing.F` 퍼즈 타깃 추가 완료.

### Phase 1 — 반응성 코어, Zero-`goid` 및 `App`/`Window` 분리
- `Build`/`Read`/`UI`/`Port` 수신자 역전 및 무소유 `State`/`Map`/`Combine`/`Derived`, 선언적 `Action` 헬퍼 구현.
- `Effect`/`Watch` 2원화, 전 빌더 Lazy 마운트, `internal/reactive/goid`·`Base`·`scopes sync.Map` 완전 삭제, 상시 O(1) `turn` 검증 도입.
- 봉인 `Source[T]`(내장 `readAny`), `ggui.Lift` + `r.Env()`, `Store.Edit`, `Tween` float 제약, `Async` context 취소, `DevKeep`/`RestorePlacement` 명명 분리.
- `App`에서 `*Window` 임베딩 제거, `App.Port()`/`Window.Port()` 분리, `AppConfig.ID` 필수화, 이벤트 `Cleanup` 반환.
- `gguivet`에 `ctxescape`, `sourcefmt` 추가 및 `FuzzReactiveLifecycle` 구축.

### Phase 2 — 불변 `Widget`/`Slot`, 2채널 자동 무효화 및 레이아웃 계약
- 불변 값 `Widget`(`Blueprint`), 불투명 `Slot`, `ggui.Custom`/`Leaf`, `m.Handle(Handlers{...})`, 마운트 경로 정체성 + `m.Keep`/`ggui.Stable` 도입.
- 컨텍스트(`lc`/`pc`) 기반 `Absent`/`Baseline` 자동 유도 및 Layout/Paint 2채널 무효화 구축, `Probe.Strict()` 차등 오라클 활성화.
- `Constraints.Hug` 2비트 + `widget.Hug`, `layout.Length` + `Limits.Resolve` + 2층 불변식, `Box(child)`/`EmptyBox()`, `Border` 인셋 구현.
- `Stack.Over`/`.Under`(`Positioned` 삭제), `Row`/`Column` `Role[FlexData]` + 프록시 투과 + `FlexItem` 무플루언트 구현.
- `Remount` 개명, `EachItem.Initial` 삭제, `VirtualList` 분리, LRU `Retain`, 중복 키 결정적 격리 구현.
- `cmd/gguigen` 도입 및 `gguivet`에 `discardedwidget`, `misplacedrole` 추가; `FuzzFlowAndBoxConstraints`, `FuzzTreeLayoutMetamorphic`, `FuzzEachKeyedVirtualization`, `FuzzMountedSettersAndDamage` 구축.

### Phase 3 — 불변 `Theme`/`Env`, 내장 `OverlayHost` 및 Reduced Motion
- 불변 `Theme` 핸들 + `Tokens`/`Derive` 분리, `theme.init()` 제거, 반응형 `Override`, `Length` 기반 `Radius = 0` 보존.
- `NewEnvKey[T comparable]`, `Inert`/`Disabled` 분리, 3상태 `Italic`, `LookupWindow`, `Box`/`Text`/`Button`/`AnimatedBox` `Bind*` 확충.
- Window/Probe 내장 5계층 `OverlayHost` 구축, 모달·토스트 비-`Widget` 전환, `b.Present` / `u.Present` / `ui.Toast(...).Show(u)`(`FrameClock` 만료) 구현, `Tooltip`/`HoverCard` 마운트 정체성 전환, 동일 프레임 포커스 트랩 수렴.
- `SystemReducedMotion` 자동 배선 및 `Target`/`Running` 반응형화, 크로스플랫폼 `EditMenu` 라우팅 통일.

### Phase 4 — `ui` 정규화, `router`, `i18n` 및 CI 최종 고정
- 모든 항목 설명값을 비-`Widget` 불변 값 플루언트 `…Entry`로 통일하고 `gguigen`/`gguivet discardedfluent` 연동.
- `InputGroup` `GroupInput` 타입 안전화, `Toggle`/`Interactive` 임베딩 제거 + `fluent[W]`, `Drawer`/`DateRangePicker`/`Chart` 모드별 타입 분리, `Icon`/`Invalid`/`bool` 세터/`Combobox`/`Table`/`Chart`/`Chat` 정규화.
- `router`의 `Env` 통합·`ActiveExact`/`ActivePrefix`·반응형 `Context`·`:param` `Redirect`·불변 `Target`·노드별 `NotFound` 구현.
- `i18n`의 `NOf`/`BytesOf`/`NumberOf`/`DateOf`/`SinceOf`·`Message.Equal`·`FrameClock` 경계 웨이크업 구현.
- `ui/api_test.go` 적합성 테스트, `gguivet` 전 규칙 8종, `Probe.Strict()` 차등 검증, `testing.F` 퍼징 8종을 CI 필수 게이트로 고정.
