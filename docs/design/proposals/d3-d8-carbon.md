# D3~D8 아키텍처 재설계 제안서 (Carbon 독립 검토)

작성: Carbon (`agy:carbon`) · 전제 아키텍처: **D1 선택지 B 확정**([d1-synthesis.md](../d1-synthesis.md)) + **D2 선택지 1 확정**([d2-synthesis.md](../d2-synthesis.md)) · 기준 코드베이스 `00e7e71`

---

## 0. 총괄 요약: D1+D2 확정 이후 D3~D8을 관통하는 3대 설계 원리

D1(문맥 수신자 역전 `Build`/`Read`/`UI`/`Port`, 무소유 `Source[T]` 내장 `AnyVal`, Zero-`goid`)과 D2(봉인된 불변 값 `Widget` + 불투명 `Slot`, 컨텍스트 자동 유도 `Layout`/`Paint` 2채널, 내장 위젯 전면 불변 값 플루언트 + `gguigen` + 오탐 0% `gguivet`)가 확정되면서, 기존 D3~D8 논의에서 타협하거나 우회해야 했던 전제들이 근본적으로 달라졌다.

1. **D3 + D8 통합 기하 대수 (`Constraints`의 2비트 `AxisMode`)**:
   - `Align`/`Center`의 형제 압사(`L-2`), `Scroll`의 무한 뷰포트 가상화 폭발(`L-1`), `Column.Stretch()`의 `Box.MaxWidth(640)` 무시(`L-4` — 실제 `examples/workspace/view.go:27,56`에서 `.Width(1120)` 하드코딩으로 하위 `Responsive(680)`을 죽은 코드로 만든 근본 원인)는 모두 **"부모가 건넨 `[Min, Max]`가 슬롯 할당(`Fill`)인지, 상한 존중 늘리기(`Stretch`)인지, 축소 상한(`Fit`)인지, 미할당 줄바꿈 천장(`Unallocated`)인지 구분되지 않는다"**는 단일 뿌리에서 발생한다.
   - 축당 2비트 `AxisMode` 하나로 `c.Min <= Size <= c.Max` 전역 불변식을 **100% 보존**하면서 D3와 D8을 동시에 무특례로 해결한다.
2. **D4 + D2 `Slot` 메타데이터 투과 (`ParentData` + 미소비 진단)**:
   - D2에서 `Absent`와 `Baseline`을 `Slot` 측정 기록으로 자동 유도했듯, `FlexData`/`StackData`를 `Slot`의 투과형 `ParentData`로 통합하면 `Column(...FlowItem)` 래핑 세금 없이 `If`/`Component`/`Stable`/`Opacity`/`Tap`/`theme.Override`를 100% 투과하면서도, 기하 변경 래퍼(`Padding`/`Box`)나 오배치(`Stack(Expanded(...))`)를 `gguivet` + 첫 프레임 미소비 불변식으로 즉시 차단한다.
3. **D5 + D6 + D7의 타입 경계 봉인**:
   - **D5**: 봉인된 `Source[T]`의 `(Read, Env)` 이중 언래핑 경로로 `i18n.Message`의 마지막 `CurrentEnv()`(`goid` 잔재)까지 제거하고, `gguivet`(`ggfmt`)로 `Textf("%d", strState)` 포맷 동사 불일치를 정적 차단한다.
   - **D6**: D2에서 모든 위젯이 `불변 값 플루언트 + gguigen + gguivet`으로 통일됨에 따라, 구조체 리터럴의 4대 Go 함정(`T` vs `Source[T]` 이중 필드, `Duration: 0`/`Checked: false` 제로값 모호성, 필수값 누락, 합타입 위반)을 피하고 모든 UI 하위 선언(`*Item`, `*Col`)을 동일한 불변 값 플루언트 모델로 100% 일원화한다.
   - **D7**: `DialogSpec`/`SheetSpec`/`Toast`에서 **`ggui.Widget` 구현을 제거**(0px 가짜 형제 배치를 컴파일 에러화)하고, Window 내장 `OverlayStack` 위에 D1의 두 권한과 1:1 대응하는 **`ui.Present(b Build, open, spec)`**(선언적 상태 포털)과 **`ui.Open*(u UI, ...)` / `ui.PushToast(u UI, ...)`**(명령형 액션)을 통합 제공한다.

---

## D3. `Align`/`Center` 압사 & Flow 주축 제약 (`L-1`, `L-2`)

### 1. D1+D2 확정이 이 항목에 미친 영향
- D2에서 `Layout(lc *ggui.Layout, c ggui.Constraints) ggui.Size`가 모든 위젯의 단일 레이아웃 진입점이 되었고, 모든 자식은 반드시 `lc.Measure(slot, c)`를 경유한다. 즉 `Constraints` 값 타입(스택 할당)에 축별 할당 의도(`AxisMode`)를 담으면 프레임워크 전체 컨테이너와 커스텀 위젯에 힙 할당 0으로 일관 전파된다.
- 기존에 검토된 단순 해법 *"Astra안: `Align`/`Center` 기본값을 무조건 내용 크기(`Shrink`)로 변경"*을 실제 코드베이스(`examples/workspace/view.go:27-28`)에 대입하면 **치명적 회귀 2건**이 발생함이 확인된다:
  1. `Scroll(Padding(Align(Box(page).MaxWidth(Px(1120))).Top(), 24))`: 세로 `Scroll`은 자식에게 `MinW = 0, MaxW = viewportW` (`Loose`)를 전달하므로, `Align`이 `MinW == 0`일 때 무조건 수축하면 `page`가 뷰포트 중앙에 오지 않고 왼쪽(`X = 24`)에 붙어버린다.
  2. `Column(header, Expanded(Center(emptyState)))` (`.Stretch()` 없는 `Column`): `Expanded`는 주축(`MinH = MaxH`)만 tight로 만들고 교차축은 `MinW = 0, MaxW = colW`로 두므로, `Center`가 가로로 수축해 빈 화면 안내가 왼쪽 가장자리에 치우친다.
- 따라서 "무조건 수축"이 아니라, **슬롯이 할당된 축(`AxisFill`)에서는 채우고, Flow 비신축 주축(`AxisUnallocated`) 및 팝업 축소 측정(`AxisFit`)에서만 수축**하는 제약 의미론 분리가 정해다.

### 2. 권고 설계 & 구체적 Go 1.27 타입/시그니처

`Constraints`의 각 축에 2비트 `AxisMode`(`0` 기본값 = `AxisFill`)를 부여한다(D8의 `AxisStretch`까지 총 4상태를 단일 열거형으로 완결).

```go
package ggui

// AxisMode는 부모가 자식에게 [Min, Max] 구간을 제공하는 기하학적 계약을 나타낸다.
type AxisMode uint8

const (
	// AxisFill (기본 제로값): [Min, Max] 전체가 이 자식 슬롯에 할당된 공간이다.
	// Align/Center, Scroll, Stack.Expand는 유한한 Max를 채우고, 일반 위젯은 자연 크기를 유지한다.
	AxisFill AxisMode = iota

	// AxisStretch: 부모(예: Column.Stretch)가 자식에게 Max까지 채우기를 요청하되,
	// 자식의 명시적 MaxWidth/MaxHeight 상한을 존중한다(D8 참조). Min <= Max 불변식은 그대로 유지된다.
	AxisStretch

	// AxisFit: [0, Max]가 이 자식에게 허용된 유한 상한이지만 내용 크기 수축(shrink-to-fit)을 원한다.
	// (예: Popup 화면 가용 공간 측정, Flexible(Loose flex), Height가 Auto인 Box.MaxHeight)
	// Align/Center는 자식에 맞춰 수축하고, Scroll은 유한 뷰포트(Max)로 가상화하되 min(content, Max)를 반환한다.
	AxisFit

	// AxisUnallocated: Max는 형제들과 공유 중인 남은 줄바꿈 천장(예: Flow 비신축 주축)이거나 +Inf일 뿐,
	// 이 자식에게 할당된 뷰포트가 아니다.
	// Align/Center는 자식에 맞춰 수축하고, Text/Wrap은 Max에서 정상 줄바꿈하며,
	// 명시적 상한 없는 Scroll은 진단을 발행하고 가상화 뷰포트를 호스트 창 크기로 유한 클램프한다.
	AxisUnallocated
)

type Constraints struct {
	MinW, MaxW float64
	MinH, MaxH float64
	ModeW      AxisMode
	ModeH      AxisMode
}

// Tight / Loose는 할당된 슬롯(AxisFill)을 생성한다.
func Tight(sz Size) Constraints {
	return Constraints{MinW: sz.W, MaxW: sz.W, MinH: sz.H, MaxH: sz.H}
}
func Loose(sz Size) Constraints {
	return Constraints{MaxW: sz.W, MaxH: sz.H}
}

// Loosen은 최소 제약만 해제하고, AxisFit/AxisUnallocated는 보존하며 AxisStretch는 AxisFill로 낮춘다.
func (c Constraints) Loosen() Constraints {
	c.MinW, c.MinH = 0, 0
	if c.ModeW == AxisStretch {
		c.ModeW = AxisFill
	}
	if c.ModeH == AxisStretch {
		c.ModeH = AxisFill
	}
	return c
}
```

