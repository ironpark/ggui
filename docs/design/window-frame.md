# Window 프레임 실행과 다음 프레임 예약

기준 커밋 `2ed8e3f`. ggui 루트 패키지 안에서 실행 순서와 책임을 분명히 한다.
공개 API, ggwd와 ggfx, 공용 frameLoop와 frameClock의 정책은 유지한다.

1. 실제 창과 WindowProbe가 공유하던 frameOn을 [window_frame.go](../../window_frame.go)로 옮긴다.
   beginFrame → 입력 수집·idle 판정·전달 → 닫힘 검사 → tick → draw →
   오류 검사 → 제출 통계·커서 갱신 → 닫힘 검사 → 다음 프레임 결정 순서를 유지한다.
   첫 포인터 관측과 실제 이동을 구분하고 전달 중 RepaintAll 호출, 창 좌표로 배치할 수 없는 포인터 영역,
   국소 재페인트의 우선순위 및 pointerRead 처리를 보존한다.
2. Window.frameSetOffload 임시 필드를 제거하고 draw에 offloadSink를 직접 넘긴다.
   window_draw.go는 페인트 방식 선택과 실행을 맡는다.
3. endFrame, wantsFrame, markWanted와 예약 계산을 모은다. 모든 dirty 사유를
   기록하고 통계 사유 하나만 고르는 순서를 유지한다. 즉시 실행이면 takePacedStep,
   대기면 takeWakeAligned를 한 번 호출한다. pacedStep에는 정렬 전 값을 저장한다.
4. 네이티브 runFrameEvent에서 IME 동기화, 커서 반영 후 기존 타이머를 정리하고
   숨김·최소화 검사, 즉시 요청 또는 지연 타이머 설치를 별도 메서드로 분리한다.
   닫힘과 오류 조기 반환, 통계 defer 위치를 유지한다.

## Carbon·Fable 독립 검토와 회귀 테스트

- 입력 전달 중 RepaintAll은 같은 world의 delivered 카운터를 증가시킨다.
  일반 상태 변경은 별도 경로에서 감지한다. 변환된 영역도 전체를 다시 그리며,
  위치가 알려진 포인터 이벤트는 필요한 영역만 갱신한다.
- 즉시 실행할 때는 시계에 대기 기한을 설정하지 않는다. 2초 뒤에 프레임이
  도착해도 시간은 최대 100ms만 진행한다. 대기 중이던 창은 요청한 시각까지
  진행할 수 있다. 창을 숨기거나 최소화할 때는 기존 타이머도 중단한다.
- [프레임 테스트](../../window_frame_test.go)에서 첫 포인터 관측과 이동,
  입력 영역별 그리기, 작업 중 닫힘, 타이머 취소, 여러 예약 사유의 동시 기록,
  시간 보정, 두 창의 Paced 주기 정렬과 빠른 창을 숨긴 후 복원을 확인한다. 네이티브 IME 동기화는 실제 창에 남긴다.

## 측정

Apple M5 Ultra, darwin/arm64에서 같은 WindowProbe 벤치마크를 변경 전후
번갈아 300ms씩 10회 실행했다. 첫 구현에서 건너뛴 프레임의 비용이 3.47%
증가해 endFrame과 wantsFrame에 드래그 여부만 넘기도록 수정했다.

| 프레임 | 변경 전 | 최종 | 프레임당 할당 횟수 전후 |
| --- | ---: | ---: | ---: |
| 건너뜀 | 259.3 ns | 257.2 ns | 1 → 1 |
| 전체 | 789.4 ns | 791.6 ns | 8 → 8 |
| 부분 | 779.5 ns | 777.5 ns | 8 → 8 |

전체·부분 그리기 시간 차이는 통계적으로 유의하지 않았다. WindowProbe.Step의
결과 생성 비용을 포함한 값이다. 실제 GPU와 창 시스템의 지연은 측정하지 않았다.
