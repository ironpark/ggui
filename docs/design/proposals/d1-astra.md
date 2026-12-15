# D1 · 읽을 수 있는 쪽에 Get을 둔다

**권고안은 빌더에서 시그널 자체를 전달하고, 값이 필요한 콜백에만 읽기 권한을 주는 것이다.** 예를 들어 `TextBind(title)`, `b.Map(count, strconv.Itoa)`, `u.Set(name, "Kim")`으로 쓴다. 여러 입력을 조건부로 읽을 때만 `r.Get(a) + r.Get(b)`가 필요하다. Go 1.27의 제네릭 메서드 덕분에 서로 다른 T를 하나의 구체 수신자에서 추론할 수 있다.

`x.Get()`을 빌더와 계산식에서 똑같이 보이게 두고 한쪽에서만 컴파일 오류를 내는 방법은 없다. Go는 호출자의 어휘적 위치에 따라 메서드 집합을 바꾸지 않는다. `x.Read(tr)` 역시 tr의 출처나 유효 기간까지 증명하지 못한다. **정적 보장은 콜백이 받은 인자와 정상적으로 생성한 핸들만 쓰는 경우에 대한 것이다.** 아래에서 이 경계를 깨는 코드도 보인다.

## 1. 공개 표면

| 받는 곳 | 문맥 | 허용하는 일 |
|---|---|---|
| 창 루트, 컴포넌트, 분기, 행 | Build | 현재 마운트에 상태·구독을 등록하고 위젯을 구성 |
| Derived | Read | 이번 평가의 의존성 수집 |
| 이벤트, Watch 본문, 작업 완료, Post 본문 | UI | 비구독 Peek, 쓰기, 현재 소유자에 작업 시작 |
| 작업 함수 | context.Context와 입력값 | 취소 확인, 결과 반환 |
| 외부 생산자 | Port | 지정한 대상에 콜백 예약 |

다음은 하나의 패키지로 검사할 수 있는 API 모형이다. 예제도 같은 패키지 표기로 쓴다. 실제 소비자는 공개 이름에 패키지 접두사를 붙인다. 기존 Widget은 여기서 자리만 표시했다. panic 본문은 구현 생략을 뜻한다.

```go
package demo

import (
    "context"
    "fmt"
    "strconv"
    "strings"
)

type Widget interface{ widget() }
type Builder func(Build) Widget
type Cleanup = func()
type Action func(UI)

type mount struct{ id uint64 }
type evaluation struct{ id uint64 }
type turn struct{ id uint64 }
type target struct{ id uint64 }
type Build struct{ m *mount }
type Read struct{ e *evaluation }
type UI struct{ t *turn }
type Port struct{ p *target }
type App struct{ root Port }

type node[T any] struct{ value T }
type Source[T any] interface{ source() *node[T] }
type Signal[T any] struct{ n *node[T] }
type State[T any] struct{ cell *node[T] }

func (s Signal[T]) source() *node[T] { return s.n }
func (s State[T]) source() *node[T] { return s.cell }
func (s State[T]) View() Signal[T] { return Signal[T]{s.cell} }

func (Build) State[T any](initial T) State[T] { panic("stub") }
func (Build) Map[A, B any](x Source[A], f func(A) B) Signal[B] { panic("stub") }
func (Build) Derived[T any](f func(Read) T) Signal[T] { panic("stub") }
func (Read) Get[T any](x Source[T]) T { panic("stub") }
func (UI) Peek[T any](x Source[T]) T { panic("stub") }
func (UI) Set[T any](x State[T], v T) { panic("stub") }
func (UI) Update[T any](x State[T], f func(T) T) { panic("stub") }

func (Build) Watch[T any](x Source[T], f func(UI, T)) Cleanup { panic("stub") }
func (Build) Effect[T any](x Source[T], f func(UI, T) Cleanup) Cleanup { panic("stub") }
func (Build) OnCleanup(f Cleanup) { panic("stub") }
func (UI) Async[I, O any](input I, work func(context.Context, I) (O, error),
    done func(UI, O, error)) Action { panic("stub") }
func (Build) Port() Port { panic("stub") }
func (Port) Post(f Action) bool { panic("stub") }
func (App) Port() Port { panic("stub") }
func (App) Window(title string, build Builder) { panic("stub") }

type Store[M any] struct{ model *M }
func (Build) Store[M any](model *M) Store[M] { panic("stub") }
func (UI) Edit[M any](s Store[M], change func(*M)) { panic("stub") }
func (Build) Select[M, T any](s Store[M], get func(*M) T) Signal[T] { panic("stub") }

func Column(children ...Widget) Widget { panic("stub") }
func Text(s string) Widget { panic("stub") }
func TextBind(s Source[string]) Widget { panic("stub") }
func Input(s State[string]) Widget { panic("stub") }
func Button(label string, click Action) Widget { panic("stub") }
func If(cond Source[bool], then Builder) Widget { panic("stub") }
func EachKeyed[T any, K comparable](rows Source[[]T], key func(T) K,
    row func(Build, Signal[T]) Widget) Widget { panic("stub") }
```