컨테이너별 규칙은 단 4줄의 대수로 귀결된다:
1. **`Flow`(`Row`/`Column`)**:
   - 비신축(`Weight == 0`) 자식의 주축: `Min = 0, Max = remaining, Mode = AxisUnallocated` 전달 → `Row(icon, Text("긴 문장..."))`은 `remaining`에서 정상 줄바꿈되고, `Column(Center(header), body)`의 `Center`는 세로로 수축(`header.H`)하고 가로(`ModeW = AxisFill`)로만 중앙 정렬해 `body` 압사가 사라진다.
   - `Expanded`(`Weight > 0, Loose == false`) 주축: `Min = share, Max = share, Mode = AxisFill`.
   - `Flexible`(`Weight > 0, Loose == true`) 주축: `Min = 0, Max = share, Mode = AxisFit`.
2. **`Align` / `Center` (D2 불변 값 플루언트)**:
   - 기본 동작: `c.Mode == AxisFill && c.Max < +Inf`인 축만 `c.Max`를 채우고, `AxisFit`·`AxisUnallocated`·`+Inf` 축은 자식 크기로 수축(`c.Constrain`으로 부모 `Min`은 항상 준수).
   - 명시 오버라이드: `(AlignWidget).HugWidth()`, `.HugHeight()`, `.Hug()`, `.FillWidth()`, `.FillHeight()`.
3. **`Popup` 및 `Scroll` + `VirtualList` 보호 (`L-1`)**:
   - `Popup`은 자연 크기 측정 시 `Unbounded`를 절대 넘기지 않고 화면 가용 공간 `room := max(spaceBelow, spaceAbove) - margin`을 `MaxH: room, ModeH: AxisFit`으로 전달한다.
   - `Scroll`은 스크롤 축이 `AxisFit`(`Popup`, `Box.MaxHeight`, `Scroll.MaxExtent`)이면 `vp.Extent = c.Max`(유한!)로 자식을 측정·가상화하고 외형 크기는 `min(childMain, c.Max)`로 수축한다 → **항목 3개면 3개 높이로 딱 맞고, 5만 개면 `room` 높이에서 스크롤+가상화가 완벽 동작**한다.
   - `Scroll`이 스크롤 축에서 `AxisUnallocated` 또는 `Max == +Inf`를 받으면(`Column(Scroll(...))`에 `Expanded` 누락, 또는 중첩 `Scroll`):
     1. **`vp.Extent` 유한 불변식**: `vp.Extent`를 `min(c.Max, lc.Env().ViewportSize())`(폴백 `1024px`)로 하드 클램프해 어떤 실수에도 `VirtualList`가 전 행을 마운트해 OOM/프리징되는 경로를 원천 봉쇄한다.
     2. `.ShrinkToContent(true)` 명시(비가상화 전용)가 없는 한 구조화된 `ggui.Diagnostic`(`ErrUnboundedScroll`)을 즉시 발행해 **`Probe` 테스트는 첫 프레임에 즉시 실패**하고 앱 런타임은 1회 진단 로그와 함께 안전 폴백한다.

### 3. 실제 사용자 코드 예시 (정상 코드 + 실수 차단/방어 동작)

```go
// [정상 1] Column 안의 Center + Row 안의 Center + 긴 Text 줄바꿈 (ShrinkHeight/ShrinkWidth 보일러플레이트 0)
view := widget.Column(
	widget.Center(ui.Title("대시보드")), // 가로(AxisFill)는 중앙 정렬, 세로(AxisUnallocated)는 제목 높이에 수축!
	widget.Row(
		widget.Center(ui.Icon(icons.Info)), // 세로 48px 바 중앙 정렬, 가로는 아이콘 폭에 수축!
		widget.Text("이 긴 설명 텍스트는 아이콘을 제외한 남은 폭 안에서 자동 줄바꿈됩니다."),
	).Gap(8),
	widget.Expanded(widget.Center(emptyPlaceholder)), // Expanded 안에서는 가로·세로 2D 정중앙 배치!
).Gap(12)

// [정상 2] 높이 지정 없는 Popup 안의 10만 행 가상화 리스트 (L-1 완전 해결)
dropdown := widget.Popup(triggerBtn,
	widget.Scroll(
		widget.VirtualList(items, itemID, 36, func(b ggui.Build, id ID, row ggui.Source[Item]) ggui.Widget {
			return renderRow(row)
		}),
	), // Popup이 ModeH=AxisFit, MaxH=화면가용높이를 전달 → 5개면 180px 수축, 10만 개면 화면 상한에서 가상화!
)

// [실수 방어] Column 안에 Expanded/MaxExtent 없이 Scroll을 직접 넣은 경우
bad := widget.Column(
	header,
	widget.Scroll(virtualRows), // ModeH == AxisUnallocated 감지!
	footer,
)
// → Probe 테스트: 첫 Layout에서 ErrUnboundedScroll("wrap Scroll in widget.Expanded/Flexible or set .MaxExtent(Px(...))")로 즉시 실패.
// → 라이브 앱: vp.Extent가 창 높이로 클램프되어 10만 행 마운트 폭발(OOM) 절대 발생 안 함.
```

### 4. 트레이드오프 및 테스트/퍼징 불변식
- **트레이드오프**: 기존에 `Column(Center(onlyChild))`처럼 단일 자식을 `Expanded` 없이 `Column`에 넣고도 `Center`의 탐욕적 세로 확장에 우연히 의존하던 코드는 세로로 수축하므로 `Column(Expanded(Center(onlyChild)))` 또는 `Center(onlyChild)` 직접 반환으로 의도를 명시해야 한다(`AGENTS.md` 원칙에 부합하는 정당한 브레이킹 체인지).
- **불변식 1 (`FuzzScrollViewportFinite`)**: 임의 중첩된 `Column`/`Row`/`Popup`/`Scroll`/`Box` 트리와 임의 창 크기(`0 < W, H < 1e5`)에 대해, 모든 `Scroll`이 하위 `Env`에 기록하는 `ScrollViewport.Extent`는 항상 `0 <= Extent < +Inf`이며 `VirtualList` 마운트 노드 수는 `ceil(Extent / itemExtent) + 2*overscan + retain`을 절대 초과하지 않는다.
- **불변식 2 (`FuzzFlowSiblingSurvival`)**: 유한 높이를 가진 `Column(Align(a), b)`에서 `a.H + gap < Column.MaxH`이고 `b`의 자연 높이가 `> 0`이면, `Align`의 정렬 방향(`Left`/`Right`/`Top`/`Bottom`/`Center`)과 무관하게 항상 `rect(b).Size.H > 0`이다.

---

## D4. `Expanded`/`Positioned` 부모 계약 (`L-3`)

