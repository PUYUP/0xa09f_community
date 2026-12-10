#!/usr/bin/env bash
# Browser-less walk through the web signup/login flow, as a member without
# JavaScript would do it (plain HTML form posts). Needs web on :5173, auth on
# :8180, api on :8080, Mailpit on :8025.
#   bash scripts/smoke_web.sh
set -euo pipefail

WEB=${WEB_URL:-http://localhost:5173}
MAILPIT=${MAILPIT_URL:-http://127.0.0.1:8025}
JAR=$(mktemp)
trap 'rm -f "$JAR"' EXIT
EMAIL="web-$(date +%s)@example.com"

post() { # path, form data...
  local path=$1; shift
  curl -s -o /dev/null -w '%{http_code} %{redirect_url}' -b "$JAR" -c "$JAR" \
    -H "Origin: $WEB" -H 'Accept: text/html' "$WEB$path" "$@"
}
code_for() { # email -> newest code in Mailpit
  for _ in $(seq 1 20); do
    local id
    id=$(curl -s "$MAILPIT/api/v1/search?query=to:$1" | python3 -c 'import sys,json;m=json.load(sys.stdin)["messages"];print(m[0]["ID"] if m else "")')
    if [ -n "$id" ]; then
      curl -s "$MAILPIT/api/v1/message/$id" | python3 -c 'import sys,json,re;t=json.load(sys.stdin)["Text"];print(re.search(r"^\s*([A-Z0-9]{3,6}(?:-[A-Z0-9]{3,6})*)\s*$",t,re.M).group(1))'
      return
    fi
    sleep 0.5
  done
  echo "no email for $1" >&2; exit 1
}
check() { if [ "$2" = "$3" ]; then echo "PASS $1"; else echo "FAIL $1 (got '$2', want '$3')"; exit 1; fi; }

echo "using $EMAIL"
check "landing page renders" "$(curl -s -o /dev/null -w '%{http_code}' "$WEB/")" 200

out=$(post '/signup?/send' --data-urlencode "email=$EMAIL")
check "signup form accepts email" "${out%% *}" 200
grep -q a09f_flow "$JAR" && echo "PASS flow cookie set (httpOnly)" || { echo "FAIL no flow cookie"; exit 1; }

CODE=$(code_for "$EMAIL")
out=$(post '/signup?/verify' --data-urlencode "email=$EMAIL" --data-urlencode "code=$(echo "$CODE" | tr 'A-Z' 'a-z')")
check "lower-case code is accepted and redirects home" "$out" "303 $WEB/"
grep -q a09f_at "$JAR" && grep -q a09f_rt "$JAR" && echo "PASS access + refresh cookies set" || { echo "FAIL token cookies missing"; exit 1; }

curl -s -b "$JAR" -c "$JAR" "$WEB/" | grep -q "Hi, $EMAIL" && echo "PASS home shows the member (SSR via Go /v1/me)" || { echo "FAIL home does not show member"; exit 1; }
check "/login redirects a logged-in member" "$(curl -s -o /dev/null -w '%{http_code}' -b "$JAR" "$WEB/login")" 303

# Expire the access token cookie: the hook must refresh transparently.
sed -i.bak '/a09f_at/d' "$JAR" && rm -f "$JAR.bak"
curl -s -b "$JAR" -c "$JAR" "$WEB/" | grep -q "Hi, $EMAIL" && echo "PASS silent refresh when the access token is gone" || { echo "FAIL refresh"; exit 1; }

out=$(post '/logout' --data '')  # empty urlencoded body, like the browser form
check "logout redirects home" "$out" "303 $WEB/"
curl -s -b "$JAR" -c "$JAR" "$WEB/" | grep -q "Join for free" && echo "PASS logged out" || { echo "FAIL still logged in"; exit 1; }

out=$(post '/login?/send' --data-urlencode "email=$EMAIL")
check "login form sends a code" "${out%% *}" 200
sleep 1
CODE=$(code_for "$EMAIL")
out=$(post '/login?/verify' --data-urlencode "email=$EMAIL" --data-urlencode "code=WRONG1")
check "wrong code is refused" "${out%% *}" 400
out=$(post '/login?/verify' --data-urlencode "email=$EMAIL" --data-urlencode "code=$CODE")
check "right code logs in" "$out" "303 $WEB/"

echo; echo "all web checks passed"
