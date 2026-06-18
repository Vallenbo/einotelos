# AGENTS.md

## Project overview

Go + CloudWeGo Eino v0.7.8 LLM framework tutorial.  
Module path: `github.com/NuyoahCh/einotelos`, Go 1.25.0.

Two disjoint entrypoints:
- **`einox/`** — web app (AI learning assistant with chat, RAG, tools, SSE)
- **`lab01/`..`lab12/`** — standalone `package main` programs, one per concept

Module 3 ("内容增强篇") is marked "to be implemented" — no files exist yet.

## Commands

```bash
go run ./einox                        # web app (needs ARK_API_KEY + ARK_MODEL_NAME)
go run ./einox -port 3000             # custom port
go run ./labXX/path/to/file.go        # any individual lab
go mod download && go mod tidy        # install deps
```

No tests (`_test.go` = zero files), no CI/CD, no Makefile, no linter/formatter config.

## Important structural facts

- **Every lab file is `package main`** — except `lab11_MultiAgent/00_common/` (shared helper, `package common`) and `einox/` subpackages (`config`, `model`, `server`, etc.).
- **Multiple `package main` files can coexist in the same subdirectory** within labs. Run them individually: `go run ./lab03_ChatModel/02_callback/option_callback.go`.
- `output/` mirrors `lab*/` with markdown docs.

## Env vars

| Variable | Required for | Default |
|---|---|---|
| `ARK_API_KEY` | einox, most labs | — |
| `ARK_MODEL_NAME` | einox | `doubao-pro-32k` |
| `DEEPSEEK_API_KEY` | lab01 | — |
| `ARK_EMBEDDING_MODEL` | einox (embedding) | `doubao-embedding` |
| `ARK_BASE_URL` | einox | `https://ark.cn-beijing.volces.com/api/v3` |
| `VECTOR_DB_TYPE` | einox | `memory` |

`.env` files are gitignored. Use `export VAR=val` or `.env`.

## Setup order

```bash
git clone <repo> && cd einotelos
go mod download && go mod tidy
export ARK_API_KEY=... ARK_MODEL_NAME=...
go run ./einox
```

Full guide in `lab.md`.
