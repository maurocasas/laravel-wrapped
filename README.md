# Laravel Wrapped 2026

Un "Wrapped" del año de tu organización en Laravel Cloud: deploys, horarios, rachas, apps favoritas y tu personalidad Cloud, en slides. Hecho con [Laravel for Go](https://laravel.com/go) e Inertia + React.

## Cómo funciona

1. Pegás un API token de Laravel Cloud (idealmente de solo lectura y que venza en 1 o 7 días).
2. La app llama solo a endpoints `GET` de `https://cloud.laravel.com/api`: organización, token, aplicaciones con sus environments, deploys de cada environment y, si el token lo permite, bases de datos y caches.
3. Calcula las estadísticas de 2026 en la zona horaria de tu navegador, las guarda en cache 30 días y te redirige a `/wrapped/{id}` para que puedas compartir el link.

El token se usa solo durante ese request: no se guarda, no se flashea a la sesión (`DontFlash`) y no llega al navegador.

### Permisos recomendados del token

- `application.view` y `environment.view` (obligatorios)
- `database_cluster.view` y `cache.view` (opcionales, para la slide de infraestructura)

Si el token tiene algún permiso que no termina en `.view`, el Wrapped muestra un aviso.

### Límites

- La API de Cloud no filtra deploys por fecha, así que se paginan desde el más nuevo y se corta al llegar a 2025 (máximo 25 páginas por environment y 60 environments).
- La API permite 120 requests/minuto por organización. El cliente reintenta los 429 respetando `Retry-After`.
- `POST /wrapped` está limitado a 5 requests por minuto por visitante.

## Desarrollo local

Requiere Go 1.27+, Node 22.18+ (o 24) y el Laravel CLI 0.5+.

```bash
npm install
laravel migrate
laravel dev
```

Usa SQLite en `storage/database.sqlite`. `/demo` muestra un Wrapped con datos de ejemplo.

Tests (la API de Cloud se simula con `httpclienttest`):

```bash
go test ./...
```

## Deploy en Laravel Cloud

1. Subí el repo a GitHub, GitLab o Bitbucket y creá la aplicación en Cloud. Cloud la detecta como Laravel Go por el `go.mod`.
2. Adjuntá una base de datos Postgres (Serverless Postgres alcanza). Cloud setea `DATABASE_URL`.
3. Deploy command: `./app migrate --force`.
4. Build y start command quedan los que Cloud completa (`npm ci && npm run build && go build … -o app .` / `./app`).
