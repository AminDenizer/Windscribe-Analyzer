#!/bin/sh
set -eu

format_go() {
    find . -type d \( -name .git -o -name build -o -name releases -o -name node_modules \
        -o -name dist -o -name wailsjs -o -name vendor \) -prune \
        -o -type f -name '*.go' -exec gofmt "$1" {} +
}

case "$1" in
    --write) format_go -w ;;
    --check)
        files=$(format_go -l)
        if [ -n "$files" ]; then
            printf '%s\n' "$files"
            exit 1
        fi
        ;;
    *) exit 2 ;;
esac
