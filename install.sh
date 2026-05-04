#!/usr/bin/env bash
set -euo pipefail

BOLD='\033[1m'
GREEN='\033[1;32m'
CYAN='\033[1;36m'
RESET='\033[0m'

echo -e "${BOLD}Building zen...${RESET}"

cd "$(dirname "$0")"
go build -o zen .

INSTALL_DIR="${HOME}/.local/bin"
mkdir -p "$INSTALL_DIR"

echo -e "${CYAN}→${RESET} Installing to ${INSTALL_DIR}/zen"
cp zen "$INSTALL_DIR/zen"
chmod +x "$INSTALL_DIR/zen"

# Detect shell
SHELL_NAME=$(basename "$SHELL")
RC_FILE=""
case "$SHELL_NAME" in
    zsh)  RC_FILE="$HOME/.zshrc" ;;
    bash) RC_FILE="$HOME/.bashrc" ;;
    fish) RC_FILE="$HOME/.config/fish/config.fish" ;;
esac

# Check PATH
if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
    echo ""
    echo -e "${CYAN}→${RESET} $INSTALL_DIR is not in your PATH. Add to $RC_FILE:"
    echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
fi

# Set up shell integration
INIT_LINE="eval \"\$(zen init $SHELL_NAME)\""
if [ "$SHELL_NAME" = "fish" ]; then
    INIT_LINE="zen init fish | source"
fi

if [ -n "$RC_FILE" ] && ! grep -q 'zen init' "$RC_FILE" 2>/dev/null; then
    echo "" >> "$RC_FILE"
    echo "# Zen - Python virtual environment manager" >> "$RC_FILE"
    echo "$INIT_LINE" >> "$RC_FILE"
    echo -e "${GREEN}✓${RESET} Added shell integration to $RC_FILE"
else
    echo -e "${GREEN}✓${RESET} Shell integration already in $RC_FILE"
fi

echo ""
echo -e "${GREEN}✓${RESET} ${BOLD}Installation complete!${RESET}"
echo "  Restart your shell or run: source $RC_FILE"
