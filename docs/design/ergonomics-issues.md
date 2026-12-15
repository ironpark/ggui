# GGUI 사용자 실수 유발 및 사용성 디자인 문제 목록

기준 커밋 `00e7e71` · [공개 API 규칙](../api-conventions.md) · [반응성](../reactivity.md) · [레이아웃](../layout.md) · [스타일링](../styling.md)

이 문서는 `ggui` 프레임워크 사용자가 실수하기 쉽거나(footgun) 사용하기 어려운 API·아키텍처 수준의 디자인 문제를 코드 근거와 함께 정리한다. 임시 우회책이 아니라 근본적인 구조 개선과 브레이킹 체인지를 포함한 해결안을 도출하기 위한 입력 문서다.

---

## 1. 반응성(Reactivity)과 소유권(Owner)

### R-1. 빌더 내부의 무경고 스냅샷 읽기와 추적 비대칭
- **근거**: `widget.go:78-103`, `internal/reactive/signal.go:172-174, 351-364`, `internal/reactive/origin_debug.go:56-60`, `internal/reactive/origin_release.go:17`
- **문제**: `App` 루트, `Component`, `View`, `If`, `Keyed`, `Each`의 빌더는 untracked(`reactive.Build`)로 실행된다. 안에서 `sig.Get()`을 읽으면 최초 스냅샷만 취하고 이후 갱신되지 않는다. 반면 `Reactive`는 내부를 추적하고 `View(r, build)`는 `r`만 추적한다. 기본 빌드에서는 경고가 전혀 없고 `-tags ggui_debug`에서도 `log.Printf` 1회 출력에 그친다.

### R-2. 구독 API 4분할과 `Watch`의 숨겨진 추적 함정
- **근거**: `internal/reactive/owner.go:205-216, 223-245`, `widget.go:224-235`
- **문제**: `Effect` / `Watch` / `Observe` / `Follow`가 실행 시점(즉시 vs 지연), 페이즈(레이아웃 전 vs 후), Owner 필수 여부, 콜백 추적 여부가 제각각이다. 특히 `Watch(src, fn)`은 `Effect(func() Cleanup { fn(src.Get()); return nil })`로 구현되어 `fn`을 `Untrack`하지 않으므로(`Follow`는 `UntrackDo` 사용), `fn` 내부에서 다른 시그널을 읽으면 의도치 않게 구독되어 재실행되거나 `ErrCycle`을 유발한다.

### R-3. Owner·Loop 요구사항의 불일치(패닉 vs 조용한 누수) 및 Eager/Lazy 분열
- **근거**: `internal/reactive/owner.go:243-260, 380-384`, `reactivity.go:651-655, 837-841`, `loop.go:320-324`, `anim.go:279, 296, 433, 447`, `internal/reactive/store.go:79-90`, `widget.go:58-116`
- **문제**:
  - `Effect`, `Watch`, `OnCleanup`, `TweenOf`, `SpringOf`는 Owner 밖에서 패닉한다.
  - `Resource`, `Debounced`, `UIThread`는 `ggui.Root(...)` 안에서도 프레임 루프 부재로 패닉한다.
  - `Derived`, `Map`, `Sprintf`, `Observe`, `SelectBind`, `Tween`, `Spring` 등은 Owner 밖에서 조용히 전역 `Base`에 붙어 영구 누수되며, `SelectBind`는 `Dispose()`조차 없다.
  - `Component`/`If`/`Keyed`는 첫 `Layout`까지 생성을 지연(lazy)하지만 `View`/`ViewOf`/`Reactive`는 생성 시 즉시 실행(eager)해, 빌더 밖에서 구성하면 누수되거나 패닉한다.

### R-4. `Textf` / `Sprintf`의 숨겨진 `AnyReader`(`GetAny()`) 제약
- **근거**: `reactivity.go:48-56, 251-289`, `internal/reactive/signal.go:51-68`, `internal/reactive/store.go:83-90`, `timeline.go:294-307`, `widget/text.go:232-244`
- **문제**: `Textf`와 `Sprintf`는 `Readable[T]`가 아니라 `interface{ GetAny() any }`만 언래핑한다. 내장 타입인 `ggui.Bind`, `ggui.Controlled`, `ggui.SelectBind`, `ggui.Resource`, `Timeline.Interval`/`Stagger`, `ggui.Interpolate`와 사용자 정의 `Readable[T]`가 `GetAny()`를 구현하지 않아, 포맷 인자로 넘기면 컴파일은 되지만 구조체/포인터 문자열이 출력되고 갱신되지 않는다. typed-nil `StateValue`는 `Layout` 중 패닉한다.

