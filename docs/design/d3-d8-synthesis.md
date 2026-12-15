# D3~D8 심층 검토: D1+D2 확정 전제 재설계 (독립 검토 취합)

Fable·Astra·Carbon 독립 검토 취합 · 기준 커밋 `00e7e71` · 선행 결정 [D1 선택지 B](d1-synthesis.md) · [D2 선택지 1](d2-synthesis.md) · 원문: [Fable](proposals/d3-d8-fable.md) · [Astra](proposals/d3-d8-astra.md) · [Carbon](proposals/d3-d8-carbon.md)

D1(`Build`/`Read`/`UI`/`Port` + 무소유 `Source` 내장 `AnyVal` + Zero-`goid`)과 D2(불변 값 `Widget` + 불투명 `Slot` + 컨텍스트 자동 유도 `Layout`/`Paint` + 내장 불변 값 플루언트 + `gguigen`/`gguivet`)가 확정되면서, **D5·D6·D7은 세 에이전트가 3/3 만장일치로 수렴**했고 **D3·D4·D8은 D2의 `Slot`/`Constraints` 위에서 훨씬 정교한 해법으로 진화**했다.

---

## 1. 3/3 만장일치 수렴 항목 (D5, D6, D7 — 바로 확정 가능)

### D5. `Textf`/`Sprintf` 및 `i18n` 언래핑 (`R-4`, `P-5`) — **3/3 만장일치**
* **결론**: `From`/`Literal` 인자 래퍼 기각. D1의 봉인된 `Source[T]`(내장 `AnyVal`)를 그대로 사용해 **`widget.Textf("count %d · %s", count, i18n.T(...))`**의 래핑 0 문법을 유지한다.
* **Zero-`goid` 서브트리 `Env` 언래핑**: `i18n.Message`의 마지막 `CurrentEnv()` 의존을 제거하고, 읽는 자리의 `(Read, Env)`로 번역·언어 시그널을 구독한다(Fable: `ggui.Lift` + `r.Env()` / Astra: `ggui.Contextual` / Carbon: `readIn(Read, Env)`). `Sprintf`는 읽는 자리에서 포맷하는 무소유 지연 소스로 동작해 서브트리 간 캐시 오염이 0이다.
* **안전 마감**:
  1. 생성 시점 `nil`/제로값 `Source` 및 `Resource`/`Store`/`Widget` 같은 비포맷 타입 전달 시 호출 지점에서 즉시 패닉.
  2. `gguivet`(`ggfmt`/`sourcefmt`)이 `Source[T]`를 `T`로 풀어 Go 표준 `printf` 동사 불일치(`Textf("%d", strState)`)와 능력 토큰(`UI`/`Build`) 전달을 정적 차단.
  3. `i18n` 반응형 변형(`NOf`/`BytesOf`/`NumberOf`/`DateOf`/`SinceOf`) + `Since`의 `Clock` 경계 웨이크업(`Probe.Advance` 연동).
* *(권고 세부안)*: 외부 패키지가 봉인된 `Source[T]`를 구현하는 공식 확장점으로 Fable의 **`ggui.Lift[T, V comparable](v V)` + `r.Env()`**가 가장 간결하고 할당이 0이다.

### D6. `*Item` 설명값 모델 (`U-1`) — **3/3 만장일치 (기존 권고 전격 역전)**
* **전제 변화**: D2에서 모든 내장 위젯이 **불변 값 플루언트 + `gguigen` + 오탐 0% `gguivet`(`discardedwidget`)**로 통일되면서, 세 에이전트 모두 기존 "구조체 리터럴" 대신 **"불변 값 플루언트 `Entry` 통일"**로 100% 수렴했다.
* **구조체 리터럴 기각 이유**: Go에서 리터럴은 `T` vs `Source[T]` 이중 필드(`Disabled` + `DisabledWhen`), 제로값 모호성(`Duration: 0`, `Checked: false`), 필수 인자 누락, 합타입 모순(`Separator: true` + `Label`)을 피할 수 없다.
* **핵심 규약**:
  * `TabEntry`, `CommandEntry`, `SidebarEntry`, `AccordionEntry`, `ToastEntry`, `ColumnEntry[T]` 및 봉인 합타입 `MenuEntry`(`MenuItem`/`MenuSeparator`/`Submenu`)는 **`ggui.Widget`(`Blueprint`)을 구현하지 않는다**.
  * → `widget.Column(ui.Tab(...))`이나 `ui.Tabs(sel, widget.Text(...))`이 **컴파일 에러**!
  * 생성자는 역할 명사(`Tab`, `MenuItem`, `CommandItem`, `Toast`), 타입은 `…Entry`로 통일. `gguigen`이 `X`/`BindX` 대칭을 생성하고 `gguivet`의 `discardedfluent`가 결과 폐기를 오탐 0%로 차단한다.
  * 순수 데이터/콜백 레코드(`Handlers`, `WindowConfig`, `Tokens`, `OverlaySpec`)만 구조체 리터럴을 유지한다.

