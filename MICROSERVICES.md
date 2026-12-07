# Microservice demo

    studio / portfolio -> gateway :8080 -> content :8081 -> mongo
                                        -> media   :8082 -> uploads volume

| Service | Code | Handles |
|---|---|---|
| gateway | `cmd/gateway` | Forwards requests; combined health check |
| content | `cmd/content` | `/api/admin/collections…`, `/api/public/…` |
| media | `cmd/media` | `/api/admin/files…`, `/uploads/…` |

Content and media are separate programs built from one Go module, so they share
code but run, stop and restart independently.

## Run

Start Docker Desktop and stop anything else on port 8080 (such as `go run ./api`).

    docker compose up --build

Then run `npm run dev` in `admin-studio`, with `NEXT_PUBLIC_API_URL` set to
`http://localhost:8080` and neither `ADMIN_TOKEN` nor `API_URL` set.

The demo database starts empty.

## Demo script

Run the commands in a second terminal, in this folder.

1. Open http://localhost:8080/api/health: every service says `ok`.
2. Add a record and upload an image in the studio. Watch the first terminal:
   the gateway logs which service each request goes to.
3. `docker compose stop media`: records can still be edited, but uploads and
   uploaded images fail, and the health page shows media as `down`.
4. `docker compose start media`: everything works again.

## Finish

    docker compose down       # keeps the demo data
    docker compose down -v    # also deletes the demo data

`go run ./api` still runs everything as one program.
