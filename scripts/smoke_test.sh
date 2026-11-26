#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
echo "==> Running ProMentor API Smoke Tests against ${BASE_URL}..."

# 1. Health & Liveness Probes
echo -n "Checking /health ... "
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/health")
if [ "${HTTP_CODE}" -ne 200 ]; then
  echo "FAILED (HTTP ${HTTP_CODE})"
  exit 1
fi
echo "OK"

echo -n "Checking /ready ... "
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/ready")
if [ "${HTTP_CODE}" -ne 200 ]; then
  echo "FAILED (HTTP ${HTTP_CODE})"
  exit 1
fi
echo "OK"

echo -n "Checking /live ... "
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/live")
if [ "${HTTP_CODE}" -ne 200 ]; then
  echo "FAILED (HTTP ${HTTP_CODE})"
  exit 1
fi
echo "OK"

# 2. Public Platform Config & Feature Flags
echo -n "Checking /api/v1/config/flags ... "
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/api/v1/config/flags")
if [ "${HTTP_CODE}" -ne 200 ]; then
  echo "FAILED (HTTP ${HTTP_CODE})"
  exit 1
fi
echo "OK"

# 3. Public Cohorts Endpoint
echo -n "Checking /api/v1/cohorts ... "
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/api/v1/cohorts")
if [ "${HTTP_CODE}" -ne 200 ]; then
  echo "FAILED (HTTP ${HTTP_CODE})"
  exit 1
fi
echo "OK"

# 4. Public Certificate Verification Endpoint
echo -n "Checking /api/v1/certificates/verify/test-hash ... "
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/api/v1/certificates/verify/test-hash")
if [ "${HTTP_CODE}" -ne 200 ]; then
  echo "FAILED (HTTP ${HTTP_CODE})"
  exit 1
fi
echo "OK"

# 5. Security & Auth Guard Check
echo -n "Checking /api/v1/users/me (unauthenticated must be 401) ... "
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/api/v1/users/me")
if [ "${HTTP_CODE}" -ne 401 ]; then
  echo "FAILED (Expected 401, got ${HTTP_CODE})"
  exit 1
fi
echo "OK"

echo "==> All API Smoke Tests Passed Successfully!"