### D7. `Dialog`/`Sheet`/`Toaster` 호스팅 (`U-6`, `C-2`, `P-2`) — **3/3 만장일치 ("제3의 통합안")**
* **결론**: 모든 창형 오버레이(`Dialog`, `Sheet`, `Drawer`, `AlertDialog`)와 `Toast`는 **`ggui.Widget`을 구현하지 않는다** → `widget.Column(page, dialog, toasts)` 같은 0px 가짜 형제 배치가 **컴파일 에러**!
* **단일 Window/Probe 내장 `OverlayHost`** (`LayerPopover < LayerSheet < LayerModal < LayerNotice < LayerInspector` 순으로 격리) 위에 **D1의 두 Capability에 1:1 대응하는 두 입구**를 둔다:
  1. **선언형 (모델/라우터 상태 연동 — `Build` 수명)**:
     ```go
     b.Present(m.Confirm, ui.AlertDialog("삭제할까요?", "...").Confirm("삭제", onDelete).Destructive())
     ```
     소유 마운트(`b`)의 살아 있는 `Env`(테마·언어)를 상속하고, `b`가 언마운트되면 즉시 닫히며, Esc/배경 클릭 시 `m.Confirm`에 `false`를 쓴다(`b.Portal` 코어 메커니즘, `ui` 역의존 없음).
  2. **명령형 (일회성 이벤트·토스트 — `UI` 액션)**:
     ```go
     // 일회성 확인 모달 (임시 State[bool] 불필요):
     u.Present(ui.AlertDialog("삭제할까요?", "...").Confirm("삭제", onDelete))
     // 토스트 (NewToaster / OnCleanup / 트리 마운트 전부 0줄, Clock 기반 만료):
     ui.Toast("저장됨", "목록이 갱신되었습니다.").Show(u) // 메서드 값 자체가 ggui.Action!
     ```
* **앵커형(`Tooltip`, `HoverCard`, `Popover`)**은 트리거를 감싸는 `Widget`으로 유지하되, 상태 키를 `Anchor{Rect}`에서 **D2 마운트 정체성**으로 교체한다.

---

## 2. 선택이 필요한 3개 항목 비교 (D3, D4, D8)

### D3. `Align`/`Center` 압사 & Flow 주축 제약 (`L-1`, `L-2`)

| 안 | 핵심 메커니즘 | 장점 | 트레이드오프 |
|---|---|---|---|
| **Fable (권고)** | `Constraints.Hug Axes` (2비트) + `c.Expand(content)` + `widget.Hug(w)` 프록시 | • `Column(Center(header), body)` 압사 제거<br>• `Expanded(Center(empty))`, `Scroll(Align(page))` **46곳 기존 정중앙 패턴 100% 보존**<br>• `Row(icon, Text(long))` 줄바꿈 보존<br>• `Popup(Scroll(VirtualList))`가 `Hug`+유한 상한으로 자동 수축/가상화 (`layout` 테스트 사본 검증 완료) | `Constraints` 1바이트 증가 |
| **Carbon** | `Constraints.ModeW/ModeH AxisMode` (4상태: `AxisFill`/`AxisStretch`/`AxisFit`/`AxisUnallocated`) | • Fable의 모든 장점 + **D8의 `AxisStretch`까지 단일 개념으로 통합**<br>• `AxisUnallocated` `Scroll`에 창 크기 클램프 + `Probe` 즉시 실패 | 상태 4가지(2비트×2축) |
| **Astra** | `Align` 무조건 `clamp(child, Min, Max)` + `Scroll` 유한 tight 필수 패닉 | • `Constraints` 추가 비트 0<br>• `Scroll` 오배치 즉시 패닉 | `Scroll(Align(page))`나 비-Stretch `Column(Expanded(Center(empty)))`처럼 Loose 확정 공간 안의 `Center`가 왼쪽 위로 쏠리는 회귀 발생 |

