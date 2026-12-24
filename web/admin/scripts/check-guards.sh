#!/bin/sh
# Setiap halaman admin wajib memanggil guardAdmin( di frontmatter-nya.
# Pengecualian: unauthorized.astro dan sign-in/**.
cd "$(dirname "$0")/.." || exit 1
fail=0
for f in $(find src/pages \( -name '*.astro' -o -name '*.ts' \) ! -name '*.test.ts' ! -name unauthorized.astro ! -path 'src/pages/sign-in/*' | sort); do
  if ! grep -q 'guardAdmin(' "$f"; then
    echo "check-guards: $f tidak memanggil guardAdmin()" >&2
    fail=1
  fi
done
exit $fail
