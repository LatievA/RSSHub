#!/bin/bash

# RSSHub Local Development Runner with Race Detector

set -e

echo "🚀 Starting RSSHub Local Development Environment"

# Load environment variables
echo "📋 Loading environment variables from .env..."
export $(grep -E '^[A-Z_]+=.*' .env | xargs)

# Verify database connection
echo "🔍 Checking database connection..."
if ! docker-compose ps db | grep -q "Up"; then
    echo "🐘 Starting PostgreSQL database..."
    docker-compose up -d db
    echo "⏳ Waiting for database to be ready..."
    sleep 5
fi

echo "✅ Database is ready!"

# Show configuration
echo "⚙️  Current Configuration:"
echo "   Database: $POSTGRES_HOST:$POSTGRES_PORT/$POSTGRES_DBNAME"
echo "   Interval: $CLI_APP_TIMER_INTERVAL"
echo "   Workers: $CLI_APP_WORKERS_COUNT"
echo "   Batch Size: $FETCH_BATCH_SIZE"

echo ""
echo "🏃 Running RSSHub with race detector..."
echo "   Command: CGO_ENABLED=1 go run -race main.go $@"
echo ""

# Run the application with race detector
CGO_ENABLED=1 go run -race main.go "$@"
