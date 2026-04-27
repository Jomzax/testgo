## Tech Stack

- **Go** + **Gin Framework** - HTTP API
- **PostgreSQL 18** - database
- **Nginx** - reverse proxy
- **Docker Compose** - orchestration

## Staff Schema

- `deploy/postgres/003_staff_schema.sql` adds `hospitals` and `staffs`
- each `staff` belongs to exactly one hospital through `staffs.hospital_id`
- patient access control depends on `patients.hospital_id`
- patient search should always filter by the logged-in staff hospital
