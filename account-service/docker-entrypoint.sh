#!/bin/sh
set -e

echo "Running account-service migrations..."
/app/scripts migrate

echo "Seeding initial demo data..."
/app/scripts seed

echo "Starting account-service API..."
exec /app/api
