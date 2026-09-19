#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# WSL: prefer Linux node/npm over Windows (/mnt/c) versions
if command -v node >/dev/null 2>&1; then
    NODE_BIN_DIR="$(cd "$(dirname "$(command -v node)")" && pwd)"
    case "$(command -v npm)" in
        /mnt/*) export PATH="$NODE_BIN_DIR:$PATH" ;;
    esac
fi

help() {
    echo "Usage: ./build.sh [all|run|clean|docker]"
    echo "  (no arg) / all   - Build everything (frontend + backend)"
    echo "  run              - Start development servers (frontend + backend)"
    echo "  clean            - Clean build artifacts"
    echo "  docker           - Build and run Docker container"
}

build_all() {
    echo "Building web for production..."
    cd "$ROOT_DIR/web" && npm run build
    echo "Building backend binary..."
    cd "$ROOT_DIR/internal" && go build -o ../bin/server ./cmd/server
    echo "Build complete! Binary: ./bin/server"
}

run_dev() {
    echo "Starting development servers..."
    cd "$ROOT_DIR/web" && npm run dev &
    cd "$ROOT_DIR/internal" && go run ./cmd/server
}

clean() {
    echo "Cleaning build artifacts..."
    rm -rf "$ROOT_DIR/internal/internal/embed/dist"
    rm -rf "$ROOT_DIR/internal/dist"
    rm -rf "$ROOT_DIR/bin"
    rm -rf "$ROOT_DIR/web/node_modules" "$ROOT_DIR/web/dist"
    rm -rf "$ROOT_DIR"/internal/data/*.db
}

docker_all() {
    echo "Building Docker image..."
    docker build -t admin-web-tpm:latest "$ROOT_DIR"
    echo "Running Docker container..."
    cd "$ROOT_DIR" && docker-compose up
}

case "${1:-all}" in
    all)    build_all ;;
    run)    run_dev ;;
    clean)  clean ;;
    docker) docker_all ;;
    help|-h|--help) help ;;
    *)      echo "Unknown command: $1"; help; exit 1 ;;
esac
