# D2 심층 검토: 타입 안전성과 단순함의 양립 (독립 검토 취합)

Fable·Astra·Carbon 독립 검토 취합 · 기준 커밋 `00e7e71` · 선행 결정 [D1 선택지 B](d1-synthesis.md) · 원문: [Fable](proposals/d2-fable.md) · [Astra](proposals/d2-astra.md) · [Carbon](proposals/d2-carbon.md)

요구사항: **"D2(위젯 프로토콜·마운트·커스텀 위젯)를 타입 시스템 차원에서 뿌리 뽑고 싶지만, 단순함을 유지하고 싶다."**

*(세 에이전트 모두 Go 1.27.4에서 실제 프로토타입 컴파일 및 오용 케이스 컴파일 에러 검증을 완료했다. Fable은 2,700줄 멀티패키지 프로토타입, `-race` 테스트, 997,975회 차등 퍼징, 6,001노드 벤치마크까지 수행했다.)*

---

## 1. 세 에이전트가 독립적으로 도달한 6대 만장일치 돌파구

1. **"Spec/Node 분리"와 "커스텀 위젯 1타입"은 모순되지 않는다**:
   - `Widget`에는 `Layout`/`Paint`가 없다(봉인된 불변 선언).
   - 커스텀 위젯 작성자는 별도의 `DialSpec` 구조체를 만들지 않고 **1개 타입(또는 1개 클로저)**만 작성하며, 프레임워크가 마운트 자리마다 독립 런타임 노드를 생성한다 → `Row(a, sep, b, sep)`가 **구조적으로 100% 안전**(`M-3` 소멸).
2. **`child.Paint(dst, r)` / `child.Layout(...)` 직접 호출이 컴파일 에러로 원천 차단된다 (`C-1`)**:
   - 자식은 `Widget`(선언) 또는 불투명 `Slot` 핸들이므로, 모든 자식 측정·페인팅이 엔진의 캐시·damage·히트 트리·인스펙터를 강제 경유한다.
3. **마운트 후 명령형 세터를 폐기하고 불변 선언 + 반응형 `Bind*`로 통일한다 (`M-1`, `M-2`)**:
   - 마운트된 노드에 외부 포인터 세터가 닿지 않으므로 paint-only 세터 리페인트 누락, 마운트 후 구조 세터 파손, 5갈래 수동 무효화 API(`Invalidate`/`Relayout`/`RepaintAll` 등)가 공개 표면에서 사라진다.
4. **"읽은 컨텍스트(패스)가 무효화 채널을 자동 결정한다" (`M-1`, `T-4`)**:
   - `Layout` 컨텍스트에서 읽은 `Source`/`Prop` 변경 → 레이아웃 dirty(측정 캐시 무효화).
   - `Paint` 컨텍스트에서만 읽은 `Source`/`Prop` 변경(`BindFill`, `BindColor`, 스프링 바늘 등) → **레이아웃 0회**, 해당 노드 Rect만 부분 damage 리페인트.
5. **15개 선택적 인터페이스 + 6종 수동 훅(`AutoKey`, `Sync`, `d.theme`, `d.rect`, `Hit`, `Adopt`) 전면 폐기 (`C-1`)**:
   - 단일 구조체 `Handlers` + 컨텍스트(`Env()`, `Rect()`)로 통합해 오타·시그니처 불일치를 컴파일 에러로 바꾸고 IDE 자동완성으로 노출한다.
6. **Zero-`goid` 마운트 트리 경로 정체성 (`AutoID` 완전 제거)**:
   - 생성 시점이 아닌 마운트 시점의 부모 경로 + 슬롯 순번/키로 정체성을 발급해 D1의 Zero-`goid`를 100% 완결한다.

---

## 2. 세 독립 제안 비교 (결정적 차이 7개 축)