### R-5. Go 타입·비교·스레드 안전성 함정
- **근거**: `internal/reactive/store.go:30-50`, `internal/reactive/lens.go:31-39`, `internal/reactive/signal.go:113-156`, `internal/reactive/thread_release.go:16-24`, `internal/reactive/thread_debug.go:12-16`, `internal/reactive/scope.go:46-72`, `anim.go:266-267, 392`, `reactivity.go:542-589, 798-804`
- **문제**:
  - `NewStore[M]`의 `Update(func(M))`가 값 타입 구조체 `M`을 받아도 컴파일되며 수정이 복사본에 적용된 뒤 조용히 버려진다.
  - 포인터 상태(`State(&Form{})`)에 `Field` 렌즈를 쓰면 제자리 수정 후 `oldPtr == newPtr` 판정으로 변경 알림이 드롭된다.
  - `safeComparable`은 인터페이스·슬라이스·맵을 포함한 타입에서 `false`를 반환해 `Equal` 미구현 시 매번 과잉 알림한다. 반면 `ComparableEqual`은 `a.Equal(b)` 호출 시 `b == nil`을 방어하지 않아 포인터 리시버 `Equal`이 패닉할 수 있다.
  - `Tween(0, d)` / `Spring(0)`은 정수 리터럴로 `T = int`가 추론되어 보간이 절삭·스냅된다.
  - UI 스레드 검사는 기본 빌드에서 no-op이며, `StateValue.mu`는 값만 보호하고 dirty 전파는 보호하지 않는다. `scopes sync.Map`은 종료된 고루틴 엔트리를 영구 보관한다. `ggui.Async`는 컴포넌트 언마운트 시 취소를 지원하지 않는다.

### R-6. `Remember` / `Keep` / `Config.Remember` 명명 혼선 및 `Remember` 키 충돌
- **근거**: `reactivity.go:353-379`, `internal/reactive/keep.go:39`, `window_config.go:43`
- **문제**: 서로 무관한 세 메커니즘(리빌드 간 메모리 상태, `ggui dev` 재시작 간 JSON 유지, 디스크 창 위치 저장)이 `Remember`/`Keep` 이름을 공유한다. `ggui.Remember(key, init)`는 빌더 밖에서 조용히 상태를 잊고, 같은 `Component` 안의 여러 `View`가 동일 `(key, type)` 네임스페이스를 공유해 서로 덮어쓴다.

---

## 2. 레이아웃과 위젯 트리

### L-1. Unbounded `Scroll`이 스크롤과 `EachKeyed` 가상화를 동시에 파괴
- **근거**: `widget/scroll.go:369-389, 454-462`, `widget/internal/virtual/virtual.go:25-27`, `widget/each.go:708-721`, `widget/popup.go:526, 550`
- **문제**: `Column` 안에 `Expanded` 없이 `Scroll`을 넣거나 `Scroll`을 중첩하면 `MaxH == Unbounded`가 전달되어 스크롤이 무력화되고 `vp.Extent = +Inf`로 전파된다. 그 결과 `EachKeyed` 가상화가 해제되어 수만 개 행이 한 번에 마운트된다. 특히 `Popup`은 열릴 때 자연 크기 측정을 위해 항상 `MaxH: Unbounded` 패스를 실행하므로, 높이 제한 없는 `Popup(Scroll(EachKeyed(...)))`는 열 때마다 가상화가 깨진다.

### L-2. `Align` / `Center`의 탐욕적 확장으로 형제 위젯 0px 압사
- **근거**: `layout/containers.go:193-206`, `layout/flow.go:151-152`
- **문제**: `Align`/`Center`가 bounded 축을 기본으로 100% 점유해, `Column(widget.Center(header), body)`에서 뒤 형제 `body`가 경고 없이 0px로 찌그러진다(`.ShrinkHeight()` 호출 필수).

### L-3. `Expanded` / `Spacer` / `Shrinkable` / `Positioned`의 직계 자식 제약
- **근거**: `widget/layout.go:174, 458-480, 525-534`
- **문제**: 부모가 `child.(*FlexWidget)` / `child.(*PositionedWidget)` 직접 타입 단언에 의존해, `ggui.If`/`View`/`Padding`/`Opacity`/`Tap` 등 어떤 래퍼로라도 감싸면 조용히 일반 자식으로 격하된다. `Positioned`와 `Shrinkable`은 디버그 경고도 없다. `Expanded(ggui.If(false, ...))`는 `Vacant()`를 전파하지 않아 빈 슬롯과 `Gap`을 계속 점유한다.

