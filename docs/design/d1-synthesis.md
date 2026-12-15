# D1 심층 검토: 컴파일 타임 안전성과 간결함의 양립 (독립 검토 취합)

Fable·Astra·Carbon 독립 검토 취합 · 기준 커밋 `00e7e71` · [통합 설계안](ergonomics-solutions.md) · 원문: [Fable](proposals/d1-fable.md) · [Astra](proposals/d1-astra.md) · [Carbon](proposals/d1-carbon.md)

요구사항: **"D1(실행 문맥·추적·소유권·UI 스레드)의 실수를 컴파일 타임에 막고 싶지만, 사용자 코드가 장황하지 않았으면 한다."**

---

## 1. 세 에이전트가 독립적으로 도달한 공통 돌파구

세 에이전트 모두 **"모든 시그널 연산에 토큰을 붙일 필요가 없다"**는 같은 해법에 도달했다.

1. **일상 UI 코드의 80~90%는 `.Get()`을 직접 부르지 않는다**: `Textf`, `TextOf`/`TextBind`, `count.Map(...)`, `Combine(...)`, `ui.TextField(name)`처럼 **시그널 값 자체를 넘기거나 조합**하면 토큰이 아예 등장하지 않는다. (Fable의 `examples/` 실측 기준: 읽기·쓰기 ~480곳 중 추적 계산 안의 읽기는 약 **36줄(7.5%)**뿐이다.)
2. **순수 파생값은 소유자(`Scope`)가 필요 없게 만든다**: 관찰자가 있을 때만 상류를 구독하는 Preact Signals식 `Derived`(Fable) 또는 업스트림에 역참조를 남기지 않는 Pull `Formula[T]`(Carbon)를 도입하면, `State`/`Map`/`Combine`/`Sprintf`에 `Scope` 토큰을 요구하지 않아도 영구 누수(`R-3`)가 원천 불가능해진다.
3. **Go 1.27 제네릭 메서드 + 봉인된 Capability 타입으로 문맥별 권한을 나눈다**:
   - **빌더(`Scope`/`Build`)**에는 추적 읽기 권한이 없어 **빌더 스냅샷 읽기(`R-1`)가 컴파일 에러**가 된다.
   - **부수효과(`Effect`/`Watch`/`Async`/`Resource`)**는 수명 소유자(`Scope`/`Build`)를 필수로 받아 **Owner 누락(`R-3`)이 컴파일 에러**가 된다.
   - **`Watch` 콜백**은 추적 읽기 권한을 받지 않아 **부수 구독(`R-2`)이 컴파일 에러**가 된다.
   - **`NewStore(*M)`**과 **`Tween[Float]`**는 값 구조체 `Store`와 정수 `Tween(0, d)` 추론(`R-5`)을 **컴파일 에러**로 차단한다.

---

## 2. 세 독립 제안 비교 (어디에 토큰을 두고, 어디서 뺐는가)

| 비교 항목 | **Fable안**<br>(최소 토큰: 추적 읽기 + 수명만) | **Astra안**<br>(수신자 역전: `b`/`r`/`u`에 제네릭 메서드) | **Carbon안**<br>(3-권한 토큰 + 무소유 `Formula` + `Action` 헬퍼) |
|---|---|---|---|
| **핵심 호출 문법** | `x.Get(t)` · `x.Peek()` · `x.Set(v)`<br>`ggui.Watch(sc, src, fn)`<br>`count.Map(fn)` (토큰 0) | `r.Get(x)` · `u.Peek(x)` · `u.Set(x, v)`<br>`b.Watch(src, fn)`<br>`b.Map(count, fn)` | `x.Get(rx)` · `x.Peek(u)` · `x.Set(u, v)`<br>`cx.Watch(src, fn)`<br>`count.Map(fn)` · `count.SetTo(0)` |
| **토큰 노출 범위** | **최소 (~7.5%)** — 동적 `Derived`/`Effect` 읽기와 수명 부수효과만. 쓰기와 `Peek`은 토큰 없음 | **전면 (100%)** — `State`/`Signal` 자체에 `Get`/`Set`/`Peek` 메서드가 아예 없음 | **경계 전면 + 일상 0** — `Map`/`Textf`/`AddBy`/`SetTo`는 토큰 0, 직접 읽기/쓰기만 `rx`/`u` |
| **이벤트 핸들러 타입** | `func()` (**기존 유지**) | `func(u UI)` | `func(u UI)` (+ `AddBy`/`SetTo`로 단축) |
| **빌더 스냅샷 읽기 (`R-1`)** | ✅ 컴파일 에러 | ✅ 컴파일 에러 | ✅ 컴파일 에러 |
| **`Watch` 부수 추적 (`R-2`)** | ✅ 컴파일 에러 | ✅ 컴파일 에러 | ✅ 컴파일 에러 |
| **Owner 누락·누수 (`R-3`)** | ✅ 컴파일 에러 + 관찰 기반 `Derived` | ✅ 컴파일 에러 (`Build` 필수) | ✅ 컴파일 에러 + 무소유 Pull `Formula` |
| **오프스레드 쓰기 (`R-5`)** | ❌ 런타임 **UI 턴 검사** + `-race` + 린트 | ✅ **컴파일 에러** (`u UI` 없이 `Set` 불가) | ✅ **컴파일 에러** (`u UI` 없이 `Set` 불가) |
| **`Derived` 내 쓰기 (`R-5`)** | ❌ 런타임 패닉 (`deriving` 카운터) | ✅ **컴파일 에러** (`Read`에 `Set` 없음) | ✅ **컴파일 에러** (`Rx`에 `Set` 없음) |
| **분기(`If`/`Each`)에 `Scope`?** | ❌ 안 줌 (`func() Widget`, 필요 시 `Component` 래핑 + 바깥 포획 상시 패닉) | ✅ 전부 줌 (`func(b Build) Widget`) | ✅ 전부 줌 (`func(cx *Scope) Widget`) |
| **Go 1.27 제네릭 메서드 핵심 활용** | `s.Map[U]`, `s.Field[U]`, `store.Select[T]` | `r.Get[T]`, `u.Set[T]`, `u.Peek[T]`, `b.State[T]` (**자동완성이 문맥에 집중**) | `cx.Derived[T]`, `cx.Watch[T]`, `cx.Async[T]`, `s.Map[U]` |
| **Go 1.27.4 컴파일 검증** | ✅ 프로토타입(900줄) + `go test -race` 12개 통과 | ✅ 정상 4종 + 오용 5종 컴파일 검증 완료 | ⬜ 설계 시그니처 제안 |
| **`goid` 제거 여부** | 추적·소유·스레드 제거 (`AutoID` 1곳만 별도) | **100% 제거** | **100% 제거** |

