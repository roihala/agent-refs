# Code — examples
> Real files. Before writing a kind of code, open the matching file and match its shape.

## Avoid (the AI tells)
- **`try/catch` that logs and returns `null`** → let it throw, or return a typed `{ data, error }` the caller must branch on (code-10, code-12).
- **Env read with `os.getenv(...)` / `process.env.X` scattered, defaults hiding missing values** → one schema-validated settings object that refuses to boot (code-11).
- **Hardcoded secrets or "changeme" defaults** → required field, no default; reject the placeholder outside dev (code-11 l.72-92).
- **One generic `utils.ts` / `helpers.py`** → name the module after the domain it owns (code-5 `catalog.ts`, code-7 `…Repository`).
- **ORM calls inside route handlers and services everywhere** → a repository class is the only thing that imports the ORM, with an explicit `select` (code-7).
- **Tests that assert on the mock they just configured** → call the real handler/route and assert on status + body (code-2), or on the query it sent.
- **Only happy-path tests** → one test per failure branch: not found, forbidden, invalid input, boundary values (code-2, code-14).
- **Comments that narrate the code (`// increment counter`)** → comment only the *why* and the non-obvious (code-4 l.152, code-6 l.87-92).
- **Boolean flags / `status` strings mutated from anywhere** → explicit states with named transitions (code-15).
- **Copy, labels and claims hardcoded in JSX** → one content object components read from (code-17 l.27-29).
- **Overloaded "smart" abstractions, factories for one implementation, config nobody asked for** → the smallest interface that hides the most (code-4: three methods).
- **Silent catch-all `except Exception:`** → catch the one known error, handle it, re-raise the rest (code-16 l.55, code-8 `cancelWithReference`).

## Examples

### code-1 · HTTP route handler (CRUD + ownership) — fastapi/full-stack-fastapi-template `backend/app/api/routes/items.py`
`approved 2026-12-07` · external · https://github.com/fastapi/full-stack-fastapi-template/blob/a79cf1cd4c4b3884b24a9361844726736ae423fb/backend/app/api/routes/items.py
File: [files/code-1-fastapi-items-route.py](files/code-1-fastapi-items-route.py)
- **Look at:** every handler is the same 4 beats: load → 404 → ownership 403 → act (l.57-62, 90-100); dependencies typed as `SessionDep, CurrentUser` so auth is in the signature, not the body; `model_dump(exclude_unset=True)` for PATCH-like updates (l.95).
- **Steal for:** any REST endpoint over a user-owned resource (FastAPI, or port the 4 beats to a Next.js `route.ts`).

### code-2 · Integration test (API against a real DB) — fastapi/full-stack-fastapi-template `backend/tests/conftest.py` + `backend/tests/api/routes/test_items.py`
`approved 2026-12-07` · external · https://github.com/fastapi/full-stack-fastapi-template/blob/a79cf1cd4c4b3884b24a9361844726736ae423fb/backend/tests/api/routes/test_items.py
File: [files/code-2-fastapi-items-api-test.py](files/code-2-fastapi-items-api-test.py)
- **Look at:** fixtures scoped by cost — session DB, module client, per-role token headers (l.21-48); one test per branch of code-1: ok / not_found / not_enough_permissions for each verb (l.60-214); asserts on status *and* the exact `detail` string.
- **Steal for:** testing a route you just wrote — mirror its branches one-to-one.

### code-3 · E2E browser test — fastapi/full-stack-fastapi-template `frontend/tests/items.spec.ts`
`approved 2026-12-07` · external · https://github.com/fastapi/full-stack-fastapi-template/blob/a79cf1cd4c4b3884b24a9361844726736ae423fb/frontend/tests/items.spec.ts
File: [files/code-3-playwright-items-e2e.spec.ts](files/code-3-playwright-items-e2e.spec.ts)
- **Look at:** locators by role and label only, never CSS (`getByRole("row").filter({ hasText })`, l.95); a fresh random user per describe with empty `storageState` (l.27-39); asserts the negative too — dialog closed, deleted row gone (l.70, 117).
- **Steal for:** Playwright tests for a CRUD screen; proving "it works where Roi will look".

