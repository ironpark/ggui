# GGUI 사용성·설계 문제 근본 해결안 (독립 검토 취합)

Fable·Astra·Carbon 독립 검토 취합 · 기준 커밋 `00e7e71` · [문제 목록](ergonomics-issues.md) · 원문: [Fable](proposals/fable.md) · [Astra](proposals/astra.md) · [Carbon](proposals/carbon.md)

이 문서는 [ergonomics-issues.md](ergonomics-issues.md)에 정리된 34개 디자인 문제(`R-1~R-6`, `L-1~L-6`, `M-1~M-3`, `T-1~T-4`, `U-1~U-7`, `P-1~P-5`, `C-1~C-3`)에 대해, [mako/AGENTS.md](../../../mako/AGENTS.md)의 5대 원칙(근본 원인 해결, 과감한 브레이킹 체인지 수용, Idiomatic Go, 기술 부채 최우선 해소, 의미 있는 불변식 테스트·퍼징)에 따라 **Fable**(`claude:fable`), **Astra**(`codex`), **Carbon**(`agy:carbon`) 세 에이전트가 서로 간섭 없이 독립 제안한 설계안을 비교·취합한 결과다.

---

## 1. 핵심 아키텍처 진단 (3/3 만장일치 5대 뿌리)

세 에이전트 모두 34개 증상이 개별 버그가 아니라 **5가지 구조적 부채**에서 파생된다고 독립적으로 동일하게 진단했다.

| 뿌리 축 | 코드상 실체 | 파생 문제 |
|---|---|---|
| **축 1. 고루틴 로컬 암묵 컨텍스트 & Eager/Lazy 분열** | `goid` 기반 `scope`/`Base`/`activeWorld`가 Owner·추적·큐·환경·시계를 한곳에 섞고, `View`/`Reactive`(eager)와 `Component`/`If`(lazy)가 분열됨 | `R-1, R-3, R-5, R-6, T-2, T-3, P-1, P-5, C-3` |
| **축 2. 단일 무효화 채널 & `Probe` 검증 경로 괴리** | `property.Owner`에 레이아웃 변경 채널만 있고 페인트 전용 무효화가 없으며, `Probe`는 항상 전체 페인트해 `skipFrame`/`drawPartial` 누락을 은폐함 | `M-1, M-2, T-1, T-4, C-3` |
| **축 3. 취약한 트리 합성 프로토콜 & 센티널 모호성** | `Widget.Layout`이 `Size`만 반환해 `Flex`/`Positioned`/`Vacant`/`Baseline`이 직계 단언·사이드채널로 새고, `0 == 미설정` 센티널이 곳곳에 혼재 | `L-1~L-6, M-3, C-1` |
| **축 4. 공유 가변 포인터·구조체 임베딩·단일 반환 타입** | 가변 `*theme.Theme` 공유 + `Equal` 포인터 단락, `ToggleWidget`/`Interactive` 임베딩 승격, 모드 무관 세터 노출, `*Item` 값/포인터 혼재 | `T-1, U-1~U-5, U-7, R-4, R-5` |
| **축 5. `App`의 메인 `*Window` 임베딩 & 트리 기생 오버레이** | `App` 수명과 메인 창 수명이 결합되어 메인 창 종료 시 앱 작업이 드롭되고, `Toaster`·모달이 0px 형제 마운트와 `Paint`에 기생 | `P-1, P-2, U-6, C-2` |

---

## 2. 문제 목록에 대한 반론 및 정정 사항

독립 코드 검증 과정에서 기존 [ergonomics-issues.md](ergonomics-issues.md)의 일부 진단에 대해 합리적인 반론과 정정이 제기되었다.