### L-4. `Box` 크기 `0` 의미론, 테두리 겹침, `MaxWidth`와 `Stretch` 충돌, `Gap`/`Space` 순서 버그
- **근거**: `layout/containers.go:236-270`, `widget/box.go:212-265`, `widget/transition.go:782-789`, `widget/layout.go:164-169, 740-767, 819-839`, `layout/flow.go:129-153`
- **문제**:
  - `Box`에서 `Width`/`Height == 0`이 "미설정(자식에 맞춤)"을 뜻해 `BindWidth`가 0에 도달하면 자식 자연 크기로 튀어오른다.
  - `Box.Border`가 레이아웃 공간을 차지하지 않아 패딩이 작으면 자식과 겹친다.
  - `Column.Stretch()` 안에서 `Box.MaxWidth`가 `MinW = MaxW` 제약에 밀려 무시된다.
  - `Wrap.Space(2).RunGap(16)` / `Grid.Space(2).RowGap(16)`은 `space`를 지우지 않아 `RunGap`/`RowGap`을 조용히 무시한다.
  - `Presence`, `Reveal`, `EachKeyed`, `Cached`, `Opacity`, `Transform`, `Pointer`, `Focus` 등 다수 래퍼가 `Vacant()`를 전파하지 않아 `Row`/`Column`/`Wrap`에 유령 `Gap`이 남는다.
  - `Stack`의 유일한 non-positioned 자식이 `Vacant`가 되면 `Positioned` 자식이 부모 전체 크기로 팽창한다(`layout/containers.go:125-146`).

### L-5. `Key` vs `Keyed` 의미 반전 및 `EachKeyed` 운영 함정
- **근거**: `widget.go:193-214`, `interactive.go:151-159`, `canvas.go:990-1042`, `widget/reveal.go:58-74`, `widget/each.go:93-103, 125, 159, 180-191, 247-249, 547-570, 683, 763-774`, `widget/each_sticky.go:130`
- **문제**:
  - `ggui.Keyed`는 키 변경 시 서브트리를 **파괴·재생성**하고, `.Key(id)`는 리빌드 시 상태를 **보존·승계**하는 정반대 개념이다. `Reveal.Key`는 `Remember`로 다르게 구현되어 빌더 밖에서 동작하지 않으며, 비교 불가능 키는 경고 없이 승계를 끈다.
  - `EachKeyed`는 중복 키에서 프로세스 패닉, `Retain(0)` 기본값으로 인한 가상화 리스트 무한 메모리 누적, `it.Initial()` stale 함정, 비비교 구조체의 O(N) 과잉 알림, `ItemExtent`/`EstimatedExtent`와 `Transition`/`StickyHeaders` 간의 침묵 비활성화 문제가 있다.

### L-6. `nil` / typed-nil 자식 및 리더 검증 불일치
- **근거**: `widget/layout.go:266-279`, `widget/box.go:102-112`, `property/property.go:275-286`, `widget.go:98-142, 193-214`, `widget/each.go:115, 143`
- **문제**: `Column`/`Row`/`Stack`과 `BindX`/`TextOf`는 생성 시 즉시 검증하지만, `Box`, 단일 자식 래퍼 전부, `View`/`If`/`Keyed`/`EachKeyed`/`Reveal`/`Presence`는 `nil`을 조용히 받아들였다가 `Layout` 시점 raw nil-deref로 죽는다. `Box(child ...Widget)`는 가변 인자지만 2개 이상 넘기면 런타임 패닉한다.

---

## 3. 마운트 후 변경(Mutation)과 리페인트·캐시 모델

### M-1. Paint-only 세터가 실제 창에서 갱신되지 않음 (`Probe`에서는 숨겨짐)
- **근거**: `widget/box.go:123-174`, `widget/text.go:256-262`, `widget/scroll.go:147-159`, `window_draw.go:67-77`, `window_frame.go:145-160`, `probe.go:112`, `docs/layout.md:43-46`
- **문제**: `Box.Fill`/`Border`/`Radius`/`Shadow`/`Gradient`/`Clip`, `Text.Color`, `Scroll.FadeEdges` 등이 마운트 후 변경 시 `props.Changed()`나 리페인트 요청을 하지 않는다. `App.Post`/`OnFrame`에서는 `Window.skipFrame`이 프레임을 건너뛰고, 다른 위젯의 클릭 핸들러에서는 `damageReach(48px)` 밖이라 부분 리페인트에서 누락된다. `Probe`는 항상 전체 프레임을 그리므로 테스트를 통과한다. `ui`의 `Dialog.Title`, `Sheet.Title`, `CardHeader.Action`, `InputGroup`, `chart.Horizontal`, `chat.Message`/`Bubble` 일부 세터도 `props.Changed()`를 누락했다.

