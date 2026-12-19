# Progress

Tool: go1.27.5 (diunduh ke `.tools/go`, diabaikan git; PATH=.tools/go/bin), node v26.10.0, pnpm 12.23.0, docker compose v5.8.0.
Remote: https://github.com/indras87/ecommerce-core

T01 | selesai | compose (postgres:5442, mailpit), Makefile, .gitignore, README | docker compose config -q; make up; psql ecommerce_test select 1; make check