1. **`R-1` 빌더 자동 추적 금지 (3/3 일치)**: `Component`/`If`/`Keyed`/`Each`까지 자동 추적으로 바꾸면 시그널 읽기 하나로 로컬 상태와 서브트리가 매번 초기화되어 fine-grained reactivity가 무너진다. Once-run 빌더와 `Reactive` 구분을 유지하고, 비추적 빌더 내 직접 읽기를 차단(`Peek` 명시)하는 것이 정해다.
2. **`T-3` `InputDisabledKey` 누적 OR은 올바른 의미론 (Fable·Astra 일치)**: 부모 비활성화를 자식이 임의로 해제하는 것은 HTML `fieldset[disabled]` 원칙에도 어긋나며 위험하다. 강제 비활성(`Inert`)은 누적 OR을 유지하고, 시각적 `Disabled`와 분리하며 `TextStyle.Italic`만 3상태(`Inherit/Normal/Italic`)로 고친다.
3. **`R-5` `safeComparable`의 보수적 알림은 안전한 기본값 (Fable·Astra 일치)**: 비교 불가 타입에서 항상 알림하는 것은 정확성을 위한 건전한 기본값이며, 진짜 버그는 `ComparableEqual`의 `b == nil` 패닉이다.
4. **`C-3` `Probe`의 기본 `Tight` 제약은 `Window`와 동일 (Fable·Astra 지적)**: 실제 창 루트도 `Tight(size)`를 쓰므로(`loop.go:707`), 핵심 괴리는 "항상 전체 페인트(`skipFrame`/`drawPartial` 미검증)"와 단일 위젯 테스트용(`ProbeWidget` loose) vs 앱 루트 테스트용(`ProbeApp` tight) 분리 부재다. 또한 `WindowProbe`가 이미 존재하므로 `Probe`와 역할을 명확히 분담한다.
5. **`L-6` typed-nil 범위 정정 (Astra 지적)**: `widget.go:312`의 `normalizeChild`가 일부 경로에서 typed-nil을 정규화하므로 "전부 raw panic"은 과장이다. 누락된 단일 자식 래퍼와 동적 빌더 반환 검증을 통일하는 것이 정확한 범위다.
6. **`U-1`의 배경 정정 (Fable 지적)**: 값 타입 설명 객체(`CommandEntry` 등)는 `api-conventions.md`의 의도된 2분류였으나, 생성자 이름(`CommandItem` → `CommandEntry`) 불일치와 값 리시버 체이닝 결과 폐기 허용이 실제 결함이다.
7. **`C-3` Go 1.27 vs `goid` 분리 평가 (Fable·Astra·Carbon)**: Go 1.27 제네릭 메서드 의존은 툴체인 정책 선택이지만, `goid`의 `runtime.g` 스캐닝과 `scopes sync.Map` 무한 누적은 별개의 아키텍처 부채다.

---

## 3. 세 에이전트 만장일치 합의 해결안 (바로 채택 가능)

아래 항목들은 세 에이전트가 본질적으로 동일한 근본 해결 방향에 합의한 항목들이다.

### 3.1 반응성·소유권 (`R`)
- **`R-2` 구독 API 2원화**: 공개 구독 API를 **`Effect`(자동 추적, 레이아웃 후)**와 **`Watch`(명시 소스만 추적, 콜백 항상 `Untrack`, `Cleanup` 반환)** 2개로 통합. `Observe`와 `Follow`는 공개 API에서 제거(위젯 내부용으로 격리).
- **`R-3` 전 빌더 Lazy 마운트 & `Base` 런타임 폐기**: `View`/`ViewOf`/`Reactive`도 `Component`/`If`와 동일하게 첫 `Layout`(마운트) 시점에 구독을 시작하고, 고루틴 암묵 `Base` 영구 부착을 폐기한다. `Derived`는 구독자 없는 구간에서 상류 구독을 끊는 소유자 불필요(Ref-counted/Pull 검증) 모델로 전환해 Owner 밖 누수를 원천 제거한다.
- **`R-5` 타입·안전성 5종 수정**:
  - `Store` 값 모델 복사 수정 소실 차단 (`NewStore[M](*M)` + `Update(func(*M))` 또는 immutable `Update(func(M) M)`).
  - `ComparableEqual` 양쪽 `nil`/typed-nil 대칭 방어.
  - `Tween`/`Spring`을 `float64`/`Float`로 제약해 `Tween(0, d)` 정수 추론 차단(커스텀 보간은 `TweenWith`).
  - `StateValue.mu` 반쪽 락 폐기 및 모든 빌드에서 UI 스레드 접근 검증/직렬화, 종료된 고루틴의 `scopes` 엔트리 회수.
  - `Async`에 `context.Context` 전달 및 Owner 언마운트 시 자동 취소·`done` 실행 억제.
- **`R-6` 명명 분리**: `StateValue.Keep` → `DevKeep`/`DevPersist`, `Config.Remember` → `RestorePlacement`/`PlacementKey`.

### 3.2 레이아웃·위젯 트리 (`L`)
- **`L-1` `Popup` 유한 측정 & Unbounded `Scroll` 가상화 보호**: `Popup` 자연 크기 측정 시 `Unbounded` 대신 화면 가용 공간 상한(`max(room, other)`) 전달. 가상화 리스트가 `+Inf` 뷰포트에서 전 행을 마운트하는 경로를 불변식으로 차단.
- **`L-4` `Box` `0` vs `Auto`, `Border` 인셋, `Gap`/`Space` 단일화, `Stack` 빈 폴백**:
  - `Box` 치수에서 `Auto`(미설정)와 `0px`을 분리(`Length` 또는 `Optional[float64]`).
  - `Box.Border`를 CSS `border-box`처럼 인셋에 포함(공간 비점유 링은 `Outline`/`StrokeOverlay`로 분리).
  - `Gap`/`Space`/`RunGap`/`RowGap` 이중 필드를 축별 단일 필드로 통합해 last-assignment-wins 보장.
  - `Stack`의 non-positioned 자식이 모두 `Vacant`/`Absent`일 때 `Positioned` 자식이 부모 전체로 팽창하지 않도록 수정.
