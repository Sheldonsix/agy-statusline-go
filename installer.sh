#!/usr/bin/env sh
set -eu

APP_NAME="agy-statusline-go"
REPO="Sheldonsix/agy-statusline-go"
INSTALL_DIR="${AGY_STATUSLINE_INSTALL_DIR:-"$HOME/.local/bin"}"

say() { printf '%s\n' "$1"; }
fail() { printf 'error: %s\n' "$1" >&2; exit 1; }
need_cmd() { command -v "$1" >/dev/null 2>&1 || fail "required command not found: $1"; }

detect_target() {
  os="$(uname -s)"
  arch="$(uname -m)"
  case "$os" in
    Darwin) goos="darwin" ;;
    Linux) goos="linux" ;;
    *) fail "unsupported OS: $os" ;;
  esac
  case "$arch" in
    x86_64 | amd64) goarch="amd64" ;;
    arm64 | aarch64) goarch="arm64" ;;
    *) fail "unsupported CPU architecture: $arch" ;;
  esac
  printf '%s-%s' "$goos" "$goarch"
}

download() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$1" -o "$2"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$2" "$1"
  else
    fail "curl or wget is required"
  fi
}

config_path() {
  case "$(uname -s)" in
    Darwin) printf '%s/Library/Application Support/agy-statusline/config.json' "$HOME" ;;
    *)
      if [ -n "${XDG_CONFIG_HOME:-}" ]; then
        printf '%s/agy-statusline/config.json' "$XDG_CONFIG_HOME"
      else
        printf '%s/.config/agy-statusline/config.json' "$HOME"
      fi
      ;;
  esac
}

write_default_config() {
  path="$(config_path)"
  mkdir -p "$(dirname "$path")"
  if [ -f "$path" ]; then
    say "Config already exists: $path"
    return
  fi
  cat >"$path" <<'JSON'
{
  "modules": {
    "dir": { "enabled": true, "order": 10 },
    "branch": { "enabled": true, "order": 20 },
    "model": { "enabled": true, "order": 30 },
    "tokens": { "enabled": true, "order": 40 },
    "quota": { "enabled": true, "order": 50 }
  },
  "display": {
    "color": "auto",
    "icons": "auto",
    "layout": "auto"
  }
}
JSON
  say "Created default config: $path"
}

main() {
  need_cmd tar
  target="$(detect_target)"
  artifact="${APP_NAME}-${target}.tar.gz"
  url="https://github.com/${REPO}/releases/latest/download/${artifact}"
  tmp_dir="$(mktemp -d)"
  trap 'rm -rf "$tmp_dir"' EXIT INT TERM

  say "Downloading ${url}..."
  download "$url" "$tmp_dir/$artifact"
  tar -xzf "$tmp_dir/$artifact" -C "$tmp_dir"

  mkdir -p "$INSTALL_DIR"
  install -m 755 "$tmp_dir/$APP_NAME" "$INSTALL_DIR/$APP_NAME"
  write_default_config
  say "Installed: $INSTALL_DIR/$APP_NAME"
  case ":${PATH:-}:" in
    *":$INSTALL_DIR:"*) ;;
    *) say "Note: add $INSTALL_DIR to your PATH to run $APP_NAME directly." ;;
  esac
}

main "$@"
