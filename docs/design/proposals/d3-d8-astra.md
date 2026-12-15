# D3–D8 독립 설계안

[D1 §5](../d1-synthesis.md)와 [D2 §5](../d2-synthesis.md)를 고정한다. 아래 코드는 Go 1.27 공개 시그니처 발췌와 사용 예다. 구현과 컴파일 검증은 범위 밖이다. 핵심 원칙은 **부모가 배치 정책을 소유하고, 선언값은 재사용하며, 실행 상태는 마운트마다 생성하는 것**이다. 컴파일 오류, 분석기 진단, 실행 중 검증을 구분한다.

## D3 · 정렬은 배정된 공간에서만, 스크롤은 유한한 뷰포트에서만 (L-1, L-2)

**선행 결정의 영향.** D2의 `lc.Measure`가 자식으로 들어가는 유일한 경로다. Align이 부모 종류를 추측할 필요가 없다. 정렬 좌표는 불변 설정이고 정렬에 쓸 여백은 제약으로 결정한다. D1의 반응형 자식이 사라지면 D2가 기록한 Absent를 기준으로 다시 배분한다.

```go
// widget
func Align(child ggui.Widget) AlignWidget
func Center(child ggui.Widget) AlignWidget
func (a AlignWidget) At(x, y float64) AlignWidget // 0..1, 기본 (.5,.5)
func Scroll(child ggui.Widget) ScrollWidget
func (s ScrollWidget) Horizontal() ScrollWidget
```

- Align은 각 축을 `[0, Max]`로 풀어 자식을 측정하고 자기 크기는 `clamp(child, Min, Max)`로 정한다. `lc.Place` 위치는 `(self-child)*fraction`이다. tight 루트에서는 화면 중앙, loose 축에서는 내용 크기다. Fill/Shrink 플래그 없이 한 축만 늘리려면 부모가 그 축을 tight로 준다(D4, D8).
- Flow는 유한한 주축에서 일반 자식에 `[0, max(0, Max−예약 gap−사용량)]`을 순서대로 준다. 긴 텍스트가 남은 폭에서 줄바꿈된다. 다음은 축소 가능 자식, 마지막은 남은 길이를 가중치로 나눈 tight 확장 자식이다. 무한 주축에서는 일반 자식의 자연 크기만 허용한다. 나눌 길이가 없는 확장은 슬롯 경로와 함께 계약 오류로 보고한다.
- **Scroll의 스크롤 축은 유한한 tight 크기를 요구한다.** 자식 측정 전에 검사하고 위반 시 모든 빌드에서 경로·축·교정법을 담은 계약 패닉을 낸다. 따라서 loose 잔여량을 먼저 먹을 수도 없다. 0 길이는 유효하며 가상 행을 만들지 않는다. 콘텐츠에만 주축 무한을 허용하고 가상화에는 별도의 유한한 실제 viewport를 전달한다. 같은 축 중첩은 내부에 명시적 높이가 있어야 한다.
- Popup은 배치 후보의 실제 가용 공간을 먼저 산출한다. 일반 팝업은 유한 loose로 측정하고, 목록용 `func (p PopupWidget) ViewportHeight(px float64) PopupWidget`은 선택한 쪽의 `min(px, room)`을 콘텐츠에 tight로 준다. 반대편을 고려할 때도 첫 측정 전에 방향을 확정한다. 무한 자연 크기 탐색을 삭제한다.

```go
// widget 패키지 이름을 w로 가져온 예
page := w.Column(w.Center(title)).Expanded(w.Scroll(rows)).Stretch()
bad := w.Column(w.Scroll(rows), footer) // 측정 시 loose 축 오류, 행 생성 전 중단
fixed := w.Column(w.Box(w.Scroll(rows)).Height(240), footer)
```

**비용과 검증.** 작은 목록도 뷰포트 길이를 정해야 한다. 내용에 맞출 짧은 메뉴는 일반 Column을 쓴다. (1) 높이 300, 제목 32, gap 8이면 본문은 260이다. 가로·세로 전치 후에도 같은 식이 성립해야 한다. (2) 팝업 방향·중첩·0·무한 제약을 퍼징한다. 잘못된 뷰포트에서 행 생성은 0회, 정상 고정 행 목록은 최초 마운트 수가 가시 행과 overscan 합 이하다.

## D4 · 부모의 값 메서드로 자식과 배치 정보를 함께 추가 (L-3)

