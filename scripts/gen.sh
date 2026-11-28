#!/usr/bin/env bash
set -euo pipefail

buf generate
sqlc generate || true
