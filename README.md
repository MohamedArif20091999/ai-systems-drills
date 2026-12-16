# ai-systems-drills

Focused drills in Go concurrency and LLM serving, plus a Python eval harness.

| # | Drill | Location | Status |
|---|-------|----------|--------|
| 1 | Rate limiter | `drills/01-rate-limiter/` | Not started |
| 2 | Batch processor | `drills/02-batch-processor/` | Not started |
| 3 | LRU cache | `drills/03-lru-cache/` | Not started |
| 4 | HTTP LLM client | `drills/04-http-llm-client/` | Not started |
| 5 | SSE proxy | `drills/05-sse-proxy/` | Not started |
| 6 | Mini-RAG + LLM-as-a-Judge evals (Python) | `evals/` | Not started |

Shared benchmark helpers live in `pkg/benchutil/`.

## Usage

```sh
make test   # go test -v ./...
make race   # go test -race -v ./...
```