- **`L-5` `Keyed` 개명 & `EachKeyed` 정비**:
  - `ggui.Keyed` → `Remount`/`RemountOn`/`RecreateOn`으로 개명해 `.Key`/`.ID`(상태 보존)와 의미 반전 해소. 비교 불가 키는 생성 시 패닉.
  - `EachItem.Initial()` 삭제(불변 키는 `func(key K, it EachItem[T]) Widget`으로 전달).
  - 가상화 `Retain` 기본값을 무제한(`0`)에서 유한 LRU로 변경(무제한은 `RetainAll()` 명시).
  - `ItemExtent`/`EstimatedExtent`와 `Transition`/`StickyHeaders`의 상호 배타 조합을 별도 타입(`VirtualList`) 분리 또는 즉시 오류로 전환.
  - 중복 키 발생 시 프로세스 크래시 대신 결정적 격리 + 오류/진단 보고(테스트에서는 실패).
- **`L-6` `Box` 시그니처 분리 & 생성 시 `nil` 검증**: `Box(child Widget)` + `EmptyBox()`/`Blank()`로 분리하고 모든 래퍼·컨트롤 생성자에서 `nil`/typed-nil 즉시 패닉.

### 3.3 마운트·리페인트·테마·환경 (`M`, `T`)
- **`M-1` Layout vs Paint 2채널 무효화**: `property.Owner`가 `Layout`(측정/배치)과 `Paint`(픽셀/damage) 무효화를 분리해 `Box.Fill`/`BorderColor`/`Radius`/`Shadow`/`Gradient`/`Clip`, `Text.Color`, `Scroll.FadeEdges` 및 `ui` 누락 세터(`Dialog.Title`, `Sheet.Title`, `CardHeader.Action`, `InputGroup`, `chart.Horizontal`, `chat.*`)가 실제 창의 `skipFrame`과 부분 리페인트에서 누락되지 않게 한다.
- **`M-2` 무효화 API 축소 & 마운트 후 구조 세터 가드**: 5갈래 무효화 API를 `Owner`의 Layout/Paint 마킹과 `Window.Repaint()`로 압축(`RepaintAll` 폐기, `Layout` 중 호출은 다음 프레임 예약으로 일관화). 구조 세터는 마운트 후 호출 시 일관되게 패닉.
- **`T-1` 불변 `Theme` vs 편집용 `Tokens` 분리**: `theme.Of(env)`는 불변 핸들만 반환하고, 편집은 값 복사 `Tokens`/`Edit`/`Derive`를 거쳐 새 불변 `Theme`을 생성한다. `Menu()`의 전역 캐시 포인터 노출과 `Equal` 포인터 단락 오염이 근본 해소된다.
- **`T-2` `theme.init()` 제거 & `Override` 반응형 & `Radius = 0` 보존**: 고루틴 국한 `init()` 부작용을 제거하고, `theme.Set` vs `(*Theme).Set` 이름 충돌을 해소하며, `Override`의 시그널 의존성을 추적하고 `RadiusLg = 0`을 `Length`/`Optional`로 보존한다.
- **`T-3` `Env` 규약 일치**: `NewEnvKey[T comparable]` 제약(비비교 타입은 `NewEnvKeyFunc`), `CurrentEnv`의 비구독 보장(또는 제거), `LookupWindow` 추가, `TextStyle.Italic` 3상태화.
- **`T-4` 핵심 시각 프로퍼티 `Bind*` 확충**: `Box.BindFill`/`BindBorderColor`/`BindBorderWidth`/`BindRadius`/`BindPadding`, `Text.BindColor`/`BindSize`, `Button.BindVariant`, `AnimatedBox.BorderWidth` 분리.

