#!/bin/sh
set -eu

src=${1:-/etc/opendocs/nginx.conf}
dst=${2:-/etc/nginx/conf.d/default.conf}
script_src=${OPENDOCS_SCRIPT_SRC:-}
frame_ancestors=${OPENDOCS_FRAME_ANCESTORS:-}
referrer_policy=${OPENDOCS_REFERRER_POLICY:-}

[ -n "$script_src$frame_ancestors$referrer_policy" ] || exit 0

fail() {
  echo "opendocs: $1" >&2
  exit 1
}

# Keeps values from escaping the quoted header or sed.
check_sources() {
  left=$(printf '%s' "$2" | LC_ALL=C tr -d "A-Za-z0-9 '+/=:.*_~%-" | wc -c)
  [ "$left" -eq 0 ] || fail "$1: $3 holds a character that a source list cannot"
}

page='/^ *add_header Content-Security-Policy "script-src /'
sandbox='/^ *add_header Content-Security-Policy "sandbox /'
edits=

if [ -n "$script_src" ]; then
  check_sources OD-HDR-001 "$script_src" OPENDOCS_SCRIPT_SRC
  edits="$edits
${page}s|'self' |'self' $script_src |"
fi

if [ -n "$frame_ancestors" ] && [ "$frame_ancestors" != "'none'" ]; then
  check_sources OD-HDR-002 "$frame_ancestors" OPENDOCS_FRAME_ANCESTORS
  # The sandbox frame must allow every ancestor of the page too.
  edits="$edits
${page}s|frame-ancestors 'none'|frame-ancestors $frame_ancestors|
${sandbox}s|frame-ancestors 'self'|frame-ancestors 'self' $frame_ancestors|"
fi

if [ -n "$referrer_policy" ]; then
  case $referrer_policy in
    no-referrer | no-referrer-when-downgrade | origin | origin-when-cross-origin | same-origin | \
      strict-origin | strict-origin-when-cross-origin | unsafe-url) ;;
    *) fail "OD-HDR-003: OPENDOCS_REFERRER_POLICY is not a referrer policy" ;;
  esac
  edits="$edits
s|^\( *add_header Referrer-Policy \)\"no-referrer\"|\1\"$referrer_policy\"|"
fi

sed "$edits" "$src" >"$dst"
echo "opendocs: security headers changed by environment variables"