---

## 3. Go 타입 시스템의 정직한 한계 (3/3 공통 확인)

어느 설계안을 채택하든 Go 언어에 라이프타임(`'a`), 제로값 금지 타입, `Send`/`Sync`, 불변 슬라이스(`[]const T`), 부정 제약(`!Pointer`)이 없기 때문에 아래 3가지는 컴파일러만으로 막을 수 없다.

1. **토큰 탈출 및 제로값 위조**: `go func() { u.Set(x, 1) }()`, `count.Get(nil)`, `ggui.UI{}` → **상시 `turn`/활성 플래그 검사(0.5ns, `goid` 불필요)** + `go func` 리터럴 내 토큰 캡처를 잡는 40줄 AST 린터로 보완.
2. **바깥 `Scope`/`Build`의 안쪽 분기 포획**: Go 렉시컬 스코핑상 바깥 `sc`를 안쪽 `If`/`Each`에서 참조 가능 → 현재 빌드 경계 포인터 비교 1회(상시 패닉)로 첫 실행에서 결정적 검출.
3. **슬라이스/맵/포인터 내부 원소 제자리 변이**: `items.Peek()[0].Done = true` → 불변 헬퍼(`Append`/`Remove`)와 `Store` 유도 + 디버그 감시로 보완.

---

## 4. 취합 권고: 두 가지 최종 조합 후보

### 후보 1. 극강의 간결함 우선 — **Fable 베이스 + Carbon `AnyVal` 통합**
> *"쓰기 318곳과 모든 버튼 핸들러에 토큰을 물리지 않고, 핵심 실수(`R-1, R-2, R-3, Store, Tween, Post`)를 컴파일 타임에 막는다."*

```go
// 일상 코드: 토큰 0개, 핸들러도 기존 그대로 func()
func Counter() ggui.Widget {
    count := ggui.State(0)
    doubled := count.Map(func(n int) int { return n * 2 })
    return widget.Column(
        widget.Textf("count %d · ×2 = %d", count, doubled),
        ui.Button("+1", func() { ggui.Add(count, 1) }),
        ui.Button("reset", func() { count.Set(0) }),
    )
}

// 동적 의존 Derived에서만 t 한 글자:
visible := ggui.Derived(func(t ggui.Tracker) []*Todo {
    if !hideDone.Get(t) { return todos.Get(t) }
    ...
})

// 부수효과가 있을 때만 Component(func(sc ggui.Scope) Widget):
ggui.Watch(sc, form, func(Profile) { failed.Set("") })
ggui.Async(sc, func(ctx context.Context) (Profile, error) { ... }, onDone)
```
- **장점**: `examples/`의 90%+ 코드가 지금과 같거나 더 짧다. 핸들러(`func()`)와 기존 `ui.Button` 생태계 충격이 가장 작다.
- **감수할 점**: 오프스레드 쓰기와 `Derived` 내 쓰기는 컴파일 에러 대신 상시 UI 턴 검사(`atomic load 2회`, `goid` 없음) + `-race` + 린트로 잡는다.

### 후보 2. 쓰기까지 100% 컴파일 차단 + 장황함 최소화 — **Astra 수신자 역전 + Fable/Carbon 무소유 조합기·Action 헬퍼 결합**
> *"Astra의 Go 1.27 제네릭 메서드 수신자(`r.Get`, `u.Set`, `b.Watch`)로 자동완성과 100% 컴파일 차단을 얻되, 일상 코드의 장황함은 무소유 `count.Map`과 `count.SetTo`/`AddBy`로 지운다."*

