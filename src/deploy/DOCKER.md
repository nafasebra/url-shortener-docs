# Docker Commands

Run all commands from the `src/deploy/` folder.

## Start

```powershell
# Build the API image and start all services
docker compose up -d --build

# Start without rebuilding
docker compose up -d
```

Open the app at http://localhost:8080

## Status

```powershell
# List running services
docker compose ps

# Follow logs (all services)
docker compose logs -f

# Follow logs for one service (api, postgres, redis)
docker compose logs -f api
```

## Stop

```powershell
# Stop and remove containers + network (keeps database volume)
docker compose down

# Also delete the database volume and all data
docker compose down -v

# Also remove the built image
docker compose down --rmi local
```

## Restart / Rebuild

```powershell
# Restart all services
docker compose restart

# Rebuild only the API after code changes
docker compose up -d --build api
```

## Shell Access

```powershell
# PostgreSQL prompt
docker compose exec postgres psql -U postgres -d url-shortener

# Redis prompt
docker compose exec redis redis-cli
```

## Health Check

```powershell
curl.exe -i http://localhost:8080/health/ready
```
