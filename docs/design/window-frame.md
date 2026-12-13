# Window 프레임 실행과 다음 프레임 예약

기준 커밋 `2ed8e3f`. ggui 루트 패키지 안에서 실행 순서와 책임을 분명히 한다.
공개 API, ggwd와 ggfx, 공용 frameLoop와 frameClock의 정책은 유지한다.

1. window_frame.go에 실제 창과 WindowProbe가 공유하는 frameOn을 둔다.
   beginFrame → 입력 수집·idle 판정·전달 → 닫힘 검사 → tick → draw →
   오류 검사 → 제출 통계·커서 갱신 → 닫힘 검사 → 다음 프레임 결정 순서를 유지한다.
   첫 포인터 관측과 실제 이동을 구분하고 전달 중 신호 쓰기, 위치 없는 이벤트,
   국소 재페인트의 우선순위 및 pointerRead 처리를 보존한다.
2. Window.frameSetOffload 임시 필드를 제거하고 draw에 offloadSink를 직접 넘긴다.
   window_draw.go는 페인트 방식 선택과 실행을 맡는다.
3. endFrame, wantsFrame, markWanted와 예약 계산을 모은다. 모든 dirty 사유를
   기록하고 통계 사유 하나만 고르는 순서를 유지한다. 즉시 실행이면 takePacedStep,
   대기면 takeWakeAligned를 한 번 호출한다. pacedStep에는 정렬 전 값을 저장한다.
4. 네이티브 runFrameEvent에서 IME 동기화, 커서 반영 후 기존 타이머를 정리하고
   숨김·최소화 검사, 즉시 요청 또는 지연 타이머 설치를 별도 메서드로 분리한다.
   닫힘과 오류 조기 반환, 통계 defer 위치를 유지한다.

수정 전 테스트로 입력·예약·중단 동작을 고정한다. WindowProbe 기반 프레임 비용과
할당을 변경 전후 비교한다. 워크스페이스와 태그별 테스트, race, WASM 빌드,
공개 API 비교 후 패치 릴리즈를 진행한다.