### 1. D1+D2 확정이 이 항목에 미친 영향
- D2 선택지 1에서 `Widget`은 봉인된 불변 선언(`Blueprint() Blueprint`)이고, 마운트된 자식 `Slot`의 측정·배치 기록으로부터 **`Absent`와 `Baseline`이 래퍼 코드 0줄로 자동 유도**된다.
- 즉 기존 `ggui`가 겪던 `child.(*FlexWidget)` 직계 포인터 단언 실패와 `Expanded(If(false, ...))`의 `Vacant` 누수 문제를 해결하기 위해 `Column(Item(a), Item(b), Flex(1, c))`처럼 모든 일반 자식에 `Item(...)` 래퍼를 강제할 필요가 없어졌다. D2의 런타임 `Slot` 그래프 위에서 **투명 제어흐름/시각 래퍼(`If`, `Component`, `Stable`, `Opacity`, `Tap`, `theme.Override`)만 정확히 투과하는 `ParentData` 프로토콜**을 정의하면 간결함과 100% 오류 검출을 동시에 달성한다.

### 2. 권고 설계 & 구체적 Go 1.27 타입/시그니처

`Expanded`/`Flexible`/`Shrinkable`/`Spacer`와 `Positioned`는 별도 커스텀 레이아웃 노드가 아니라 **엔진 내장 `ParentData` 어태치먼트 `Blueprint`**로 구현한다.

```go
package widget

// FlexData는 Flow(Row/Column) 부모가 소비하는 슬롯 메타데이터다.
type FlexData struct {
	Weight float64
	Shrink float64
	Loose  bool
}

func Flex(weight float64, child ggui.Widget) FlexWidget      // Weight > 0, tight share
func Expanded(child ggui.Widget) FlexWidget                  // Flex(1, child)
func Flexible(weight float64, child ggui.Widget) FlexWidget  // Weight > 0, Loose: true (AxisFit)
func Shrinkable(child ggui.Widget) FlexWidget                // Shrink: 1
func Spacer() ggui.Widget                                    // Flex(1, Blank().Present())

// PositionedWidget은 Stack 부모가 소비하는 불변 값 플루언트 오버레이 선언이다.
// 엣지 오프셋 미지정 시 기존처럼 Stack 전체 크기로 tight 배치되며,
// Top/Right/Bottom/Left 지정 시 Align+Padding 3중 중첩 없이 즉시 핀 배치된다.
type PositionedWidget struct { /* 불변 값 */ }

func Positioned(child ggui.Widget) PositionedWidget
func (p PositionedWidget) Top(v ggui.Length) PositionedWidget
func (p PositionedWidget) Right(v ggui.Length) PositionedWidget
func (p PositionedWidget) Bottom(v ggui.Length) PositionedWidget
func (p PositionedWidget) Left(v ggui.Length) PositionedWidget
func (p PositionedWidget) Inset(top, right, bottom, left ggui.Length) PositionedWidget
```

**엔진 투과·소비 계약 (D2 `*ggui.Layout` 통합)**:
1. **투명 투과 경계 vs 기하 소유 경계**:
   - **투과 허용(Transparent Pass-Through)**: `ggui.If`, `ggui.Match`, `ggui.Remount`, `ggui.Component`, `ggui.Stable`, `ggui.Provide`/`theme.Override`, `widget.Opacity`, `widget.Presence`, `widget.Tap`, `widget.Focus`, `widget.Semantics`.
   - **비투과(Geometry-Owning Boundary)**: `widget.Box`, `widget.Padding`, `widget.Align`/`Center`, `widget.Scroll`, `widget.Row`/`Column`/`Stack`/`Grid`/`Wrap` 및 모든 `ggui.Custom` 위젯.
2. **소비 마킹 & 미소비 즉시 실패**:
   - `Flow.Layout`은 각 자식 `slot`에 대해 `lc.ConsumeFlex(slot)`을 호출해 투명 래퍼 체인을 따라 활성 리프 경계 전까지의 `FlexData`를 회수하고 `consumed = true`로 마킹한다(`Stack.Layout`은 `lc.ConsumePositioned(slot)` 호출).
   - 프레임의 `Measure` 종료 시 `consumed == false`로 남은 `FlexData`·`StackData`(예: `Stack` 안의 `Expanded`, `Column` 안의 `Positioned`, `Padding(Expanded(x), 8)`처럼 기하 래퍼 바깥으로 감싼 실수)는 엔진이 즉시 `ErrMisplacedParentData` 진단을 발행해 **`Probe` 테스트를 첫 레이아웃에서 100% 실패**시킨다(`-tags ggui_debug` 불필요).
3. **정적 분석(`gguivet` `misplacedslot`)**:
   - 리터럴 트리에서 비투과 부모(`Stack`, `Box`, `Padding`, `Align`, `Scroll`, `Grid`, `Wrap`)에 `Flex`/`Expanded`/`Spacer`를 직접 전달하거나 `Stack` 외 컨테이너에 `Positioned`를 직접 전달한 코드를 컴파일 전 `go vet` 단계에서 오탐 0%로 차단한다.
4. **`Absent` 메타모픽 동치 보장**:
   - `Expanded(ggui.If(cond, fn))`에서 `cond == false`이면 슬롯이 `Absent`로 판정되어 `Flow`가 해당 슬롯의 `Weight`와 `Gap`을 모두 회수하고 남은 활성 `Expanded` 형제들에게 잔여 공간을 재분배한다(의도적 빈 공간은 `lc.Present()`를 호출하는 `widget.Spacer()`만 점유).

### 3. 실제 사용자 코드 예시 (정상 코드 + 실수 차단/방어 동작)

```go
// [정상 1] If / Component / Stable / Opacity 투과 및 두 중첩 순서의 완전 동치
row := widget.Row(
	sidebar,
	// If 안쪽에 Expanded를 두든, Expanded 안쪽에 If를 두든 100% 동일하게 동작하며 false일 때 유령 Gap이 0!
	ggui.If(showEditor, func(b ggui.Build) ggui.Widget {
		return ggui.Stable(widget.Expanded(editorPane(b)))
	}),
	widget.Expanded(ggui.If(showPreview, func(b ggui.Build) ggui.Widget {
		return previewPane(b)
	})),
).Gap(12)

// [정상 2] Align + Padding 중첩을 제거한 불변 값 플루언트 Positioned
card := widget.Stack(
	thumbnail,
	widget.Opacity(0.95, widget.Positioned(liveBadge).Top(ggui.Px(8)).Right(ggui.Px(8))),
)

// [실수 차단 1 — gguivet 정적 에러 + Probe 즉시 실패] 기하 변경 래퍼 순서 역전
_ = widget.Column(
	widget.Padding(widget.Expanded(body), 16),
	// gguivet: Expanded inside Padding has no effect on outer Column; wrap as widget.Expanded(widget.Padding(body, 16))
)

// [실수 차단 2 — gguivet 정적 에러 + Probe 즉시 실패] 잘못된 부모 컨테이너
_ = widget.Stack(base, widget.Expanded(overlay))
// gguivet & Probe: Expanded requires Row or Column parent (found Stack); use widget.Positioned in Stack
```

### 4. 트레이드오프 및 테스트/퍼징 불변식
- **트레이드오프**: 함수 경계를 넘어 `func badHelper() ggui.Widget { return widget.Expanded(x) }`를 `Stack(badHelper())`에 넣는 간접 오용은 Go의 단일 `ggui.Widget` 반환 타입 특성상 컴파일러 대신 **첫 프레임 `Probe` 상시 실패**로 잡는다. 대신 일상 UI 코드의 90%를 차지하는 일반 자식들에 `widget.Item(...)` 래핑 보일러플레이트를 단 한 글자도 부과하지 않는다.
- **불변식 1 (`FuzzParentDataMetamorphic`)**: 임의의 유효한 `Row`/`Column`/`Stack` 트리에서 임의 자식(특히 `Expanded`·`Positioned`의 바깥 또는 안쪽)에 투명 래퍼(`If(Const(true), ...)`, `Component`, `Stable`, `Opacity(1, ...)`, `theme.Override(id, ...)`)를 무작위로 삽입·제거해도 모든 리프 노드의 최종 배치 `Rect`는 비트 단위로 100% 동일하다.
- **불변식 2 (`FuzzConditionalFlexZeroGhost`)**: `Expanded(If(Const(false), ...))`와 `If(Const(false), Expanded(...))`는 어떤 형제 조합·`Gap`에서도 동일하며, 현존 자식이 `K`개일 때 적용된 총 간격은 정확히 `max(K-1, 0) * Gap`이다.

