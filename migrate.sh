#!/bin/bash
# Sentinel Migration Management Script

# Set Go toolchain to auto-download required version
export GOTOOLCHAIN=auto

# Change to project directory
cd "$(dirname "$0")"

# Check if action parameter is provided
if [ $# -eq 0 ]; then
    echo "🗄️  Sentinel Migration Manager"
    echo ""
    echo "Usage:"
    echo "  ./migrate.sh status                    # Check migration status"
    echo "  ./migrate.sh up                       # Run pending migrations"
    echo "  ./migrate.sh create add_user_avatar    # Create new migration"
    echo "  ./migrate.sh down 001_create_users     # Rollback migration"
    echo ""
    exit 1
fi

ACTION=$1
shift

case $ACTION in
    "status")
        echo "📊 Checking migration status..."
        go run cmd/migrate/main.go -action=status
        ;;
    "up")
        echo "⬆️  Running pending migrations..."
        go run cmd/migrate/main.go -action=up
        ;;
    "create")
        if [ $# -eq 0 ]; then
            echo "❌ Migration name is required"
            echo "Usage: ./migrate.sh create <migration_name>"
            exit 1
        fi
        echo "📝 Creating new migration: $1"
        go run cmd/migrate/main.go -action=create -name="$1"
        ;;
    "down")
        if [ $# -eq 0 ]; then
            echo "❌ Migration version is required"
            echo "Usage: ./migrate.sh down <migration_version>"
            exit 1
        fi
        echo "⬇️  Rolling back migration: $1"
        go run cmd/migrate/main.go -action=down -version="$1"
        ;;
    *)
        echo "❌ Unknown action: $ACTION"
        echo "Valid actions: status, up, create, down"
        exit 1
        ;;
esac
