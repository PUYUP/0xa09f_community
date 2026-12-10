#!/usr/bin/env bash
# Browser-less walk through every web auth flow, as a member without
# JavaScript would do it (plain HTML form posts). Needs web on :5173, auth on
# :8180, api on :8080, Mailpit on :8025.
#   bash scripts/smoke_web.sh
set -euo pipefail

WEB=${WEB_URL:-http://localhost:5173}
MAILPIT=${MAILPIT_URL:-http://127.0.0.1:8025}
JAR=$(mktemp)
trap 'rm -f "$JAR"' EXIT
EMAIL="web-$(date +%s)@example.com"
PASSWORD="restore1958"      # letters + numbers, no symbols
NEW_PASSWORD="amplifier2024"

post() { # path, form data... -> "status redirect_url"
  local path=$1; shift
  curl -s -o /dev/null -w '%{http_code} %{redirect_url}' -b "$JAR" -c "$JAR" \
    -H "Origin: $WEB" -H 'Accept: text/html' "$WEB$path" "$@"
}
page() { curl -s -b "$JAR" -c "$JAR" "$WEB$1"; }
mail_count() { curl -s "$MAILPIT/api/v1/search?query=to:$EMAIL" | python3 -c 'import sys,json;print(json.load(sys.stdin)["messages_count"])'; }
code_after() { # wait for an email beyond the given count, print its code
  for _ in $(seq 1 30); do
    if [ "$(mail_count)" -gt "$1" ]; then
      local id
      id=$(curl -s "$MAILPIT/api/v1/search?query=to:$EMAIL" | python3 -c 'import sys,json;print(json.load(sys.stdin)["messages"][0]["ID"])')
      curl -s "$MAILPIT/api/v1/message/$id" | python3 -c 'import sys,json,re;t=json.load(sys.stdin)["Text"];print(re.search(r"^\s*([A-Z0-9]{3,6}(?:-[A-Z0-9]{3,6})*)\s*$",t,re.M).group(1))'
      return
    fi
    sleep 0.5
  done
  echo "no new email for $EMAIL" >&2; exit 1
}
check() { if [ "$2" = "$3" ]; then echo "PASS $1"; else echo "FAIL $1 (got '$2', want '$3')"; exit 1; fi; }
contains() { if grep -q "$2" <<<"$3"; then echo "PASS $1"; else echo "FAIL $1 (missing '$2')"; exit 1; fi; }

echo "using $EMAIL"
check "landing page renders" "$(curl -s -o /dev/null -w '%{http_code}' "$WEB/")" 200

# --- signup: email -> code -> choose password --------------------------------
n=$(mail_count)
out=$(post '/signup?/send' --data-urlencode "email=$EMAIL")
check "signup form accepts email" "${out%% *}" 200
CODE=$(code_after "$n")
out=$(post '/signup?/verify' --data-urlencode "email=$EMAIL" --data-urlencode "code=$(echo "$CODE" | tr 'A-Z' 'a-z')")
check "verified signup goes to 'choose a password'" "$out" "303 $WEB/signup/password"
contains "password page shows the rules" "At least one number" "$(page /signup/password)"
out=$(post '/signup/password' --data-urlencode "password=radiotube")
check "password without a number is refused" "${out%% *}" 400
out=$(post '/signup/password' --data-urlencode "password=$PASSWORD")
check "letters + numbers password is saved, member goes home" "$out" "303 $WEB/"
home=$(page /)
contains "home greets the new member by their random handle (SSR via Go /v1/me)" "Hi, @user_" "$home"
contains "a message confirms the password and welcomes the member" "Password saved. Welcome to a09f!" "$home"
check "password page now redirects (password already set)" "$(curl -s -o /dev/null -w '%{http_code}' -b "$JAR" "$WEB/signup/password")" 303
check "/login redirects a logged-in member" "$(curl -s -o /dev/null -w '%{http_code}' -b "$JAR" "$WEB/login")" 303

# Expire the access token cookie: the hook must refresh transparently.
sed -i.bak '/a09f_at/d' "$JAR" && rm -f "$JAR.bak"
contains "silent refresh when the access token is gone" "Hi, @user_" "$(page /)"

out=$(post '/logout' --data '')  # empty urlencoded body, like the browser form
check "logout redirects home" "$out" "303 $WEB/"
home=$(page /)
contains "logged out" "Join for free" "$home"
contains "a message confirms the logout" "You are logged out." "$home"

# --- email + password login ---------------------------------------------------
out=$(post '/login?/login' --data-urlencode "email=$EMAIL" --data-urlencode "password=wrong12345")
check "wrong password is refused" "${out%% *}" 400
out=$(post '/login?/login' --data-urlencode "email=$EMAIL" --data-urlencode "password=$PASSWORD")
check "email + password logs in" "$out" "303 $WEB/"
post '/logout' --data '' >/dev/null

# --- login with an email code -------------------------------------------------
n=$(mail_count)
out=$(post '/login/code?/send' --data-urlencode "email=$EMAIL")
check "code login sends a code" "${out%% *}" 200
CODE=$(code_after "$n")
out=$(post '/login/code?/verify' --data-urlencode "email=$EMAIL" --data-urlencode "code=WRONG1")
check "wrong code is refused" "${out%% *}" 400
out=$(post '/login/code?/verify' --data-urlencode "email=$EMAIL" --data-urlencode "code=$CODE")
check "right code logs in" "$out" "303 $WEB/"
post '/logout' --data '' >/dev/null

# --- forgot password ----------------------------------------------------------
n=$(mail_count)
out=$(post '/reset-password?/send' --data-urlencode "email=$EMAIL")
check "reset code requested" "${out%% *}" 200
CODE=$(code_after "$n")
out=$(post '/reset-password?/verify' --data-urlencode "email=$EMAIL" --data-urlencode "code=$CODE")
check "reset code accepted" "${out%% *}" 200
out=$(post '/reset-password?/reset' --data-urlencode "email=$EMAIL" --data-urlencode "code=$CODE" --data-urlencode "password=short1")
check "too-short new password is refused" "${out%% *}" 400
out=$(post '/reset-password?/reset' --data-urlencode "email=$EMAIL" --data-urlencode "code=$CODE" --data-urlencode "password=$NEW_PASSWORD")
check "new password saved and member logged in" "$out" "303 $WEB/"
contains "home shows the member after reset" "Hi, @user_" "$(page /)"
post '/logout' --data '' >/dev/null
out=$(post '/login?/login' --data-urlencode "email=$EMAIL" --data-urlencode "password=$PASSWORD")
check "old password no longer works" "${out%% *}" 400
out=$(post '/login?/login' --data-urlencode "email=$EMAIL" --data-urlencode "password=$NEW_PASSWORD")
check "new password works" "$out" "303 $WEB/"

echo; echo "all web checks passed"
