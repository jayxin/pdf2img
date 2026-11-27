#!/bin/bash

RED="\033[31m"
GREEN="\033[32m"
YELLOW="\033[33m"
NC="\033[0m"

red_msg() {
  echo -e "${RED}$1${NC}"
}

green_msg() {
  echo -e "${GREEN}$1${NC}"
}

yellow_msg() {
  echo -e "${YELLOW}$1${NC}"
}

check_cmd() {
  local cmd="$1"
  # Check if command exists
  if ! command -v "$cmd" >/dev/null 2>&1; then
      red_msg "Error: Command '$cmd' not found"
      exit 1
  fi
}

check_and_run() {
    local cmd="$1"
    local status

    # Run the command and capture status
    yellow_msg "Starting: '$cmd'\n"
    bash -c "$cmd"
    status=$?

    if [ $status -eq 0 ]; then
        green_msg "\nSuccess\n"
    else
        red_msg "\nFailed with code $status\n"
    fi

    return $status
}

branch=$(git rev-parse --abbrev-ref HEAD)
for remote in $(git remote) ; do
  check_and_run "git push $remote $branch"
done