- Source는 하나의 비공개 메서드로 읽기 입력을 통일한다. 구체 State와 Signal은 필드 이름도 다르게 둔다. 비공개 필드만으로는 동일한 기반 구조체 사이의 명시적 변환을 막지 못한다. 읽기 전용 인자에는 `s.View()`를 넘긴다. Source에 State를 그대로 넣으면 타입 단언으로 복구할 수 있다. 외부 입력은 상태와 Post를 통해 연결한다.
- 제네릭 메서드는 구체 타입에만 둔다. Source의 메서드는 수신 인터페이스에 이미 정해진 T만 사용한다. Read와 UI를 임베딩으로 합치지 않는다. Build에는 Peek도 쓰기도 없다. UI에는 Get이나 구독 생성이 없다.
- Store는 M을 모델 본체로 정의한다. `b.Store(&Form{})`의 결과는 `Store[Form]`이며 Edit는 항상 `*Form`을 받는다. Edit 종료 시 버전 하나를 발행하고 Select를 재평가한다. 포인터를 제자리 변경하는 기존 Field는 제거한다. 값 갱신은 Update로 새 값을 반환하고 가변 모델은 Edit로만 발행한다. 기본 State 쓰기는 항상 발행하고, 중복 제거가 필요하면 명시적인 동등성 함수를 받는 별도 연산을 둔다. 포인터 동일성이나 인터페이스 비교 가능성을 추측하지 않는다.

## 2. 사용자 코드

### ① 카운터와 파생 텍스트

```go
func Counter(b Build) Widget {
    count := b.State(0)
    twice := b.Map(count, func(n int) int { return 2*n })
    return Column(
        TextBind(b.Map(twice, strconv.Itoa)),
        Button("+1", func(u UI) {
            u.Update(count, func(n int) int { return n+1 })
        }),
    )
}
```

숫자 두 개를 함께 표시하려면 `b.Derived(func(r Read) string { return fmt.Sprintf("%d × 2 = %d", r.Get(count), r.Get(twice)) })`로 바꾼다. 포맷 함수에는 일반 값만 준다. 반응형 포맷에서 임의의 `...any`를 검사하는 GetAny 경로를 없앤다.

### ② 폼 검증과 저장 취소

