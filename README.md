# go-clean-template-full

Production-ready Go project template (Clean Architecture)

Features included:
- Gin (HTTP router)
- GORM (Postgres)
- Viper (config with env override)
- Zap (structured logging)
- Swagger (swaggo comments + swagger.yaml placeholder)
- Health & readiness endpoints
- Graceful shutdown
- Request/response logging middleware
- Error handling middleware
- DB migrations folder (sql)
- Dockerfile + Makefile (no docker-compose)

## Quickstart
1. Edit `config/config.dev.yaml` and/or `config/config.yaml`.
2. Run DB migrations using your preferred tool (migrate CLI or psql): `migrations/001_init.up.sql`.
3. `make run` or `go run ./cmd/app`.
4. Swagger UI (if swagger dependencies installed) available at `/swagger/index.html` when running with internet to fetch swagger files.

## Notes
This repo is intended as a starter template. Adjust modules and dependency versions in `go.mod` as needed.