---

## D5. `Textf`/`Sprintf` 및 `i18n` 언래핑 최종 마감 (`R-4`, `P-5`)

### 1. D1+D2 확정이 이 항목에 미친 영향
- D1 선택지 B에서 **`Source[T]`가 패키지 봉인 인터페이스**가 되고 내부 `AnyVal` 언래핑 메서드를 내장하기로 확정되면서, 과거 `Readable[T]`(`Get() T`만 보유)와 `AnyReader`(`GetAny() any`)가 분리되어 `Bind`/`Controlled`/`SelectBind`/`Interpolate`가 포맷 인자에서 누락되던 구조적 균열(`R-4`)의 90%가 봉합되었다.
- 그러나 **D1의 Zero-`goid`와 D2의 2채널(`Layout`/`Paint`) `Env` 전달이 결합되면서 반드시 마감해야 할 핵심 고리 3개**가 드러난다:
  1. **`i18n.Message`의 숨은 `goid` 의존 제거**: 현행 `i18n.Message.Get()`(`i18n/message.go:104`)은 `ggui.CurrentEnv()`(고루틴 로컬 암묵 `Env`)를 호출한다! Zero-`goid` 아키텍처에서는 `CurrentEnv()`가 삭제되므로, 위젯 서브트리 `i18n.Provide(loc, child)`와 트리 밖 `ggui.Derived`/`ggui.Sprintf` 양쪽에서 캐시 오염 없이 동작하는 `(Read, Env)` 이중 평가 경로가 필수다.
  2. **`i18n` 포매터 반응성·시계 통합 (`P-5`)**: `N`/`Bytes`/`Number`/`Date`/`Since`의 `Source[T]` 수용, `Since`의 `time.Now()` 직접 호출 제거(프레임 시계 경계 웨이크업 연동), `*[]any` 포인터로 인해 항상 `==`가 깨지던 `Message` 동등성 정규화.
  3. **`args ...any`의 타입/nil 구멍 정적·즉시 차단**: `Textf("%d", stringState)` 포맷 동사 불일치, `Resource[T]`/`Store[M]`/`Widget` 같은 비스칼라 컨테이너 직접 전달, 제로값/nil `Source` 전달을 런타임 `Layout` 패닉이나 `"{0xc000...}"` 쓰레기 문자열 출력 전에 차단해야 한다.

### 2. 권고 설계 & 구체적 Go 1.27 타입/시그니처

1. **봉인된 `Source[T]`의 Zero-Reflection `(Read, Env)` 이중 언래핑**:
   - 모든 `Source[T]`(`State[T]`, `Signal[T]`, `Derived`, `Map`, `Combine`, `Field`, `Lens`, `Bind`, `Controlled`, `Tween`, `Spring`, `Timeline.Interval`, `Interpolate`, `i18n.Message`)는 패키지 내부 `anySource`를 필수 구현한다:
     ```go
     package ggui

     // Source[T]는 봉인된 반응형 읽기 인터페이스다. (Binding[T]는 Source[T]를 임베드)
     type Source[T any] interface {
     	read(r Read) T
     	readIn(r Read, env Env) T
     	readAny(r Read, env Env) any
     	validSource() bool
     }

     // Sprintf는 무소유 순수 파생 Source[string]을 반환한다 (상수 인자만 있으면 Const[string] 단락).
     func Sprintf(format string, args ...any) Source[string]
     ```
   - 일반 시그널은 `readIn(r, _)`이 `read(r)`로 직행(오버헤드 0)하며, **`i18n.Message`만 `readIn(r, env)`에서 서브트리 `env`의 `*i18n.Localizer`와 그 활성 언어 `Source[language.Tag]`를 `r.Get(loc.Tag())`로 구독**한다!
   - 반면 위젯 트리 밖(`ggui.Derived`, `ggui.Sprintf`, 메뉴, 토스트)에서 `r.Get(msg)`로 읽힐 때는 `loc.T(...)`로 바인딩된 로컬라이저 또는 앱 루트 `i18n.DefaultLocale()` 시그널을 구독한다 → **`goid` 0%, 서브트리 `i18n.Provide` 100% 동작, 공유 `Derived`의 서브트리 간 캐시 오염 0%**!

2. **생성 시점 즉시 검증 (`validateFormatArgs`) + 상수 폴딩**:
   - `widget.Textf`, `ui.Titlef`/`Captionf`/`Codef`, `ggui.Sprintf`, `i18n.T`, `i18n.N`/`NOf`는 **호출(생성) 시점**에 인자 슬라이스를 1회 검사한다:
     - `anySource`인데 `!s.validSource()`(제로값 `State[T]{}` 또는 typed-nil)이면 생성 호출 스택에서 즉시 패닉.
     - `Resource[T]`, `Store[M]`, `Widget`, `Build`, `Read`, `UI`, `Port`(`nonFormatValue` 마커 구현체)가 들어오면 `"ggui: Textf arg 0 is Resource[User]; pass r.Data() instead"`로 생성 즉시 패닉.
     - 반응형 `anySource` 인자가 0개이면 생성 시 1회 포맷 후 정적 문자열로 폴딩해 프레임당 할당 0.

3. **`i18n` 반응형 API 완결 & 경계 웨이크업 시계 (`P-5`)**:
   ```go
   package i18n

   type Integer interface{ ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint64 }
   type NumberValue interface{ Integer | ~float32 | ~float64 }

   // Message는 ggui.Source[string] 및 ggui.Equalizer[Message]를 구현하는 불변 값이다.
   type Message struct { /* 불변 인자 슬라이스, Equal 구현으로 동일 시그널 핸들 재전달 시 무효화 0 */ }

   func T(key string, args ...any) Message
   func N(n int, one, other string, args ...any) Message
   func NOf[I Integer](n ggui.Source[I], one, other string, args ...any) Message
   func Bytes(n int64) Message
   func BytesOf[I Integer](n ggui.Source[I]) Message
   func Number[N NumberValue](v N) Message
   func NumberOf[N NumberValue](v ggui.Source[N]) Message
   func Date(t time.Time, style DateStyle) Message
   func DateOf(t ggui.Source[time.Time], style DateStyle) Message
   func Since(t time.Time) Message
   func SinceOf(t ggui.Source[time.Time]) Message
   func (m Message) Context(ctx string) Message
   ```
   - `Since` / `SinceOf`는 `time.Now()` 대신 `env.Clock().StepAt(r, nextUnitBoundary(elapsed))`를 구독해 **다음 단위 경계(1분 미만은 매초, 1시간 미만은 매분)에서만 정확히 웨이크업**하므로 유휴 CPU 소모가 0이고 `Probe.Advance(5 * time.Minute)`와 100% 결정적으로 동기화된다.

4. **`gguivet` `ggfmt` 패스 (~60줄 `go/types` 정적 동사 검증)**:
   - `Textf`/`Sprintf`/`i18n.T`/`N`/`NOf` 호출에서 `ggui.Source[V]`를 구현하는 인자 타입을 내부 타입 `V`로 언래핑한 뒤 Go 표준 `printf` 동사 호환성 검사를 수행한다. `From(x)`/`Lit(x)` 래퍼 소음 없이 **`Textf("%d", strState)`가 컴파일/린트 단계에서 즉시 적발**된다.

### 3. 실제 사용자 코드 예시 (정상 코드 + 실수 차단/방어 동작)

```go
// [정상] State, Derived, Controlled, Tween, 중첩 i18n.Message 모두 래핑 0으로 자동 반응
count := ggui.State(3)
quota := ggui.State[int64](1536 * 1024)
progress := m.Spring(targetRatio) // ggui.Source[float64]

summary := widget.Column(
	widget.Textf("%s · %.1f%%",
		i18n.NOf(count, "%d개 파일", "%d개 파일"),
		progress.Map(func(v float64) float64 { return v * 100 }),
	),
	widget.Text(i18n.T("사용량: %s (갱신: %s)", i18n.BytesOf(quota), i18n.SinceOf(lastSync))),
)

// [실수 차단 1 — gguivet 정적 에러] Source[string]에 %d 포맷 동사 사용
name := ggui.State("ggui")
_ = widget.Textf("count: %d", name)
// gguivet(ggfmt): Textf format %d has arg name of wrong unwrapped type string (from ggui.State[string])

// [실수 차단 2 — 생성 즉시 패닉] Resource[Profile] 자체를 포맷 인자로 전달하거나 제로값 State 전달
var uninit ggui.State[int]
_ = widget.Textf("user: %s, n: %d", profileRes, uninit)
// panic at call site: ggui: Textf arg 0 is ggui.Resource[Profile] (pass .Data()); arg 1 is zero ggui.State[int]
```

