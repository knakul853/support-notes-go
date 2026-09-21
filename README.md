# support-notes-go

A small Go + Postgres HTTP API for support notes.

## Endpoints

- `GET /health` -> `200 {"status":"ok"}`
- `POST /auth/register` creates a generated test user, team, and owner membership
- `POST /auth/login` returns an HTTP-only `support_session` cookie
- `GET /team` returns the authenticated user's team and role
- `POST /auth/logout` removes the stored session
- `GET /notes` -> `200` list of notes
- `GET /notes/{id}` -> `200` single note, `404` if missing
- `POST /notes` (json `{"owner":"...","body":"..."}`) -> `201` created note

## Env vars

- `DATABASE_URL` (required) - Postgres DSN, e.g. `postgres://assay:assay@postgres:5432/assay`
- `PORT` (optional, default `8080`)

## Run locally

```bash
docker network create support-notes-net || true

docker run -d --name postgres --network support-notes-net \
  -e POSTGRES_USER=assay -e POSTGRES_PASSWORD=assay -e POSTGRES_DB=assay \
  postgres:16-alpine

docker build -t support-notes-go .

docker run --rm -p 8080:8080 --network support-notes-net \
  -e DATABASE_URL=postgres://assay:assay@postgres:5432/assay \
  support-notes-go
```

Then:

```bash
curl localhost:8080/health
curl localhost:8080/notes
curl -X POST localhost:8080/notes -d '{"owner":"carol","body":"hi"}'
```

## QA bootstrap contract

The service has no committed test credentials. A QA controller can create isolated
state through the public API after health is ready:

```bash
curl -sS -X POST http://localhost:8080/auth/register \
  -H 'content-type: application/json' \
  -d '{"email":"<generated>","password":"<generated-12+-chars>","team_name":"<generated>"}'

curl -sS -c /tmp/support-notes.cookies \
  -X POST http://localhost:8080/auth/login \
  -H 'content-type: application/json' \
  -d '{"email":"<same-generated-email>","password":"<same-generated-password>"}'

curl -sS -b /tmp/support-notes.cookies http://localhost:8080/team
```

`POST /auth/register` is idempotent only through controller-owned generated names:
a duplicate email or team returns `409`. The database and every generated user,
team, membership, and session disappear with the run's Postgres teardown.
