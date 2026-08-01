#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd -- "${SCRIPT_DIR}/.." && pwd)"
cd "${ROOT_DIR}"

if (( $# > 1 )) || { (( $# == 1 )) && [[ "$1" == -* ]]; }; then
  printf '用法：%s [服务名]\n' "${0##*/}" >&2
  exit 2
fi

if (( $# == 0 )); then
  docker compose logs -f --tail=200
else
  docker compose logs -f --tail=200 "$1"
fi
