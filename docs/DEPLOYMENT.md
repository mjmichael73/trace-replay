# Deployment Guide — trace-replay

## Overview

This document covers deployment options for trace-replay.

## Prerequisites

- Docker and Docker Compose
- Access to target environment
- Required API keys and secrets

## Local Development

```bash
# Start development environment
docker compose up -d

# View logs
docker compose logs -f

# Stop environment
docker compose down
```

## Production Deployment

### Environment Variables

Create a `.env` file with the following variables:

```bash
# Application
APP_ENV=production
APP_DEBUG=false
APP_SECRET=your-secret-key

# Database
DATABASE_URL=postgresql://user:pass@host:5432/dbname

# Redis
REDIS_URL=redis://host:6379

# API Keys
API_KEY=your-api-key
```

### Docker Deployment

```bash
# Build image
docker build -t trace-replay .

# Run container
docker run -d \
  --name trace-replay \
  -p 8080:8080 \
  --env-file .env \
  trace-replay
```

### Docker Compose (Production)

```bash
# Start all services
docker compose -f docker-compose.prod.yml up -d

# Check status
docker compose ps

# View logs
docker compose logs -f
```

## Health Checks

```bash
# Check application health
curl http://localhost:8080/health

# Check database connection
curl http://localhost:8080/health/db
```

## Monitoring

- **Logs**: Check application logs for errors
- **Metrics**: Monitor Prometheus metrics (if configured)
- **Alerts**: Set up alerting for critical metrics

## Rollback

```bash
# Rollback to previous version
docker compose down
docker compose -f docker-compose.prev.yml up -d
```

## Troubleshooting

See TROUBLESHOOTING.md for common issues.