### M-2. 5갈래 무효화 API와 마운트 후 구조 세터 방어 불일치
- **근거**: `widget.go:155-168, 338, 594-643, 800-829`, `boundary.go:153-210`, `input.go:980-995`, `widget/scroll.go:105, 141`, `widget/within.go:35, 104`
- **문제**: `Invalidate(env)` / `Relayout(env)` / `Component.Invalidate()` / `Window.Repaint()` / `RepaintAll()`의 적용 시점과 부작용이 복잡하게 얽혀 있다(`Layout` 내 `Relayout`/`comp.Invalidate` 증발, 입력 핸들러 밖 `RepaintAll` 무시 등). 또한 `If`/`Each`만 마운트 후 구조 세터 호출 시 패닉하고 `Scroll.Horizontal`/`Within.OnHover`/`Popup.*` 등은 조용히 깨진다.

### M-3. 위젯 인스턴스 재사용 무경고 파괴
- **근거**: `widget.go:552, 621`, `boundary.go:61-66`, `widget/layout.go:113-114`, `hitregion.go:293-298`
- **문제**: 위젯이 프레임별 레이아웃·히트·캐시 상태를 내부 가변 필드에 보유해, 한 위젯 인스턴스를 두 슬롯에 재사용하면 경고 없이 첫 번째 슬롯의 레이아웃과 히트 트리가 파괴된다.

---

## 4. 테마(`ui/theme`)와 환경(`Env`)

### T-1. 공유 가변 `*theme.Theme` 포인터와 캐시 오염·무효화 스킵
- **근거**: `ui/theme/environment.go:14, 41-55, 102`, `ui/theme/theme.go:150-165`, `ui/theme/config.go:307-334`
- **문제**: `theme.Use()`와 `theme.Of(env)`가 공유 가변 `*theme.Theme` 포인터를 반환한다. `.Clone()` 없이 수정하면 전역 싱글톤이 오염될 뿐 아니라, `Theme.Equal`의 `if t == other { return true }` 단락 때문에 `theme.Set(t)`가 `sameTheme == true`로 판단해 리페인트·재레이아웃 무효화까지 건너뛴다. `t.Menu()` 역시 프로세스 전역 `invertedMenus` 포인터를 노출하며 `Clone()`이 이를 얕게 복사한다.

### T-2. `theme.Override`의 시그널 미추적 및 `theme.init()`의 고루틴 국한 부작용
- **근거**: `ui/theme/environment.go:27-29, 195-207`, `environment.go:116-146`, `loop.go:731-812`
- **문제**:
  - `theme.Override(fn, child)`가 부모 테마 포인터만 캐시 키로 써서, `fn` 안에서 읽은 반응형 시그널 변경을 영원히 무시한다.
  - `ui/theme`의 `init()`이 `init` 고루틴의 `Base` 월드에만 기본 테마를 설치해, `t.Parallel()` 서브테스트나 다른 고루틴에서 만든 `Probe`/`App`은 무테마 기본값으로 떨어진다.
  - `theme.Set(t)`(전역 상태 변경)와 `(*Theme).Set(k, v)`(불변 copy-on-write 빌더)가 이름이 충돌한다.
  - `resolveInPlace()`가 `0`인 파생 radius(`RadiusLg` 등)를 "미설정"으로 간주해 덮어쓰므로, 컨트롤은 둥글게 두고 카드만 각지게(`RadiusLg = 0`) 만들 수 없다(`ui/theme/theme.go:489-490, 523-531`).

