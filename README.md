# Nectere API

Nectere is a social time and proximity application. The backend is written in Go and uses PostgreSQL. The Android client is written in Kotlin and communicates with the backend through Retrofit.

## Architecture

```text
Android client
    |
    | HTTPS / JSON + Bearer access token
    v
HTTP router and authentication middleware
    |
    v
Domain handlers
    |
    v
Domain services
    |
    v
Repositories / PostgreSQL
```

The code is organized by business domain. HTTP routing and middleware live in `internal/httpapi`; request handlers live in `internal/domain`; dependency construction is centralized in `internal/container`; database schema and connection setup live in `internal/db`.

## Requirements implemented

- REST resource-oriented routes using nouns and HTTP methods.
- JWT bearer authentication for protected endpoints.
- PostgreSQL persistence.
- Pagination for group activities and group availability using `limit` and `offset`.
- Filtering for activities (`q`) and availability (`date`, `activityId`).
- Pagination navigation through HTTP `Link` headers (`first`, `next`, `prev`) and page metadata headers (`X-Page-Limit`, `X-Page-Offset`, `X-Page-Items`).
- Hypermedia links (`_links`) in the hierarchical group representation.
- A hierarchical resource combining a group, its activities and each activity's availabilities.

## REST API

The API is prefixed with `/api`. Protected endpoints require:

```http
Authorization: Bearer <access-token>
Accept: application/json
```

### Authentication

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/auth/register` | Register an account |
| POST | `/api/auth/login` | Authenticate |
| POST | `/api/auth/refresh` | Rotate the refresh token |
| POST | `/api/auth/logout` | Revoke the refresh token |

### Groups

| Method | Endpoint | Description |
|---|---|---|
| GET | `/api/groups` | List groups for the authenticated user |
| POST | `/api/groups` | Create a group |
| GET | `/api/groups/{groupId}` | Hierarchical group representation |
| GET | `/api/groups/{groupId}/activities` | List/filter/paginate activities |
| POST | `/api/groups/{groupId}/activities` | Create an activity |
| GET | `/api/groups/{groupId}/activities/{activityId}/availabilities` | List/filter/paginate availabilities for one activity |
| GET | `/api/groups/{groupId}/availability` | Legacy group-wide availability route (kept for compatibility) |
| POST | `/api/groups/{groupId}/availability` | Create availability |
| GET | `/api/groups/{groupId}/members` | List group members |
| POST | `/api/groups/{groupId}/members` | Add group members |
| PATCH | `/api/groups/{groupId}` | Rename a group |
| DELETE | `/api/groups/{groupId}` | Delete a group |
| PATCH | `/api/groups/members/nickname` | Update a member nickname |
| PATCH | `/api/activities/{id}` | Update an activity |
| DELETE | `/api/activities/{id}` | Delete an activity |
| PATCH | `/api/availability/{id}` | Update availability |
| DELETE | `/api/availability/{id}` | Delete availability |

Legacy query-based group member/update/delete routes are retained for the current Android client; new clients should use the path-scoped REST routes above.\n\nOther resource groups include `/api/me`, `/api/users/search`, `/api/connections`, `/api/friend-requests`, `/api/connection-types`, `/api/sessions`, `/api/presence`, `/api/stats` and `/api/admin`.

## Pagination and filtering

List endpoints for activities and availability accept:

| Parameter | Meaning | Default |
|---|---|---:|
| `limit` | Maximum number of returned items (maximum 100) | 20 |
| `offset` | Number of items to skip | 0 |

Activity filtering:

```http
GET /api/groups/{groupId}/activities?q=hiking&limit=10&offset=0
```

The `q` parameter performs a case-insensitive substring search in activity names and descriptions.

Availability filtering:

```http
GET /api/groups/{groupId}/activities/{activityId}/availabilities?date=2026-11-03&limit=10&offset=0
```

The `date` and `activityId` filters are optional and can be combined.

Responses remain JSON arrays for compatibility with existing Android screens. Pagination navigation and metadata are returned as HTTP headers:

```http
X-Page-Limit: 10
X-Page-Offset: 0
X-Page-Items: 3
Link: </api/groups/.../activities?limit=10&offset=0>; rel="first",
      </api/groups/.../activities?q=hiking&limit=10&offset=10>; rel="next"
```

`X-Page-Items` is the number of items in the current page; `X-Total-Count` is the total number of matching database rows.

## Hypermedia and hierarchical resource

`GET /api/groups/{groupId}` returns one group with nested activities and availabilities. The response also contains `_links` on the group and each activity, allowing clients to discover related resources.

Example (abbreviated):

```json
{
  "id": "group-uuid",
  "name": "Weekend hikers",
  "ownerId": "user-uuid",
  "createdAt": "2026-11-03T10:00:00Z",
  "activities": [
    {
      "id": "activity-uuid",
      "groupId": "group-uuid",
      "name": "Hiking",
      "description": "Saturday trail",
      "availabilities": [
        {
          "id": "availability-uuid",
          "activityId": "activity-uuid",
          "memberId": "user-uuid",
          "date": "2026-11-07",
          "startTime": "09:00:00",
          "endTime": "13:00:00",
          "note": "Meet at the station"
        }
      ],
      "_links": {
        "self": "/api/activities/activity-uuid",
        "availabilities": "/api/activities/activity-uuid/availabilities",
        "group": "/api/groups/group-uuid"
      }
    }
  ],
  "_links": {
    "self": "/api/groups/group-uuid",
    "activities": "/api/groups/group-uuid/activities",
    "availabilities": "/api/groups/group-uuid/availability",
    "members": "/api/groups/group-uuid/members",
    "collection": "/api/groups"
  }
}
```

The authenticated user must be a member of the requested group. A group that does not exist or is not visible to the user returns `404`.

## HTTP status codes

| Code | Meaning |
|---|---|
| 200 | Successful read or update |
| 201 | Resource created |
| 204 | Resource deleted; no response body |
| 400 | Invalid request body or query parameter |
| 401 | Missing or invalid authentication |
| 403 | Authenticated user is not allowed to perform the action |
| 404 | Resource not found or not visible |
| 409 | Conflict with existing data |
| 500 | Unexpected server-side failure |

## OpenAPI

The OpenAPI 3.1 specification is embedded in the server binary and served at `/openapi.yaml`. Swagger UI is available at `/docs` while the API is running. Locally, open `http://localhost:8080/docs` (or replace `8080` with the configured `PORT`), then select **Local development server** in Swagger UI's server list.

The source specification is [`docs/openapi.yaml`](docs/openapi.yaml). It can also be imported into Swagger Editor or Postman.

## Run locally

Requirements: Go 1.22+, Docker and Docker Compose.

1. Create a local environment file:

   ```bash
   cp .env.example .env
   ```

2. Set `DATABASE_URL`, `JWT_SECRET` and `PORT` in `.env`. Use a long random JWT secret outside local development.
3. Start PostgreSQL:

   ```bash
   docker compose up -d
   ```

4. Start the API:

   ```bash
   go run ./cmd/server
   ```

5. Check the health endpoint:

   ```bash
   curl http://localhost:8080/health
   ```

The database schema is initialized by the application startup path in the current development configuration.

## Testing

Run backend tests:

```bash
go test ./...
```

Format Go code:

```bash
gofmt -w .
```

Import `docs/openapi.yaml` into Postman to create requests. Authenticate first, then set the access token as a Bearer token for protected routes.

## Android compatibility

The Android Retrofit API retains the existing list response types. Activity and availability list calls now additionally accept optional pagination and filter parameters. `groupOverview()` exposes the hierarchical resource and its hypermedia links without changing the existing screens' list contracts.