### code-4 · Deep module, tiny interface — golang/sync `singleflight/singleflight.go`
`approved 2026-12-07` · external · https://github.com/golang/sync/blob/1f920df1e8fcf601d1aaf0f2ea500e1d2ccce105/singleflight/singleflight.go
File: [files/code-4-go-singleflight.go](files/code-4-go-singleflight.go)
- **Look at:** the whole public surface is `Do`, `DoChan`, `Forget` (l.95, 125, 214) over ~150 lines of hard concurrency; field comments state the locking contract (l.60-73); panics are captured with their stack and re-raised to every waiter (l.28-57, 152).
- **Steal for:** dedup/caching layers, "call this expensive thing once" helpers, any module where you're tempted to expose internals.

### code-7 · DB access layer (repository) — calcom/cal.com `PrismaBookingAuditRepository.ts`
`approved 2026-12-07` · external · https://github.com/calcom/cal.com/blob/ae027bb70e694e2d2c44569f398d6cbcee0389b1/packages/features/booking-audit/lib/repository/PrismaBookingAuditRepository.ts
File: [files/code-7-calcom-booking-audit-repository.ts](files/code-7-calcom-booking-audit-repository.ts)
- **Look at:** Prisma client injected via `deps` (l.16, 50), class `implements` an interface the rest of the app depends on (l.49); reusable `select` constants that exclude PII (l.22-47); JSON column validated with zod on the way out (`parsed`, l.52).
- **Steal for:** any Prisma/Supabase/SQL data access; method naming (`findAllForBooking`, not `getBookingAuditsForBooking`).

### code-8 · Background job queue + worker — calcom/cal.com `packages/features/tasker/`
`approved 2026-12-07` · external · https://github.com/calcom/cal.com/tree/ae027bb70e694e2d2c44569f398d6cbcee0389b1/packages/features/tasker
File: [files/code-8-calcom-tasker-queue-worker.ts](files/code-8-calcom-tasker-queue-worker.ts)
- **Look at:** one type map ties each task name to its payload type, so `create("sendSms", wrongPayload)` won't compile (l.13-48); worker = fetch batch → run handler → `succeed` or `retry` with backoff, isolated per task via `allSettled` (l.60-91); queue state lives in plain columns (`attempts < maxAttempts`, `scheduledAt < now`, l.101-131).
- **Steal for:** a cron-driven Postgres job queue in a Next.js/Supabase app. Note: no row claiming (`FOR UPDATE SKIP LOCKED`) — add it if two workers can run at once.

