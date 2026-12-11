#!/usr/bin/env bash
# Checks for what the C++ client builds with: pkg-config, protoc, grpc_cpp_plugin, and the protobuf
# and gRPC C++ libraries (agni issue 1638). On a GitHub runner it installs Ubuntu's packages when
# they are missing. Elsewhere it says what to install. CI's clients group runs it.
set -euo pipefail

have() {
  command -v pkg-config >/dev/null && command -v protoc >/dev/null && command -v grpc_cpp_plugin >/dev/null &&
    pkg-config --exists grpc++ protobuf
}

if have; then
  echo "protobuf $(pkg-config --modversion protobuf), gRPC $(pkg-config --modversion grpc++)"
  exit 0
fi

if [ -n "${GITHUB_ACTIONS:-}" ] && command -v apt-get >/dev/null; then
  # packages.microsoft.com answered 403 for a while one evening, failing apt-get update over a
  # repository nothing here uses. Dropping it first leaves the Ubuntu archive.
  sudo rm -f /etc/apt/sources.list.d/microsoft-prod.list /etc/apt/sources.list.d/microsoft-prod.sources
  sudo apt-get update
  sudo apt-get install -y --no-install-recommends pkg-config libgrpc++-dev libprotobuf-dev protobuf-compiler protobuf-compiler-grpc
  have
  echo "protobuf $(pkg-config --modversion protobuf), gRPC $(pkg-config --modversion grpc++)"
  exit 0
fi

echo "The C++ client needs pkg-config, protobuf and gRPC for C++."
echo "  macOS:  brew install pkg-config protobuf grpc"
echo "  Ubuntu: sudo apt-get install pkg-config libgrpc++-dev libprotobuf-dev protobuf-compiler protobuf-compiler-grpc"
exit 1