### 4. 트레이드오프 및 테스트/퍼징 불변식
- **트레이드오프**: Go에 문자열 리터럴 의존 제네릭 타입이 없으므로 포맷 동사 검사는 Go 컴파일러 본체가 아닌 `gguivet`(`ggfmt`)이 담당한다(D1의 `ctxescape`, D2의 `discardedwidget`과 동일한 단일 `go vet -vettool` 파이프라인에 통합되어 추가 도구 비용 0).
- **불변식 1 (`TestAllSourcesUnwrap`)**: 리플렉션/패키지 심볼 스캔 적합성 테스트로 레포 내 `Source[T]`/`Binding[T]`를 반환하는 모든 공개 생성자의 반환값을 `Textf`, `Sprintf`, `i18n.T`에 넣었을 때 초기 포맷과 값 갱신 후 리레이아웃이 100% 일치함을 검증한다.
- **불변식 2 (`FuzzI18nSubtreeIsolationAndSince`)**: 서로 다른 언어를 `i18n.Provide`한 두 서브트리가 동일한 `i18n.Message` 값과 공유 `ggui.Sprintf`를 동시에 렌더링할 때 상대 서브트리 언어로 오염되는 프레임이 0회이며, `Probe.Advance(dt)` 시 `SinceOf`가 `time.Now()`와 무관하게 시뮬레이션 시계만으로 정확히 갱신된다.

---

## D6. `*Item` 설명값 모델 재평가 (`U-1`)

### 1. D1+D2 확정이 이 항목에 미친 영향
- **전제의 완전한 역전**: D2 확정 전에는 위젯이 가변 포인터(`*ButtonWidget`)였고 반환값 폐기 정적 분석기(`gguivet`)가 없었기 때문에, 값 플루언트 `CommandEntry.Disabled(true)`의 결과 폐기 버그를 막으려고 구조체 리터럴(`CommandEntry{...}`)이 우세안으로 꼽혔다.
- **그러나 D2 선택지 1 확정 이후 상황이 정반대가 되었다**:
  1. 모든 내장 위젯이 이미 **불변 값 플루언트 + `gguigen`(`X`/`BindX` 대칭 코드생성) + 오탐 0% `gguivet`(`discardedwidget`/`discardedfluent`)** 체제로 통일되었다.
  2. 반대로 Go에서 UI 항목(`CommandItem`, `TabItem`, `Toast`, `SidebarItem`)을 **순수 구조체 리터럴**로 바꾸면 4가지 고질적 결함이 새로 발생한다:
     - **`T` vs `Source[T]` 이중 필드 함정**: Go에 유니온 필드가 없어 `{Disabled: true, DisabledSource: sig}`처럼 충돌 가능한 중복 필드를 노출하거나 정적 값마다 `Disabled: ggui.Const(true)`를 강제하게 된다.
     - **제로값 센티널 함정 (`L-4` 재발)**: `Toast{Title: "저장됨"}`에서 `Duration`의 제로값 `0`이 "영구 유지"와 "기본 5초" 중 무엇인지 구분할 수 없고, `CommandItem{Checked: false}`가 "체크 불가능한 일반 명령"인지 "체크 해제 상태인 토글 명령"인지 구분 불가능해진다(`ui/command.go:25`).
     - **필수 인자 누락 허용**: `Tab{}`이나 `CommandItem{}`처럼 `Label`/`Action`이 빠진 불완전 리터럴을 컴파일러가 막지 못한다.
     - **합타입(Sum-type) 불변식 붕괴**: `{Separator: true, Label: "Save", Action: fn}` 같은 모순 상태를 표현할 수 있게 된다.
- 따라서 D2 확정 이후 가장 단순하고 일관된 해법은 **위젯과 UI 하위 항목(`*Item`, `*Col`)을 100% 동일한 "생성자(필수 인자) + 불변 값 플루언트(`gguigen` + `gguivet`)" 모델로 통일**하고, 구조체 리터럴은 순수 수동 설정 레코드(`ggui.Handlers`, `ggui.WindowConfig`, `theme.Tokens`)에만 쓰는 것이다.

### 2. 권고 설계 & 구체적 Go 1.27 타입/시그니처

`ui` 패키지 내 기존 포인터/값 50:50 분열(`*MenuItemWidget`, `*NavigationItem`, `*CarouselSlide`, `*EditorTab` vs 값 `CommandEntry`, `TabPage`, `SidebarEntry`, `ToastMessage`)과 생성자-반환타입 명명 불일치를 **2계층 불변 값 플루언트 규칙**으로 전면 정리한다:

1. **계층 A — 독립 위젯 항목 (`ggui.Widget` 구현 불변 값)**:
   - `ui.MenuItem`, `ui.MenuCheckbox`, `ui.MenuRadio`, `ui.MenuSub`, `ui.MenuSeparator`: `Menu`/`ContextMenu` 안에서 `ggui.If` 등과 자유롭게 섞이는 실제 `ggui.Widget` 불변 값 타입.
2. **계층 B — 부모 전용 스키마 항목 (`ggui.Widget` 미구현 불변 값 플루언트)**:
   - `ui.TabItem`, `ui.CommandItem`, `ui.SidebarItem`, `ui.AccordionItem`, `ui.NavigationItem`, `ui.CarouselItem`, `ui.EditorTabItem`, `ui.BreadcrumbItem`, `ui.Toast`, `ui.TableCol[T]`.
   - **전 항목 공통 규약**:
     - 비공개 필드 + 필수 인자를 강제하는 생성자 함수(`CommandItem` vs `CommandSeparator`로 합타입 분리).
     - 모든 세터는 값 리시버 → 새 값 반환, `//ggui:fluent` 지시자로 `gguigen`이 `X(v T)` / `BindX(s ggui.Source[T])` 쌍과 `fluent[T]` 컴파일 단언을 자동 생성.
     - 토글 가능 불리언 세터는 `bool` 인자 통일(`U-3`: `.Disabled(bool)` / `.BindDisabled(Source[bool])`), 열거형 프리셋만 무인자 허용(`.Destructive()`, `.Success()`).
     - `gguivet`의 `discardedwidget` 패스를 `discardedfluent`(모든 `ggui`/`widget`/`ui`/`i18n`/`theme` 불변 빌더 값 타입 포함)로 확장해 결과 폐기 버그를 오탐 0%로 정적 차단.
3. **계층 C — 순수 데이터/콜백 테이블만 구조체 리터럴**:
   - `ggui.Handlers{...}`, `ggui.Semantics{...}`, `ggui.WindowConfig{...}`, `theme.Tokens{...}`, `ui.SelectOption[T]{Value, Label}`.

```go
package ui

// CommandItem: 불변 값 플루언트 (포인터 없음, Bind* 대칭, 합타입 안전)
type CommandItem struct { /* 비공개 불변 필드 */ }

func Command(label string, action func(ggui.UI)) CommandItem
func CommandSeparator() CommandItem // 세터 없는 구분선도 합타입으로 안전 표현

func (c CommandItem) Icon(ic IconSpec) CommandItem
func (c CommandItem) Group(name string) CommandItem
func (c CommandItem) Shortcut(chord string) CommandItem
func (c CommandItem) Keywords(terms ...string) CommandItem
func (c CommandItem) Disabled(v bool) CommandItem
func (c CommandItem) BindDisabled(s ggui.Source[bool]) CommandItem
func (c CommandItem) Checked(v bool) CommandItem // 호출 시 자동으로 checkable=true 활성화
func (c CommandItem) BindChecked(s ggui.Source[bool]) CommandItem

// TabItem: 생성자 Tab(...) -> TabItem 1:1 대응, 반응형 Badge/Disabled 완비
type TabItem struct { /* 비공개 불변 필드 */ }

func Tab(label string, content ggui.Widget) TabItem
func (t TabItem) Header(w ggui.Widget) TabItem
func (t TabItem) Badge(text string) TabItem
func (t TabItem) BindBadge(s ggui.Source[string]) TabItem
func (t TabItem) Disabled(v bool) TabItem
func (t TabItem) BindDisabled(s ggui.Source[bool]) TabItem
func (t TabItem) Tooltip(text string) TabItem
```

