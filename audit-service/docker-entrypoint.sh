#!/bin/sh
set -e

echo "Running audit-service migrations..."
/app/script migrate

echo "Starting audit-service..."
exec /app/audit
