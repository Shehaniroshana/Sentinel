# Database Migrations

Automatic migration system that runs on application startup.

## How It Works

When you start the server (`go run cmd/server/main.go`):
1. Automatically scans `migrations/` directory for new `.up.sql` files
2. Compares against applied migrations in database
3. Runs any pending migrations automatically
4. Logs progress and continues server startup

## Migration Files

Naming convention:
- `<timestamp>_<name>.up.sql` - Forward migration
- `<timestamp>_<name>.down.sql` - Rollback migration

## Commands

```bash
# Using shell scripts (recommended)
./migrate.sh status                    # Check migration status
./migrate.sh create add_feature        # Create new migration
./migrate.sh up                        # Manual migration run
./migrate.sh down 001_create_users     # Rollback migration

# Or using Go directly
go run cmd/migrate/main.go -action=status
go run cmd/migrate/main.go -action=create -name=add_feature
go run cmd/migrate/main.go -action=up
go run cmd/migrate/main.go -action=down -version=001_create_users
```

## Status Output Example

```
📊 Migration Status
==================
Total migration files: 2
Applied migrations: 2
Pending migrations: 0
✅ Database is up to date

✅ Applied Migrations:
  - 001_create_users (applied: 2026-02-11 14:37:28)
  - 002_create_refresh_tokens (applied: 2026-02-11 14:37:28)
```

## Usage

1. **Create migration**: `./migrate.sh create add_user_avatar`
2. **Edit generated files**: Add SQL to `.up.sql` and `.down.sql`
3. **Start server**: `./start-server.sh` - Migrations run automatically
4. **Check status**: `./migrate.sh status`

## Migration Tracking

The system uses a `migrations` table to track:
- Applied migrations with timestamps
- Prevents duplicate execution
- Enables rollback capability

## Best Practices

- Always create both up and down migrations
- Use descriptive migration names
- Keep migrations atomic (one change per migration)
- Test locally before deployment