**선행 결정의 영향.** D2의 불변 플루언트가 있으므로 별도 래퍼나 모든 자식의 타입 변환 없이도 부모가 계약을 표현할 수 있다. Blueprint에는 부모별 메타데이터를 넣지 않는다. D1의 If와 View는 슬롯의 내용만 결정한다.

```go
// widget
func Column(children ...ggui.Widget) ColumnWidget
func Row(children ...ggui.Widget) RowWidget
func Stack(children ...ggui.Widget) StackWidget
// RowWidget에도 동일하게 생성
func (c ColumnWidget) Add(children ...ggui.Widget) ColumnWidget
func (c ColumnWidget) Expanded(child ggui.Widget) ColumnWidget
func (c ColumnWidget) Flex(weight int, child ggui.Widget) ColumnWidget
func (c ColumnWidget) Shrinkable(child ggui.Widget) ColumnWidget
func (c ColumnWidget) Spacer() ColumnWidget
func (s StackWidget) Add(children ...ggui.Widget) StackWidget
func (s StackWidget) Positioned(at Insets, child ggui.Widget) StackWidget
type Insets struct { Left, Top, Right, Bottom layout.Length }
```

`Expanded(x)`은 `Flex(1,x)`, Spacer는 명시적으로 present인 빈 확장 칸이다. weight는 양수만 받는다. Insets에서 Auto는 미지정, Px(0)은 가장자리 고정이다. 양 끝이 지정되면 남은 길이를 0 이상으로 제한해 tight로 준다. Stack의 일반 자식이 모두 absent이면 기준 크기는 부모 Min이다. 위치 자식만으로 Max까지 커지지 않는다.

```go
base := w.Column(header)
page := base.Expanded(w.Box(ggui.If(show, func(b ggui.Build) ggui.Widget {
    return w.Scroll(rows)
})).Pad(8)).Add(footer)
scene := w.Stack(page).Positioned(w.Insets{Top: layout.Px(0)}, badge)
w.Stack(page).Expanded(badge) // 컴파일 오류
w.Column().Positioned(w.Insets{}, badge) // 컴파일 오류
base.Expanded(body) // discardedwidget 진단
```

생성자 입력 슬라이스는 복사한다. 체인은 역순 단일 연결 목록에 불변 블록을 O(1)에 붙이고 마운트에서 한 번 순서대로 펼쳐 각 레코드를 `m.Child`의 Slot과 짝짓는다. 같은 base에서 갈라진 선언 사이에 append 여유 용량을 공유하지 않는다. 중간 래퍼가 패딩을 더해도 가중치는 바깥 칸에 남는다.

**Absent 처리.** 우선 전원이 있다고 보고 D3 순서로 측정한다. absent 칸의 크기·가중치·gap을 제외해 영향받은 칸을 다시 측정하고 최종 기록만 배치에 쓴다. absent 칸도 구독을 유지한다. 같은 패스의 가시성은 할당 길이 0과 독립이어야 한다. 제약에 따라 구조를 바꾸는 Responsive는 분기에 상관없이 칸을 유지하려면 `lc.Present()`를 쓴다. 재측정 중 새로 사라진 칸은 이번 패스에서 계속 제외해 최대 N회 제거로 끝낸다.

**비용과 검증.** 혼합 목록은 체인이 길어지고 최악의 재측정은 O(N²)다. (1) 투명 래퍼 삽입 전후 rect와 baseline을 비교한다. (2) If(false) 칸이 있는 트리와 해당 칸을 삭제한 트리의 나머지 배치가 같고 다시 true로 바꾸면 원래 가중치가 복원돼야 한다.

## D5 · 한 번의 인자 분류와 읽는 위치별 평가 (R-4)

**선행 결정의 영향.** D1이 모든 Source에 비공개 `readAny`를 강제한다. 패키지 밖에서 그 메서드를 재구현할 수 없으므로 ggui가 포맷 인자를 만들고 평가한다. D2의 Text는 결과를 Layout에서 읽는다. 생성 시 구독이나 Build 포획은 없다.