```go
// 일상 코드: 무소유 Map + 선언적 Action 헬퍼로 토큰 최소화
func Counter() ggui.Widget {
    count := ggui.State(0)
    doubled := count.Map(func(n int) int { return n * 2 })
    return widget.Column(
        widget.Textf("count %d · ×2 = %d", count, doubled),
        ui.Button("+1", ggui.AddBy(count, 1)),
        ui.Button("reset", count.SetTo(0)),
    )
}

// 복잡한 계산: r.Get(a) + r.Get(b) (Derived 내 u.Set은 컴파일 에러!)
badge := ggui.Derived(func(r ggui.Read) string {
    return fmt.Sprintf("%d × %d", r.Get(count), r.Get(step))
})

// 복잡한 이벤트·Watch·Async: u UI로만 쓰기/Peek 가능 (오프스레드 쓰기 컴파일 에러!)
b.Watch(form, func(u ggui.UI, _ Profile) {
    if u.Peek(failed) != "" { u.Set(failed, "") }
})
ui.Button("저장", func(u ggui.UI) {
    snap := u.Peek(form)
    u.Set(saving, true)
    u.Async(snap, save, func(u ggui.UI, res Profile, err error) {
        u.Set(saving, false)
        ...
    })
})
```
- **장점**: **오프스레드 쓰기**와 **`Derived` 내 쓰기**까지 컴파일 에러로 차단되고, IDE에서 `r.` / `u.` / `b.`만 치면 해당 문맥에서 허용된 연산만 자동완성되며 `goid`를 100% 제거할 수 있다.
- **감수할 점**: 모든 커스텀 이벤트 콜백이 `func(u ggui.UI)`를 받아야 하고, 쓰기 호출(`u.Set(x, v)`)이 기존 `x.Set(v)` 대비 `u.` 한 단계가 추가된다.

---

## 5. 최종 결정 (ADR: 선택지 B 확정)

**선택지 B**를 D1의 최종 아키텍처로 확정한다.

### 확정 핵심 규약
1. **문맥 수신자 역전 (Go 1.27 제네릭 메서드)**:
   - `State[T]` / `Signal[T]` / `Source[T]` 자체에는 직접 `Get()` / `Set()` / `Peek()` 메서드를 두지 않는다.
   - 문맥별 Capability 수신자 4종을 분리한다:
     - `Build` (마운트·수명 소유): `b.Watch`, `b.Effect`, `b.OnCleanup`, `b.Port()`, `b.Store` (추적 읽기·쓰기 불가 → 빌더 스냅샷 읽기 `R-1` 컴파일 차단)
     - `Read` (추적 계산): `r.Get[T](Source[T]) T` 전용 (쓰기 불가 → `Derived` 내 상태 변이 컴파일 차단)
     - `UI` (UI 스레드 액션): `u.Peek[T](Source[T]) T`, `u.Set[T](State[T], T)`, `u.Update`, `u.Edit`, `u.Async` (추적 읽기 불가 → `Watch` 부수 구독 `R-2` 컴파일 차단)
     - `Port` (고루틴 경계 전송): `p.Post(func(u UI)) bool` 전용 (`App.Port()`는 앱 수명, `b.Port()`는 마운트 수명 → 오프스레드 쓰기 `R-5` 및 메인 창 종료 드롭 `P-1` 컴파일 차단)
2. **일상 코드 간결화 (토큰 0 영역 극대화)**:
   - **무소유(Ownerless) 순수 파생**: `ggui.State(v)`, `s.Map(fn)`, `ggui.Combine(...)`, `ggui.Derived(func(r Read) T)`는 관찰자가 있을 때만 상류를 구독하는 Pull/관찰 기반으로 구현해 `Build` 없이 어디서나 누수 없이 생성한다.
   - **선언적 `Action` 헬퍼**: `s.SetTo(v)`, `ggui.AddBy(s, d)`, `ggui.ToggleOn(s)`, `store.Action(fn)`으로 단순 이벤트 클로저의 `func(u UI)` 보일러플레이트를 제거한다.
   - **`Source[T]` 내장 `AnyVal` (`R-4`)**: 모든 `Source[T]`가 내부 `readAny(Read) any`를 만족하도록 통합해 `widget.Textf`/`Sprintf`/`i18n.T`가 별도 래핑 없이 모든 반응형 값을 자동 언래핑한다.
3. **Zero-`goid` & Go 한계 보완선**:
   - `internal/reactive/goid`의 `runtime.g` 오프셋 스캐닝 및 `scopes sync.Map`을 완전 제거한다(생성 시 `AutoID`도 마운트 경로 기반으로 이관).
   - Go 타입 시스템이 막지 못하는 토큰 캡처 탈출(`go func() { u.Set(...) }()`)·제로값 위조(`UI{}`)·바깥 `Build` 포획은 **상시 `turn`/경계 검증(O(1), `goid` 불필요)** + `gguivet` AST 규칙(`go func` 내 `UI`/`Read`/`Build` 캡처 금지)으로 마감한다.