```go
type Form struct{ Name string }

func Editor(b Build, save func(context.Context, Form) (string, error)) Widget {
    name := b.State("")
    message := b.State("")
    valid := b.Map(name, func(s string) bool { return strings.TrimSpace(s) != "" })
    var cancel Action
    stop := func(u UI) {
        if cancel != nil {
            cancel(u)
            cancel = nil
        }
    }
    b.Watch(name, func(u UI, _ string) {
        stop(u)
        if u.Peek(valid) {
            u.Set(message, "")
        } else {
            u.Set(message, "이름을 입력하세요")
        }
    })
    return Column(Input(name), TextBind(message),
        Button("저장", func(u UI) {
            if !u.Peek(valid) { return }
            stop(u)
            input := Form{Name: strings.TrimSpace(u.Peek(name))}
            u.Set(message, "저장 중")
            cancel = u.Async(input, save, func(u UI, id string, err error) {
                cancel = nil
                if err != nil {
                    u.Set(message, err.Error())
                    return
                }
                u.Set(message, "저장됨 "+id)
            })
        }),
        Button("취소", func(u UI) {
            if cancel != nil {
                stop(u)
                u.Set(message, "저장 취소")
            }
        }))
}
```

Watch는 최초에도 한 번 실행한다. 편집·재저장·취소 시 이전 작업의 완료 권한을 UI 큐에서 즉시 폐기하고 context를 취소한다. 완료는 반드시 다음 UI 턴 이후에 배달하며 실행 직전에 작업 ID와 소유자의 생존을 확인한다. 이미 큐에 들어간 오래된 완료도 새 cancel을 지울 수 없다. 언마운트는 살아 있는 작업을 모두 취소한다. 서버에 이미 반영된 저장을 되돌리려면 별도 서버 계약이 필요하다.

### ③ 분기와 키별 로컬 상태

```go
type Row struct { ID int; Title string }

func List(b Build, rows Source[[]Row]) Widget {
    show := b.State(true)
    toggle := func(u UI) { u.Set(show, !u.Peek(show)) }
    return Column(Button("목록", toggle), If(show, func(branch Build) Widget {
        return EachKeyed(rows, func(x Row) int { return x.ID },
            func(row Build, item Signal[Row]) Widget {
                open := row.State(false)
                title := row.Map(item, func(x Row) string { return x.Title })
                return Column(TextBind(title),
                    Button("상세", func(u UI) { u.Set(open, !u.Peek(open)) }),
                    If(open, func(detail Build) Widget {
                        return TextBind(detail.Map(item, func(x Row) string {
                            return fmt.Sprintf("번호 %d", x.ID)
                        }))
                    }))
            })
    }))
}
```

같은 키의 교체는 item만 갱신한다. 재정렬은 open을 유지하고 삭제나 분기 해제는 해당 하위 트리를 폐기한다. 중복 키는 조정 전에 오류로 처리한다. 가상화로 행을 언마운트해도 남길 상태는 상위 모델에 키별로 둔다. 형제 목록은 각자의 마운트 아래에서 키를 해석한다. 이 경우 문자열 Remember가 필요 없다.

### ④ 두 창과 외부 생산자

```go
func feed(ctx context.Context, p Port, dst State[string], in <-chan string) {
    for {
        select {
        case <-ctx.Done():
            return
        case line, ok := <-in:
            if !ok || !p.Post(func(u UI) { u.Set(dst, line) }) { return }
        }
    }
}

func Windows(app App, in <-chan string) {
    app.Window("메인", Counter)
    app.Window("로그", func(b Build) Widget {
        latest := b.State("")
        ctx, cancel := context.WithCancel(context.Background())
        b.OnCleanup(cancel)
        go feed(ctx, b.Port(), latest, in)
        return TextBind(latest)
    })
}
```

App이 자체 디스패처를 소유하고 각 창은 그 아래 독립 루트다. b.Port()는 현재 마운트까지 대상을 좁힌다. 따라서 메인 창 종료 뒤에도 로그 창이 살아 있으면 갱신된다. App.Port()는 앱 수명 작업 전용이다. Post의 true는 큐 수락만 의미한다. 닫힌 대상은 false를 반환하며 수락 뒤 폐기된 대상은 실행 전에 걸러낸다. 종료와 전송은 같은 잠금으로 순서화하고 콜백은 잠금 밖에서 실행한다. 창별 접근은 대상과 상태의 소유 관계를 확인한다. 포커스나 첫 창으로 대체하지 않는다.