| 축 | **Fable** (프로토타입 값 복제 + 컨텍스트 유도) | **Astra** (구체 값 `Widget` + `plan` 자동 순회 + 함수형 옵션) | **Carbon** (봉인 인터페이스 + `Custom[N]` + `Slot.Paint` + `PinScope`) |
|---|---|---|---|
| **커스텀 위젯 정의** | **값 프로토타입 복제**: `ggui.New(Dial{...})` (`Mount`/`Layout`/`Paint` 3메서드, `NoMount`/`PaintsChildren` 임베드) | **함수 클로저 1개**: `Custom(func(Build) Handlers, children...)` — 구조체 0개도 가능, 역할 프리셋(`WithSlider`) | **제네릭 클로저 + 1구조체**: `ggui.Custom(func(b *Build) *dialNode { ... })` (`Layout`/`Paint` 2메서드) |
| **자식 페인트 방식** | `lc.Place(slot, pt)` + `pc.Child(slot)` / `pc.ChildAt(slot, pt)` | **공개 API에서 자식 `Paint` 삭제** — `Layout`의 `plan`을 엔진이 `before → 자식들 → after`로 자동 순회 | `slot.Layout(ctx, c)` + `slot.Paint(ctx, origin)` |
| **`Absent`/`Baseline` 전파** | **전달 코드 0줄!** `Layout`은 `Size`만 반환, 프레임워크가 측정·배치 기록에서 **자동 유도** (`lc.Present()`/`lc.Baseline(y)`로만 예외) | `Container`는 `Measure` 반환(`Inset`/`Group.Finish` 전파), `Leaf`는 `Size` 반환 | `Layout`이 `Measure` 반환 + `cm.Inflate(insets, c)` 한 줄로 `Absent`·`Baseline`·`ParentData` 동시 전파 |
| **내장 위젯 설정 문법** | 불변 값 **플루언트 체이닝** (`Box(x).Pad(16).BindFill(f)`) + `gguigen` + 오탐 0% `gguivet` 40줄 | **함수형 옵션** (`Box(x, Pad(16), BindFill(f))`) — `b.Pad(16)` 폐기 자체가 컴파일 에러 | 불변 값 **플루언트 체이닝** (`BoxOf(x).Pad(16).BindFill(f)`) + `gguigen` + 오탐 0% `gguivet` 25줄 |
| **`Responsive` 포커스/IME 유지** | **`ggui.Stable(w)`** (경계 내 위치 무관하게 포커스·캐럿 `m.Keep` 승계) | **`Responsive(bp, Vertical, Horizontal, children...)`** (자식 고정, `Layout` 함수만 교체) | **`Responsive(bp, func(p *PinScope) (wide, narrow))`** (`p.Pin(w)`로 중첩 구조 변경에도 동일 `Slot` 공유) |
| **`Handlers` 등록 시점** | **`Mount` 시 1회 (`m.Handle`)** — 프레임당 클로저 할당 0 (`Disabled`는 `Prop`, `Semantics`는 `func(Read)`) | **`setup` 시 1회** (`Leaf(...).WithSlider(...)`) — 프레임당 할당 0 | **`Paint` 시 `ctrl.Hit(ctx, bounds, Handlers{...})`** — 조건부 변경에 유연하나 매 프레임 리터럴 생성 |
| **성능·검증 근거** | 2,700줄 프로토타입, 6,001노드 무변경 **2 alloc**, 1,000개 `BindFill` **Layout 0회 / 14 alloc**, 997,975회 퍼징 통과 | Go 1.27.4 외부 패키지 컴파일, 정상 4종 + 오용 10문장 + `TestReuse` 통과 | Go 1.27.4 프로토타입 컴파일 + `-race` 테스트 + 오용 5종 통과 |

---

## 3. 교차 평가: 각 안의 고유한 함정과 상호 보완

