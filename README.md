# conductor

The root application for the dev workspace. It depends on `postgres` and `ai-stack`.

## Endpoints

- `GET /health`
- `GET /data` — verifies connectivity to postgres
- `GET /predict` — proxies to ai-stack

## Devspace config

See [`devspace.yaml`](devspace.yaml).
