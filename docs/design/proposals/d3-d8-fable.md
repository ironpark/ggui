# D3~D8 재설계 제안 (Fable) — D1 선택지 B + D2 선택지 1 전제

기준 커밋 `00e7e71` · 전제 [D1 선택지 B](../d1-synthesis.md) · [D2 선택지 1](../d2-synthesis.md) · 입력 [문제 목록](../ergonomics-issues.md) · [기존 해결안 §4](../ergonomics-solutions.md)

독립 검토다. 다른 에이전트의 제안서는 읽지 않았고, 기존 D3~D8 선택지는 출발점으로 삼지 않았다.

**검증 범위**: Go 1.27.4에서 (1) 아래 타입 시그니처의 정상 사용과 오용 6종 컴파일 결과, (2) `layout` 패키지 사본에 D3 규칙을 넣은 뒤 기존 `layout` 테스트와 신규 테스트 3개, (3) D8 해석식 퍼징 850만 회를 확인했다. 엔진 쪽(자리 조정, 역할 마운트 검사, 오버레이 호스트)은 설계만 했고 구현 검증은 하지 않았다. 상세는 [§7](#7-검증-내역).

---

## 0. 요약

### 공통 논지: D2가 만든 `Slot`이 D3~D8을 한 문제로 만든다

D2 이전에는 부모가 `child.Layout(c)`를 직접 불렀다. 부모와 자식 사이에 끼어들 곳이 없었으므로 "자리에 대한 약속"은 전부 관습(직계 타입 단언, 0px 형제, `Shrink*()` 세터, "부모 최소가 이긴다")으로 흩어졌다. D2는 모든 자식 구동을 `lc.Measure(slot, c)` / `lc.Place(slot, pt)` 한 지점으로 모았다. D3~D8은 그 지점에서 **자리(Slot)의 계약을 타입으로 올리는** 같은 작업의 여섯 면이다.

| # | 자리의 무엇인가 | 권고 | 컴파일 타임 차단 | 런타임으로 남는 것 |
|---|---|---|---|---|
| **D3** | 자리가 주는 공간의 **의도** | `Constraints`에 축별 `Hug` 비트. 채우는 위젯은 *확정 축*만 채운다 | — (동작 자체가 바뀜) | 같은 축 중첩 `Scroll` 진단 |
| **D4** | 자리의 **역할** | `Stack`은 API 위치(`.Over`/`.Under`), `Row`/`Column`은 `Role[D]` + 프록시 투과 | `Positioned` 오배치(타입 삭제), `Expanded(x).Pad(8)` | 비-Flow 아래 `Expanded`: 마운트 시 패닉 + `gguivet` |
| **D5** | 값이 **읽히는 자리의 문맥** | `ggui.Lift` 단일 확장점, `Sprintf`는 읽는 자리에서 포맷 | 언래핑 안 되는 반응형 타입(존재 불가), 비교 불가 소스 | 포맷 동사 불일치: `gguivet` |
| **D6** | 컨테이너 전용 **자리 값** | 불변 값 플루언트 `Entry`. `Widget`이 아니다 | `Column(ui.Tab(..))`, `ui.Tabs(sel, widget.Text(..))` | 결과 폐기: `gguivet` (D2와 같은 규칙) |
| **D7** | 트리 **밖의 자리** | `Overlay`는 `Widget`이 아니다. `b.Present`(선언) + `u.Present`(명령) 단일 호스트 | `Column(.., ui.Dialog(..))`, `UI` 없는 곳(빌더·고루틴)에서 표시 | 캡처한 `u`의 고루틴 탈출: D1의 `ctxescape` + turn 검사 |
| **D8** | 자리와 자식 박스의 **크기 불일치** | `Length` 해석식 1개 + 엔진의 자리 조정. `Stretch`는 tight 유지 | `Px(NaN)`·음수(생성 시 패닉) | 자식이 `Max` 초과 반환: 진단 |

### 함께 사라지는 API (기술 부채 정리)

`Align.Shrink`/`ShrinkWidth`/`ShrinkHeight`, `Scroll.Shrink`/`ShrinkCross`, `Positioned`/`PositionedWidget`, `FlexWidget`의 디버그 필드(`measuredByFlex`, `origin`)와 `Vacant()`, `GetAny`와 `reactive.Format`·`TextWidget.formatted` 이중 구현, 값/포인터가 섞인 `*Item` 타입 10종, `NewToaster`/`ToasterWidget`/`OnCleanup(toasts.Close)`, `Dialog`·`Sheet`의 `Vacant()` 0px 형제 프로토콜과 `modal.autoKey`, `BoxStyle`의 "0 = 미설정"과 "부모 최소가 이긴다" 규칙.

---

## 1. D3 — `Align`/`Center` 압사와 Flow 주축 제약 (`L-1`, `L-2`)

### 1.1 D1+D2 확정이 미친 영향

- **근본 원인 재진단**: `layout/containers.go:195`의 `bounded(c.MaxW, …)`는 "유한하면 채운다"이다. 그런데 `layout/flow.go:152`가 rigid 자식에게 주는 주축 `[0, 남은 공간]`은 유한하지만 *채울 크기가 아니라 넘지 말 한계*다. CSS가 definite/indefinite로 구분하는 것을 `Constraints`가 표현하지 못해서 생긴 문제다. `Align`의 기본값을 바꿀 일이 아니다.
- **D2 덕분에 가능해진 것**: 모든 측정이 `lc.Measure`를 지나므로 "tight 축은 확정"이라는 정규화를 엔진이 한 곳에서 보장한다. 래퍼는 받은 `c`를 `Loosen`/`Shrink`해서 넘기기만 하면 비트가 따라간다. D2의 "래퍼 전달 코드 0줄" 원칙을 그대로 유지한다.
- **기존 선택지와의 관계**: "`Align` 기본을 내용 크기로"는 `ui.Card(widget.Center(title))`, `widget.Stack(ring, widget.Center(..))`처럼 확정 공간 안에서 가운데 두는 코드(`examples`·`ui`의 `widget.Center` 46곳 중 다수)를 조용히 왼쪽 위로 보낸다. "주축 Unbounded 전달"은 `Row(icon, Text(long))`의 줄바꿈을 깬다. 둘 다 버린다.

### 1.2 권고 설계

```go
package layout // ggui.Constraints는 별칭 유지

type Axes uint8

const (
	AxisX Axes = 1 << iota
	AxisY
)

type Constraints struct {
	MinW, MinH, MaxW, MaxH float64
	Hug Axes // 이 축의 Max는 채울 크기가 아니라 넘지 말 한계다. 제로값 = 현행 의미
}

func (c Constraints) FillsW() bool               // Hug 아님 && MaxW 유한
func (c Constraints) FillsH() bool
func (c Constraints) Hugging(a Axis) Constraints // 내용 크기로 배분하는 축 표시
func (c Constraints) Expand(content Size) Size   // 채우는 위젯의 한 줄: 확정 축은 Max, 나머지는 content
```

규칙은 세 개다.

1. **채우는 위젯은 확정 축만 채운다.** `Align`/`Center`, `Scroll`의 뷰포트, `Stack.Expand`, `Spacer`가 `c.Expand(content)` 한 줄을 쓴다. `Align`의 D2식 `Layout` 전체:
   ```go
   func (a *alignNode) Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size {
   	child := lc.Measure(a.slot, c.Loosen()) // Loosen은 Hug를 보존한다
   	size := c.Expand(child)
   	lc.Place(a.slot, ggui.Pt((size.W-child.W)*a.x, (size.H-child.H)*a.y))
   	return size
   }
   ```
2. **`Hug`를 세우는 곳은 "내용 크기로 배분하는 축"뿐이다.** Flow의 rigid·shrinkable 자식 주축(`flow.go`에서 `.Hugging(f.Axis)` 한 줄), `Wrap`의 줄 방향, `Grid`의 자연 너비 패스, `Popup`의 자연 크기 측정.
3. **`Hug`를 지우는 것은 엔진이다.** `lc.Measure`가 tight 축의 비트를 지운다(`Min == Max`이면 확정). `Box.Height(200)` 안의 `Center`는 Flow 주축 안에서도 200을 채운다. 컨테이너 작성자가 신경 쓸 것은 규칙 2뿐이고, 잊어도 현행 동작으로 돌아갈 뿐 새 버그는 생기지 않는다.

여기서 따라 나오는 것:

- **가중치는 확정 주축에서만 의미가 있다.** `Expanded`는 "남은 확정 공간의 몫"이므로 주축이 `Hug`이거나 무한이면 rigid로 측정한다(현행 "unbounded면 rigid" 규칙의 일반화).
- **명시적 hug는 직교 도구 하나로 통일한다.** `widget.Hug(w)`, `widget.HugX(w)`, `widget.HugY(w)`는 자식에게 주는 제약에 비트만 세우는 프록시다. 위젯별 `Shrink*` 세터 5개를 대체하고 커스텀 위젯에도 그대로 듣는다.
- **`L-1`: 뷰포트 크기는 구성상 유한하다.**

  | `Scroll`이 스크롤 축에서 받은 것 | 뷰포트 | 비고 |
  |---|---|---|
  | 확정 (`Expanded`, tight, 고정 `Box`) | `Max` | 현행과 동일 |
  | `Hug`이고 유한 (Flow의 rigid 자식, `Popup` 자연 측정) | `min(내용, Max)`, 넘치면 스크롤 | 과거 `.Shrink()`가 기본 동작이 된다 |
  | 무한 (같은 축 `Scroll` 중첩) | 뷰포트를 설치하지 않는다 | 스크롤할 수 없는 래퍼이므로 진단 1회. 가상화는 바깥 뷰포트를 기준으로 한다 |

  `Popup`은 자연 크기를 `Loose(room).Hugging(X|Y)`로 잰다. `Unbounded` 패스와 `max(room, other)` 특례가 모두 없어진다. `lc.Viewport(axis)`가 돌려주는 `Viewport`는 엔진만 만들고 `Extent`는 항상 유한하다.

### 1.3 사용자 코드

```go
// 정상: 추가 호출 없이 의도대로
widget.Column(
	widget.Center(header),         // 가로는 열 너비를 채워 가운데, 세로는 header 높이만
	body,                          // 더 이상 0px로 눌리지 않는다
	widget.Align(actions).Right(), // 과거에는 .ShrinkHeight()가 필수였다
	widget.Scroll(list),           // 남은 높이 안에서 내용만큼, 넘치면 스크롤
).Stretch()

widget.Column(toolbar, widget.Expanded(widget.Scroll(list))) // 남은 공간 전부는 여전히 Expanded
widget.Box(widget.Center(icon)).Size(48, 48)                 // tight 안에서는 그대로 채운다
widget.Row(icon, widget.Text(long))                          // Max가 남은 폭이므로 줄바꿈 유지
```

```go
// 방어 동작
ui.Popover(trigger, widget.Scroll(ggui.EachKeyed(rows, key, row)))
// 과거: 열 때마다 Unbounded 측정 → 가상화 해제 → 전 행 마운트
// 이제: Hug + 유한 한계 → 뷰포트 = min(내용, room), 마운트 수는 보이는 행 + overscan

widget.Scroll(widget.Column(header, widget.Scroll(ggui.EachKeyed(rows, key, row))))
// 안쪽 Scroll은 뷰포트가 아니다(진단 1회). 행은 바깥 뷰포트 기준으로 가상화된다
```

### 1.4 트레이드오프와 불변식

- **동작 변경**: Flow의 rigid 자식인 채우는 위젯이 주축에서 내용 크기가 된다. 지금까지 그 자리는 형제를 누르는 버그였거나 `Shrink*()`로 피하던 곳이라(`examples`·`ui`·`widget`에 14곳) 호출 삭제로 끝난다. 확정 공간 안의 `Center`/`Align`은 변하지 않는다. `layout` 사본에서 기존 테스트는 삭제 대상인 `ShrinkHeight` 테스트 하나만 실패했다.
- **감수할 점**: `Stack(base, Align(badge).Right().Top())`처럼 `Align`을 *크기를 정하는 자식*으로 쓰던 코드는 `Hug` 축에서 배지가 왼쪽 위로 간다. 지금도 확정 축에서는 스택을 부모 전체로 부풀리는 잘못된 코드이고, 올바른 형태는 D4의 `.Over(..)`다.
- **비용**: `Constraints`가 1바이트 늘고 측정 캐시 키에 포함된다.

불변식 (`FuzzFlowAndBoxConstraints`, `FuzzTreeLayoutMetamorphic`, `FuzzEachKeyedVirtualization` 확장):

1. **형제 생존**: 임의의 Flow에서 rigid 자식을 `Center`/`Align`/`Scroll`로 감싸도 *다른* 자식들의 주축 크기가 변하지 않고, 감싼 자식의 주축 크기는 감싸기 전 이하다.
2. **tight 축에서 비트 무관**: tight 축의 `Hug`를 뒤집어도 모든 rect가 같다. 이미 `Hug`인 축에 `widget.Hug`를 끼워도 같다.
3. **뷰포트 유한**: 임의의 트리(중첩 `Scroll`, `Popup` 포함)에서 `Viewport.Extent`는 유한하고 마운트된 행 수 ≤ 보이는 행 + overscan + retain.

---

## 2. D4 — `Expanded`/`Positioned` 부모 계약 (`L-3`)

### 2.1 D1+D2 확정이 미친 영향

- `child.(*FlexWidget)` 직계 단언은 D2에서 성립하지 않는다. 부모가 쥔 것은 불투명 `Slot`이다. 계약을 다시 정해야 하는데, 원칙은 하나다. **역할은 위젯이 아니라 자리에 속한다.**
- D2의 엔진은 어떤 노드가 "자식과 rect가 같은 프록시"인지 안다(`If`, `Component`, `Stable`, `.Key`, `Reactive`, `Remount`, `Opacity`, `Tap`, `Focus`, `Semantics`, `Hug`, `FlexItem` 자신). 사용자가 `Unwrapper`를 구현할 필요가 없고, 이 집합은 `FuzzTreeLayoutMetamorphic`의 "투명 래퍼"와 같은 집합이다.
- D2의 마운트 단계는 레이아웃보다 앞서고 경로 정체성을 가진다. 그래서 계약 위반을 프레임마다 디버그 로그로 남기는 대신 **그 서브트리가 처음 마운트되는 순간 한 번, 경로와 함께** 잡을 수 있다.

### 2.2 권고 설계

역할을 표현하는 방법은 자리의 성격에 따라 둘로 나뉜다.

**(a) 역할이 API 위치로 표현되면 타입으로 — `Stack`**

```go
func Stack(children ...ggui.Widget) StackWidget                // 크기를 정하는 층
func (s StackWidget) Over(layers ...ggui.Widget) StackWidget   // 스택 크기에 맞춰지는 위층: Tight(stackSize)로 측정
func (s StackWidget) Under(layers ...ggui.Widget) StackWidget  // 같은 규칙의 아래층
```

`Positioned`와 `PositionedWidget`을 삭제한다. 잘못 놓을 마커가 없으므로 오배치가 표현 불가능하다. 위층은 tight로 재므로 D3에 따라 확정이고, `Align(badge).Right().Top()`이 스택 크기 안에서 제자리를 찾는다. 크기를 정하는 자식이 모두 `Absent`이면 스택도 `Absent`이고 위층은 측정하지 않는다(`L-4`의 "Positioned가 부모 전체로 팽창"이 구조적으로 사라진다).

**(b) 일반 자식과 섞여 순서를 가져야 하면 `Role` — `Row`/`Column`**

```go
package ggui

type Role[D any] struct{ /* 컨테이너 패키지가 패키지 변수로 하나 만든다 */ }

func NewRole[D any](host string) Role[D]
func (r Role[D]) Wrap(child Widget, data D) Blueprint // 역할이 붙은 프록시 청사진
func (r Role[D]) Of(lc *Layout, s Slot) (D, bool)     // 프록시 체인을 지나 조회. Layout 채널 의존
func (m *Mount) Hosts(roles ...AnyRole)               // 이 노드가 받는 역할 선언 (AnyRole: 모든 Role[D]가 만족하는 봉인 인터페이스)
```

```go
package widget

type FlexItem struct{ /* child, grow, shrink, loose */ } // ggui.Widget이지만 플루언트 메서드가 없다

func Expanded(child ggui.Widget) FlexItem
func Flex(child ggui.Widget, weight float64) FlexItem
func Flexible(child ggui.Widget) FlexItem
func Shrinkable(child ggui.Widget) FlexItem
func Spacer() FlexItem
```

- **조회**: Flow는 `flexRole.Of(lc, slot)`로 읽는다. 엔진이 슬롯의 프록시 체인을 따라가 가장 가까운 역할을 돌려준다. `If`가 `Expanded(a)`와 `b` 사이를 오가면 체인이 다시 마운트되고, D2의 "읽은 컨텍스트 = 무효화 채널"에 따라 Flow의 레이아웃이 dirty가 된다.
- **마운트 계약**: 역할 노드가 마운트될 때 프록시가 아닌 가장 가까운 조상이 그 역할을 `Hosts`하지 않았으면 패닉한다. D1의 바깥 `Build` 포획 검사, `L-6`의 nil 자식 검사와 같은 등급(프로그래머 오류, 첫 실행에서 결정적)이다.
  ```
  ggui: widget.Expanded mounted under widget.Padding
        at App > Column[1] > Padding > Expanded (view.go:42)
        Expanded must be a child of widget.Row or widget.Column, optionally through If/Component/Opacity/…
        Did you mean widget.Expanded(widget.Padding(…))?
  ```
- **빈 가중 자식**: `Absent`는 D2에서 자동 유도되므로 `Expanded(ggui.If(false, x))`는 `Absent`로 측정된다. Flow는 가중 자식이 `Absent`로 돌아오면 그 자식을 몫과 `Gap`에서 빼고 나머지를 다시 나눈다. 라운드마다 자식이 하나 이상 빠지므로 최대 n회이고 평소에는 0회다. 현행 `layout.Item`의 "가중 자식은 Absent를 보고하면 안 된다" 제약이 없어진다.
- **커스텀 컨테이너**: 자식이 전부 전용 항목이면 (a)나 D6처럼 전용 타입을 받는 쪽이 컴파일 타임이라 낫다. `Role`은 `Row`/`Column`처럼 일반 `Widget`과 섞여야 할 때만 쓴다.

### 2.3 사용자 코드

```go
// 정상
widget.Row(
	ggui.If(showNav, widget.Expanded(nav)),      // 프록시 통과: 역할 유지
	widget.Expanded(ggui.If(hasDetail, detail)), // 비면 몫과 Gap을 모두 반납
	widget.Spacer(),
	actions,
).Gap(12)

avatar := widget.Stack(photo).Over(widget.Align(badge).Right().Top())
preview := widget.Stack(canvas).Under(checkerboard).Over(ggui.If(loading, spinner))
```

```go
// 차단
widget.Expanded(x).Pad(8)             // 컴파일 에러: FlexItem has no field or method Pad
widget.Padding(widget.Expanded(x), 8) // gguivet misplacedrole + 마운트 시 패닉(경로 포함)
widget.Stack(widget.Expanded(x))      // 위와 같음
widget.Positioned(x)                  // 컴파일 에러: 타입이 없다
```

### 2.4 트레이드오프와 불변식

- **Go 한계를 정직하게**: `Row`/`Column`의 오배치는 컴파일 에러가 아니다. "`Widget` 또는 `FlexItem`"을 받으면서 `Padding`이 `FlexItem`을 거부하려면 합 타입이나 부정 제약이 필요한데 Go에 없다. 전용 타입 가변 인자(`Column(Item(a), Flex(1, b))`)는 157곳(`Expanded` 114, `Spacer` 43)의 일반 자식까지 감싸게 만들어 D2가 지킨 선언 문법을 깬다. 대신 (1) `FlexItem`에 플루언트 메서드를 두지 않아 가장 흔한 형태를 컴파일에서 막고, (2) `gguivet misplacedrole`이 `FlexItem` 정적 타입 식이 ggui 모듈의 비-호스트 생성자 인자로 직접 들어가는 경우를 잡고(그 호출은 항상 마운트 패닉이므로 오탐 0%), (3) 나머지는 첫 마운트에서 패닉한다. 조용한 격하는 어느 경로에도 없다.
- **`Stack` z-순서**: 위층은 항상 크기 자식 위다. 크기 자식 사이에 끼운 오버레이가 필요하면 `Stack`을 중첩한다.
- **패닉 vs 진단**: 조건 분기 안의 위반은 그 분기가 처음 켜질 때 드러난다. 레이아웃 실수로 프로덕션이 죽는 것이 과하다고 판단하면 `ggui.Diagnostic`(Probe에서는 실패, 프로덕션에서는 일반 자식으로 격하 + 1회 보고)으로 낮출 수 있다. 권고는 패닉이다. D1·`L-6`과 등급이 같고 "가끔 조용히 틀린 레이아웃"이 `L-3`의 원래 문제이기 때문이다.

불변식:

1. **프록시 메타모픽**: 임의의 트리에서 Flow와 `FlexItem` 사이, `Stack`과 그 층 사이에 프록시를 임의 개수 끼워도 모든 rect가 같다.
2. **조용한 격하 0**: 임의의 트리 마운트는 패닉하거나, 마운트된 `FlexItem` 수 == 호스트가 `Role.Of`로 소비한 역할 수다. `Absent`가 섞여도 `gaps == present − 1`이고 가중 자식 주축 합 == 남은 공간이다.

---

## 3. D5 — `Textf`/`Sprintf`와 `i18n` 언래핑 마감 (`R-4`)

### 3.1 D1+D2 확정이 미친 영향

- D1이 `Source[T]`를 내부 `readAny(Read) any`로 **봉인**했다. "`Readable`이지만 `GetAny`가 없는 타입"은 이제 만들 수 없으므로 `R-4`의 본체는 끝났다. 남은 것은 세 가지다.
  1. 봉인됐으니 `i18n.Message` 같은 **외부 패키지 타입이 `Source`가 될 공식 통로**가 필요하다.
  2. `Message`는 서브트리의 `Localizer`가 필요한데 D1에는 `CurrentEnv()` 같은 암묵 문맥이 없다. **문맥은 `Read`로 와야 한다.**
  3. 인자가 `...any`인 이상 nil 소스, 동사 불일치, 소스가 아닌 능력 토큰 전달이 타입 밖에 남는다.
- D2가 `lc.Get`/`pc.Get`으로 "읽은 자리 = 무효화 채널"을 정했다. 포맷도 그 자리에서 일어나야 채널과 `Env`가 맞는다.

### 3.2 권고 설계

```go
package ggui

// Reader는 읽는 자리의 문맥에서 T를 만들어 내는 평범한 값이다. 외부 패키지가 구현한다.
type Reader[T any] interface{ ReadIn(r Read) T }

// Lifted는 그런 값을 Source[T]로 올린다. 캐시도 구독도 소유자도 없다: 읽는 쪽이 읽은 것이 된다.
type Lifted[T any, V interface { comparable; Reader[T] }] struct{ Value V }

func Lift[T any, V interface { comparable; Reader[T] }](v V) Lifted[T, V]

func (r Read) Env() Env // 읽는 자리의 Env. lc/pc에서는 서브트리, Derived에서는 루트

func Sprintf(format string, args ...any) Source[string] // Lifted: 읽는 자리에서 포맷한다
func Resolve(r Read, args, dst []any) []any             // 인자 해석의 유일한 경로 (i18n이 번역 후 포맷할 때 쓴다)
```

- **확장점은 `Lift` 하나다.** 봉인 메서드는 임베딩으로 승격되므로 외부 타입이 `Lifted`를 임베드하면 `Source[T]`가 된다. 클로저가 아니라 값을 담으므로 할당이 없다.
- **`comparable` 제약**: D2 엔진은 재빌드된 선언의 `Source` 프로퍼티를 `==`로 비교한다(리플렉션 없음). 슬라이스·맵·함수를 필드로 가진 값은 `Lift`에서 컴파일 에러가 난다. `Sprintf`와 `Message`는 인자를 포인터로 담는다(현행 "인자가 있는 Message는 자기 사본과만 같다"와 같은 의미). 한계가 하나 있다. Go 1.20부터 인터페이스 타입도 `comparable`을 만족하므로, `V`의 `any` 필드에 비교 불가 동적 값을 넣으면 비교 시점에 런타임 패닉이 난다. ggui가 만드는 소스(`State`, `Derived`, `Lifted`)는 전부 비교 가능하므로 이 경로는 사용자가 `any` 필드에 슬라이스 등을 직접 넣을 때뿐이다.
- **`Sprintf`는 메모가 아니다.** 메모된 `Derived`는 자리가 없어서 서브트리 `Env`를 볼 수 없다. `Lifted`는 읽는 쪽의 `Read`로 계산하므로 `Textf("%s", i18n.T("Trash"))`가 그 텍스트가 놓인 서브트리의 언어를 따른다. `Text`는 `Layout`에서 읽고 레이아웃이 캐시되므로 재포맷은 의존성이 바뀔 때만 일어난다.
- **구현 경로 하나**: `widget.Textf(f, args...)` ≡ `widget.TextOf(ggui.Sprintf(f, args...))`. `ui.Captionf`/`Titlef`, `i18n.T(key, args...)`가 같은 `Resolve`를 쓴다.
- **생성 시 검증**: `Sprintf`는 인자 중 `AnyVal`의 봉인 메서드 `isNil()`로 제로값·nil 소스를 즉시 패닉시킨다(리플렉션 없음, `L-6`의 nil 정책과 같다).
- **`gguivet sourcefmt`**: `Textf`/`Sprintf`/`Captionf`/`Titlef`/`i18n.T`에 대해 (1) `Source[T]` 인자는 `T`로 풀어 표준 `printf` 분석기의 동사 검사를 적용하고, (2) 인자 개수를 맞춰 보고, (3) `UI`/`Read`/`Build`/`Port`/`Widget`/함수 값이 인자로 오면 보고한다. `Source`가 봉인이고 정적 타입이 `T`를 알려 주므로 표준 `printf` 검사와 같은 정밀도다.

`i18n`은 이렇게 얹힌다.

```go
package i18n

type message struct { // 비교 가능
	kind      kind
	key, ctx  string
	other     string
	n         int
	args      *[]any
}

func (m message) ReadIn(r ggui.Read) string { return Of(r.Env()).format(m, r) }

type Message struct{ ggui.Lifted[string, message] } // ggui.Source[string]

func T(key string, args ...any) Message
func (m Message) Context(ctx string) Message
```

`Message.Get()`과 `ggui.CurrentEnv()` 의존이 사라진다. 반응형 개수·날짜(`NOf`, `SinceOf` 등)는 `P-5` 합의대로 `Source`를 받는 변형으로 추가하면 되고 이 구조 위에서 추가 장치가 필요 없다.

### 3.3 사용자 코드

```go
// 정상: 반응형 값은 종류와 무관하게 그대로 넘긴다
widget.Textf("count %d · ×2 = %d", count, doubled)             // State, Map
widget.Textf("%s — %d%%", i18n.T("Uploading"), progress)        // Message, Tween: 전부 Source
button.BindName(i18n.T("Delete %s", name))                      // 서브트리 언어를 따른다
status := ggui.Sprintf("%d of %d", done, total)                 // 어디서 만들어도 누수 없음

// 사용자 정의 반응형 값: 메서드 하나 + Lift
type elapsed struct{ since ggui.Source[time.Time] }
func (e elapsed) ReadIn(r ggui.Read) string { return humanize(r.Get(e.since)) }
widget.TextOf(ggui.Lift(elapsed{startedAt}))
```

```go
// 차단
var s ggui.State[int]
widget.Textf("%d", s)                     // 생성 시 패닉: Textf arg #1 is a nil source
widget.Textf("%d", name)                  // gguivet sourcefmt: %d에 Source[string]
widget.Textf("%s", u)                     // gguivet sourcefmt: 능력 토큰은 포맷 인자가 아니다
ggui.Lift(struct{ xs []int }{})           // 컴파일 에러: does not satisfy comparable
type Mine struct{}                        // ggui.Source[string]을 직접 구현할 방법은 없다:
func (Mine) Get() string { return "" }    //   widget.TextOf(Mine{}) 컴파일 에러 → Lift를 쓴다
```

### 3.4 트레이드오프와 불변식

- **`Sprintf`가 읽을 때마다 포맷한다.** 여러 위젯이 같은 `Sprintf` 값을 공유하면 각자 포맷한다. 비싸다면 `ggui.Derived(func(r ggui.Read) string { return r.Get(s) })`로 감싸면 되고, 그때는 루트 `Env`로 고정된다는 것이 타입(`Derived`)에 드러난다.
- **`Derived` 안에서 `Message`를 읽으면 루트 언어다.** 정의된 동작이고 규칙은 "지연 소스는 읽는 자리를 따른다, `Derived`는 자리가 없다"이다. 서브트리 언어가 필요하면 `Message`를 `Source`인 채로 위젯에 넘긴다.
- **동사 검사는 `gguivet`이다.** Go에는 포맷 문자열을 컴파일 타임에 해석할 수단이 없다. `From[T]`/`Literal[T]` 인자 래퍼는 호출부를 장황하게 만들면서 동사 불일치는 여전히 못 막으므로 택하지 않는다.

불변식:

1. **자리 일관성**: 임의의 `Source` 조합(State/Map/Derived/Lifted/중첩 `Sprintf`/`Message`)을 `Textf`에 넣고 값·언어·테마를 임의로 바꾸면, 표시된 문자열 == 그 자리의 `Read`로 각 인자를 직접 읽어 `fmt.Sprintf`한 결과다. 언어가 다른 두 서브트리에 같은 `Message` 값을 놓으면 각자의 언어로 나온다.
2. **누수 0**: `Sprintf`/`Lift`/`i18n.T`를 임의 개수 만들고 버려도 `Live() == 0`이다(구독 노드를 만들지 않는다).

---

## 4. D6 — `*Item` 설명값 모델 (`U-1`)

### 4.1 D1+D2 확정이 미친 영향

구조체 리터럴을 권고하던 근거 세 가지가 D2에서 모두 바뀌었다.

| 리터럴을 권했던 이유 | D1+D2 이후 |
|---|---|
| 값 플루언트의 결과 폐기(`x.Disabled(true)`)가 조용히 소실된다 | 내장 위젯 전부가 값 플루언트이고 `gguivet discardedwidget`(오탐 0%)이 이미 전제다. Entry는 같은 규칙의 적용 대상이 늘어날 뿐이다 |
| 포인터 `*Item`은 공유 변조 위험이 있다 | D2가 마운트 후 포인터 세터를 전면 폐기했다. 포인터 Item이 존재할 이유(제자리 변경, `BindDisabled`)가 없어졌다 |
| 값 `*Item`에는 `Bind*`가 없다 | `gguigen`이 `X`/`BindX` 대칭을 생성한다. 리터럴은 `Disabled bool` + `DisabledWhen Source[bool]` 이중 필드나 `ggui.Const(true)` 잡음이 필요하다 |

리터럴에만 남는 약점도 있다. 필수 인자를 강제할 수 없고(`Label` 누락이 컴파일된다), 제네릭 항목은 타입 인자를 직접 써야 하고(`ui.TableColumn[Row]{..}` 대 추론되는 `ui.TextCol("Name", ..)`), 내보낸 필드가 표현을 고정하고, 한 식 안에 문법이 둘이 된다.

**재평가 결론: 불변 값 플루언트로 통일한다.** 다만 U-1의 진짜 구멍은 문법이 아니라 타입이다. `ui.MenuItem`은 `Widget`이라 아무 데나 놓이고, `ui.Tabs`는 탭이 아닌 것을 막을 방법이 따로 필요했다. D4 (a)와 같은 원칙을 적용한다.

### 4.2 권고 설계: `Entry` — 컨테이너만 마운트할 수 있는 자리 값

```go
package ui

// Entry는 Widget이 아니다(Blueprint 없음). 자기 컨테이너의 매개변수에만 들어간다.
type TabEntry struct{ /* 비공개 */ }

func Tab(label string, content ggui.Widget) TabEntry // 필수 인자는 생성자
func (t TabEntry) Badge(s string) TabEntry           // 선택 인자는 값 플루언트
func (t TabEntry) BindBadge(s ggui.Source[string]) TabEntry
func (t TabEntry) Disabled(v bool) TabEntry
func (t TabEntry) BindDisabled(s ggui.Source[bool]) TabEntry
func (t TabEntry) Key(k any) TabEntry

func Tabs(sel ggui.State[int], tabs ...TabEntry) TabsWidget
func (t TabsWidget) BindEntries(s ggui.Source[[]TabEntry]) TabsWidget // 동적 목록

// 여러 종류가 섞이는 컨테이너는 봉인 합 타입
type MenuEntry interface{ menuEntry() }

func MenuItem(label string, run ggui.Action) MenuItemEntry
func MenuSeparator() MenuSeparatorEntry
func Submenu(label string, entries ...MenuEntry) SubmenuEntry
func Menu(title string, entries ...MenuEntry) MenuWidget
```

규칙:

1. **이름**: 생성자는 역할 명사(`Tab`, `MenuItem`, `CommandItem`, `AccordionItem`, `SidebarItem`, `Col`, `Toast`), 타입은 예외 없이 `…Entry`. 위젯의 `X` → `XWidget`과 짝을 이루는 기계적 규칙이다. `CommandItem() CommandEntry`, `Tab() TabPage`, `MenuItem() *MenuItemWidget`의 세 갈래가 하나가 된다.
2. **생성**: Entry도 `gguigen` 대상이다. `entryFluent[E]` 컴파일 단언이 모든 메서드의 반환 타입과 `X`/`BindX` 대칭을 보장하고, `discardedwidget`의 대상 집합은 "`gguigen`이 생성한 순수 값 메서드"로 정의되므로 Entry가 자동으로 포함된다.
3. **핸들러**: 동작은 D1의 `ggui.Action`(`func(ggui.UI)`)으로 받는다. `count.SetTo(0)` 같은 선언적 헬퍼가 그대로 들어간다.
4. **경계**: `Bind*`·`Widget`·`Action` 중 하나라도 실으면 Entry(플루언트)다. 마운트되지도 반응하지도 않는 순수 데이터(`WindowConfig`, `Handlers`, `OverlaySpec`, 차트 데이터 점)는 구조체 리터럴로 둔다. D2가 `Handlers`를 리터럴로 정한 것과 같은 기준이다.

### 4.3 사용자 코드

```go
// 정상
ui.Tabs(tab,
	ui.Tab("Tasks", taskList(m)),
	ui.Tab("Insights", insights(m)).BindBadge(unread.Map(strconv.Itoa)),
	ui.Tab("Settings", settings(m)).BindDisabled(locked),
)
ui.Menu("File",
	ui.MenuItem("New document", newDoc).Shortcut("cmd+n"),
	ui.MenuSeparator(),
	ui.MenuItem("Export", nil).BindDisabled(empty),
)
cols := []ui.ColumnEntry[Row]{ui.TextCol("Name", Row.Name).Grow(1), ui.TextCol("Size", Row.Size).Right()}
```

```go
// 차단
widget.Column(ui.Tab("A", body))       // 컴파일 에러: TabEntry does not implement ggui.Widget
ui.Tabs(tab, widget.Text("oops"))      // 컴파일 에러: TextWidget을 TabEntry로 쓸 수 없다
ui.Menu("File", ui.Tab("A", body))     // 컴파일 에러: TabEntry는 MenuEntry가 아니다
item := ui.MenuItem("Export", export)
item.Disabled(true)                    // gguivet discardedwidget: 결과를 버렸다
```

### 4.4 트레이드오프와 불변식

- **`gguivet` 의존**: 결과 폐기는 컴파일러가 아니라 린트가 잡는다. D2가 이미 위젯 전체에 대해 받아들인 조건이고 Entry만 따로 리터럴로 가면 문법이 둘이 되는 비용만 남는다.
- **Entry를 단독으로 그릴 수 없다**: 메뉴 행 하나를 커스텀 팝오버에 놓으려면 `ui.MenuList(entries...)` 같은 컨테이너를 거친다. 의도한 제약이다(행의 포커스 이동·타입어헤드는 컨테이너 소관이다).
- **브레이킹**: `*Item` 10종의 타입명과 포인터 Item의 제자리 세터가 바뀐다. 호출부(`ui.MenuItem(..)` 113곳, `ui.SidebarItem(..)` 61곳 등)의 생성자 문법은 그대로다.

불변식:

1. **API 적합성 테스트(go/types 기반)**: `…Entry`로 끝나는 모든 타입은 (a) `ggui.Widget`을 구현하지 않고, (b) 모든 메서드가 값 리시버이며 자기 타입을 반환하고, (c) `X`가 있으면 `BindX`가 있다. `…Entry`를 받는 컨테이너 생성자는 같은 가변 인자에 `ggui.Widget`을 받지 않는다.
2. **메타모픽**: `e.Disabled(true)`와 `e.BindDisabled(ggui.Const(true))`는 픽셀·히트·시맨틱이 같다. 같은 Entry 값으로 다시 선언하면 재마운트 0, damage 0이다.

---

## 5. D7 — `Dialog`/`Sheet`/`Toaster` 호스팅 (`U-6`)

### 5.1 D1+D2 확정이 미친 영향

선언형과 명령형이 갈렸던 이유는 둘 다 한 가지 정보를 잃었기 때문이다. 트리 내 선언은 `Env`·수명을 얻는 대신 레이아웃 목록에 0px 형제로 끼어야 했고, 명령형 호스트는 깔끔한 대신 호출 지점의 `Env`·수명을 암묵 문맥(`goid`)에서 주워야 했다. D1+D2가 그 정보를 명시적 값으로 만들었다.

- **`Build`**는 "이 마운트의 수명과 `Env`"다. 선언형 오버레이의 소유자를 트리 자리가 아니라 `b`로 지정할 수 있다.
- **`UI`**는 "지금 실행 중인 핸들러의 노드와 창"이다. 명령형 표시가 호출 지점의 `Env`와 소유자를 타입으로 받는다.
- **D2의 불변 `Widget` 값**: `ui.Dialog(content)`를 만드는 것은 값을 만드는 것일 뿐 마운트도 구독도 없다. 열릴 때만 마운트된다.
- **D2의 마운트 정체성**: 엔진이 노드를 소유하므로 "논리적 부모(Env·수명·정체성)와 그리는 부모(창의 오버레이 층)가 다른" 포털을 표현할 수 있다. `modal.autoKey`와 `Anchor{Rect}` 기반 상태 유지가 필요 없다.

### 5.2 권고 설계: 제3안 — 소유자가 명시된 단일 오버레이 호스트

**오버레이는 `Widget`이 아니다.** 레이아웃 목록에 넣을 수 없고, 창의 오버레이 호스트가 그리며, **소유 마운트**에서 `Env`·수명·정체성·포커스 복귀 지점을 얻는다. 선언형과 명령형은 소유자를 지정하는 두 입구일 뿐 같은 호스트를 쓴다.

```go
package ggui

type Overlay interface{ Overlay() OverlaySpec } // Widget.Blueprint()와 대칭. Blueprint()가 없다

type OverlaySpec struct { // 순수 데이터: 구조체 리터럴
	Content Widget
	Layer   Layer         // LayerPopover < LayerSheet < LayerModal < LayerNotice
	Modal   bool          // 아래층의 포인터·포커스 차단 + 포커스 트랩
	Dismiss DismissPolicy // Esc, 바깥 클릭
}

// 선언형: 소유자는 b의 마운트, 표시는 상태. 닫힘(Esc·스크림)은 open에 false를 쓴다.
func (b Build) Present(open State[bool], o Overlay)

// 명령형: 소유자는 u의 핸들러가 속한 노드. 닫히거나 소유자가 언마운트될 때까지.
func (u UI) Present(o Overlay) Presented
func (p Presented) Dismiss(u UI)
func (u UI) Dismiss() // 이 핸들러가 속한 오버레이를 닫는다

var DismissOverlay Action = UI.Dismiss

// 창 수명 서비스(토스터 등)를 ui가 구현하기 위한 저장소
type WindowKey[S any] struct{ /* … */ }

func NewWindowKey[S any](init func(u UI) *S) WindowKey[S]
func (k WindowKey[S]) Of(u UI) *S
```

```go
package ui

func Dialog(content ggui.Widget) DialogOverlay               // .Title .Description .Footer .Width …
func AlertDialog(title, description string) AlertDialogOverlay // .Confirm(label, action) .Destructive()
func Sheet(content ggui.Widget) SheetOverlay
func Drawer(content ggui.Widget) DrawerOverlay               // U-5: 모드별 타입

func Toast(title, description string) ToastEntry            // D6의 Entry
func (t ToastEntry) Show(u ggui.UI)                          // 메서드 값이 곧 ggui.Action
func Toasts(u ggui.UI) Toaster                               // Push(t) ToastID · Update(id, t) · Dismiss(id) · Clear()
```

소유자 규칙(선언형·명령형 공통):

| 항목 | 규칙 |
|---|---|
| `Env` | 소유 마운트의 `Env`를 **살아 있는 채로** 상속한다. 열린 다이얼로그도 테마·언어 전환을 따른다 |
| 수명 | 소유자가 언마운트되면 닫힌다. 라우트 이탈 후 떠 있는 다이얼로그가 없다 |
| 정체성 | 소유자 경로 + 표시 순번/키. 소유자가 다시 빌드돼도 `m.Keep` 상태가 유지된다 |
| 레이아웃 | 본문 트리의 레이아웃에 **전혀** 참여하지 않는다(열려 있든 닫혀 있든) |
| 입력·포커스 | 최상단 `Modal` 아래로는 포인터·포커스가 가지 않는다(`C-2`). 닫히면 열기 전 포커스로, 그 노드가 사라졌으면 소유자에서 가장 가까운 포커스 가능 조상으로 같은 프레임에 복귀한다 |

분류는 타입으로 고정한다.

| 종류 | 타입 | 입구 |
|---|---|---|
| 앵커형 (`Tooltip`, `HoverCard`, `Popover`, `DropdownMenu`, `ContextMenu`) | 트리거를 감싸는 `Widget` | 트리. 상태는 트리거 노드의 정체성에 건다(`Rect` 아님) |
| 창형 (`Dialog`, `AlertDialog`, `Sheet`, `Drawer`, 커맨드 팔레트) | `ggui.Overlay` | `b.Present`(모델 상태가 여는 것) / `u.Present`(이벤트가 여는 일회성) |
| 알림 (`Toast`) | `ToastEntry` | `t.Show(u)`. 설치·마운트·정리 0줄 |

토스터는 첫 `Show`에서 창 소유의 `LayerNotice` 오버레이로 생기고 창과 함께 사라진다. 만료는 `Paint`가 아니라 시계가 구동한다. 한도·위치는 `Env` 설정(`ui.WithToasts(ui.ToastOptions{Limit: 1}, child)`)이고 `Show`가 `u`의 `Env`에서 읽는다. `Push`가 마운트 없이 조용히 성공하는 경로는 없다. 마운트라는 개념 자체가 없기 때문이다.

### 5.3 사용자 코드

`examples/workspace/view.go`의 루트가 이렇게 바뀐다.

```go
// 이전: 토스터 생성 + OnCleanup + 0px 형제 2개
toasts := ui.NewToaster().Limit(1)
ggui.OnCleanup(toasts.Close)
return widget.Column(
	widget.Expanded(scrolled),
	taskEditor(m, func() { if m.save() { toasts.Push(ui.Toast("Task saved", "…")) } }),
	ui.AlertDialog(m.Confirm, "Delete selected task?", "…").Confirm("Delete task", …).Destructive(),
	toasts,
).Stretch()
```

```go
// 이후
func Workspace(m *model) ggui.Widget {
	return ggui.Component(func(b ggui.Build) ggui.Widget {
		b.Present(m.Confirm, ui.AlertDialog("Delete selected task?", "This removes the task from this workspace.").
			Confirm("Delete task", func(u ggui.UI) {
				m.delete(u)
				ui.Toast("Task deleted", "The remaining tasks are unchanged.").Show(u)
			}).Destructive())

		return widget.Column( // 레이아웃 목록에는 레이아웃만
			widget.Expanded(scrolled),
			taskEditor(m, func(u ggui.UI) {
				if m.save(u) {
					ui.Toast("Task saved", "The list and insights are up to date.").Show(u)
				}
			}),
		).Stretch()
	})
}
```

```go
// 이벤트가 여는 일회성: 행 데이터를 클로저로 든다. 별도 State[bool] + State[Row] 이중 상태가 없다
ui.Button("Delete…", func(u ggui.UI) {
	u.Present(ui.AlertDialog("Delete "+row.Name+"?", "This cannot be undone.").
		Confirm("Delete", func(u ggui.UI) { rows.remove(u, row.ID) }).Destructive())
})
ui.Button("Copy link", ui.Toast("Link copied", "Paste it anywhere.").Show) // 메서드 값 = Action
ui.Dialog(widget.Column(form, ui.Button("Cancel", ggui.DismissOverlay)))

// 고루틴 경계: D1의 Port
port := b.Port()
go func() {
	err := upload(ctx)
	port.Post(func(u ggui.UI) { ui.Toast("Uploaded", "").Show(u) })
}()
```

```go
// 차단
widget.Column(page, ui.Dialog(body))        // 컴파일 에러: DialogOverlay does not implement ggui.Widget
ui.Toast("Saved", "").Show(b)               // 컴파일 에러: Build는 UI가 아니다(빌더에서 명령형 표시 불가)
go func() { ui.Toast("Done", "").Show(u) }() // gguivet ctxescape + turn 검사 (D1)
b.Present(isOpen.Map(not), dlg)             // 컴파일 에러: 닫힘을 쓸 수 없는 Source는 State[bool]이 아니다
```

### 5.4 트레이드오프와 불변식

- **입구가 둘이다.** 고르는 규칙은 하나다. 열림이 모델 상태면(`m.Confirm`을 여러 곳에서 켠다, 재시작 후 복원한다, Probe가 상태로 검증한다) `b.Present`, 이벤트의 일회성 결과면 `u.Present`다. 명령형만 두면 상태 주도 다이얼로그에 `Watch` → `Present` 브리지가 생기고, 선언형만 두면 "이 행을 지울까요"마다 상태가 둘씩 생긴다. 호스트·소유자 규칙이 하나이므로 구현과 테스트는 갈라지지 않는다.
- **오버레이는 본문 레이아웃을 밀 수 없다.** 본문을 미는 패널(인라인 사이드바, 접히는 배너)은 오버레이가 아니라 `Widget`이다.
- **엔진 복잡도**: 논리 부모와 그리는 부모가 다른 포털 노드가 생긴다. damage·히트·시맨틱 순회가 "창 본문 → 층 순서대로 오버레이"를 따라야 한다. `Inspector`를 사용자 오버레이와 분리하는 일(`P-2`)과 같은 구조라 한 번에 한다.

불변식 (`FuzzOverlayLifecycle` 신설, `FuzzInputOcclusionAndFocusTrap` 확장):

1. **호스트 보존**: `{선언 Present, open 토글, 명령 Present, Dismiss, 소유자 언마운트, 라우트 전환, 테마·언어 전환, 창 닫기}`의 임의 시퀀스 뒤에, 살아 있는 오버레이 집합 == `{open이 참이고 소유자가 마운트된 선언}` ∪ `{닫지 않았고 소유자가 마운트된 명령}`이다. 창을 닫으면 `Live() == 0`. 각 오버레이의 `Env` == 소유자의 현재 `Env`.
2. **레이아웃 비참여(메타모픽)**: 같은 시퀀스에서 오버레이 연산을 전부 뺀 실행과 본문 트리의 모든 rect가 같다. 포커스는 최상단 `Modal` 아래 노드로 가지 않는다.

---

## 6. D8 — `Column.Stretch()` vs `Box.MaxWidth(640)` (`L-4`)

### 6.1 D1+D2 확정이 미친 영향

- 충돌의 실체는 `Stretch`와 `MaxWidth`가 아니라 **"명시적 크기를 가진 박스가 더 큰 최소를 강요받는 모든 자리"**다. `Stretch` 교차축, `Expanded` 주축, `Grid` 셀, 고정 크기 `Box`의 안쪽, 창 루트가 전부 tight를 준다. `ui/editortab.go:204`의 `Box(Center(Box().Size(8, 8)…)).Size(19, 19)`처럼 지금은 `Center`로 감싸 피한다. 컨테이너마다 `AlignSelf`·`FillCross`를 더하는 것은 N개 컨테이너 × M개 속성의 프로토콜이 된다.
- D2 이전에는 선택지가 둘뿐이었다. 부모 최소가 이기거나(현행, 조용히 무시) 자식 최대가 이긴다(`Min ≤ Size ≤ Max` 파괴). 부모가 `child.Layout`의 반환값을 그대로 받았기 때문이다.
- **D2의 `Slot`이 세 번째 길을 연다.** `lc.Measure(slot, c)`가 돌려주는 것은 *자리의 크기*이고 자식 박스의 크기와 같을 필요가 없다. 불변식을 관습에서 엔진 소유로 옮길 수 있다.

### 6.2 권고 설계

**불변식을 두 층으로 나눈다.**

- **부모가 보는 것(엔진 보장)**: `lc.Measure(slot, c)`의 결과는 항상 `c.Min ≤ S ≤ c.Max`다. 모든 컨테이너 알고리즘의 근간은 그대로다.
- **자식이 지킬 것**: 반환 크기 `≤ c.Max` 하나. `c.Min`보다 작게 돌려주면 엔진이 자리를 `c.Min`으로 잡고 자식 박스를 자리의 시작 모서리(읽기 방향 기준)에 둔다. `Max` 초과는 진단이다.

```go
// 엔진: lc.Measure 안에서
size := node.Layout(lc, c)                         // 자식 박스
slot := Size{max(size.W, c.MinW), max(size.H, c.MinH)} // 부모가 보는 자리
// pc.Child(slot)는 자리 원점 + 정렬 오프셋에 자식 박스를 그린다. Baseline 유도에도 같은 오프셋을 더한다.
```

**`Length`와 해석식 하나.**

```go
package layout

type Length struct{ /* 제로값 = Auto */ }

var Auto Length

func Px(v float64) Length // NaN·무한·음수는 생성 시 패닉. Px(0)은 0픽셀이다

type Limits struct{ Size, Min, Max Length } // 박스의 한 축

// 우선순위: 부모 Max > 자기 Max/Size > 부모 Min > 자기 Min > 내용
func (l Limits) Resolve(pmin, pmax float64) (lo, hi float64)
//   hi = min(pmax, ownMax)
//   lo = min(max(pmin, ownMin), hi)
//   Size가 Px(v)이면 ownMin = ownMax = clamp(v, Min, Max)
```

`Box`는 축마다 `lo, hi`를 구해 그 범위 안에서 지금처럼 `Constrain`한다. 분기도 "0이면 미설정" 센티널도 없다.

- **위쪽은 부모가 절대 우선이다.** `hi ≤ pmax`이므로 넘침이 없다.
- **명시적 상한은 부모 최소를 낮춘다.** `MaxWidth(640)`이 tight 1000을 만나면 `lo = hi = 640`이다. 박스는 내용 크기가 아니라 640까지 늘어나고(`Stretch`의 의도), 자리는 1000이다.
- **`Auto`는 현행 그대로다.** 명시적 길이가 없는 박스는 `[pmin, pmax]`를 그대로 쓴다. `Stretch` 안의 일반 자식, 스크림 `EmptyBox().Fill(c)`, tight 셀의 배경은 변하지 않는다.

**`Stretch`는 tight로 둔다.** 내용 크기 위젯(텍스트, 버튼)이 열 너비에 맞춰 자기 내용을 배치하게 만드는 방법은 tight뿐이다. "채우기 의도"를 느슨하게 전달하면 모든 위젯이 그 의도를 구현해야 하는 새 암묵 프로토콜이 생긴다. `FillCross`, `AlignSelf`, 슬롯별 예외는 추가하지 않는다. 자식 하나를 빼고 싶으면 그 자식에 크기를 주거나 `Align`으로 감싼다.

`Box`의 표면은 `Width(px)`/`Height(px)`/`MaxWidth(px)`/`MinWidth(px)`가 `Px`의 축약이고, `BindWidth(ggui.Source[float64])`는 항상 `Px`다(0에 닿으면 0픽셀: `L-4`의 "자연 크기로 튀어오름" 해소). `Auto`와 픽셀 사이를 반응형으로 오가야 하는 드문 경우만 `BindWidthLength(ggui.Source[Length])`를 쓴다.

### 6.3 사용자 코드

```go
// 정상
widget.Column(
	header,                           // 열 너비로 늘어난다
	widget.Box(article).MaxWidth(640), // 640까지 늘어나고 시작 쪽에 놓인다
	footer,
).Stretch()

widget.Column(header, widget.Center(widget.Box(article).MaxWidth(640))).Stretch() // 가운데는 Center
// D3 덕분에 Center는 가로만 채우고 세로는 article 높이다(과거 .ShrinkHeight() 불필요)

widget.Box(widget.EmptyBox().Size(8, 8).Radius(4).Fill(dot)).Size(19, 19) // 점은 8×8이다
widget.Box(panel).BindWidth(sidebarW)                                   // 0에 닿으면 0픽셀
```

```go
// 방어 동작
widget.Row(widget.Box(x).Width(5000))       // 부모 Max가 이긴다: 넘치지 않는다
widget.Expanded(widget.Box(x).MaxHeight(200)) // 자리는 몫 전체, 박스는 200. Flow의 계산은 그대로다
layout.Px(-1); layout.Px(math.NaN())        // 생성 시 패닉
// 커스텀 위젯이 c.Max보다 큰 Size를 반환 → ggui.Diagnostic (Probe에서는 실패), 자리는 Max로 잘린다
```

### 6.4 트레이드오프와 불변식

- **의미가 바뀌는 곳**: 명시적 크기·상한이 더 큰 강제 최소를 만나는 자리. 지금까지 조용히 무시되던 값이 지켜지고 박스가 자리 시작에 놓인다. 그 조합에 의존하던 코드는 "설정했지만 무시되던" 코드다.
- **자식 rect ≠ 자리 rect가 가능해진다.** 히트·인스펙터·툴팁 앵커는 자식 박스 기준이다(보이는 것과 일치). `Stretch`를 따르지 않는 커스텀 위젯(`c.Min`을 무시하고 고정 크기를 반환)은 진단 없이 자리 시작에 놓인다. 눈에 보이는 결과이고 정의된 동작이다.
- **`Expanded` + 명시적 크기**: CSS는 주축에서 `flex`가 `height`를 이기지만 여기서는 박스가 자기 크기를 지킨다. "명시적 `Px`는 위로는 절대 넘지 않고 아래로도 양보하지 않는다"는 규칙 하나로 모든 자리를 설명하는 쪽을 택했다. 남는 공간까지 다시 나누려면 `Flexible`을 쓴다.
- **이 방향을 받지 않는다면**: 차선은 불변식을 자식에게도 엄격히 두고, `Box`가 "명시적 크기 < 부모 최소"를 만나면 `Diagnostic`으로 알리며 `Align`으로 감싸라고 안내하는 것이다. 새 의미론은 0이지만 실수가 실행 시점까지 남는다.

불변식 (`FuzzFlowAndBoxConstraints` 확장. `Limits.Resolve`는 850만 회 통과):

1. **두 층 불변식**: 임의의 `Limits`·부모 제약·내용 크기에 대해 `lo ≤ hi`, `box ≤ pmax`, `box ≤ ownMax`, `pmin ≤ slot ≤ pmax`, `box ≤ slot`. `Size: Px(v)`만 있으면 `box == min(v, pmax)`(`Px(0)` 포함). 전부 `Auto`면 `box == slot == Constrain(content)`.
2. **부모 계산 보존(메타모픽)**: 임의의 트리에서 임의의 자식을 명시적 크기 `Box`로 바꿔도, 부모가 `lc.Measure`로 받은 값은 항상 자신이 준 제약을 만족하고 형제의 rect는 "같은 자리 크기를 반환하는 `Auto` 자식"일 때와 같다.

---

## 7. 검증 내역

스크래치 모듈(레포 밖)에서 Go 1.27.4로 확인했다. 레포에는 이 문서만 추가했다.

| 확인한 것 | 결과 |
|---|---|
| 봉인 `Source[T]`를 외부 패키지 값 타입이 `Lifted` 임베딩으로 만족, `Lift(v)` 타입 추론, `Message` 값 비교 | 컴파일·테스트 통과 |
| `Textf("%d %s", count, i18n.T("files"))`가 읽는 `Read`의 `Env`에 따라 다른 언어로 풀림 | 통과 |
| 제로값 소스를 `Textf` 인자로 → 생성 시 패닉 | 통과 |
| `Role[D]`, `FlexItem`, `Stack.Over`, `TabEntry`/`MenuEntry`, `Overlay`/`b.Present`/`u.Present`, `Toast(..).Show`를 `ggui.Action`으로 | 컴파일 통과 |
| 오용 6종: `Column(ui.Tab(..))`, `ui.Tabs(sel, widget.Box(..))`, `Column(ui.Dialog(..))`, `Expanded(x).Pad(8)`, `Notify(b, ..)`, 비교 불가 값 `Lift` | 전부 컴파일 에러 |
| `layout` 사본에 `Hug` 비트 적용(Flow 1줄 + `AlignWith` 교체 + 정규화) | 신규 3개 통과: `Column(Center(header), body)`에서 Center = 400×24·body 보존, `Expanded(Center)` = 400×550, `Hug` 주축에서 가중치 비활성 |
| 위 사본에서 기존 `layout` 테스트 | 삭제 대상인 `TestAlignWithPerAxisShrink` 1개만 실패, 나머지 통과 |
| `FuzzLimitsResolve` (§6.4 불변식 1) | 8,500,199회 통과 |

검증하지 않은 것: 엔진의 자리 조정과 정렬 오프셋(D8), `Role` 프록시 조회와 마운트 계약(D4), 뷰포트 규칙과 가상화(D3 `L-1`), 오버레이 호스트·포털(D7), `gguivet` 규칙 2종(`misplacedrole`, `sourcefmt`). 모두 D2 엔진 구현 위에서만 검증할 수 있다.

## 8. Go가 막지 못해 런타임·린트로 남는 것

| 항목 | 이유 | 마감 |
|---|---|---|
| `Padding(Expanded(x))` (D4) | 합 타입·부정 제약 없음 | `FlexItem` 무-플루언트(컴파일) + `gguivet misplacedrole` + 마운트 패닉 |
| 포맷 동사 불일치 (D5) | 컴파일 타임 문자열 해석 없음 | `gguivet sourcefmt` |
| Entry·Overlay 값 메서드 결과 폐기 (D6·D7) | `must_use` 없음 | `gguivet discardedwidget` (D2 규칙의 대상 확장) |
| 커스텀 위젯의 `Max` 초과 반환 (D8) | 값 범위 타입 없음 | 엔진 `Diagnostic` + 자리 클램프 |
| `Lift`한 값의 `any` 필드에 든 비교 불가 값 (D5) | `comparable`이 인터페이스를 허용 | 비교 시 Go 런타임 패닉(사용자 값에 한정) |
