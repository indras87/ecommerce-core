#!/bin/sh
# Gagal jika package selain cmd/* bergantung pada package dummy.
set -e
fail=0
for pkg in $(go list ./internal/... | grep -v '/dummy$'); do
  if go list -deps "$pkg" | grep -E 'internal/(payment|shipping)/dummy' >/dev/null; then
    echo "DILARANG: $pkg mengimpor package dummy"; fail=1
  fi
done
exit $fail
