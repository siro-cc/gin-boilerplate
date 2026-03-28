# TDD Feature Template

This project now includes a concrete feature template based on the authenticated `profile` flow.

Use these files as the copy-and-adapt starting point for a new feature:

- `forms/profile.go`
- `services/profile.go`
- `controllers/profile.go`
- `controllers/profile_test.go`
- `services/profile_test.go`
- `tests/profile_test.go`

## Recommended workflow

1. Start with the service test.
2. Add or extend the repository interface needed by the service.
3. Implement the service until the test passes.
4. Add the controller test for request validation and HTTP mapping.
5. Implement the controller and wire it in `server/router.go`.
6. Add or update the integration test only after unit tests are green.

## Mapping guide

- Request validation belongs in `forms/`.
- Business rules belong in `services/`.
- HTTP concerns belong in `controllers/`.
- SQL and persistence belong in `models/`.
- Dependency wiring belongs in `server/router.go`.
- End-to-end checks belong in `tests/`.

## Practical rule

If a new requirement can be tested without Gin, the SQL database, or Redis, write that test in `services/` first.
If a requirement is about status codes, JSON shape, or binding, write that test in `controllers/`.
If a requirement is about SQL behavior, write or update an integration test in `tests/`.
