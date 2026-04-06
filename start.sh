#!/bin/bash
# ============================================================
# FinTrack — One-click launcher
# Double-click this file or run: ./start.sh
# ============================================================

set -e

cd "$(dirname "$0")"

# Use local Go if it was downloaded into the project directory
if [ -d "./go/bin" ]; then
    export PATH="$(pwd)/go/bin:$PATH"
fi

# --- Check for Go ---
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed."
    echo ""
    echo "Install it with one of these methods:"
    echo "  • sudo snap install go --classic"
    echo "  • sudo apt install golang-go"
    echo "  • sudo pacman -S go"
    echo "  • https://go.dev/dl/"
    echo ""
    read -p "Press Enter to exit..."
    exit 1
fi

echo "🔨 Building FinTrack..."
go build -o server .

echo "🚀 Starting FinTrack at http://localhost:8080"
echo "   Press Ctrl+C to stop."
echo ""

# Open browser automatically (works on most Linux desktops)
if command -v xdg-open &> /dev/null; then
    (sleep 1 && xdg-open "http://localhost:8080" || true) &
fi

./server