### 3.4 `ui` 컴포넌트 (`U`)
- **`U-2` `InputGroup` 타입 안전화 & 무변조 스타일링**: `InputGroup`이 bare input 인터페이스만 받게 해 `ui.TextField` 전달을 컴파일 에러로 차단. Addon 버튼과 `Menubar`의 자식 인플레이스 변조를 제거하고 `Env` 기본값/전용 생성자로 전환. `ui.Label` → `FormLabel`/`FieldLabel`로 명명 분리, `PopoverWith`의 중첩 버튼 제거.
- **`U-3` 컨트롤 규격 통일**: `.Icon` 단일 타입 수용(`IconSource`/`IconSpec` 또는 `Role`/`Leading` 분리), 전 입력 컨트롤 `Invalid`/`BindInvalid` 지원, `nil` 바인딩 생성자 즉시 패닉, 토글 가능 속성은 `bool` 인자 통일(0-인자 단방향 금지), `Combobox` 클리어 제로값 충돌 해소(`Option[T]` 또는 `ClearTo(v)`), `Field.Error`/`Errors` 단일 슬롯화.
- **`U-4` 구조체 임베딩 제거**: `ToggleWidget`의 `*ButtonWidget` 임베딩과 컨트롤의 `Interactive` 공개 임베딩을 비공개 필드 합성으로 전환해 플루언트 체이닝 반환 타입 보존.
- **`U-5` 모드별 반환 타입 분리**: `*DrawerWidget`, `*DateRangePickerWidget`, Cartesian/Radial 차트를 전용 타입으로 분리해 무효 세터 컴파일 차단.
- **`U-6` `Toaster` 호스트 서비스화 & `Tooltip`/`HoverCard` 안정 ID**: `Toaster`를 Window/Host 내장 서비스로 승격하고 만료 타이머를 `Paint`가 아닌 `Clock`으로 구동. `Tooltip`/`HoverCard`의 `Rect` 기반 상태 유지를 안정 ID로 교체.
- **`U-7` 단위·테이블·채팅 정규화**: `ColorIndex` 0-based 통일, `ggui.Angle` 도입, `chart.BindData`, `Table` 선택 API 단일화 + 자동 행 높이 기본값 + `BindColumns`/수직 구분선 지원, `chat.Questionnaire` 플루언트화 및 `chat.Trace` 생성 시 검증.

### 3.5 플랫폼·라우터·`i18n`·입력 (`P`, `C`)
- **`P-1` `App`에서 `*Window` 임베딩 제거**: `App` 수명 큐(`App.Post`/앱 `Scope`)와 창 수명 큐(`Window.Post`)를 분리해 메인 창 종료 후에도 앱 작업·보조 창이 정상 동작. `Dialogs`/`Clipboard`/`Keychain`/`IdleMotion`을 "앱 기본값 + 창 재정의"로 통일. `SingleInstance`/`GlobalShortcut`/`OnOpenURL`/메뉴를 포커스 창 기준으로 일원화(창이 모두 닫혀도 앱 명령 실행).
- **`P-2` 생명주기 일관화**: `Run()` 전 설정(`GlobalShortcut`, 창 상태, `HideToTray`)을 선언적 상태/큐잉 또는 `WindowConfig`로 통합, `Window.Setup` 오픈 후 호출 차단, 모든 이벤트 리스너(`OnFrame`/`OnKey`/`OnDrop`/`OnCloseRequest`/`OnQuitRequest`/`OnReopen`)가 `Cleanup` 반환 또는 `Scope` 자동 해제. `restorePlacement`를 `start()` 이전으로 이동, `AppID`의 `Title` 폴백 제거, `Inspector`를 별도 오버레이 레이어로 분리, 동적 `BindMenu`와 Windows/Linux `AppMenubar`의 `EditMenu` 포커스 라우팅 통일.
- **`P-3` Reduced Motion 자동화 & `Timeline` 수정**: `SystemReducedMotion()`을 `App`/`Probe` 기본 `Env`에 자동 연결하고 `Tween`/`Spring`/`Motion`/`Timeline` 전 엔진이 준수. `Target()`/`Running()` 반응형화. `Repeat < 0` + 큰 `dt`를 O(1) 모듈러 연산으로 처리.
- **`P-4` `router` 정비**: `Env`를 통한 `router` 제공, `Active("/")` 정확/접두사 분리, `Context.Query`/`Location`을 `Readable`로 일원화, `Redirect`의 `:param` 치환 및 쿼리 보존, 불변 `Target`/`RouteID`로 다중 라우터 재사용 허용, 레이아웃 노드별 `NotFound`, 플랫폼 무관 `Browser`/`Hash`/`Auto` 히스토리.
- **`P-5` `i18n` 정비**: `NOf`/`BytesOf`/`NumberOf`/`DateOf`/`SinceOf` 반응형 변형, `Message.Equal` 구현, `Since`의 `ClockTime` + 경계 웨이크업 연동.
- **`C-2` 클릭-포커스 모달 차폐 & 동일 프레임 수렴**: `pointerDown`이 포인터-불투명 최상단 영역 아래나 활성 `FocusTrap` 외부의 `key` 영역에 포커스를 주지 않도록 단일 히트 경로로 통합. 페인트 직후 같은 프레임에서 트랩 진입/복귀 및 이탈 포커스 정리를 확정.

---

## 4. 핵심 설계 분기점 (8대 의사결정 매트릭스)

세 에이전트의 설계 철학 차이로 갈린 8개 핵심 지점이다. 구현 착수 전 방향을 확정해야 한다.

