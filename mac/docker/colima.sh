#!/usr/bin/env bash
# Colima as the Docker runtime. Never deletes the existing VM (and its images,
# containers and volumes): it only creates it when missing and starts it.
# Resources can be overridden: COLIMA_CPU=4 COLIMA_MEMORY=8 dot install colima
set -euo pipefail

CPU="${COLIMA_CPU:-1}"
MEMORY="${COLIMA_MEMORY:-2}"

if colima status >/dev/null 2>&1; then
  echo "   Colima is already running"
elif grep -qx default <<<"$(colima list 2>/dev/null | awk 'NR > 1 { print $1 }')"; then
  echo "   Starting existing Colima VM"
  colima start
else
  echo "   Creating Colima VM (cpu=$CPU, memory=${MEMORY}GB)"
  if [[ "$(uname -m)" == arm64 ]]; then
    # Apple Silicon: native virtualization + virtiofs (much faster than qemu/9p).
    colima start --cpu "$CPU" --memory "$MEMORY" --arch aarch64 --vm-type vz --mount-type virtiofs
  else
    colima start --cpu "$CPU" --memory "$MEMORY"
  fi
fi

if command -v docker >/dev/null 2>&1; then
  docker context use colima >/dev/null
  echo "   docker context → colima"
fi