## 3. 컴파일 오류로 확인하는 다섯 가지 경계

각 함수는 독립적으로 위 모형에 추가한다. 실패 줄을 한 줄씩 남겨도 같은 원인으로 거절되어야 한다.

```go
func badBuild(b Build) Widget {
    title := b.State("초기값")
    return Text(b.Peek(title))
}
```

1. Build에는 Peek이 없다. `title.Get()`도 정의되지 않았고 `Text(title)`은 string 자리에 State를 넘긴다. TextBind가 허용된 경로다.

```go
func badOwner(x Signal[int], work func(context.Context, int) (int, error)) {
    Effect(x, func(UI, int) Cleanup { return nil })
    Async(1, work, func(UI, int, error) {})
}
```

2. 두 패키지 함수가 존재하지 않는다. 메서드 식 `Build.Effect[int]`와 `UI.Async[int, int]`에도 첫 인자로 수신자가 필요하다. 생존하는 소유자라는 증명은 별개다.

```go
func badWatch(b Build, x, y Signal[int]) {
    b.Watch(x, func(u UI, _ int) { _ = u.Get(y) })
}
```

3. UI에 Get이 없다. `u.Peek(y)`는 허용되며 Watch의 구독 집합은 x 하나로 고정된다. y도 필요하면 두 값을 읽는 Derived를 입력으로 준다.

```go
func badWorker(p Port, dst State[string]) {
    dst.Set("완료")
    p.Set(dst, "완료")
}
```

4. State와 Port 어디에도 Set이 없다. 이 검사는 함수가 고루틴인지 판별하지 않는다. feed처럼 UI 없이 실행되는 함수에서 직접 쓰기 경로를 없앤다.

```go
func badModel(b Build, u UI) {
    _ = b.Store(Form{})
    s := b.Store(&Form{})
    u.Edit(s, func(f Form) { f.Name = "복사본" })
    _ = b.Field(b.State(&Form{}), func(f *Form) *string { return &f.Name })
}
```

5. Store 인자는 *M이며 Edit의 두 번째 인자는 `func(*Form)`이어야 한다. Field는 공개 목록에서 제거했으므로 모든 State에서 거절된다. Go에는 임의 T가 포인터가 아님을 나타내는 일반 제약이 없다. 이 설계는 값 구조체용 Field도 포기한다.

## 4. 구현 계약과 한계

