#!/bin/sh
# Fails if any test fails or total coverage is below $MIN_COVERAGE (default 80).
set -e
MIN_COVERAGE="${MIN_COVERAGE:-80}"
PROFILE="$(mktemp)"
trap 'rm -f "$PROFILE"' EXIT

echo "Running tests..."
# Test everything except cmd/ (entrypoint only, no tests).
PKGS=$(go list ./... | grep -v '/cmd')
if ! go test -race -coverprofile="$PROFILE" $PKGS; then
  echo "❌ Tests failed. Fix them before committing/pushing."
  exit 1
fi

TOTAL=$(go tool cover -func="$PROFILE" | awk '/^total:/ {sub("%","",$3); print $3}')
if awk -v t="$TOTAL" -v m="$MIN_COVERAGE" 'BEGIN { exit !(t < m) }'; then
  echo "❌ Coverage ${TOTAL}% is below the required ${MIN_COVERAGE}%."
  exit 1
fi
echo "✅ All tests passed, coverage ${TOTAL}% (min ${MIN_COVERAGE}%)."