- **Fable의 약점 1 (프로토타입 참조 필드 공유)**: `ggui.New(Dial{...})`는 Go 값 복제(`*n = s.proto`)라, 사용자가 실수로 `Dial` 구조체에 `map`/포인터 상태를 넣어두면 복제본끼리 공유된다. → **Carbon의 `Custom(func(m *Mount) *dialNode)` 클로저 팩토리**를 쓰면 마운트마다 새 구조체를 생성하므로 `Mount` 메서드 1개도 줄고(2메서드 `Layout`/`Paint`) 참조 공유 실수도 원천 차단된다.
- **Astra의 약점 2 (`plan` 전용 순회 & 함수형 옵션 네임스페이스)**: 자식 페인트를 `plan`으로만 제한하면 커스텀 클립/스크롤/오버레이 자유도가 줄고, `Box(x, Pad(16), BindFill(f))` 함수형 옵션은 100+ 위젯 간 옵션 함수 이름 충돌(`Pad`, `Width`, `BindDisabled`)과 가독성 저하를 유발한다. 반면 Astra의 **구체 `Widget` 값(nil 인터페이스 차단)**과 **역할 프리셋(`Slider` 등)** 아이디어는 매우 우수하다.
- **Carbon의 약점 3 (`Paint` 내 `Handlers` 매 프레임 등록)**: `Paint`마다 `Handlers` 리터럴과 클로저를 새로 만들면 프레임당 할당과 GC 부담이 생긴다. → **Fable의 `Mount` 시 1회 등록(`m.Handle`)**이 0-alloc으로 우월하다.

---

## 4. 취합 권고: 두 가지 최종 후보

### 선택지 1 (권고). **Fable 코어 + Carbon `Custom` 팩토리 합성안**
> *"기존 `ggui`의 간결한 플루언트 문법과 커스텀 페인트 자유도를 유지하면서, `child.Paint`·`M-3`·`M-1`/`M-2`·`L-4`·`U-4`·`goid`를 구조적으로 뿌리 뽑는다."*

- **선언(`Widget`)**: 불변 값 타입(내장 위젯은 값 플루언트 체이닝 + `gguigen` 코드생성 + `fluent[W]` 컴파일 단언). `Layout`/`Paint` 없음 → `child.Paint`/`child.Layout` **컴파일 에러**.
- **커스텀 위젯**: **1타입 + 2메서드(`Layout`/`Paint`)**:
  ```go
  func Dial(value ggui.State[float64], name string) ggui.Widget {
      return ggui.Custom(func(m *ggui.Mount) *dialNode {
          d := &dialNode{val: value, name: name, needle: m.Spring(value)}
          m.Handle(ggui.Handlers{Pointer: d.pointer, Key: d.key, CaptureDrag: true, ...})
          return d
      })
  }
  ```
- **레이아웃·페인트·무효화 (Fable 코어)**:
  - `Layout(lc *ggui.Layout, c Constraints) Size` → `lc.Measure`/`lc.Place` 기록에서 **`Absent`와 `Baseline` 자동 유도** (래퍼 전달 코드 **0줄**).
  - `Paint(pc *ggui.Paint)` → `pc.Child(slot)` / `pc.ChildAt(slot, pt)`.
  - **읽은 컨텍스트 = 무효화 채널** (`lc.Prop`/`lc.Get` → layout dirty, `pc.Prop`/`pc.Get` → 레이아웃 0회 + 부분 damage).
  - **`m.Handle(Handlers{...})`** 마운트 1회 등록(프레임당 할당 0).
  - **Zero-`goid` 마운트 정체성 + `m.Keep[S]` + `ggui.Stable(w)`** (`Responsive` 중첩 구조 변경에도 포커스·IME 유지).
- **Go 한계 보완선**: 값 플루언트 결과 폐기(`b := Box(x); b.Pad(16)`)는 오탐 0% `gguivet` 40줄(`discardedwidget`)로 차단, 컨텍스트 탈출은 D1과 같은 `ctxescape` 분석기 + 상시 O(1) 패스/소유자 검사로 차단.

### 선택지 2. **Astra 순수 선언안 (구체 `Widget` + 함수형 옵션 + `plan` 자동 순회)**
> *"`gguivet` 없이 `b.Pad(16)` 폐기와 `nil` 위젯까지 Go 컴파일러 혼자서 막고, 컨테이너 `Paint` 루프 자체를 없앤다."*

