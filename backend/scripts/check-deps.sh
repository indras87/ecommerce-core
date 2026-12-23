#!/bin/sh
# Gagal jika package selain cmd/* bergantung pada package provider (dummy, midtrans).
set -e
fail=0
for pkg in $(go list ./internal/... | grep -vE '/(dummy|midtrans)$'); do
  if go list -deps "$pkg" | grep -E 'internal/(payment|shipping)/(dummy|midtrans)' >/dev/null; then
    echo "DILARANG: $pkg mengimpor package provider"; fail=1
  fi
done
exit $fail