> **종합 권고 (D3)**: Astra의 무조건 수축은 Loose 확정 슬롯 회귀가 크므로 기각. **D8 선택에 따라 연동**: D8을 Fable(엔진 자리 조정)로 가면 **Fable의 `Hug` 2비트**, D8을 Carbon(`AxisStretch`)으로 가면 **Carbon의 `AxisMode` 4상태**가 가장 깔끔하다.

---

### D4. `Expanded`/`Positioned` 부모 계약 (`L-3`)

| 안 | `Stack` 오버레이 | `Row`/`Column` 가중치 | 컴파일 차단 범위 |
|---|---|---|---|
| **Astra** | `Stack(base).Positioned(insets, badge)` (부모 메서드) | `Column(header).Expanded(body).Add(footer)` (부모 메서드) | **100% 컴파일 차단!** (`Stack.Expanded`, `Padding(Expanded)` 전부 컴파일 에러, `Item(...)` 래핑도 불필요!) |
| **Fable** | `Stack(base).Over(badge).Under(bg)` (`Positioned` 타입 삭제!) | `Row(a, Expanded(b), c)` — `ggui.Role[D]` + 프록시 투과 + `FlexItem` 무플루언트 | `Positioned` 오배치 & `Expanded(x).Pad(8)` 컴파일 차단; 비-Flow 아래 `Expanded`는 `gguivet` 오탐 0% + 첫 마운트 패닉 |
| **Carbon** | `Positioned(badge).Top(Px(8)).Right(Px(8))` (`Slot` 투과 `ParentData`) | `Row(a, Expanded(b), c)` (`Slot` 투과 `ParentData`) | `gguivet misplacedslot` + 첫 프레임 미소비 진단 |

> **종합 권고 (D4)**:
> - **`Stack`은 부모 메서드화(`Stack(base).Over(...)`/`.Under(...)` 또는 `.Positioned(insets, w)`)가 압도적으로 우월**하다 — `Positioned` 오배치와 `Stack` 빈 팽창 버그가 컴파일·구조 차원에서 완전 소멸한다.
> - **`Row`/`Column`**은 두 선택지 중 택일:
>   - **D4-A (Astra — 부모 메서드 체이닝)**: `Column(header).Expanded(body).Add(footer)` → `Expanded` 오배치까지 **100% 컴파일 에러**, `Role` 런타임 마운트 검사 불필요! (대신 `If(show, Expanded(nav))` 대신 `Expanded(If(show, nav))` 순서로 작성)
>   - **D4-B (Fable — `Role[D]` + 프록시 투과)**: 기존 `Row(a, Expanded(b), c)` 가변 인자 선언과 `If(show, Expanded(nav))` 모두 유지, 오배치는 `gguivet` + 마운트 패닉.

---

### D8. `Column.Stretch()` vs `Box.MaxWidth(640)` (`L-4`)

| 안 | 핵심 메커니즘 | `Column(Box(form).MaxWidth(640)).Stretch()` 동작 | 전역 불변식 `Min <= Size <= Max` |
|---|---|---|---|
| **Carbon (`AxisStretch`)** | `Column.Stretch()`가 `MinW=0, MaxW=W, ModeW=AxisStretch` 전달, `Box.MaxWidth`가 `MaxW`만 640으로 낮춤 (`StretchCenter()` 제공) | 1200px 창 → **640px 꽉 참**, 480px 창 → **480px 꽉 참** (반응형 완벽!) | **100% 유지** (`0 <= 640 <= 1200`) |
| **Fable (2층 불변식 + `Limits.Resolve`)** | `Stretch`는 `Tight` 유지; `Box`가 640 반환 시 **엔진 `lc.Measure`가 부모에게 자리 1200을 돌려주고 640 박스를 배치** (850만 회 퍼징 검증) | 1200px 창 → **640px 꽉 참**, 480px 창 → **480px 꽉 참**; `Grid`·고정 `Box` 등 **모든 tight 부모**에서도 동일 동작 | 부모 측(`slot`) 100% 유지; 자식 박스 `<= slot` 분리 |
| **Astra (엄격 유지 + `Center` 래핑)** | `Stretch`는 `Tight`, 직접 `MaxWidth`는 충돌 진단; `Column(Center(Box(form).MaxWidth(640))).Stretch()` 사용 | 직접 배치는 1000px + 진단; `Center` 안에서는 자연 폭 320→320, 900→640 (640까지 늘리지 않음) | **100% 유지** |