- **문맥 보관은 컴파일된다.** `UI{}`, `Build{}`, `Read{}`도 만들 수 있다. 포인터 내부에 매 호출마다 별도 유효 기간을 두고 반환 시 defer로 닫는다. 재사용하는 슬롯에는 세대를 붙인다. 비어 있거나 만료된 문맥, 부모 Build를 행에서 재사용하는 경우, 다른 창 상태 접근은 그래프에 닿기 전에 진단한다. 장기 보관 가능한 것은 Port와 상태 핸들이다. 상태 수명은 소유자를 넘지 않는다.
- **동시 캡처는 더 어렵다.** `go func(){ u.Set(x, 1) }()`은 컴파일되며 원래 턴이 열려 있으면 만료 검사도 통과한다. 프로덕션 UI 실행기를 OS 스레드에 고정하고 플랫폼별 현재 스레드 확인을 문맥 진입 시 적용한다. 외부에서 재진입 가능한 Get·Peek·쓰기·등록도 검사 대상이다. 스레드 확인이 없는 백엔드는 동일한 보장을 주장할 수 없다. Probe는 브라우저나 네이티브 창 없이 독립 실행기와 테스트 큐를 주입한다. 캡처 린트와 race 테스트는 보조 수단이다.
- **순수성·깊은 복사도 증명되지 않는다.** `u.Peek(ptr).Name = "x"`, 외부에 남은 모델 별칭, 작업에 넘긴 슬라이스의 동시 변경은 가능하다. 가변 입력은 경계에서 복사하고 Select는 값 투영을 반환한다. nil 모델과 nil Source는 등록 시 검사한다. fmt.Sprint로 핸들을 문자열화하는 우회도 Go가 허용한다.
- **구독과 평가를 분리한다.** 모든 빌더는 마운트 시 실행한다. 그래프 생성은 Build에서만 허용하고 전역 Base로의 폴백을 제거한다. Derived는 평가마다 직접 받은 Read에 의존성을 기록하고 분기 변경 시 이전 간선을 정리한다. Watch와 Effect는 입력 안정화 후 레이아웃 전에 최초 1회 및 배치당 변경 시 실행한다. Effect의 이전 정리는 재실행 직전과 최종 폐기 시 한 번씩 수행한다. 콜백 쓰기는 다음 안정화 단계로 보내며 자기 입력을 반복 갱신하는 순환은 런타임 진단 대상이다. Observe와 Follow는 통합한다.
- **goid 제거 범위**는 internal/reactive/scope.go의 listener와 owner를 넘어선다. 레이아웃 기록기는 Layout의 Env에, 페인트 기록기는 Canvas에, 타이머·dirty 큐·스크래치는 실행기에 둔다. 서브트리 환경은 `b.Env() Signal[Env]`로 노출하고 Provide가 만든 가장 가까운 값을 전달한다. 창이 없는 Probe에서는 선택적 창 조회가 실패를 명시한다. Current 계열과 암묵적 Scope.Run, 기존 Get 호환 경로를 함께 걷어내야 전역 scopes 맵을 삭제할 수 있다.

## 5. 대안과 검증

| 안 | 일상 코드 / 복잡한 식 | 정적 안전성 | goid 의존 | 학습 곡선 |
|---|---|---|---|---|
| 권고안 | TextBind(x), b.Map(x, f) / r.Get(x) | 문맥별 메서드와 입력 타입 검사 | 없음 | 빌더·계산·이벤트 세 문맥 |
| 명시적 토큰 | x.Read(tr), x.Set(ui, v) | 같은 권한 분리 시 동등 | 없음 | 읽기마다 토큰 선택 |
| 암묵적 Get | x.Get() | 빌더와 계산식이 같은 호출을 허용 | 현 구현은 사용 | 첫 사용은 쉽고 추적 규칙을 별도로 학습 |

명시적 토큰 안에도 Map과 바인딩을 제공할 수 있다. 권고안의 이점은 복잡한 식에서 읽기마다 몇 글자를 줄이고, 자동 완성에서 현재 가능한 동작을 한 수신자에 모으는 데 있다. 비용은 기존 사용자 정의 Get 구현체와의 호환성, 문맥 전달, 동적 수명 검사다.

구현 시에는 외부 패키지의 정상 예제와 오류 예제를 각각 컴파일해 비공개 필드와 타입 추론까지 검증한다. 실행 테스트에서는 y만 변경했을 때 Watch 호출 횟수가 그대로인지, 메인 창 종료 후 보조 창의 실제 표시 문자열이 바뀌는지 확인한다. Probe.Find 실패를 텍스트 부재의 근거로 쓰지 않는다. 퍼징은 키 교체·재정렬·삭제와 작업 시작·취소·완료·창 닫기의 순서를 섞고, 참조 모델과 비교해 살아 있는 키의 상태 보존, 폐기 후 완료 0회, 정리 중복 0회를 검사한다.

**문서 검증 결과** — Go 1.27.4에서 위 API 모형과 정상 예제 네 개를 한 패키지로 컴파일해 통과했다. 오용 예제 다섯 개를 각각 추가했을 때 모두 해당 줄에서 예상한 오류가 발생했다. 구현을 생략했으므로 실행 동작은 검증 범위 밖이다.
