# Echo 서버 Graceful Shutdown 구현 요약

## 설계 포인트

- liveness(`/healthz`): 프로세스가 살아있는지, 항상 200
- readiness(`/readyz`): 트래픽 수용 가능 여부, 종료 직전 false→503
- 종료 시퀀스: SIGTERM 수신 → readiness=false → Echo.Shutdown(10s) → 종료

## Go Context 철학

- 요청 단위의 생명주기: `context.Context`는 취소와 데드라인을 상위→하위 고루틴으로 전파합니다. 긴 작업, 외부 호출은 반드시 컨텍스트를 인자로 받아 중단 가능해야 합니다.
- 불변성과 명시성: 컨텍스트는 값으로 전달하지만 내부 상태는 불변이며, API는 `ctx context.Context`를 첫 번째 인자로 받는 관례를 따릅니다.
- 리소스 누수 방지: 취소 신호를 체크해 블로킹 I/O를 빠르게 반환시키고, 타임아웃을 통해 영원히 걸리지 않게 만듭니다.

### 핸들러/서비스 전파 규칙

```go
// 컨트롤러
func (h *Handler) Do(c echo.Context) error {
    ctx := c.Request().Context()
    if err := h.svc.Work(ctx, c.Param("id")); err != nil { /* ... */ }
    return c.NoContent(http.StatusOK)
}

// 서비스
func (s *Service) Work(ctx context.Context, id string) error {
    // 외부 호출에 데드라인 부여
    ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
    defer cancel()
    return s.repo.Save(ctx, id)
}
```

## 데모 엔드포인트

- `GET /debug/slow?d=5s` 지연 응답(기본 5s)
- `POST /debug/shutdown` 내부적으로 SIGTERM 트리거

## 재현 방법

1. 서버 실행 후 슬로우 요청을 보내고, 바로 종료 트리거

```bash
curl "http://localhost:5678/debug/slow?d=5s" &
curl -X POST http://localhost:5678/debug/shutdown
```

2. 종료 중에는 `/readyz` 가 503을 반환

```bash
curl -i http://localhost:5678/readyz
```

## 기대 로그/동작

- "waiting interrupt signal ..." 이후 종료 신호 수신
- readiness=false 저장 후 10초 타임아웃으로 Graceful Shutdown
- 진행 중 요청(`/debug/slow`) 완료 후 정상 종료

### 종료 중 신규 요청 거부 로그

종료 진입 후에는 신규 요청을 503으로 거부합니다.

예시 로그:

- readiness=false: reject new request path=/api/posts
- shutting down gracefully...
- http: Server closed

재현:

```bash
curl "http://localhost:5678/debug/slow?d=5s" &

curl -i http://localhost:5678/readyz

curl -X POST http://localhost:5678/debug/shutdown
```

## Graceful Shutdown in Go 실전 팁

- 종료 순서 고정: readiness=false → `Server.Shutdown(ctx)` → 최종 `cancel()`
- 넉넉한 타임아웃: 트래픽 특성에 맞게 5~30s 사이로 조정
- 핸들러는 컨텍스트 체크: 루프/슬립 구간에서 `select { case <-ctx.Done(): ... }`로 빠르게 반환
- 외부 리소스: DB 풀/큐 소비자는 `Shutdown` 전에 신규 작업 수락 중단, 잔여 작업만 처리