### T-3. `Use` / `Current` / `Lookup` 규약 위반과 `Env` 비대칭
- **근거**: `docs/api-conventions.md:62`, `environment.go:138, 177-186, 356-359, 624-628, 846-884`, `app.go:992, 1103-1146`
- **문제**:
  - 규약은 `CurrentX`가 비구독이라고 명시하지만 `CurrentEnv()`는 레이아웃/페인트 밖에서 구독한다.
  - `CurrentHost()`/`CurrentWindow()`는 컨텍스트 밖 패닉(후자는 `Probe`에서 `nil`), `CurrentScale()`/`CurrentScope()`/`CurrentClipboard()`는 기본값 반환으로 일관성이 없다. `LookupWindow()`도 없다.
  - `UseEnv()`/`theme.Use()`는 서브트리 `Provide`를 무시하고 루트만 읽는다. `TextStyle.Italic`과 `InputDisabledKey`는 누적 OR이라 하위에서 끌 수 없다. 비비교 값을 `Env.With`에 넣으면 매 프레임 `env.rev`가 증가해 `CachedWidget`이 무력화된다.

### T-4. 반응형 스타일 바인딩 부족으로 인한 전체 위젯 리빌드 강제
- **근거**: `examples/router/main.go:71-72`, `examples/sqlite/view.go:144-185`, `examples/gallery/main.go:62-73`, `widget/box.go:213-247`, `widget/transition.go:647-654`
- **문제**: `ui.Button` variant나 `widget.Box` fill/border/radius/padding, `widget.Text` color/size 등에 `Bind*`가 없어, 상태에 따라 스타일만 바꿀 때도 `ggui.If`/`ggui.View`로 위젯 전체를 파괴·재생성하게 된다. 반대로 루트에서 `theme.Use()`를 읽으면 테마 전환마다 트리 전체가 초기화되어 상태 있는 컨트롤을 빌더 밖으로 호이스팅해야 한다. `AnimatedBoxWidget`은 `BorderWidth` 없이 `Border(w, c)`와 `BindBorderColor`만 있어 호출 순서에 따라 바인딩이 끊긴다.

---

## 5. `ui` 컴포넌트 API와 `widget` 경계

### U-1. `*Item` 계열의 값 타입 vs 포인터 타입 혼재
- **근거**: `ui/command.go:30-61`, `ui/sidebar.go:123-187`, `ui/accordion.go:24-40`, `ui/tabs.go:78-104`, `ui/toast.go:99-139`, `ui/table.go:33-76` vs `ui/menu_item.go:112-140`, `ui/navigationmenu.go:110-120`, `ui/carousel.go:25-38`, `ui/editortab.go`
- **문제**: 동일한 `*Item` 명명 패턴인데 절반은 값 타입(변수에 `x.Disabled(true)` 호출 후 재대입 안 하면 조용히 소실, `BindDisabled` 미지원), 절반은 포인터 타입(제자리 변경 + `BindDisabled`/`Key`/`Name` 지원)이다.

### U-2. `ui.InputGroup` 타입 안전성 결여와 addon 변조, `ui` vs `widget` 경계 혼란
- **근거**: `ui/inputgroup.go:15-17, 52, 107-127`, `ui/label.go:23`, `ui/text.go:29-69`, `ui/card.go:35-63`, `ui/popover.go:35-57`
- **문제**:
  - `ui.InputGroup(input ggui.Widget)`에 `ui.TextField`를 넣으면 컴파일은 되지만 이중 테두리·포커스링으로 깨진다(맨 `widget.TextInput`만 허용). addon으로 넘긴 `ButtonPrimary`를 몰래 `ButtonGhost`+`ExtraSmall`로 변조한다.
  - `ui.Card`는 `Width`/`Height`/`Size`/`MaxWidth`가 없어 크기 지정에 `widget.Box` 래핑이 필요하다. `ui.Label`은 `theme.Label` 텍스트 스타일이 아니라 인터랙티브 폼 라벨이다. `ui.PopoverWith`는 내부를 `ButtonWidget`으로 감싸 `ui.Button`을 넘기면 중첩 버튼이 된다.

