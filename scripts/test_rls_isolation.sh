#!/usr/bin/env bash
# test_rls_isolation.sh
#
# The RLS isolation test required by Technical Documentation §14.2 and wired into
# CI as a required check on every migration (§12.3 CI/CD Pipeline): log in as
# School A, attempt to read School B's data - must return empty, never an error
# and never real data.
#
# Run manually:   ./scripts/test_rls_isolation.sh
# Exit code 0 = pass, non-zero = fail (suitable for a CI required-check step).

set -euo pipefail

DB_HOST="${DB_HOST:-localhost}"
DB_NAME="${DB_NAME:-temarilink_db}"
APP_USER="${APP_USER:-app_user}"
APP_PASSWORD="${APP_PASSWORD:-dev_only_change_me}"

SCHOOL_A="11111111-1111-1111-1111-111111111111"
SCHOOL_B="22222222-2222-2222-2222-222222222222"

export PGPASSWORD="$APP_PASSWORD"

fail=0

run_as_app_user() {
  psql -h "$DB_HOST" -U "$APP_USER" -d "$DB_NAME" -tA "$@"
}

echo "[1/3] School A must see exactly its own row, and nothing else..."
result=$(run_as_app_user <<SQL
BEGIN;
SET LOCAL app.current_school_id = '$SCHOOL_A';
SELECT count(*) FROM _rls_verification.probe;
COMMIT;
SQL
)
count=$(echo "$result" | grep -E '^[0-9]+$' | tail -1)
if [ "$count" != "1" ]; then
  echo "  FAIL: expected 1 row visible to School A, got $count"
  fail=1
else
  echo "  PASS"
fi

echo "[2/3] School A explicitly querying School B's row by ID must return 0 rows..."
result=$(run_as_app_user <<SQL
BEGIN;
SET LOCAL app.current_school_id = '$SCHOOL_A';
SELECT count(*) FROM _rls_verification.probe WHERE school_id = '$SCHOOL_B';
COMMIT;
SQL
)
count=$(echo "$result" | grep -E '^[0-9]+$' | tail -1)
if [ "$count" != "0" ]; then
  echo "  FAIL: School A could see School B's row (count=$count) - TENANT ISOLATION BROKEN"
  fail=1
else
  echo "  PASS"
fi

echo "[3/3] No tenant context set must fail closed (0 rows, not all rows)..."
result=$(psql -h "$DB_HOST" -U "$APP_USER" -d "$DB_NAME" -tA -c \
  "SELECT count(*) FROM _rls_verification.probe;")
count=$(echo "$result" | grep -E '^[0-9]+$' | tail -1)
if [ "$count" != "0" ]; then
  echo "  FAIL: querying with no app.current_school_id set returned $count rows (should be 0, fail-closed)"
  fail=1
else
  echo "  PASS"
fi

if [ "$fail" -eq 0 ]; then
  echo ""
  echo "RLS isolation: ALL CHECKS PASSED"
  exit 0
else
  echo ""
  echo "RLS isolation: FAILED - do not deploy"
  exit 1
fi