```go
// ggui
type AnyVal interface { readAny(Read) any }
type Source[T any] interface {
    AnyVal
    read(Read) T
}
type FormatArgs struct { /* 비공개 불변 인자 목록 */ }
func Args(values ...any) FormatArgs
func (a FormatArgs) Resolve(r Read) []any
func Sprintf(format string, args ...any) Source[string]
// widget
func Textf(format string, args ...any) TextWidget
// i18n
type messageSource interface { ggui.Source[string] }
type Message struct { messageSource /* 내부 키와 문맥 생략 */ }
func T(key string, args ...any) Message
func NOf(n ggui.Source[int], one, other string, args ...any) Message
```

- `Textf`는 `TextOf(ggui.Sprintf(...))`로 구현한다. Args는 가변 인자를 복사하고 AnyVal과 리터럴로 한 번 분류한다. typed-nil AnyVal은 생성 시 인자 번호를 담아 패닉한다. 일반 nil은 fmt의 값이다. Resolve는 호출별 독립 버퍼에 각 AnyVal을 같은 Read로 한 단계만 푼다. 중첩 Message도 자체 평가 시 자기 인자를 푼다. 임의 구조체 내부를 탐색하지 않는다.
- Message는 비공개 인터페이스를 임베드해 Source 메서드를 승격하고 외부 필드 교체를 막는다. 생성자는 항상 유효한 Source를 채우며 제로 Message는 `func (m Message) ValidSource() bool`이 false를 반환한다. 공통 Source 검사기는 nil 검사 후 이 선택적 검사를 실행한다. 번역은 읽는 서브트리의 Localizer를 참조한다. 이를 위해 ggui에 `func Contextual[T any](fn func(Read, Env) T) Source[T]`를 두고 현재 읽기 경로의 Env를 전달한다. Sprintf 등 파생 연산도 문맥 의존 결과를 서로 다른 Env끼리 캐시 공유하지 않는다. Localizer의 언어 Source 변경을 추적한다. NOf는 n을 한 번 읽어 복수형 선택과 첫 인자에 같이 쓴다. T의 인자 없는 문장은 %를 그대로 둔다.
- `gguivet ggfmt`는 상수 포맷에서 Source[T]의 **T**로 동사·개수·인덱스·별표 폭을 검사한다. Formatter 구현과 정적 타입이 불명확한 any는 단정하지 않는다. 카탈로그 로딩 시 번역의 인자 인덱스와 요구 타입을 원문과 대조해 불일치 시 원문으로 복귀하고 진단한다.

```go
count := ggui.State(3)
label := i18n.NOf(count, "%d file", "%d files")
line := w.Textf("%s · %d", label, count)
bad := w.Textf("%s", count) // ggfmt 진단
badPlural := i18n.NOf(ggui.State("3"), "one", "many") // 컴파일 오류
```

**비용과 검증.** 이종 `...any`의 동적 포맷은 컴파일 보장이 없고 fmt의 오류 표기를 유지한다. (1) Bind·Resource·Timeline 등 모든 Source 계열의 결과를 직접 `r.Get`한 fmt 결과와 대조한다. (2) 동일 line을 두 언어 하위 트리에 동시 마운트하고 언어 하나만 전환한다. 번역 누출이 없고 마지막 해제 후 상류 구독이 0이어야 한다.

## D6 · 상호작용 항목은 불변 값 플루언트로 통일 (U-1)

**선행 결정의 영향.** D2가 코드 생성과 결과 폐기 검출 비용을 이미 부담한다. 항목은 Widget처럼 설정하되 Blueprint를 구현하지 않는다. 필수 인자·액션을 생성자에서 받고 선택 속성마다 하나의 저장칸을 둔다. D1의 Action과 Source를 그대로 담는다.

```go
// ui
type CommandEntry struct { /* 비공개 필드 */ }
func CommandItem(label string, run ggui.Action) CommandEntry
func (e CommandEntry) Disabled(v bool) CommandEntry
func (e CommandEntry) BindDisabled(v ggui.Source[bool]) CommandEntry
func (e CommandEntry) Key(k string) CommandEntry
func (e CommandEntry) Name(v string) CommandEntry
func (e CommandEntry) BindName(v ggui.Source[string]) CommandEntry
func Command(entries ...CommandEntry) CommandWidget
```

MenuItem·TabItem 등도 각 컨테이너 전용 구체 값 타입을 반환한다. 구분선처럼 액션이 없는 종류는 별도 생성자로 만든다. 생성 시 nil 액션·typed-nil 바인딩을 거절하고 컨테이너가 입력을 복사하며 제로 항목과 중복 명시 키를 검사한다. Key는 형제 내 정체성이므로 BindKey는 없다. 내부적으로 Disabled와 BindDisabled가 같은 Prop을 교체한다. 활성화 직전 UI에서 최신 비활성 여부를 확인해 이전 프레임의 단축키 입력도 차단한다.