- `type Widget struct { spec *recipe }` (구체 값 → `nil` 위젯 불가) + `Box(x, Pad(16), BindFill(f))` 함수형 옵션 + `Layout`이 반환하는 `plan` 기반 엔진 자동 페인트 + `Responsive(bp, Vertical, Horizontal, children...)`.
- **감수할 점**: 기존 플루언트 체이닝을 전부 함수형 옵션으로 전환(옵션 네임스페이스 관리 비용), 커스텀 컨테이너의 페인트 순서/클립/효과를 모두 `plan` 스키마로 표현해야 함, 중첩 구조가 다른 `Responsive` 화면의 배치 제약.

---

## 5. 최종 결정 (ADR: 선택지 1 확정)

**선택지 1 (Fable 코어 + Carbon `Custom` 팩토리 합성안)**을 D2의 최종 아키텍처로 확정한다.

### 확정 핵심 규약
1. **불변 값 선언 `Widget` + 불투명 `Slot`**:
   - `Widget`에는 `Layout`/`Paint`가 없다(`Blueprint() Blueprint`로 봉인). 자식은 마운트 시 `m.Child(w)`/`m.Children(ws)`로 불투명 `Slot`을 얻고, 오직 `lc.Measure(slot, c)` / `lc.Place(slot, pt)` / `pc.Child(slot)` / `pc.ChildAt(slot, pt)`로만 구동한다 → `child.Paint`/`child.Layout` 직접 호출은 **컴파일 에러**.
   - 동일 `Widget` 값의 다중 배치(`Row(a, sep, b, sep)`)는 자리마다 독립 노드가 마운트되어 **100% 안전**(`M-3` 소멸).
2. **커스텀 위젯 1타입 단순성 (`ggui.Custom` / `ggui.Leaf`)**:
   - 상태 있는 커스텀 위젯은 Carbon의 클로저 팩토리 `ggui.Custom(func(m *ggui.Mount) *myNode { ... })`로 마운트마다 새 노드를 생성한다 → **구조체 1개 + 2메서드(`Layout`/`Paint`)**로 단순하고, 프로토타입 값 복제 시의 참조 필드 공유 함정을 원천 제거한다.
3. **컨텍스트 유도 기반 레이아웃·2채널 무효화·핸들러 (Fable 코어)**:
   - `Layout(lc *ggui.Layout, c Constraints) Size`는 `Size`만 반환하며, 프레임워크가 `lc.Measure`/`lc.Place` 기록에서 `Absent`와 `Baseline`을 **자동 유도**한다(`lc.Present()`/`lc.Baseline(y)`로만 예외 명시 → 래퍼 전달 코드 0줄).
   - **읽은 컨텍스트 = 무효화 채널**: `lc.Prop`/`lc.Get` 변경은 레이아웃 dirty, `pc.Prop`/`pc.Get` 변경은 레이아웃 0회 + 해당 노드 Rect만 부분 damage 리페인트(`M-1`/`M-2` 소멸).
   - **15개 선택적 인터페이스 → `m.Handle(ggui.Handlers{...})` 1회 등록** (프레임당 할당 0, 오타·시그니처 불일치 컴파일 에러).
4. **Zero-`goid` 마운트 정체성 + `Keep` + `Stable`**:
   - 정체성(`ident`)은 생성 시점이 아닌 마운트 트리 경로(부모 + 슬롯 인덱스/키)로 발급하여 D1의 Zero-`goid`를 100% 완결한다.
   - `Responsive` 등 자리가 달라지는 분기 전환에서 포커스·캐럿·스크롤(`m.Keep[S]`)을 유지하려면 `ggui.Stable(w)` 또는 `.Key(k)`를 명시한다.
5. **내장 위젯 불변 값 플루언트 + `gguigen` + `gguivet`**:
   - 내장 위젯은 불변 값 타입 플루언트 체이닝(`widget.Box(x).Pad(8).BindFill(f)`)으로 통일하고 `gguigen` + `fluent[W]` 컴파일 단언으로 `U-4`와 `X`/`BindX` 대칭을 보장한다.
   - 값 세터 결과 폐기(`b.Pad(16)`)는 오탐 0% `gguivet`(`discardedwidget`)으로, 컨텍스트 탈출은 `ctxescape` + 상시 O(1) live/소유자 검사로 마감한다.

