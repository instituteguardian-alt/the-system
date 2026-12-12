# RBAC matrix

Roles: `admin`, `operator`, `auditor`, `ingest`.

| Endpoint                              | Method | admin | operator | auditor | ingest |
|---------------------------------------|--------|:-----:|:--------:|:-------:|:------:|
| /v1/enrollments                       | POST   |       |          |         |   ✓    |
| /v1/telemetry                         | POST   |       |          |         |   ✓    |
| /v1/policies                          | POST   |   ✓   |          |         |        |
| /v1/policies/{version}                | GET    |   ✓   |    ✓     |         |        |
| /v1/artifacts                         | POST   |   ✓   |    ✓     |         |        |
| /v1/artifacts/{id}                    | GET    |   ✓   |    ✓     |         |        |
| /v1/artifacts/{id}                    | DELETE |   ✓   |    ✓     |         |        |
| /v1/endpoints                         | GET    |   ✓   |    ✓     |    ✓    |        |
| /v1/endpoints/{id}                    | GET    |   ✓   |    ✓     |    ✓    |        |
| /v1/endpoints/{id}/status             | PATCH  |   ✓   |          |         |        |
| /v1/actions                           | POST   |   ✓   |    ✓     |         |        |
| /v1/actions                           | GET    |   ✓   |    ✓     |    ✓    |        |
| /v1/audit                             | GET    |   ✓   |          |    ✓    |        |
| /v1/audit/verify                      | GET    |   ✓   |          |    ✓    |        |
| /healthz                              | GET    |  any  |   any    |   any   |  any   |

Notes:
- `ingest` is the machine role used by the agent enrollment and telemetry paths.
- `auditor` is read-only across everything except mutations.
- `admin` is the only role that can issue policies and change endpoint status.
