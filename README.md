# isiintegrationday — Backend API (ISI Keur Massar 2026)

API REST & SSE modulaire en **Go** + **PostgreSQL 16** + **Stockage Objet S3 (MinIO / R2 / AWS S3)** pour la Journée d'Intégration de l'Institut Supérieur d'Informatique (ISI Keur Massar).

## Stack Production Docker Compose

Le fichier `docker-compose.yml` déploie un environnement isolé et complet :
* **`postgres` (`postgres:16-alpine`)** : Base de données relationnelle avec volume persistant `isiintegration_pg_data` et healthcheck `pg_isready` (non exposée publiquement).
* **`minio` (`minio/minio:latest`)** : Stockage objet **100 % compatible S3** avec volume persistant `isiintegration_minio_data` pour :
  * `avatars/<uuid>.<ext>` — Portraits étudiants (servis avec cache immuable pour les affiches & E-Billets).
  * `proofs/<uuid>.<ext>` — Captures d'écran des paiements Wave (**strictement privées**, jamais publiques, accessibles uniquement aux rôles `SUPER_ADMIN` et `TREASURER`).
  * Compatible sans changement de code avec **Cloudflare R2** ou **AWS S3** via `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`.
* **`api`** : Serveur Go stateless lié uniquement sur `127.0.0.1:${HOST_BIND_PORT:-8085}` derrière le reverse proxy HTTPS `https://isiintegration.ambo-tech.com`.

## Architecture modulaire

```text
cmd/server/           — Entrée serveur, nettoyage horaire des sessions, arrêt gracieux
internal/config/      — Variables d'environnement (PostgreSQL, S3/MinIO, CORS, Cookies)
internal/domain/      — Modèles, erreurs sentinelles, validateurs, signature QR HMAC-SHA256
internal/database/    — Pool PostgreSQL (pgx/v5), migrations SQL embarquées, seed ISI
internal/storage/     — Interface ObjectStore + implémentations S3/MinIO (AWS SDK v2) & Local
internal/realtime/    — Broker SSE temps réel pour les alertes du comité
internal/middleware/  — Sécurité HTTP, CORS, rate limiter, auth cookie HttpOnly & RBAC
internal/repository/  — Accès PostgreSQL découpé par domaine
internal/handler/     — Handlers HTTP découpés par module métier + routeur
```

## Déploiement sur VPS

```bash
cp .env.example .env
# Renseigner les mots de passe forts dans .env
docker compose up -d --build
```

### Sauvegarde rapide PostgreSQL

```bash
docker exec isiintegrationday-postgres pg_dump -U isiadmin isiintegrationday > backup_$(date +%F).sql
```

## Tests

```bash
go test -v ./...
```

## CI/CD (`https://ci.ambo-tech.com` — Woodpecker CI v3)

Deux pipelines sont configurés dans `.woodpecker/` (plus un workflow GitHub Actions dans `.github/workflows/ci.yml`) :

* **`.woodpecker/ci.yml`** : exécute `go mod verify`, `go vet`, `go test` et `go build` à chaque `push` / `pull_request`.
* **`.woodpecker/deploy.yml`** : sur chaque `push` vers `main` (ou déploiement manuel), lance les tests, synchronise `/var/www/isiintegrationday` sur le commit exact, reconstruit/relance la stack Docker (`docker compose up -d --build`) et vérifie le healthcheck live `https://isiintegration.ambo-tech.com/api/v1/health`.

> **Prérequis Woodpecker (une seule fois)** : dans `https://ci.ambo-tech.com` → dépôt `nosleepman1/isiintegrationday` → **Settings → Trusted**, cochez **Volumes** pour autoriser le montage de `/var/run/docker.sock` et `/var/www/isiintegrationday`.

