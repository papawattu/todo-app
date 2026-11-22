# todo-app

Simple web-based todo application.

**Dogfood target** for Coxswain Phase 9 (Adoption) — see
`docs/PLAN-PHASE9-ADOPTION.md` in the coxswain repo.

## Status

Skeleton — the first real Coxswain Loop goal will build the basic CRUD todo app
on top of this.

## First goal (A0)

Build a basic CRUD todo web app:

- GET / — list todos (HTML page)
- POST /todos — create a todo
- DELETE /todos/{id} — delete a todo
- Persistence: in-memory for v1 (SQLite for v2)

Stack: pick the simplest that works (Python/FastAPI or Go/net/http). No auth in v1.

## Dogfood run evidence

Each run's evidence (loop.yaml, plan attempts, events, README) lands in the
coxswain repo under `.samples/dogfood-real-<TS>/` — not in this repo.
