# isiintegrationday — Backend API (ISI Keur Massar 2026)

API REST & SSE modulaire en **Go** + **PostgreSQL** pour la Journée d'Intégration de l'Institut Supérieur d'Informatique (ISI Keur Massar).

## Architecture modulaire

```text
cmd/server/           — Point d'entrée HTTP & arrêt gracieux
internal/config/      — Configuration environnement (PostgreSQL, CORS, Cookies)
internal/domain/      — Modèles, erreurs sentinelles, validateurs, signature QR HMAC-SHA256
internal/database/    — Pool PostgreSQL (pgx/v5), migrations SQL embarquées et seed ISI
internal/realtime/    — Broker SSE temps réel pour les alertes du comité
internal/middleware/  — Sécurité HTTP, CORS, rate limiter, auth cookie HttpOnly & RBAC
internal/repository/  — Accès PostgreSQL découpé par entité (event, staff, participant, payment, ticket, analytics, directory, notification)
internal/handler/     — Handlers HTTP découpés par module métier + routeur
```

## Déploiement Docker (VPS PostgreSQL)

1. Copier `.env.example` vers `.env` et renseigner `DATABASE_URL`, `SESSION_SECRET`, `QR_SECRET` et `CORS_ORIGINS`.
2. Lancer le conteneur :
   ```bash
   docker compose up -d --build
   ```
3. Pointer le reverse proxy de `https://isiintegration.ambo-tech.com` vers le port exposé (`HOST_BIND_PORT`, par défaut `8085`).

## Tests

```bash
go test -v ./...
# Avec PostgreSQL pour les tests d'intégration E2E :
TEST_DATABASE_URL="postgres://user:pass@localhost:5432/isiintegrationday?sslmode=disable" go test -v ./...
```
