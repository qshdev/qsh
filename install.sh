#!/bin/sh
set -e

if ! command -v go >/dev/null 2>&1; then

    if command -v dnf >/dev/null 2>&1; then
        sudo dnf install -y golang >/dev/null 2>&1

    elif command -v apt >/dev/null 2>&1; then
        sudo apt update -qq >/dev/null 2>&1
        sudo apt install -y golang-go >/dev/null 2>&1

    elif command -v pacman >/dev/null 2>&1; then
        sudo pacman -Sy --noconfirm go >/dev/null 2>&1

    elif command -v brew >/dev/null 2>&1; then
        brew install go >/dev/null 2>&1

    else
        printf '\033[41mError\033[0m: Unsupported package manager.  Install Go manually & run >> \n\ngo build -o "$HOME/.local/bin/qsh" ./Source \033[33mOR\033[0m download the precompilated bin in /bin/OS/ARCH/qsh\n'
        exit 1
    fi

fi

mkdir -p "$HOME/.config/qsh"
mkdir -p "$HOME/.local/bin"
cp Source/quercus.json "$HOME/.config/quercus/quercus.json"
go build -o "$HOME/.local/bin/qsh" ./Source

printf '\033[32mDone\033[0m! Welcome to Quercus. \033[34mv: 0.2.0\033[0m\n'
printf 'Type \033[33mhelp\033[0m to see available commands.\n'
printf 'Type \033[32mqsh\033[0m in your terminal to start the shell.\n'
printf '\033[33mNote\033[0m: Customize the shell by editing:\n'
printf '\033[34m%s/Quercus/Source/quercus.json\033[0m\n' "$HOME"
printf '\033[34mEnjoy!\033[0m :)\n'