| # | 쟁점 | Fable (`claude:fable`) | Astra (`codex`) | Carbon (`agy:carbon`) | 종합 권고 / 결정 |
|---|---|---|---|---|---|
| **D1** | **실행 문맥 & `goid` 범위** (`R-1, R-3, T-3, C-3`) | **하이브리드**: 수명 있는 것만 명시적 `Scope` 인자(`Component(func(s Scope) W)`), `Derived`는 소유자 불필요, 빌더 내 `Get()`은 패닉. `goid`는 `listener`/`derivedDepth` 전용으로 축소 | **완전 명시적**: `Readable.Read(Tracker)` + `Scope` + `UIScope`. `goid`와 GLS를 100% 제거 | **암묵 문법 유지 + 하드 가드**: 기존 `Component(func() W)` 유지, `Base` 폐기, 빌더 내 `Get()` 즉시 패닉, 상시 UI 스레드 ID 검증 | **[확정 — 선택지 B]** ([d1-synthesis.md](d1-synthesis.md#5-최종-결정-adr-선택지-b-확정)): Astra의 문맥 수신자 역전(`Build`/`Read`/`UI`/`Port`, `r.Get`/`u.Set`) + Fable/Carbon의 무소유 파생(`s.Map`, 관찰 기반 `Derived`)·선언적 `Action` 헬퍼(`SetTo`/`AddBy`) + `Source` 내장 `AnyVal` 결합, `goid` 100% 제거. |
| **D2** | **위젯 선언 vs 마운트 노드 분리** (`M-3, C-1`) | 현행 `Widget` 유지 + `Layout() Measure` 확장 + `dst.Region(r, Handlers{...})` + `Owner` 프레임 스탬프 검사 + `//ggui:prop` codegen | **`WidgetSpec.Mount(ctx) Node` 전면 분리** (`Node.Measure(*LayoutContext, C)`, `ctx.Paint(slot, r)`로 `Node` 은닉) | 현행 `Widget` 유지 + `ChildWrapper`/`ControlBox` 합성 + 동일 프레임 중복 마운트 검사 | **[확정 — 선택지 1]** ([d2-synthesis.md](d2-synthesis.md#5-최종-결정-adr-선택지-1-확정)): Fable 코어(불변 값 `Widget`, `Slot`, `Layout`/`Paint` 컨텍스트 자동 유도 `Absent`/`Baseline`·2채널 무효화, `m.Handle(Handlers)` 1회 등록, Zero-`goid` 마운트 정체성 + `Keep`/`Stable`, `gguigen`+`gguivet`) + Carbon의 `Custom(func(m *Mount) *node)` 클로저 팩토리(1타입·2메서드). |
| **D3** | **`Align`/`Center` 압사 & Flow 주축 제약** (`L-1, L-2`) | `Constraints.Hug` 2비트 + `c.Expand(content)` + `widget.Hug` 프록시 | `Align` 무조건 수축 + `Scroll` 유한 tight 필수 패닉 | `Constraints.AxisMode` 4상태 (`Fill`/`Stretch`/`Fit`/`Unallocated`) | **[확정 — 조합 I (Fable)]** ([d3-d8-synthesis.md](d3-d8-synthesis.md#3-확정-결정-현황-adr)): `Constraints.Hug` 2비트 + `c.Expand(content)` + `widget.Hug` 프록시 (`Align.Shrink*`/`Scroll.Shrink*` 5종 삭제), `Popup` 유한 `Hug` 측정으로 `Viewport.Extent` 유한 불변식 보장. |
| **D4** | **`Expanded`/`Positioned` 부모 계약** (`L-3`) | `Stack.Over`/`.Under` + `Row`/`Column` `Role[D]` + 프록시 투과 | **`Column(header).Expanded(body).Add(footer)`** / `Stack.Positioned` (부모 메서드 체이닝) | `Slot` 투과형 `ParentData` + `gguivet` | **[확정 — D4-B (Fable)]** ([d3-d8-synthesis.md](d3-d8-synthesis.md#3-확정-결정-현황-adr)): `Stack.Over`/`.Under`로 `Positioned` 삭제(컴파일 차단) + `Row`/`Column`은 `ggui.Role[D]`·프록시 자동 투과·`FlexItem` 무플루언트 + `gguivet misplacedrole` + 첫 마운트 패닉. |
| **D5** | **`Textf`/`Sprintf` 언래핑 메커니즘** (`R-4`) | 봉인 `Source` + `ggui.Lift` + `r.Env()` + `gguivet sourcefmt` | 봉인 `Source` + `Contextual(Read, Env)` + `gguivet ggfmt` | 봉인 `Source`(`readIn(Read, Env)`) + `gguivet ggfmt` | **[확정 — 3/3 만장일치 + Fable `Lift`]** ([d3-d8-synthesis.md](d3-d8-synthesis.md#3-확정-결정-현황-adr)): D1 봉인 `Source[T]`(래핑 0) + `ggui.Lift`·`r.Env()`(`i18n` `CurrentEnv` 제거) + 생성 시 nil 패닉 + `gguivet` 포맷 동사 검사 + `i18n` 반응형 `Of`/시계 연동. |
| **D6** | **`*Item` 설명값 타입 모델** (`U-1`) | 불변 값 플루언트 `…Entry` (`Widget` 미구현) + `gguigen`/`gguivet` | 불변 값 플루언트 `…Entry` (`Widget` 미구현) + `gguigen`/`gguivet` | 불변 값 플루언트 `*Item` (`Widget` 미구현) + `gguigen`/`gguivet` | **[확정 — 3/3 만장일치]** ([d3-d8-synthesis.md](d3-d8-synthesis.md#3-확정-결정-현황-adr)): D2 전 위젯 불변 값 플루언트 통일에 맞춰 `…Entry`(비-`Widget`) 불변 값 플루언트로 통일 + `gguigen`/`gguivet` 통합. |
| **D7** | **`Dialog`/`Sheet` 선언 방식** (`U-6`) | 비-`Widget` `Overlay` + `b.Present` & `u.Present` + `Toast.Show(u)` | 비-`Widget` `Modal` + `ui.Present(b, ...)` & `ui.Notify(u, ...)` | 비-`Widget` `*Spec` + `ui.Present(b, ...)` & `ui.Open*`/`PushToast(u, ...)` | **[확정 — 3/3 만장일치]** ([d3-d8-synthesis.md](d3-d8-synthesis.md#3-확정-결정-현황-adr)): 모달·토스트 `Widget` 미구현 + Window/Probe 내장 단일 `OverlayHost` + 선언형 `b.Present` & 명령형 `u.Present`/`Toast.Show(u)` (`FrameClock` 만료). |
| **D8** | **`Column.Stretch()` vs `Box.MaxWidth`** (`L-4`) | `Length` + `Limits.Resolve` + D2 엔진 2층 불변식(`slot` vs `box`) | 엄격 유지 + `Center` 래핑 + 충돌 진단 | `Constraints.AxisStretch` + `StretchCenter()` | **[확정 — 조합 I (Fable)]** ([d3-d8-synthesis.md](d3-d8-synthesis.md#3-확정-결정-현황-adr)): `Length`(`Auto` vs `Px(0)`, `float64` 표면 유지) + `Limits.Resolve` + 엔진 2층 불변식(`Stretch`·`Grid`·고정 `Box` 전부 일관). |

---

## 5. 통합 정적 검증 · 테스트 · 퍼징 전략

세 에이전트 모두 `gglint.toml`에 없는 **`go/analysis` 기반 전용 분석기**, **`Probe` 차등 오라클**, **불변식·상태전이 중심 `testing.F` 퍼징**의 3축을 제시했다.

### 5.1 전용 정적 분석기 (`cmd/gguivet` / `go vet -vettool`)
타입 시스템으로 막을 수 없는 실수만 선별해 컴파일·CI 단계에서 차단한다:
1. **`snapshotread`**: 비추적 빌더 리터럴(`Component`, `View`, `If`, `Remount`, `Each*`, `NewWindow`) 본문에서 `Readable.Get()` 직접 호출 탐지 (`Peek` 제안).
2. **`paintdirect`**: `Canvas.Paint` 구현 밖에서 `Widget.Paint(dst, r)` 직접 호출 탐지 (`dst.Paint` 강제).
3. **`offthread` / `threadescape`**: `go func()`, `Async` work, `Resource` load 내부에서 UI 상태 쓰기·위젯 세터 호출 탐지.
4. **`scopeescape`** *(D1에서 `Scope` 채택 시)*: `Scope` 값을 분기 빌더/구조체/전역에 캡처하거나 `go` 문에서 `Post`/`Context` 외 용도로 사용 탐지.
5. **`discardedfluent`**: 부수효과 없는 값 리시버 메서드(`Theme.With`, `i18n.Message.*` 등) 반환값 폐기 탐지.
6. **`pointerlens` / `nilwidget` / `ggfmt`**: 포인터 상태에 대한 `Field` 호출, 리터럴/typed-nil 위젯 전달, `Textf`/`Sprintf` 포맷 동사 불일치 검사.
7. **API 적합성 테스트(`ui/api_test.go`, reflect/go-types 기반)**: 모든 `*W` 위젯의 플루언트 메서드 반환 타입 일치(`U-4`), `X`/`BindX` 대칭(`T-4`), 전 폼 컨트롤의 `Invalid`/`BindInvalid` 구현(`U-3`), 모든 `Binding`/`Readable` 생성자·세터의 `nil`/typed-nil 즉시 패닉(`U-3, L-6`) 자동 검증.

### 5.2 `Probe` 및 `WindowProbe` 오라클 개선
- **차등 오라클(`Probe.Strict()` / `WindowProbe` 연동)**: 증분 프레임(`skipFrame` + `drawPartial`) 결과와 캐시 전체 무효화 후 처음부터 다시 그린 결과를 픽셀·히트 영역·시맨틱 트리 단위로 대조. `M-1`, `M-2`, `T-1`, `damageReach` 초과 그리기를 자동 적발.
- **쿼리 API 분리**: `FindInteractive`/`FindControl`(활성 히트) vs `FindSemantics`(disabled 포함) vs `FindText`/`ByText`(일반 텍스트) 분리 및 미발견 시 실패하는 `Get(t, ...)` 헬퍼 제공 (`examples/router/main_test.go:34` 같은 허위 통과 테스트 차단).
- **누수 & 진단 오라클**: `Close()` 후 살아 있는 computation/구독/타이머 `Live() == 0` 검증, 구조화된 `ggui.Diagnostic` 발생 시 `Probe` 기본 실패.
- **제약 역할 분리**: `ProbeApp`(Window와 동일한 tight 루트) vs `ProbeWidget`(부모 아래 배치를 모사하는 loose 제약).

### 5.3 핵심 `testing.F` 퍼징 타깃 (통합 8종)
| 타깃 | 생성 입력 | 핵심 검증 불변식 |
|---|---|---|
| `FuzzReactiveLifecycle` | mount/set/batch/dispose/post/cycle 연산 시퀀스 | 글리치 프리, dispose 후 effect 실행 0회, cleanup 정확히 1회, 루트 종료 후 `Live() == 0`, 순환 시 `ErrCycle` |
| `FuzzFlowAndBoxConstraints` | 임의 weight/shrink/absent/Length(Auto,0,값)/border/`0`/`+Inf`/`NaN` | `Min <= Size <= Max` & 유한 실수, 유령 gap 0(`gaps == present-1`), `Px(0)` 보존, border 안쪽 자식 배치 |
| `FuzzTreeLayoutMetamorphic` | 문법 기반 임의 위젯 트리 + 임의 위치 프록시 래퍼(`If(true)`/`Opacity`/`Tap`/`Component`) 삽입 | **메타모픽**: 투명 래퍼 삽입 전후 모든 rect 동일(`L-3, L-4`), 뷰포트 `Extent` 항상 유한(`L-1`) |
| `FuzzEachKeyedVirtualization` | 슬라이스 삽입·삭제·이동·**중복 키** + 스크롤 점프 | 패닉 0, 마운트 수 `<= visible + overscan + retain`, 삭제 키 cleanup 1회, 빈 목록 후 살아 있는 행 0 |
| `FuzzMountedSettersAndDamage` | 마운트 후 세터/시그널/포인터/`Advance(dt)` 시퀀스 | **차등 오라클**: 부분·스킵 렌더 결과 == 전체 리빌드·리페인트 결과(`M-1, M-2`) |
| `FuzzInputOcclusionAndFocusTrap` | 중첩 trap, 불투명 오버레이, 스크롤, press/release 중 노드 제거, 라우트 전환 | 불투명 영역 아래·활성 trap 밖 포커스 이동 0회(`C-2`), press/release 짝 일치, 프레임 직후 포커스 유효성 수렴 |
| `FuzzRouteNavigation` | `%2F`, 기형 escape, 유니코드, 중복 query, fragment, `:param` redirect 체인 | 패닉 0, 왕복 정규화 일치, 순환 시 `ErrRedirectLoop` 수렴, 실패 시 history 불변 |
| `FuzzClockJumpAndTheme` | `dt ∈ {0, 거대, 음수, NaN}`, `Repeat < 0`, `OnDone`, reduced motion 전환, `FromCSS`/`Tokens` | 콜백/스텝 횟수 상한, 값 유한, `Theme.Resolve` 멱등 및 `Radius = 0` 보존, `Equal` 반사·대칭 무패닉 |

---

## 6. 통합 실행 로드맵

세 에이전트의 로드맵(Astra/Fable의 "검증 오라클·즉시 버그 선행" + Carbon의 "하위 계약 우선")을 결합한 권장 실행 순서다.

```
Phase 0 (오라클 + 무파괴 치명 버그 선행)
   ├──> Phase 1 (반응성 코어 · Scope/Owner · App/Window 분리)
   └──> Phase 2 (프로퍼티 2채널 무효화 · 레이아웃 프로토콜 · Length)
              │
              ▼
        Phase 3 (불변 Theme/Env · OverlayHost · Reduced Motion)
              │
              ▼
        Phase 4 (ui API 정규화 · router · i18n · gguivet CI 고정)
```

### Phase 0 — 검증 오라클 선행 & API 변경 없는 치명 버그 즉시 수정
- **선행 이유**: 대규모 브레이킹 리팩터링 전에 차등 오라클과 회귀 테스트가 있어야 실수 없이 이행할 수 있다.
- **즉시 수정 버그**: `Watch` 콜백 `Untrack`(`R-2`), `ComparableEqual` 양쪽 `nil` 방어(`R-5`), `Wrap`/`Grid` `Space`+`RunGap`/`RowGap` 버그(`L-4`), `Popup` 측정 `max(room, other)`(`L-1`), `restorePlacement` 실행 순서(`P-2`), `Timeline` `Repeat < 0` O(1) 모듈러(`P-3`), `pointerDown` 모달 포커스 차폐(`C-2`).
- **오라클 구축**: `Probe.Strict()`/`WindowProbe` 차등 검증, `FindText`/`FindSemantics` 분리, `gguivet` 초기 패스(`snapshotread`, `paintdirect`, `offthread`), `ui/api_test.go` 적합성 테스트, 핵심 fuzz 타깃.

### Phase 1 — 반응성 코어·소유권·멀티 윈도우 생명주기 확립 (`R-1~R-6`, `P-1~P-2`)
- **적용 ADR**: **D1 확정**(선택지 B: `Build`/`Read`/`UI`/`Port` 수신자 역전 + 무소유 파생 + `Action` 헬퍼 + Zero-`goid`), **D5 확정**(봉인 `Source` 내장 `AnyVal` + `ggui.Lift`·`r.Env()`).
- 소유자 없는(관찰 기반) `Derived`, 전 빌더 Lazy 마운트, `Base` 런타임 및 `goid`/`scopes sync.Map` 완전 제거, `Effect`/`Watch` 2원화, 상시 `turn`/경계 검증, `Store`/`Tween`/`Async` 정규화.
- `App`에서 `*Window` 임베딩 제거, 앱/창 큐 분리(`App.Port` vs `b.Port`), 이벤트 `Cleanup`/수명 자동 해제, `AppConfig.ID` 필수화.

### Phase 2 — 불변 `Widget`/`Slot` 프로토콜, 2채널 무효화 & 레이아웃 (`M-1~M-3`, `L-1~L-6`, `C-1`)
- **적용 ADR**: **D2 확정**(선택지 1: 불변 값 `Widget` + `Slot` + `Custom(func(*Mount) *node)` + 컨텍스트 유도 `Absent`/`Baseline`·2채널 무효화 + `m.Handle` + `gguigen`/`gguivet`), **D3+D8 확정**(조합 I: `Constraints.Hug` 2비트 + `Length`·`Limits.Resolve` + 엔진 2층 불변식), **D4 확정**(D4-B: `Stack.Over`/`.Under` + `Row`/`Column` `Role[D]`·프록시 투과).
- `Box(child)`/`EmptyBox()`, `Border` 인셋, `VirtualList` 분리, `Remount`/`.Key`·`Stable`·`Keep` 정체성 통일, `EachKeyed` 정비(`Initial` 삭제, 기본 LRU `Retain`), `Popup` 유한 `Hug` 측정.

### Phase 3 — 불변 `Theme`/`Env`, 호스트 오버레이, Reduced Motion (`T-1~T-4`, `U-6`, `P-3`)
- **적용 ADR**: **D7 확정**(비-`Widget` `Overlay` + Window/Probe 내장 단일 `OverlayHost` + 선언형 `b.Present` & 명령형 `u.Present`/`Toast.Show(u)` + `FrameClock` 만료).
- 불변 `Theme` + 편집용 `Tokens` 분리, `theme.init()` 제거, 반응형 `Override`, `NewEnvKey[T comparable]`, `Box`/`Text`/`Button` `Bind*` 확충, `SystemReducedMotion` 자동 배선.

### Phase 4 — `ui` 표면 정규화, `router`, `i18n` 및 메이저 릴리스 정리 (`U-1~U-5, U-7`, `P-4~P-5`, `C-3`)
- **적용 ADR**: **D6 확정**(모든 `*Item`을 비-`Widget` 불변 값 플루언트 `…Entry`로 통일 + `gguigen`/`gguivet` 통합).
- `InputGroup` 타입 안전화, `Toggle`/`Interactive` 임베딩 제거(`fluent[W]` 단언), 모드별 타입 분리(`Drawer`, `DateRangePicker`, `Chart`), `Icon`/`Invalid`/bool 세터/`Table`/`Chart`/`Chat` 정규화.
- `router`의 `Env` 통합·`ActiveExact`/`ActivePrefix`·반응형 `Context`·불변 `Target`·`:param` `Redirect`, `i18n` 반응형 `Of` 및 `Clock` 경계 웨이크업 연동.
- 전체 `gguivet` 패스(`discardedwidget`/`discardedfluent`, `ctxescape`, `misplacedrole`, `sourcefmt`) 및 8대 `testing.F` 퍼징을 CI 필수 게이트로 고정.
