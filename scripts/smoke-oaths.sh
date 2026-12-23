#!/usr/bin/env bash
# Smoke contract: prove the test suite can fail.
# 1. A plausible defect in production code must turn go test red (behavior level).
# 2. A bound oath sentence that no longer matches its step must turn go test
#    red (oath level). Zero bound oath examples is a failure: go test stays
#    green when varar.config.json matches no oaths.
# Runs against a temporary copy; the working tree is never touched.
set -euo pipefail
REPO_ROOT="$(git rev-parse --show-toplevel)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

tar --exclude='./.git' --exclude='./.quill' --exclude='./quill' -cf - -C "$REPO_ROOT" . | tar -xf - -C "$tmp"

fail=0

# 1. Plausible defect: put a stray word in the document title.
sed -i.bak 's/<title>/<title>Untitled/' "$tmp/quill.go"
rm "$tmp/quill.go.bak"
if (cd "$tmp" && go test ./... >/dev/null 2>&1); then
  echo "SMOKE FAIL: a plausible defect in quill.go did not turn go test red"
  fail=1
else
  echo "ok: test suite caught a plausible defect in quill.go"
fi
cp "$REPO_ROOT/quill.go" "$tmp/quill.go"

# 2. Oath drift: reword a bound sentence so it no longer matches its step.
bound=$(cd "$tmp" && go test -run TestVarar -v 2>&1 | grep -c "RUN.*TestVarar/" || true)
if [ "$bound" -eq 0 ]; then
  echo "SMOKE FAIL: no oath examples ran; check the paths in varar.config.json"
  fail=1
else
  sed -i.bak 's/creates a file called/makes a file called/' "$tmp/varar/using.md"
  rm "$tmp/varar/using.md.bak"
  if (cd "$tmp" && go test ./... >/dev/null 2>&1); then
    echo "SMOKE FAIL: a drifted oath sentence did not turn go test red"
    fail=1
  else
    echo "ok: oath suite caught a drifted oath sentence"
  fi
fi

exit "$fail"
