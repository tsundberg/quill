#!/usr/bin/env bash
# Smoke contract: prove the test suite can fail.
# 1. A plausible defect in production code must turn go test red (unit level).
# 2. A bound oath sentence that no longer matches its step must turn go test
#    red (oath level). While zero oath examples are bound, the oath check is
#    skipped with a notice.
# Runs against a temporary copy; the working tree is never touched.
set -euo pipefail
REPO_ROOT="$(git rev-parse --show-toplevel)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

tar --exclude='./.git' --exclude='./.quill' --exclude='./quill' -cf - -C "$REPO_ROOT" . | tar -xf - -C "$tmp"

fail=0

# 1. Plausible defect: drop the exclamation mark from the greeting.
sed -i.bak 's/Hello, World!/Hello, World/' "$tmp/hello.go"
rm "$tmp/hello.go.bak"
if (cd "$tmp" && go test ./... >/dev/null 2>&1); then
  echo "SMOKE FAIL: a plausible defect in hello.go did not turn go test red"
  fail=1
else
  echo "ok: unit suite caught a plausible defect in hello.go"
fi
cp "$REPO_ROOT/hello.go" "$tmp/hello.go"

# 2. Oath drift: reword a bound sentence so it no longer matches its step.
bound=$(cd "$tmp" && go test -run TestVarar -v 2>&1 | grep -c "RUN.*TestVarar/" || true)
if [ "$bound" -eq 0 ]; then
  echo "notice: no bound oath examples yet; oath drift check skipped"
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