```go
save := ui.CommandItem("저장", saved.SetTo(true)).Key("save")
menu := ui.Command(save.BindDisabled(busy))
preview := ui.Command(save.Disabled(true))
save.Disabled(true) // discardedwidget 진단
w.Column(save)      // 컴파일 오류, Blueprint 없음
```

**비용과 검증.** 공개 리터럴은 정적 데이터에 간편하지만 선택 bool과 바인딩을 함께 표현하려면 Const 래핑이나 필드 간 우선순위가 필요하다. 항목도 `gguigen`의 생성 대상에 등록하고 Widget 제약이 없는 속성별 `fluent[W]` 단언과 생성된 순수 메서드 목록을 공유한다. 이름만 같은 사용자 메서드는 검사하지 않는다. (1) 서로 다른 파생 항목과 원본의 동작 독립성을 확인한다. (2) 정적·동적 세터 순서를 퍼징해 마지막 설정만 작동하고 교체된 Source에는 구독이 남지 않는지 검사한다.

## D7 · 창이 그리는 레이어, 호출 위치가 소유하는 수명 (U-6)

**선행 결정의 영향.** D1 Build는 지속 선언을 등록하고 UI는 일회성 이벤트를 발행한다. D2의 마운트 정체성으로 창과 논리 부모를 찾을 수 있다. Window와 Probe에 같은 내장 호스트를 두고, ui 패키지의 Dialog·Sheet는 선언형, 토스트는 이벤트형으로 진입점을 구분한다.

```go
// ui
type Modal struct { /* 열림 Source, 닫기 Action, 내용 Widget, 종류 */ }
func Dialog(open ggui.Source[bool], close ggui.Action, body ggui.Widget) Modal
func Sheet(open ggui.Source[bool], close ggui.Action, body ggui.Widget) Modal
func (d Modal) Title(text string) Modal
func Present(b ggui.Build, dialogs ...Modal)
func Notify(u ggui.UI, text string, ttl time.Duration) (ToastID, error)
func Dismiss(u ggui.UI, id ToastID) bool
```

```go
func editor(b ggui.Build) ggui.Widget {
    open := ggui.State(false)
    ui.Present(b, ui.Dialog(open, open.SetTo(false),
        ui.Button("완료", open.SetTo(false))).Title("편집"))
    return ui.Button("열기", open.SetTo(true))
}
func saved(u ggui.UI) {
    if _, err := ui.Notify(u, "저장됨", 3*time.Second); err != nil {
        log.Print(err)
    }
}
// w.Column(ui.Dialog(open, closeAction, body))  // 컴파일 오류
// ui.Notify(b, "완료", time.Second)             // 컴파일 오류
```

- 코어에 ui 의존성을 만들지 않는다. ggui의 `func (b Build) Portal(visible Source[bool], content Widget)`이 논리 자식용 별도 슬롯을 예약한다. Present가 각 Modal을 scrim과 본문을 가진 Widget으로 조립해 등록한다. `func (u UI) ShowToast(content Widget, ttl time.Duration) (ToastID, error)`는 같은 호스트에 일회성 슬롯을 요청한다. ui.ToastID는 코어 타입 별칭이다. 등록 시점의 Build나 UI 자체를 보관하지 않는다.
- 슬롯 키는 창·소유 마운트·포털 전용 순번으로 정한다. 일반 레이아웃과 gap에는 들어가지 않는다. 가시성은 소유 경계에서 관찰하고 false→true 때만 본문을 마운트한다. 논리 부모의 **현재 Env**를 따라 테마와 번역이 갱신된다. 시각적 제약·클립은 창 기준이다. Esc와 바깥 클릭은 최상단 모달의 닫기 Action만 호출한다. 실제 닫힘은 Source가 결정하며 닫힌 뒤 유효한 이전 포커스를 복원한다. 히트·포커스 탐색은 같은 모달 경계에서 멈춘다.
- Notify는 이벤트의 소유 마운트 또는 창 루트에 귀속한다. 창이 특정되지 않는 App.Port 콜백이면 `ErrNoWindow`와 무효 ID를 반환한다. ttl은 양수만 허용한다. 호스트가 Clock 만료 시점을 예약하므로 Paint가 없어도 만료한다. 닫기·만료·소유자 제거·창 종료는 같은 멱등 제거 경로를 거친다. 재사용된 슬롯의 오래된 ID는 세대 검사로 거절한다. Tooltip/HoverCard도 마운트 ID를 키로 쓰고 Rect는 위치 계산에만 쓴다.

