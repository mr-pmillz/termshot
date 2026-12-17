#!/bin/bash

set -euo pipefail

export CLICOLOR=1

termshot --clip-canvas --filename .doc/example-cmd-figlet.png -- lolcat -f <(figlet -f big termshot)
termshot --columns 128 --clip-canvas --filename .doc/example-ls-a.png -- ls -a
termshot --columns 128 --clip-canvas --show-cmd --filename .doc/example-cmd-ls-a.png -- ls -a
termshot --columns 128 --clip-canvas --show-cmd --filename .doc/example-cmd-ls-pipe-grep.png -- "ls -1 | grep go"

# Redaction examples use sample output and display-only commands.
printf 'Account    dev-team@example.org\nProject    Atlas North\nRegion     us-east-1\nStatus     \033[1;38;2;86;212;149mConnected\033[0m\n' |
  termshot --raw-read - --clip-canvas --redact dev-team --redact 'Atlas North' \
    -f .doc/example-redact.png

printf '\nURL       https://atlas-web.example.org\nVersion   v2.8.1\nStatus    \033[1;38;2;86;212;149mHealthy\033[0m\n' |
  termshot --raw-read - --clip-canvas -c --highlight-cmd --highlight-tight \
    --redact atlas-web -f .doc/example-redact-command.png -- appctl status atlas-web

printf '\nSigned in as dev-team@example.org\nWorkspace    Atlas North\nRole         Editor\n' |
  termshot --raw-read - --clip-canvas --light -c --highlight-cmd \
    --redact dev-team --redact-color black -f .doc/example-redact-black.png \
    -- teamctl login dev-team@example.org

printf '\nEnvironment   staging\nStatus        \033[1;38;2;86;212;149mPublished\033[0m\n' |
  termshot --raw-read - --clip-canvas -c --highlight-cmd --redact-flag=--token \
    -f .doc/example-redact-flag.png -- deploy --token demo-key --env staging

printf '\nAccount   demo\nStatus    \033[1;38;2;21;128;81mConnected\033[0m\n' |
  termshot --raw-read - --clip-canvas --light -c --highlight-cmd \
    --redact-flag=-p --redact-flag=--key --redact-color black \
    -f .doc/example-redact-flag-last.png -- appctl -p 'two words' -u demo --key=demo-key