### 3. 실제 사용자 코드 예시 (정상 코드 + 실수 차단/방어 동작)

```go
// [정상] Widget과 *Item이 100% 동일한 불변 값 플루언트 + D1 Action 헬퍼 문법으로 조화
tabs := ui.Tabs(m.ActiveTab,
	ui.Tab("작업", taskList(m)).BindBadge(pendingBadge),
	ui.Tab("인사이트", insights(m)),
	ui.Tab("관리자", adminPane(m)).BindDisabled(isGuest),
).Line()

palette := ui.CommandPalette(m.Query,
	ui.Command("새 작업", m.CreateTask).Icon(icons.Plus).Shortcut("cmd+n"),
	ui.Command("다크 모드", ggui.ToggleOn(m.Dark)).BindChecked(m.Dark),
	ui.CommandSeparator(),
	ui.Command("선택 삭제", m.DeleteSelected).BindDisabled(noSelection),
)

// [실수 차단 1 — gguivet 정적 에러] 값 세터 결과 폐기 (U-1 근본 원인)
cmd := ui.Command("저장", m.Save)
cmd.Disabled(true)
// gguivet(discardedfluent): return value of ui.CommandItem.Disabled is never used (immutable value builder)

// [실수 차단 2 — 컴파일 에러] 비-위젯 스키마 항목을 일반 레이아웃에 잘못 배치
_ = widget.Column(ui.Tab("작업", nil)) // compile error: ui.TabItem does not implement ggui.Widget
```

### 4. 트레이드오프 및 테스트/퍼징 불변식
- **트레이드오프**: 조건부 옵션 조립 시 `cmd = cmd.Disabled(true)`처럼 재대입이 필요하지만, 이는 D2에서 확정된 모든 내장 위젯(`box = box.Pad(16)`)과 완전히 동일한 Go 표준 불변 값 패턴(`time.Time`, `net/netip.Addr`)이므로 학습 비용이 0이며 공유 포인터 제자리 변조(`U-5` `Menubar` 변조 류)가 구조적으로 불가능해진다.
- **불변식 1 (`TestUIItemValueInvariants`)**: `go/types` 기반 API 적합성 테스트가 `ui` 패키지의 모든 `*Item`/`*Col` 타입에 대해 ① 구조체에 가변 포인터/맵 노출이 없고(슬라이스 방어 복사), ② 모든 값 세터가 자기 자신 타입 `T`를 반환하며, ③ 상태성 프로퍼티(`Disabled`, `Checked`, `Badge`, `Label`)마다 `X`/`BindX` 쌍이 100% 대칭 존재함을 CI에서 강제한다.

---

## D7. `Dialog`/`Sheet`/`Toaster` 호스팅 아키텍처 (`U-6`, `C-2`, `P-2`)

### 1. D1+D2 확정이 이 항목에 미친 영향
- **D1의 `Build` vs `UI` 분리가 "선언형 vs 명령형" 논쟁을 자연스럽게 해소한다**:
  - 기존 논의는 "모달을 트리 안에 선언형으로 둘 것인가, `OverlayHost.ShowDialog` 명령형으로 둘 것인가"의 양자택일이었다.
  - 그러나 실제 앱(`examples/workspace/view.go`)에는 **두 종류의 오버레이가 공존**한다:
    1. **모델/라우터 상태 연동 모달(`b ggui.Build`)**: URL `/tasks/42/edit`나 `m.Editing`(`State[bool]`)에 의해 열리고 닫히는 편집 `Sheet`/`Dialog` — 명령형 전용으로 만들면 초기 상태 오픈이나 양방향 동기화를 위해 수동 `b.Watch` 보일러플레이트를 짜야 한다.
    2. **일회성 액션 알림·확인(`u ggui.UI`)**: 버튼 클릭이나 `u.Async` 완료 시 띄우는 `Toast`와 `"정말 삭제하시겠습니까?"` `Alert` — 선언형 전용으로 만들면 도메인 모델마다 `Confirm State[bool]` 필드를 파고 `NewToaster()`/`OnCleanup`과 루트 `Column` 끝 0px 형제 나열을 반복해야 한다.
- **D2의 봉인된 `Widget` + 마운트 경로 정체성**:
  - `DialogSpec`/`SheetSpec`/`AlertSpec`/`Toast`가 **`ggui.Widget`을 구현하지 않도록 분리**하면, 루트 `Column(..., dialog, toasts)`에 0px 가짜 형제로 끼워 넣는 안티패턴 자체가 **컴파일 에러**가 된다!
  - 또한 현행 `ui/modal.go:114`가 `FocusTrap`/애니메이션 상태 유지를 위해 쓰던 `autoKey()`(`goid` 의존!)를 D2의 마운트 경로 정체성 `(b.Path(), portalOrdinal)`로 완전 대체해 Zero-`goid`를 완결한다.

### 2. 권고 설계 & 구체적 Go 1.27 타입/시그니처

모든 `Window`(및 테스트 `Probe`)가 루트 레이아웃 위에 내장 **`OverlayStack`**(일반 포털/팝오버 → 모달 스택 → 토스트 레이어 → 최상단 `Inspector` 레이어 순으로 격리, `P-2` 해결)을 기본 보유하고, 그 위에 **D1의 `Build`(선언적 포털)와 `UI`(명령형 액션) 두 진입점**을 제공한다.

```go
package ui

// 1. 스펙 타입들 — 모두 불변 값 플루언트이며 ggui.Widget을 구현하지 않는다! (0px 형제 배치 컴파일 차단)
type DialogSpec struct { /* 불변 값 */ }
type SheetSpec struct { /* 불변 값 */ }
type DrawerSpec struct { /* 불변 값 — Sheet와 분리해 .Left() 무효 세터 컴파일 차단(U-5) */ }
type AlertSpec struct { /* 불변 값 */ }
type Toast struct { /* 불변 값 (D6) */ }

func Dialog(title string, body func(b ggui.Build, h OverlayHandle) ggui.Widget) DialogSpec
func Sheet(title string, body func(b ggui.Build, h OverlayHandle) ggui.Widget) SheetSpec
func Drawer(title string, body func(b ggui.Build, h OverlayHandle) ggui.Widget) DrawerSpec
func Alert(title, description string) AlertSpec
func (a AlertSpec) Confirm(label string, onConfirm func(ggui.UI)) AlertSpec
func (a AlertSpec) Cancel(label string, onCancel func(ggui.UI)) AlertSpec
func (a AlertSpec) Destructive() AlertSpec

// ModalSpec은 Present로 상태 바인딩할 수 있는 모달 스펙 봉인 인터페이스다.
type ModalSpec interface{ modalSpec() } // DialogSpec, SheetSpec, DrawerSpec, AlertSpec

type OverlayHandle struct{ /* 불투명 핸들 */ }
func (h OverlayHandle) Close(u ggui.UI)

// 2. 선언적 상태 연동 포털 (Build 수명):
//    open이 true일 때 Window OverlayStack에 마운트하고, Esc/배경 클릭 시 open.Set(false)를 동기화하며,
//    b의 서브트리 Env(Theme, i18n)와 마운트 경로 정체성(b.Path() + 순번)을 자동 상속한다.
//    b가 언마운트되면 포털과 FocusTrap도 동일 프레임에 즉시 해제된다.
func Present(b ggui.Build, open ggui.Binding[bool], spec ModalSpec)

// 3. 명령형 원샷 모달 & 토스트 서비스 (UI 액션):
//    클릭/Watch/Async 콜백의 u가 가진 창 및 호출 위젯 서브트리 Env를 자동 캡처한다.
//    NewToaster(), OnCleanup(toasts.Close), 모델의 임시 Confirm State[bool]이 모두 사라진다.
func OpenDialog(u ggui.UI, spec DialogSpec) OverlayHandle
func OpenSheet(u ggui.UI, spec SheetSpec) OverlayHandle
func OpenDrawer(u ggui.UI, spec DrawerSpec) OverlayHandle
func OpenAlert(u ggui.UI, spec AlertSpec) OverlayHandle

type ToastID uint64
func PushToast(u ggui.UI, t Toast) ToastID
func UpdateToast(u ggui.UI, id ToastID, t Toast) bool
func DismissToast(u ggui.UI, id ToastID)
```

