#!/usr/bin/env bash
# PulseWatch Phase 1 smoke test. Backend must be running (go run .).
# Usage: bash test_api.sh        (override with BASE=http://host:port)

BASE=${BASE:-http://localhost:8080}
API="$BASE/api/v1"
BODY=$(mktemp)
pass=0
fail=0

check() { # name expected actual
  if [ "$2" = "$3" ]; then
    echo "PASS  $1"; pass=$((pass + 1))
  else
    echo "FAIL  $1 (expected $2, got $3)"; fail=$((fail + 1))
  fi
}

contains() { # name needle
  if grep -q "$2" "$BODY"; then
    echo "PASS  $1"; pass=$((pass + 1))
  else
    echo "FAIL  $1 (response missing: $2)"; fail=$((fail + 1))
  fi
}

lacks() { # name needle
  if grep -q "$2" "$BODY"; then
    echo "FAIL  $1 (response should not contain: $2)"; fail=$((fail + 1))
  else
    echo "PASS  $1"; pass=$((pass + 1))
  fi
}

# req METHOD URL [TOKEN] [JSON]  -> prints HTTP status, body goes to $BODY
req() {
  local method=$1 url=$2 token=$3 data=$4
  local args=(-s -o "$BODY" -w '%{http_code}' -X "$method" "$url" -H 'Content-Type: application/json')
  [ -n "$token" ] && args+=(-H "Authorization: Bearer $token")
  [ -n "$data" ] && args+=(-d "$data")
  curl "${args[@]}"
}

extract() { sed -n "s/.*\"$1\":\"\([^\"]*\)\".*/\1/p" "$BODY" | head -n1; }

STAMP=$(date +%s)
EMAIL1="user1_$STAMP@example.com"
EMAIL2="user2_$STAMP@example.com"
PASS="password123"

echo "== Health"
check "healthz returns 200" 200 "$(req GET "$BASE/healthz")"
contains "healthz body says ok" '"status":"ok"'

echo "== Auth"
check "register works" 201 "$(req POST "$API/auth/register" "" "{\"name\":\"User One\",\"email\":\"$EMAIL1\",\"password\":\"$PASS\"}")"
TOKEN1=$(extract token)
[ -n "$TOKEN1" ] && echo "PASS  token returned" && pass=$((pass + 1)) || { echo "FAIL  no token returned"; fail=$((fail + 1)); }
lacks "password hash never returned" "password_hash"
check "duplicate email rejected" 409 "$(req POST "$API/auth/register" "" "{\"name\":\"X\",\"email\":\"$EMAIL1\",\"password\":\"$PASS\"}")"
check "short password rejected" 400 "$(req POST "$API/auth/register" "" "{\"name\":\"X\",\"email\":\"short_$STAMP@example.com\",\"password\":\"abc\"}")"
check "bad email rejected" 400 "$(req POST "$API/auth/register" "" "{\"name\":\"X\",\"email\":\"nope\",\"password\":\"$PASS\"}")"
check "wrong password rejected" 401 "$(req POST "$API/auth/login" "" "{\"email\":\"$EMAIL1\",\"password\":\"wrongpass1\"}")"
check "unknown email rejected" 401 "$(req POST "$API/auth/login" "" "{\"email\":\"ghost_$STAMP@example.com\",\"password\":\"$PASS\"}")"
check "login works" 200 "$(req POST "$API/auth/login" "" "{\"email\":\"$EMAIL1\",\"password\":\"$PASS\"}")"
check "login is case-insensitive on email" 200 "$(req POST "$API/auth/login" "" "{\"email\":\"$(echo "$EMAIL1" | tr a-z A-Z)\",\"password\":\"$PASS\"}")"

echo "== Protected routes"
check "/me without token blocked" 401 "$(req GET "$API/me")"
check "/me with garbage token blocked" 401 "$(req GET "$API/me" "not.a.token")"
check "/me with token works" 200 "$(req GET "$API/me" "$TOKEN1")"
contains "/me returns the right email" "$EMAIL1"
check "monitors without token blocked" 401 "$(req GET "$API/monitors")"

echo "== Monitor validation"
check "ftp url rejected" 400 "$(req POST "$API/monitors" "$TOKEN1" '{"name":"Bad","url":"ftp://example.com"}')"
check "missing name rejected" 400 "$(req POST "$API/monitors" "$TOKEN1" '{"url":"https://example.com"}')"
check "bad interval rejected" 400 "$(req POST "$API/monitors" "$TOKEN1" '{"name":"Bad","url":"https://example.com","interval_seconds":120}')"
check "bad method rejected" 400 "$(req POST "$API/monitors" "$TOKEN1" '{"name":"Bad","url":"https://example.com","method":"HACK"}')"
check "bad expected_status rejected" 400 "$(req POST "$API/monitors" "$TOKEN1" '{"name":"Bad","url":"https://example.com","expected_status":"abc"}')"

echo "== Monitor CRUD"
check "create monitor" 201 "$(req POST "$API/monitors" "$TOKEN1" '{"name":"Example Site","url":"https://example.com","group":"web"}')"
MID=$(extract id)
contains "defaults applied (interval 300)" '"interval_seconds":300'
contains "defaults applied (status pending)" '"status":"pending"'
lacks "user_id not leaked" "user_id"
check "list monitors" 200 "$(req GET "$API/monitors" "$TOKEN1")"
contains "list contains new monitor" "$MID"
check "search finds monitor" 200 "$(req GET "$API/monitors?q=example" "$TOKEN1")"
contains "search result correct" "$MID"
check "search with no match" 200 "$(req GET "$API/monitors?q=zzznomatch" "$TOKEN1")"
lacks "no-match search is empty" "$MID"
check "filter by group" 200 "$(req GET "$API/monitors?group=web" "$TOKEN1")"
contains "group filter correct" "$MID"
check "get one monitor" 200 "$(req GET "$API/monitors/$MID" "$TOKEN1")"
check "update monitor" 200 "$(req PUT "$API/monitors/$MID" "$TOKEN1" '{"name":"Renamed","url":"https://example.org","interval_seconds":60}')"
contains "update applied" '"name":"Renamed"'
check "pause monitor" 200 "$(req PATCH "$API/monitors/$MID/pause" "$TOKEN1")"
contains "status is paused" '"status":"paused"'
check "resume monitor" 200 "$(req PATCH "$API/monitors/$MID/resume" "$TOKEN1")"
contains "status back to pending" '"status":"pending"'
check "invalid id returns 404" 404 "$(req GET "$API/monitors/not-a-uuid" "$TOKEN1")"

echo "== Dashboard and history endpoints"
check "overview works" 200 "$(req GET "$API/overview?range=24h" "$TOKEN1")"
contains "overview has monitor counts" '"monitors":{'
check "overview rejects bad range" 400 "$(req GET "$API/overview?range=5y" "$TOKEN1")"
check "overview needs auth" 401 "$(req GET "$API/overview")"
check "results endpoint works" 200 "$(req GET "$API/monitors/$MID/results?range=7d" "$TOKEN1")"
check "stats endpoint works" 200 "$(req GET "$API/monitors/$MID/stats?range=30d" "$TOKEN1")"
check "timeseries works" 200 "$(req GET "$API/monitors/$MID/timeseries?range=90d" "$TOKEN1")"
contains "timeseries has points array" '"points":'

echo "== Incidents and monitor options"
check "incidents list works" 200 "$(req GET "$API/incidents" "$TOKEN1")"
contains "incidents list has array" '"incidents":'
check "incidents need auth" 401 "$(req GET "$API/incidents")"
check "incidents bad status rejected" 400 "$(req GET "$API/incidents?status=banana" "$TOKEN1")"
check "incidents active filter works" 200 "$(req GET "$API/incidents?status=active" "$TOKEN1")"
check "unknown incident is 404" 404 "$(req GET "$API/incidents/00000000-0000-0000-0000-000000000000" "$TOKEN1")"
check "note on unknown incident is 404" 404 "$(req POST "$API/incidents/00000000-0000-0000-0000-000000000000/updates" "$TOKEN1" '{"message":"hi"}')"
check "monitor with headers and keyword accepted" 201 "$(req POST "$API/monitors" "$TOKEN1" '{"name":"Hdr","url":"https://example.com","headers":{"X-Test":"1"},"keyword":"Example","failure_threshold":1}')"
HID=$(extract id)
contains "headers stored" '"headers":"{'
contains "failure threshold stored" '"failure_threshold":1'
check "bad header name rejected" 400 "$(req POST "$API/monitors" "$TOKEN1" '{"name":"Bad","url":"https://example.com","headers":{"Bad Name":"1"}}')"
check "header value with newline rejected" 400 "$(req POST "$API/monitors" "$TOKEN1" '{"name":"Bad","url":"https://example.com","headers":{"X-A":"a\nb"}}')"
check "delete header monitor" 204 "$(req DELETE "$API/monitors/$HID" "$TOKEN1")"

echo "== Data isolation (user 2 must not touch user 1's data)"
req POST "$API/auth/register" "" "{\"name\":\"User Two\",\"email\":\"$EMAIL2\",\"password\":\"$PASS\"}" > /dev/null
TOKEN2=$(extract token)
check "user 2 cannot read user 1 monitor" 404 "$(req GET "$API/monitors/$MID" "$TOKEN2")"
check "user 2 cannot update it" 404 "$(req PUT "$API/monitors/$MID" "$TOKEN2" '{"name":"Hacked","url":"https://evil.com"}')"
check "user 2 cannot pause it" 404 "$(req PATCH "$API/monitors/$MID/pause" "$TOKEN2")"
check "user 2 cannot delete it" 404 "$(req DELETE "$API/monitors/$MID" "$TOKEN2")"
check "user 2 cannot read its results" 404 "$(req GET "$API/monitors/$MID/results" "$TOKEN2")"
check "user 2 cannot read its timeseries" 404 "$(req GET "$API/monitors/$MID/timeseries" "$TOKEN2")"
req GET "$API/monitors" "$TOKEN2" > /dev/null
lacks "user 2 list does not include it" "$MID"

echo "== Delete"
check "owner can delete" 204 "$(req DELETE "$API/monitors/$MID" "$TOKEN1")"
check "deleted monitor is gone" 404 "$(req GET "$API/monitors/$MID" "$TOKEN1")"

rm -f "$BODY"
echo
echo "Result: $pass passed, $fail failed"
[ "$fail" -eq 0 ]