### U-3. 컨트롤 간 시그니처 불일치 (`Icon`, `Invalid`, `nil` 바인딩, 단방향 bool, `Position/Side`)
- **근거**: `ui/card.go:598`, `ui/button.go:223`, `ui/menu_item.go:112`, `ui/togglegroup.go:196`, `ui/textfield.go:184`, `ui/select.go:233`, `ui/slider.go:34`, `ui/rangeslider.go:39`, `ui/combobox.go:57, 175-182`, `ui/combobox_chips.go:59`, `ui/sheet.go:228-253`, `ui/field.go:82-130`, `ui/breadcrumb.go:84-90`
- **문제**:
  - `.Icon(...)`이 `icons.Role` / `*icons.Widget` / `ggui.Widget` / `func(T) *icons.Widget` 4가지로 제각각이다.
  - `.Invalid`/`BindInvalid`가 `TextField`/`Combobox`/`NumberInput`/`DatePicker`에 없다.
  - `nil` 바인딩이 `RangeSlider`/`ComboboxMultiple`/`Calendar`에서는 즉시 패닉, `Slider`/`Combobox`/`Checkbox`/`Switch`/`Select`/`Tabs`/`Dialog`/`Sheet`/`AlertDialog`/`Progress`에서는 `Layout`/`Paint` 시점 raw nil-deref다.
  - 0-인자 단방향 bool 세터(`.Small()`, `.Clip()`, `.Ghost()`, `.Compact()`, `.Multiple()`)와 `bool` 인자 세터(`.Dismissible(bool)`, `.Native(bool)`)가 임의로 섞여 있다.
  - `Combobox.ClearButton(true)`는 제로값 `T`를 써서 유효한 `0`/enum 값과 충돌한다. `Field.Error`와 `Field.Errors`는 last-assignment-wins를 깨고 합쳐진다.

### U-4. 임베딩으로 깨지는 플루언트 체이닝
- **근거**: `ui/toggle.go:31, 65-123`, `ui/button.go:185-373`, `interactive.go:96-151`, `widget.go:98, 114`
- **문제**: `ToggleWidget`이 `*ButtonWidget`을 임베드해 `.Shortcut()`/`.Pad()`/`.Radius()` 호출 시 반환 타입이 `*ButtonWidget`으로 바뀌어 `.OnChange()`가 컴파일 에러가 나거나 `.Outline()`이 버튼 메서드로 전환된다. `Interactive` 임베딩 위젯들은 `void` 메서드(`BindName`, `SetInert` 등)가 그대로 승격되어 체이닝이 끊긴다.

### U-5. 단일 반환 타입의 무효 설정 허용
- **근거**: `ui/sheet.go:149-154, 549`, `ui/datepicker.go:45-67`, `ui/calendar.go:24-33`, `ui/menubar.go:52-57, 121`, `ui/chart/chart.go:141, 212-239`
- **문제**: `Drawer`가 `*SheetWidget`을 반환해 `.Left()` 호출 시 드로어가 조용히 비활성화되고, `DatePicker`/`DateRangePicker`, `Calendar*`, `chart.Widget`도 모드에 맞지 않는 세터가 컴파일되고 무시된다. `ui.Menubar`는 전달받은 `*MenuWidget`을 제자리 변조한다.

### U-6. 오버레이·토스트의 암묵적 트리 마운트 요구와 침묵 실패
- **근거**: `ui/toast.go:209, 237-251, 353-404`, `ui/modal.go:123-140`, `ui/tooltip.go:291`, `ui/hovercard.go:134`, `examples/workspace/view.go:11-43`
- **문제**: `Toaster`를 위젯 트리에 마운트하지 않아도 `Push()`가 정상 `ToastID`를 반환하고 경고도 없으며 만료도 `Paint`에 묶여 동작하지 않는다. 매번 `OnCleanup(toasts.Close)`와 루트 `Column`에 0크기 형제로 `Dialog`/`Sheet`/`Toaster`를 나열하는 패턴이 강제된다. `Tooltip`/`HoverCard`는 `.Key` 없이 `Anchor{Rect: r}`로 상태를 유지해 스크롤/이동 시 호버 상태가 초기화된다.

### U-7. `ui/table`, `ui/chart`, `ui/chat`의 마찰과 단위 불일치
- **근거**: `ui/table.go:85-87, 237-263`, `ui/datatable.go:123-125`, `examples/sqlite/view.go:372-440`, `ui/theme/tokens.go:64-67`, `ui/chart/chart.go:71-89, 190, 348-357`, `ui/chat/questionnaire.go:86, 167`, `ui/chat/trace.go:87-97, 136-138`, `ui/chat/bubble.go:118-131`
- **문제**:
  - `theme.ChartColor(i)`(0-based) vs `chart.Series.ColorIndex`(1-based); `chart.Angles`(도/반시계) vs `LinearGradient`(라디안/시계); `chart.Widget`에 `BindData` 부재(리빌드 시 입장 애니메이션 재실행).
  - `ui.Table`의 3가지 유사 선택 API(`BindSelected`/`BindSelection`/`BindSelectedRows`), 37px 고정 기본 행 높이로 인한 컨트롤 클리핑, 동적 스키마/수직 구분선 미지원(`examples/sqlite`에서 이중 `FromFuncs` 해킹 유발).
  - `chat.Questionnaire.SetItems` 비플루언트 `void`, `chat.Trace`의 지연된 레이아웃 시점 패닉.

