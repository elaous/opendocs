#!/bin/sh
set -eu

src=${1:-/etc/opendocs/nginx.conf}
dst=${2:-/etc/nginx/conf.d/default.conf}
script_src=${OPENDOCS_SCRIPT_SRC:-}
frame_ancestors=${OPENDOCS_FRAME_ANCESTORS:-}
referrer_policy=${OPENDOCS_REFERRER_POLICY:-}
marker='# Written by 40-opendocs-headers.sh.'

[ "$frame_ancestors" != "'none'" ] || frame_ancestors=

fail() {
  echo "opendocs: $1" >&2
  exit 1
}

written_here() {
  [ -f "$dst" ] && [ "$(head -n 1 "$dst")" = "$marker" ]
}

if [ -z "$script_src$frame_ancestors$referrer_policy" ]; then
  if written_here; then
    cp "$src" "$dst" || fail "OD-HDR-005: cannot write $dst"
  fi
  exit 0
fi

# Keeps values from escaping the quoted header or sed.
check_characters() {
  left=$(printf '%s' "$2" | LC_ALL=C tr -d "A-Za-z0-9 '+/=:.*_~%-" | wc -c)
  [ "$left" -eq 0 ] || fail "$1: $3 holds a character that a source list cannot"
}

origin() {
  case $1 in
    *\'*) return 1 ;;
    http://[A-Za-z0-9]* | https://[A-Za-z0-9]* | http://\*.?* | https://\*.?*) return 0 ;;
  esac
  return 1
}

page='/^ *add_header Content-Security-Policy "script-src /'
sandbox='/^ *add_header Content-Security-Policy "sandbox /'
edits=
set -f

if [ -n "$script_src" ]; then
  check_characters OD-HDR-001 "$script_src" OPENDOCS_SCRIPT_SRC
  for source in $script_src; do
    case $source in
      blob: | \'self\' | \'unsafe-eval\' | \'sha256-*\' | \'sha384-*\' | \'sha512-*\') ;;
      *) origin "$source" ||
        fail "OD-HDR-001: OPENDOCS_SCRIPT_SRC takes http(s) origins, blob:, or a quoted hash, 'self' or 'unsafe-eval'" ;;
    esac
  done
  edits="$edits
${page}s|'self' |'self' $script_src |"
fi

if [ -n "$frame_ancestors" ]; then
  check_characters OD-HDR-002 "$frame_ancestors" OPENDOCS_FRAME_ANCESTORS
  # 'self' or * would let the Scripts frame load the app.
  for source in $frame_ancestors; do
    origin "$source" || fail "OD-HDR-002: OPENDOCS_FRAME_ANCESTORS takes http(s) origins of other sites, or 'none'"
  done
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

if [ -e "$dst" ] && ! written_here && ! cmp -s "$src" "$dst"; then
  fail "OD-HDR-004: $dst is not the image's file, so it is left alone; remove it or unset the OPENDOCS_ variables"
fi

{ echo "$marker" && sed "$edits" "$src"; } >"$dst" || fail "OD-HDR-005: cannot write $dst"
echo "opendocs: security headers changed by environment variables"
