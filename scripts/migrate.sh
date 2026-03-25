#!/bin/bash
#
# Database migration script
#

set -e

DB_PATH="${1:-./data/incidents.db}"
MIGRATIONS_DIR="./internal/storage/migrations"

echo "Running migrations on database: $DB_PATH"

# Check if sqlite3 is installed
if ! command -v sqlite3 &> /dev/null; then
    echo "Error: sqlite3 is not installed"
    echo "Install it with: brew install sqlite (macOS) or apt-get install sqlite3 (Linux)"
    exit 1
fi

# Create directory if it doesn't exist
mkdir -p "$(dirname "$DB_PATH")"

# Check if migrations directory exists
if [ ! -d "$MIGRATIONS_DIR" ]; then
    echo "Error: Migrations directory not found: $MIGRATIONS_DIR"
    echo "Please create the migration files first (see IMPLEMENTATION_GUIDE.md Phase 4)"
    exit 1
fi

# Run each migration
for migration in "$MIGRATIONS_DIR"/*.sql; do
    if [ -f "$migration" ]; then
        echo "Applying migration: $(basename "$migration")"
        sqlite3 "$DB_PATH" < "$migration"
    fi
done

echo ""
echo "✓ Migrations complete!"
echo "Database: $DB_PATH"