---

## 6. 멀티 윈도우, 라우터, `i18n`, 플랫폼 API

### P-1. `App`의 메인 `*Window` 임베딩으로 인한 멀티 윈도우 생명주기 결함
- **근거**: `app.go:26-28, 108-110, 146, 222-291, 508-516, 813-850`, `loop.go:331-339, 440-445, 487-488`, `reactivity.go:799`, `menu.go:213-237`
- **문제**:
  - `app.Post`, `App.Setup` 내 `CurrentHost().Post`, `ggui.Async`가 메인 윈도우의 `frameLoop`에 바인딩되어, 보조 윈도우가 열려 있어도 **메인 윈도우가 닫히면 이후 작업이 모두 조용히 드롭**된다(`ggui.UIThread()`만 생존).
  - `App.SetDialogs`/`SetClipboard`는 메인 윈도우 전용, `App.SetKeychain`/`SetIdleMotion`은 앱 전역으로 스코프가 불일치한다.
  - `SingleInstance`/`GlobalShortcut`/`OnOpenURL` 콜백이 문서와 달리 포커스 윈도우가 아니라 `ws[0]`(또는 먼저 그린 창) 컨텍스트로 실행된다. `menuSelected`에는 포커스 전환 레이스 및 모든 창 닫힘 시 액션 드롭 문제가 있다.

### P-2. `Run()` 전/후 호출 순서 제약, 해제 불가 콜백, 크로스플랫폼 메뉴/트레이 갭
- **근거**: `app.go:122-124, 685-691, 710-714`, `window.go:169-220, 633-644, 913-991`, `app_hotkey.go:159-176`, `loop.go:163-236`, `ui/appmenubar.go:41-48`, `menu.go:374-499`, `window_placement.go:124-135`
- **문제**:
  - `App.GlobalShortcut`은 `Run()` 전 실패(`ErrNotRunning`), `HideToTray()`/`Window.Minimize`/`Focus`/`SetFullscreen`은 `Run()` 전 조용히 무시, `Window.Setup`은 오픈 후 호출해도 가드 없이 무시된다.
  - `OnQuitRequest`/`OnReopen`/`OnCloseRequest`/`OnFrame`/`OnKey`/`OnDrop`은 해제(unsubscribe) 불가 및 `OnCleanup` 미연동.
  - `ui.AppMenubar`가 Windows/Linux에서 `EditMenu` 포커스 디스패치를 우회하고 빈 서브메뉴를 일반 항목으로 렌더링하며, `App.Menu()`가 정적 슬라이스라 동적 메뉴 갱신이 반영되지 않는다.
  - `Window.start()`가 `restorePlacement` 전에 실행되어 초기 `build`가 복원 전 크기를 읽고, `AppID` 미설정 시 `Config.Title`을 설정 디렉토리명으로 써서 제목 변경 시 창 위치가 유실된다. `Window.Inspector(true)`가 사용자 `SetOverlay`를 덮어쓴다.

### P-3. OS Reduced Motion 미연동 및 애니메이션 불일치
- **근거**: `probe_ergonomics_test.go:184-190`, `app_syspref.go`, `anim.go:328-345, 477-503, 592-637`, `timeline.go:50, 143, 202-246`
- **문제**: `SystemReducedMotion()`이 `App`/`Probe`에서 `ReducedMotionKey`로 자동 연결되지 않는다. 또한 `TweenValue`, `SpringValue`, `Motion.MoveTo`/`Toggle`은 `ReducedMotionKey`를 아예 확인하지 않고, `TimelineValue`는 루트 `Env`만 확인한다. `Tween.Target()`/`Spring.Target()`/`Timeline.Running()`은 비반응형이며, `Repeat < 0` + `OnDone` 조합에서 시계 점프 시 무한에 가까운 동기 루프가 돈다.