**핵심 런타임 보장 3가지**:
1. **시계 구동 토스트 만료**: 토스트 수명 타이머는 `Paint` 호출 여부가 아니라 호스트 `FrameClock`에 직접 연결되어 창 비가시 구간/부분 리페인트(`skipFrame`)와 무관하게 정확히 만료되며, 포인터 호버 또는 키보드 포커스가 토스트 스택에 머무는 동안 일시 정지된다.
2. **동일 프레임 포커스 차폐 & 트랩 수렴 (`C-2`)**: `OverlayStack`과 본문 트리가 단일 역순 히트·포커스 디스패처를 공유하여 불투명 오버레이·모달 scrim 뒤쪽 위젯으로 클릭-포커스가 관통하는 경로를 원천 차단하고, 레이아웃/페인트 직후 **동일 프레임 안에서** `FocusTrap` 진입·이탈 포커스 복귀를 완료한다.
3. **앵커형 인라인 오버레이 (`Tooltip`, `HoverCard`, `Popover`)**: 트리거 위젯을 감싸는 `ggui.Widget`으로 유지하되, 호버/열림 상태 키를 `Anchor{Rect}` 대신 **D2 마운트 슬롯 정체성(`SlotID`)**에 바인딩해 스크롤·리레이아웃으로 좌표가 이동해도 호버 상태가 초기화되지 않는다(`U-6` 해결).

### 3. 실제 사용자 코드 예시 (`examples/workspace/view.go` 전후 비교)

```go
// [정상] NewToaster / OnCleanup / 0px 형제 나열 / m.Confirm 임시 상태가 모두 사라진 깔끔한 화면
func Workspace(m *Model) ggui.Widget {
	return ggui.Component(func(b ggui.Build) ggui.Widget {
		// 1. 상태 연동 편집 Sheet: m.Editing(Binding[bool])과 양방향 연결, Column 레이아웃 오염 0
		ui.Present(b, m.Editing, ui.Sheet("작업 편집", func(b ggui.Build, h ui.OverlayHandle) ggui.Widget {
			return taskEditorForm(b, m, func(u ggui.UI) {
				if m.SaveDraft(u) {
					h.Close(u)
					ui.PushToast(u, ui.Toast("작업 저장됨", "목록이 갱신되었습니다.").Success())
				}
			})
		}).Right().Width(ggui.Px(420)))

		// 2. 일회성 삭제 확인 Alert & Toast: 버튼 클릭 핸들러(u UI)에서 직관적으로 완결
		deleteBtn := ui.Button("선택 삭제", func(u ggui.UI) {
			ui.OpenAlert(u, ui.Alert("선택한 작업을 삭제할까요?", "이 작업은 되돌릴 수 없습니다.").
				Destructive().
				Confirm("삭제", func(u ggui.UI) {
					m.DeleteSelected(u)
					ui.PushToast(u, ui.Toast("작업 삭제됨", "").Info())
				}))
		}).Outline().BindDisabled(m.NoSelection)

		return widget.Column(
			toolbar(m, deleteBtn),
			widget.Expanded(taskScrollPage(m)),
		).Stretch()
	})
}

// [실수 차단 — 컴파일 에러] 예전 습관대로 Dialog나 Toast를 Column 자식으로 끼워 넣은 경우
_ = widget.Column(
	page,
	ui.Alert("삭제?", "..."), // compile error: ui.AlertSpec does not implement ggui.Widget
)
```

### 4. 트레이드오프 및 테스트/퍼징 불변식
- **트레이드오프**: `ui.Present(b, ...)`를 쓰려면 순수 함수 뷰가 아닌 `ggui.Component(func(b ggui.Build) ggui.Widget)` 경계가 필요하다. 하지만 모달을 소유하는 화면 단위는 이미 상태/수명 경계이며, 그 대가로 0px 유령 `Gap`, 미마운트 `Toaster` 침묵 드롭, `Scroll` 클리핑/언마운트 모달 증발, `autoKey()` `goid` 의존을 한 번에 영구 제거한다.
- **불변식 1 (`FuzzOverlayOcclusionAndTrap`)**: 중첩 `Present`·`OpenDialog`·`PushToast` 오픈/종료/언마운트와 임의 좌표 `PointerDown`/`Tab`/`Esc` 입력 시퀀스에 대해, 최상단 모달 scrim 뒤쪽 위젯으로 포커스나 포인터 이벤트가 전달되는 횟수는 0회이며 모든 프레임 종료 시점의 `FocusedNode`는 활성 최상단 `FocusTrap` 내부이거나 `nil`이다.
- **불변식 2 (`TestToastClockExpiryWithoutPaint`)**: 아무 위젯도 변경되지 않아 본문 리페인트가 스킵되는 구간에서도 `Probe.Advance(5 * time.Second)`만으로 토스트가 정확히 만료·정리되며, 창 종료 시 살아남은 오버레이 `Build` 스코프 수는 항상 `0`이다.

---

## D8. `Column.Stretch()` vs `Box.MaxWidth(640)` (`L-4`)

### 1. D1+D2 확정이 이 항목에 미친 영향
- D2에서 확정된 레이아웃 프로토콜은 커스텀 위젯과 내장 컨테이너 모두가 `sz := lc.Measure(slot, c)` 반환값에 대해 **`c.MinW <= sz.W <= c.MaxW && c.MinH <= sz.H <= c.MaxH` 전역 기하 불변식**이 성립한다고 신뢰하는 위에서 동작한다(`Positioned`의 `Tight(stackSize)`, `Grid`의 `Tight(cellW)`, 창 루트 `Tight(winSize)`). 따라서 *"명시적 `MaxWidth`가 부모 `MinW`를 깨고 더 작은 크기를 반환하게 하자"*는 규칙 반전안은 전역 불변식을 파괴하므로 채택해서는 안 된다.
- 동시에 *"단순히 `Column.FillCross()`(느슨한 `MinW = 0, MaxW = 1200`)만 추가하자"*는 안 역시 실제 반응형 레이아웃을 검증해 보면 반쪽짜리임이 드러난다:
  - `MinW = 0, MaxW = 1200`을 넘기면 `ui.Card(widget.Text("짧은 글")).MaxWidth(Px(640))`이 480px 모바일 창에서는 **480px로 꽉 차고** 1200px 데스크톱 창에서는 **640px로 꽉 차는** 반응형 카드 동작 대신, 양쪽 모두에서 텍스트 폭(`80px`)으로 쪼그라든다!
  - 실제로 `examples/workspace/view.go:27,56`을 보면 `Box.MaxWidth(1120)`이 1120px까지 늘어나지 않는 문제 때문에 작성자가 어쩔 수 없이 `Box(page).Width(1120)`로 고정 폭을 박았고, 그 결과 680px 미만 창에서 페이지만 잘리고 내부 `widget.Responsive(680, ...)` 분기가 영원히 실행되지 않는 실제 버그가 발생해 있었다!
- 또한 컴포넌트 합성(`func ProfileCard() ggui.Widget { return ui.Card(...).MaxWidth(Px(640)) }`)이나 `ggui.If` 래핑 너머에서도 `Column(Header(), ProfileCard()).Stretch()`가 호출부 `AlignSelf` 보일러플레이트 없이 바로 작동해야 한다.

### 2. 권고 설계 & 구체적 Go 1.27 타입/시그니처

**D3에서 도입한 `Constraints`의 `AxisStretch` 모드 + `Length`(`Auto` vs `Px(0)`)**가 전역 불변식 `Min <= Size <= Max`를 단 한 번도 깨지 않고 이 문제를 수학적으로 완결한다.