> **종합 권고 (D8)**: D3와 짝으로 선택한다.
> - **조합 I (Fable D3 `Hug` + D8 2층 불변식)**: `Constraints`에 `Hug` 2비트만 추가하고, `Stretch`·`Grid`·고정 `Box` 모든 tight 자리에서 `Box.MaxWidth`/`Size`가 일관되게 동작한다(`Limits.Resolve` 850만 회 퍼징 완료, `FillCross`/`StretchCenter` 같은 추가 메서드 0개, 가운데 정렬은 그냥 `Center(Box(...).MaxWidth(640))`).
> - **조합 II (Carbon D3+D8 통합 `AxisMode`)**: `Min <= Size <= Max`를 자식 반환값에도 예외 없이 100% 지키면서 `AxisMode` 4상태 하나로 D3+D8을 모두 해결한다(`Column.StretchCenter()`로 640px 중앙 카드 한 줄 작성).

---

## 3. 확정 결정 현황 (ADR)

- **D3 + D8 [확정 — 조합 I (Fable)]**:
  - `Constraints.Hug Axes` 2비트 + `c.Expand(content)` + `widget.Hug`/`HugX`/`HugY` 프록시 (`Align.Shrink*`·`Scroll.Shrink*` 5종 삭제). `Popup`은 `Loose(room).Hugging(X|Y)`로 측정해 `Viewport.Extent` 유한 불변식 보장.
  - `layout.Length`(`Auto` vs `Px(v)`, `Box.Width`/`MaxWidth`/`BindWidth`는 기존 `float64` 표면 유지 + 내부 `Length`) + `Limits.Resolve` + D2 엔진의 2층 불변식(부모에게는 `c.Min <= slot <= c.Max` 보장, 자식 박스는 명시적 크기·상한 준수).
- **D5 [확정 — 3/3 만장일치 + Fable `Lift`]**: D1 봉인 `Source[T]`(내장 `AnyVal`) + `ggui.Lift[T, V comparable]` & `r.Env()`로 `i18n.Message`의 `CurrentEnv()`(`goid`) 제거 + 생성 시 nil/제로값 패닉 + `gguivet` 포맷 동사 검사 + `i18n.NOf`/`SinceOf`(시계 연동).
- **D6 [확정 — 3/3 만장일치]**: 모든 `*Item`을 불변 값 플루언트 `…Entry`(`ggui.Widget` 미구현)로 통일 + `gguigen`/`gguivet`(`discardedfluent`) 통합.
- **D7 [확정 — 3/3 만장일치]**: `Dialog`/`Sheet`/`Drawer`/`AlertDialog`/`Toast`는 `ggui.Widget` 미구현; Window/Probe 내장 단일 `OverlayHost` + 선언형 `b.Present(open, overlay)` & 명령형 `u.Present(overlay)` / `ui.Toast(...).Show(u)` (`FrameClock` 만료).
- **D4 [확정 — D4-B (Fable)]**:
  - `Stack`은 부모 메서드 `Stack(base).Over(...)`/`.Under(...)`로 전환해 `Positioned` 타입과 오배치를 컴파일 차원에서 삭제.
  - `Row`/`Column`은 `ggui.Role[D]` + 프록시 자동 투과 + `FlexItem` 무플루언트(`Expanded(x).Pad(8)` 컴파일 에러) + `gguivet misplacedrole`(오탐 0%) + 첫 마운트 패닉으로 기존 `Column(a, Expanded(b), c)` 트리 가독성과 `If` 양방향 합성을 유지.