**비용과 검증.** 일회성 모달에도 열림 상태가 필요하지만 라우트 이탈 시 별도 Close가 필요 없다. (1) 두 창에 같은 선언을 놓고 중첩 모달 열기·Esc·이탈을 섞어 다른 창의 포커스·입력에 영향이 없는지 본다. (2) 가짜 시계로 Paint 없이 만료·Dismiss·창 종료 순서를 퍼징해 제거 1회와 잔여 타이머·구독 0을 검증한다.

## D8 · Stretch를 유지하고 제한 폭은 별도 배치 영역으로 표현 (L-4)

**선행 결정의 영향.** D2의 측정 기록은 부모가 실제로 준 Constraints를 만족해야 한다. D3 Align이 이미 외곽 크기와 내용 크기를 분리한다. 이 경계를 재사용하면 Flow가 자식의 Box 설정을 역으로 검사할 이유가 없다.

```go
// layout
type Length struct { /* 지정 여부와 유한한 비음수 값 */ }
func Auto() Length // Length{}와 동일
func Px(v float64) Length
// widget
func (c ColumnWidget) Stretch() ColumnWidget
func (b BoxWidget) MaxWidth(px float64) BoxWidget
func (b BoxWidget) BindMaxWidth(px ggui.Source[float64]) BoxWidget
func (b BoxWidget) Width(px float64) BoxWidget
func (b BoxWidget) BindWidth(px ggui.Source[float64]) BoxWidget
func (b BoxWidget) AutoWidth() BoxWidget
```

숫자 세터는 내부적으로 Px로 변환한다. 미설정과 AutoWidth는 Auto, 0은 명시적 0이다. 음수·NaN·무한 픽셀은 거절한다. Box는 축마다 부모 `[lo,hi]`에 대해 `upper = clamp(localMax,lo,hi)`로 정한다(Auto 상한은 hi). 명시 폭은 `[lo,upper]`에 고정하고 Auto는 내용과 양쪽 border·padding을 합산해 같은 구간에 제한한다. 자식 제약은 확정한 구간의 양 끝에서 인셋을 차감하고 0에서 자른다. 따라서 고정 높이 Box는 Scroll에 유한 tight 높이를 전달한다. 폭·테두리 두께는 Layout, 색은 Paint에서 읽는다.

```go
card := w.Box(form).MaxWidth(640)
page := w.Column(w.Center(card)).Stretch() // 폭 1000, 자연 폭 900 → 중앙 640
direct := w.Column(card).Stretch()         // 폭 1000 → 카드 1000, 충돌 진단
left := w.Column(w.Align(card).At(0, 0)).Stretch()
```

Stretch는 유한 교차축을 tight로 준다. 무한이면 자연 폭 중 최댓값을 구해 유한 tight로 재측정한다. 직접 배치에서 `localMax < lo`이면 부모 제약을 지키고 경로·실제 Min·요청 상한·Center 예시를 담은 진단을 같은 충돌 동안 한 번만 낸다. Center를 넣으면 바깥 칸은 1000이고 Box가 받는 범위는 0..1000이다. **640은 상한**이므로 자연 폭 320은 320으로 남는다. 항상 가능한 한 640을 쓰려면 Center 안에서 Width(640)을 지정한다. 배경·테두리·히트 영역도 안쪽 Box에 붙인다.

**비용과 검증.** 한 단계의 추가 슬롯을 감수해 별도 FillCross 모드와 예외 전파를 피한다. (1) 부모 폭 0·320·640·1000에서 직접 배치와 Center 배치의 rect·히트 영역을 대조한다. (2) 유효한 유한 Min과 유한 또는 무한 Max, Auto·Px(0)·인셋을 퍼징해 모든 반환 크기가 유한하고 `Min ≤ Size ≤ Max`인지, 느슨한 축에서 폭이 0으로 애니메이션될 때 자연 폭으로 튀지 않는지 검사한다.