```go
package ggui

// Length는 미설정(Auto)과 명시적 0px(Px(0))을 타입 수준에서 분리한다 (L-4).
type Length struct {
	val float64
	set bool
}

var Auto Length // 제로값 == 미설정(자식에 맞춤)

func Px(v float64) Length        { return Length{val: max(v, 0), set: true} }
func (l Length) IsAuto() bool    { return !l.set }
func (l Length) Px() (float64, bool) { return l.val, l.set }

// CapW는 Box/Card 등의 명시적 MaxWidth 상한을 제약에 적용한다.
// 부모의 하드 최소치(c.MinW)는 절대 침범하지 않으면서(Min <= Max 불변식 보존!),
// AxisStretch 모드에서는 c.MaxW만 상한으로 낮춰 자식이 min(parentMax, limit)까지 늘어나게 한다.
func (c Constraints) CapW(limit float64) Constraints {
	limit = max(limit, c.MinW)
	if limit < c.MaxW {
		c.MaxW = limit
		if c.ModeW == AxisFill || c.ModeW == AxisUnallocated {
			c.ModeW = AxisFit
		}
		// c.ModeW == AxisStretch 인 경우 AxisStretch를 그대로 유지! → limit까지 꽉 채움!
	}
	return c
}

// Constrain은 모든 위젯이 최종 크기를 확정할 때 호출하는 불변식 함수다.
// AxisStretch 축에서는 유한한 c.Max까지 자동 확장한 뒤 [Min, Max]로 클램프한다.
func (c Constraints) Constrain(s Size) Size {
	w, h := s.W, s.H
	if c.ModeW == AxisStretch && !math.IsInf(c.MaxW, 1) {
		w = c.MaxW
	}
	if c.ModeH == AxisStretch && !math.IsInf(c.MaxH, 1) {
		h = c.MaxH
	}
	return Size{
		W: min(max(w, c.MinW), c.MaxW),
		H: min(max(h, c.MinH), c.MaxH),
	}
}
```

**동작 원리 (`Column.Stretch()` & `Column.StretchCenter()`)**:
1. `Column(...).Stretch()`(1200px 창)는 자식에게 `MinW: 1200` 대신 **`MinW: 0, MaxW: 1200, ModeW: AxisStretch`**를 전달한다.
2. **일반 자식 (`ui.TextField`, `ui.Button`, 커스텀 위젯)**: `c.Constrain(natural)` 호출만으로 `ModeW == AxisStretch`에 의해 자동으로 **1200px**까지 늘어난다(기존 `.Stretch()` 호환성 100%).
3. **`MaxWidth`가 지정된 자식 (`ui.Card(form).MaxWidth(ggui.Px(640))`, 함수나 `If`로 감싸져 있어도 동일)**:
   - 내부에서 `capped := c.CapW(640)` → `{MinW: 0, MaxW: min(parentW, 640), ModeW: AxisStretch}`가 된다.
   - 1200px 데스크톱 창에서는 `Card`와 그 안의 `form`이 정확히 **640px**로 꽉 차고(`0 <= 640 <= 1200` 불변식 100% 성립!), 480px 모바일 창에서는 **480px**로 반응형 확장된다!
4. **진정한 하드 `Tight` 부모 (`Grid` 셀, `Positioned`, `Box.Width(Px(1200))`)**: `MinW = 1200, MaxW = 1200, ModeW = AxisFill`을 전달하므로 `c.CapW(640)`이 `max(640, c.MinW) = 1200`을 지켜 `Min <= Size <= Max`가 절대 깨지지 않는다.
5. **상한에 걸린 자식의 교차축 정렬**:
   - `Column(...).Stretch()`: CSS `align-items: stretch`와 동일하게 교차축 시작점(`X = 0`) 정렬.
   - `Column(...).StretchCenter()`: 자식들을 `MaxWidth`까지 늘리되, `MaxWidth`에 의해 컬럼보다 작아진 자식은 **자동으로 수평 정중앙(`X = (1200-640)/2 = 280`)**에 배치한다!
   - 개별 자식을 자연 폭으로 두고 정렬하고 싶을 때는 `widget.Align(saveBtn).Right()`를 감싸면 `c.Loosen()`이 `AxisStretch → AxisFill`로 낮추므로 `saveBtn`은 자연 폭(`80px`)을 유지한 채 오른쪽 끝에 놓인다.
6. **`Box` 나머지 `L-4` 완결**:
   - `Width`/`Height`/`MaxWidth`/`MaxHeight`는 모두 `ggui.Length`를 받아 `BindWidth(anim)`가 `ggui.Px(0)`에 도달해도 자식 자연 크기로 튀어오르지 않고 정확히 `0px`로 수렴한다.
   - `Box.Border(w, color)`는 `EdgeInsets`와 합산되어 CSS `border-box`처럼 자식 레이아웃 인셋을 차지하며, 레이아웃 비점유 장식 링은 `Box.Outline(w, color)`로 분리한다.

### 3. 실제 사용자 코드 예시 (정상 코드 + 실수 차단/방어 동작)

```go
// [정상 1] 함수로 캡슐화된 MaxWidth(640) 카드가 Column.StretchCenter() 안에서 완벽히 반응형 동작
// - 480px 창: Header 480px, ProfileCard 480px (내부 Responsive 분기 정상 작동!)
// - 1200px 창: Header 1200px, ProfileCard 640px (X=280 수평 중앙!), 우측 하단 저장 버튼은 자연 폭 우측 정렬
func ProfileCard(m *Model) ggui.Widget {
	return ui.Card(
		widget.Column(
			ui.TextField(m.Name).Placeholder("이름"),   // 카드 내부 폭(최대 640-pad)까지 자동 Stretch!
			ui.TextField(m.Email).Placeholder("이메일"),
		).Gap(12).Stretch(),
	).Pad(20).MaxWidth(ggui.Px(640))
}

page := widget.Column(
	topBanner,
	ggui.If(m.ShowProfile, func(b ggui.Build) ggui.Widget { return ProfileCard(m) }),
	widget.Align(ui.Button("저장", m.Save)).Right(),
).Gap(16).StretchCenter()

// [정상 2] Px(0) 애니메이션 수렴 — 0 도달 시 자연 크기로 튀어오르던 L-4 버그 소멸
drawerWidth := openSpring.Map(func(t float64) ggui.Length { return ggui.Px(t * 280) })
sidebar := widget.Box(navContent).BindWidth(drawerWidth).Clip(true)
```

### 4. 트레이드오프 및 테스트/퍼징 불변식
- **트레이드오프**: `Box.Width`/`Height`/`MaxWidth`/`MaxHeight`가 `float64` 대신 `ggui.Length`(`ggui.Px(640)`, `ggui.Auto`)를 받도록 브레이킹 변경되지만(또는 편의 메서드 `WidthPx(640)` 병행 가능), `0 == 미설정` 센티널 버그를 타입 시스템에서 영구 추방하고 향후 비율/뷰포트 단위 확장의 기반이 된다.
- **불변식 1 (`FuzzConstraintsAlgebra`)**: 임의의 유효 제약 `c`(`0 <= Min <= Max`, 임의 `AxisMode`)와 임의 `limit >= 0`, `EdgeInsets >= 0`, `want Size`에 대해 `c2 := pad.Shrink(c.CapW(limit))`는 항상 `0 <= c2.Min <= c2.Max`를 만족하며, `sz := c.Constrain(want)`는 예외 없이 `c.MinW <= sz.W <= c.MaxW && c.MinH <= sz.H <= c.MaxH`를 만족한다.
- **불변식 2 (`FuzzStretchRespectsMaxWidth`)**: 유한 교차축 폭 `W`를 가진 `Column(...).Stretch()`(또는 `.StretchCenter()`) 아래 임의 투명 래퍼(`If`/`Component`)로 감싼 `Box(child).MaxWidth(Px(M))`의 최종 폭은 항상 정확히 `min(W, M)`이며, `Box.Border(B, col)`와 `Pad(P)`가 설정된 경우 자식 `Rect`는 항상 부모 `Box` 경계로부터 최소 `B + P` 안쪽에 위치한다.
