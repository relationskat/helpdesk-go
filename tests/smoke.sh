#!/bin/sh
set -eu
base=${BASE_URL:-http://127.0.0.1:8080}
curl -fsS "$base/healthz" | tr -d '\n' | grep -q '"status":"ok"'
login=$(curl -fsS -X POST "$base/login" -H 'Content-Type: application/json' -d '{"username":"anna","password":"anna-lab5"}')
printf '%s\n' "$login" | grep -q '"role":"requester"'
token=$(printf '%s\n' "$login" | sed -n 's/.*"token":"\([0-9a-f]*\)".*/\1/p')
test "${#token}" -eq 64
created=$(curl -fsS -X POST "$base/tickets" -H 'Content-Type: application/json' -H "Authorization: Bearer $token" -d '{"title":"HelpDesk smoke check","description":"Демонстрационная проверка","category_id":1}')
printf '%s\n' "$created" | grep -q '"status":"open"'
id=$(printf '%s' "$created" | sed -n 's/.*"id":\([0-9][0-9]*\).*/\1/p')
test -n "$id"
curl -fsS "$base/tickets" -H "Authorization: Bearer $token" | grep -q "\"id\":$id,\"title\":\"HelpDesk smoke check\""
echo 'PASS: health, login, create ticket, find created ticket'
