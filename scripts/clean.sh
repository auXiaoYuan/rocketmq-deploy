#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd -- "${SCRIPT_DIR}/.." && pwd)"
cd "${ROOT_DIR}"

if [[ ! -r /dev/tty || ! -w /dev/tty ]]; then
  echo "错误：clean.sh 必须在交互式终端中执行。" >&2
  exit 1
fi

printf "危险操作：将删除 RocketMQ 容器、卷、数据和日志。输入 yes 继续：" > /dev/tty
IFS= read -r confirmation < /dev/tty
if [[ "${confirmation}" != "yes" ]]; then
  echo "已取消。"
  exit 0
fi

cleanup_dirs=(
  "${ROOT_DIR}/data/broker-master"
  "${ROOT_DIR}/data/broker-slave"
  "${ROOT_DIR}/logs/namesrv"
  "${ROOT_DIR}/logs/broker-master"
  "${ROOT_DIR}/logs/broker-slave"
  "${ROOT_DIR}/logs/proxy"
  "${ROOT_DIR}/logs/dashboard"
)

for parent in "${ROOT_DIR}/data" "${ROOT_DIR}/logs"; do
  if [[ -L "${parent}" ]]; then
    echo "拒绝清理符号链接目录：${parent}" >&2
    exit 1
  fi
done

for path in "${cleanup_dirs[@]}"; do
  case "${path}" in
    "${ROOT_DIR}"/data/*|"${ROOT_DIR}"/logs/*) ;;
    *)
      echo "拒绝清理非 data/logs 路径：${path}" >&2
      exit 1
      ;;
  esac
  if [[ -L "${path}" ]]; then
    echo "拒绝清理符号链接目录：${path}" >&2
    exit 1
  fi
done

docker compose down -v

for path in "${cleanup_dirs[@]}"; do
  mkdir -p "${path}"
  find "${path}" -xdev -mindepth 1 -delete
  : > "${path}/.gitkeep"
done

echo "RocketMQ 容器、卷、数据和日志已清理。"