### code-9 · Form (Next.js Server Action + zod) — shadcn-ui/ui `form-next-demo*`
`approved 2026-12-07` · external · https://github.com/shadcn-ui/ui/blob/e4734c7c1a09272e5fad0713cee2b35979eedad4/apps/v4/registry/new-york-v4/examples/form-next-demo.tsx
File: [files/code-9-shadcn-next-server-action-form.tsx](files/code-9-shadcn-next-server-action-form.tsx)
- **Look at:** one zod schema shared by server and client (l.7-25); the action `safeParse`s and returns `fieldErrors` instead of throwing (l.41-48); `useActionState` gives state + `pending`, inputs re-seeded from returned values and disabled while pending (l.100, 141-142, 184); `aria-invalid` + `data-invalid` drive the error styling.
- **Steal for:** any form in a Next.js app; also the reference React component shape (small, composed primitives, no local state it doesn't need).

### code-10 · Typed API client — resend/resend-node `src/resend.ts`
`approved 2026-12-07` · external · https://github.com/resend/resend-node/blob/3ee859735f5adfa3e02bad6313fbd49e68d55862/src/resend.ts
File: [files/code-10-resend-api-client.ts](files/code-10-resend-api-client.ts)
- **Look at:** constructor fails loudly with the fix in the message (l.76); every call returns `{ data, error, headers }` — never throws for HTTP errors, so callers must branch (l.104-205); a deliberate abort is the one thing re-thrown (l.135); idempotency key as a first-class option (l.225).
- **Steal for:** wrapping any third-party or internal HTTP API in TS.

### code-11 · Config loader that refuses to boot — fastapi/full-stack-fastapi-template `backend/app/core/config.py`
`approved 2026-12-07` · external · https://github.com/fastapi/full-stack-fastapi-template/blob/a79cf1cd4c4b3884b24a9361844726736ae423fb/backend/app/core/config.py
File: [files/code-11-fastapi-settings-fail-loud.py](files/code-11-fastapi-settings-fail-loud.py)
- **Look at:** required values have no default (`SECRET_KEY: str`, l.27); types do validation (`PostgresDsn`, `EmailStr`, l.35); placeholder secrets are a hard error outside dev, a warning in dev (l.72-92); one module-level `settings` instance (l.95).
- **Steal for:** any service's settings (Python). TS equivalent: `@t3-oss/env-nextjs` `createEnv` with a zod schema.

### code-12 · Error hierarchy — encode/httpx `httpx/_exceptions.py`
`approved 2026-12-07` · external · https://github.com/encode/httpx/blob/e347fb5e93b91f7cf63a575f595f33db8d90fe20/httpx/_exceptions.py
File: [files/code-12-httpx-exceptions.py](files/code-12-httpx-exceptions.py)
- **Look at:** the module docstring *is* the tree, so callers know what to catch (l.5-37); errors carry context (`.request`, `.response`) and refuse to return `None` silently (l.71-73, 131); messages say what happened *and* the likely cause (`StreamConsumed`, l.162); a context manager attaches context at the boundary (l.218).
- **Steal for:** designing errors for a library, SDK, or service layer.

### code-13 · CLI entrypoint — benbjohnson/litestream `cmd/litestream/main.go`
`approved 2026-12-07` · external · https://github.com/benbjohnson/litestream/blob/043a31004190d565b90e28a3062a33b9e0376ffa/cmd/litestream/main.go
File: [files/code-13-litestream-cli-main.go](files/code-13-litestream-cli-main.go)
- **Look at:** `main()` only maps errors to exit codes; all work is in a testable `Run(ctx, args)` (l.88-109); subcommands as a flat `switch` to one struct each (l.146-192); usage errors carry a `Try:` hint (l.111, 200-214); hand-written help text (l.216).
- **Steal for:** any CLI (Go, or the same shape with Python `argparse`/`typer`).

### code-14 · Unit test (pure functions, edge cases) — honojs/hono `src/utils/ipaddr.test.ts`
`approved 2026-12-07` · external · https://github.com/honojs/hono/blob/717dc17cb80bff270ddc557614fe3c3e1b916a1f/src/utils/ipaddr.test.ts
File: [files/code-14-hono-ipaddr-unit-test.ts](files/code-14-hono-ipaddr-unit-test.ts)
- **Look at:** invalid inputs as a `test.each` list, one case name per input (l.78, 109); tagged-template tables for input → expected (l.88, 129); a tiny helper that asserts error *type and code* (l.15); boundaries spelled out (`255.255.255.255`, `> 255`) and round-trip checks (l.150).
- **Steal for:** testing parsers, formatters, validators, pricing math — anything pure.

### code-15 · State machine — tldraw/tldraw `tools/HandTool/` (parent + Idle/Pointing/Dragging)
`approved 2026-12-07` · external · https://github.com/tldraw/tldraw/tree/18bf90c8456731a6804b830f63b3c52172ed42f2/packages/tldraw/src/lib/tools/HandTool
- **Look at:** one class per state, each ~20 lines, declaring `id` and handling only the events it cares about (l.43-107); parent declares `initial` + `children()` (l.14-19); every exit path (`onPointerUp`, `onCancel`, `onInterrupt`) funnels into one `complete()` (l.99-106, 161).
- **Steal for:** multi-step UI interactions, wizards, upload/job status flows — anything with "what state am I in?" bugs. (tldraw license is source-available: copy the shape, not the code.)

### code-16 · Migration (reversible data migration) — django/django `contrib/auth/migrations/0011_update_proxy_permissions.py`
`approved 2026-12-07` · external · https://github.com/django/django/blob/6627fe5101667a292bc47f62f37edc49eb593207/django/contrib/auth/migrations/0011_update_proxy_permissions.py
File: [files/code-16-django-data-migration.py](files/code-16-django-data-migration.py)
- **Look at:** forward and reverse are the same function with `reverse=True` (l.21, 63); uses the historical models from `apps.get_model`, not imports; each unit in its own `transaction.atomic` and a known conflict becomes a precise operator warning, not a crash (l.50-60); explicit `dependencies` (l.72-75).
- **Steal for:** any migration that moves *data*, not just schema (Alembic/Prisma/Supabase SQL — same discipline: reversible, scoped transactions, named conflict handling).

