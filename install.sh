#!/bin/sh
set -e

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
	printf 'Unsoported package manager, install go manually and type "go build -o "$HOME/.local/bin/qsh" ./Source" to compile.'
    exit 1
fi

go build -o "$HOME/.local/bin/qsh" ./Source
printf '\033[32mDone\033[0m! Welcome to Quercus. \033[34mv: 0.2.0\033[0m\ntype \033[33m"help"\033[0m to see available commands. Type \033[32m"qsh"\033[0m in your terminal to start the shell everytime. \033[33mNote\033[0m: Cusmize your shell editing the json file in Quercus/Source/quercus.json , \033[34menjoy!\033[0m :)'