### P-4. `router`의 사용성·안전성 함정
- **근거**: `router/router.go:70, 90-141, 216-218, 336-353`, `router/context.go:20-58, 85-105`, `router/tree.go:65, 180-244`, `docs/routing.md:455-486`
- **문제**:
  - `Env` 기반 `UseRouter`가 없어 모든 하위 컴포넌트에 `*Router`를 수동 전달해야 한다.
  - `r.Active("/")`가 항상 `true`이고 잘못된 URL에서 패닉한다.
  - `PageFunc`에서 `c.Query("q")`나 `c.Location()`을 직접 읽으면 초기값으로 고정된다(`NotFound` 동일).
  - `router.Redirect`가 `:param` 치환과 쿼리/프래그먼트 전달을 지원하지 않는다.
  - `*router.Target`이 `router.New`에서 인플레이스 변이되어 재사용 시 패닉하며, `Replace`와 쿼리 파라미터를 지원하지 않는다.
  - 경로 없는 두 `Layout("", ...)`이 각자의 `NotFound`를 가질 수 없다. `router.Browser`/`Hash`는 WASM 전용이라 크로스플랫폼 앱에 빌드 태그 보일러플레이트를 강제한다.

### P-5. `i18n`의 반응성·테스트 시계 단절
- **근거**: `i18n/message.go:18-28, 65, 100-104`, `i18n/formats.go:20-56, 88, 129, 218`, `i18n/localizer.go:113-126, 315-324`
- **문제**: `i18n.N`/`Bytes`/`Number`/`Date`/`Since`가 `Readable[T]`를 받지 않는다. `i18n.Message`의 `args`가 `*[]any`라 동일 인자도 `==`가 `false`다. `i18n.Since`가 `time.Now()`를 직접 써서 `Probe.Advance`와 단절되며 자동 갱신도 없다. `i18n.Provide`는 트리 밖(`Derived`, 메뉴, 토스트)에 도달하지 못한다.

---

## 7. 커스텀 위젯 프로토콜, 포커스, 테스트 및 정적 검증

### C-1. 커스텀 위젯의 암묵적 프로토콜 과부하
- **근거**: `examples/custom/dial.go:17-125`, `examples/custom/disclosure.go:15-33`, `interactive.go:82-252`, `canvas.go:269-274, 389-426, 477-484`, `property/property.go:71-85, 305`
- **문제**: `Widget` 인터페이스는 2메서드지만 실제로는 15개 이상의 선택적 인터페이스(`DragCapturer`, `TouchDragCapturer`, `KeyConsumer`, `ChordClaimer`, `TabStopper`, `Actor`, `Vacant`, `Baseliner` 등)와 수동 훅(`AutoKey`, `Sync`, `Hit`, `Layout`에서 `Env`/`theme` 캐싱, `Paint`에서 `rect` 캐싱)을 빠짐없이 맞춰야 한다. `dst.Paint(child, r)` 대신 `child.Paint(dst, r)`를 호출하면 경고 없이 damage·히트 트리·인스펙터가 깨진다.

### C-2. 클릭-포커스 모달/오버레이 관통 및 포커스 지연
- **근거**: `input.go:720`, `hitregion.go:321-323`, `focus.go:79-83`, `widget/popup.go:463, 469`, `core_ergonomics_test.go:209-211`, `router/lifetime_test.go:123-124`
- **문제**: `pointerDown`의 `in.setFocus(in.findKey(ev.pos))`가 불투명 `HitPointer` 오버레이나 `activeScope`를 무시해, 모달 scrim이나 비포커스 오버레이 카드를 클릭하면 그 뒤의 `TextField`에 포커스가 들어간다. 또한 `FocusTrap` 진입이나 라우트 이탈 후 포커스 재검증에 2프레임 또는 추가 입력 이벤트가 필요하다.

### C-3. `Probe` 테스트 함정과 정적 가드레일(`gglint`) 부재
- **근거**: `probe.go:159-171, 435-470`, `examples/router/main_test.go:34`, `examples/todo/main_test.go:16-20, 49-53`, `gglint.toml:1-42`, `go.mod:3`
- **문제**:
  - `Probe.Find`가 role 있는 활성 히트 영역만 검색해 일반 텍스트나 disabled 버튼에 대해 항상 `false`를 반환, 무의미한 통과 테스트(`examples/router/main_test.go:34`)를 유발한다. `Probe`는 기본 `Tight` 제약과 전체 페인트로 동작해 레이아웃·부분 리페인트 버그를 가린다.
  - `gglint.toml`에 ggui 전용 정적 분석기가 없어 핵심 오용(빌더 스냅샷 읽기, Owner 누수, UI 스레드 위반, 값 타입 `Store`, `child.Paint` 직접 호출 등)이 컴파일·린트 단계에서 전혀 걸러지지 않는다.
  - `go 1.27.0` 제네릭 메서드 의존성과 `runtime.g` 오프셋 스캐닝(`internal/reactive/goid`)으로 인한 도구체인·런타임 취약성도 존재한다.
