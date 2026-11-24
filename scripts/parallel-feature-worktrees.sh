#!/usr/bin/env bash
# Create isolated feature worktrees from one commit without touching existing work.
#
# Usage:
#   scripts/parallel-feature-worktrees.sh [--dry-run] <base-commit> <name:branch:path> ...
#
# `path` may be absolute or relative to the parent of the repository. Branches
# must start with feature/. The script refuses to overwrite an existing branch
# or worktree path and never deletes or resets anything.
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: scripts/parallel-feature-worktrees.sh [--dry-run] <base-commit> <name:branch:path> ...

  base-commit  commit from which every feature branch is created
  name         short task label used only in this script's output
  branch       new branch, must match feature/<name>
  path         worktree directory; relative paths are resolved next to the repo

Example:
  scripts/parallel-feature-worktrees.sh HEAD \
    backend:feature/example-backend:example-backend \
    gui:feature/example-gui:example-gui
EOF
}

dry_run=0
if [[ ${1:-} == "--dry-run" ]]; then
  dry_run=1
  shift
fi
if (( $# < 2 )); then
  usage >&2
  exit 2
fi

base_commit=$1
shift
repo_root=$(git rev-parse --show-toplevel)
parent_dir=$(dirname "$repo_root")

if ! git -C "$repo_root" cat-file -e "${base_commit}^{commit}" 2>/dev/null; then
  echo "error: ${base_commit} is not a commit in this repository" >&2
  exit 1
fi

if (( ! dry_run )) && [[ -n $(git -C "$repo_root" status --porcelain) ]]; then
  echo "error: working tree is not clean; commit or stash changes first" >&2
  exit 1
fi

registered_paths=$(git -C "$repo_root" worktree list --porcelain | awk '$1 == "worktree" {print substr($0, 10)}')

for spec in "$@"; do
  IFS=: read -r name branch rel_path <<<"$spec"
  if [[ -z $name || -z $branch || -z $rel_path ]]; then
    echo "error: malformed spec '${spec}'; expected name:branch:path" >&2
    exit 1
  fi
  if [[ ! $branch =~ ^feature/[A-Za-z0-9._-]+$ ]]; then
    echo "error: branch '${branch}' must match feature/<name>" >&2
    exit 1
  fi
  if [[ $rel_path == /* ]]; then
    path=$rel_path
  else
    path="$parent_dir/$rel_path"
  fi
  if [[ $path == "$repo_root" || $path == "$repo_root"/* ]]; then
    echo "error: worktree path '${path}' must be outside the repository" >&2
    exit 1
  fi
  if [[ -e $path ]]; then
    echo "error: worktree path '${path}' already exists" >&2
    exit 1
  fi
  if printf '%s\n' "$registered_paths" | grep -Fxq -- "$path"; then
    echo "error: worktree path '${path}' is already registered" >&2
    exit 1
  fi
  if git -C "$repo_root" show-ref --verify --quiet "refs/heads/${branch}"; then
    echo "error: branch '${branch}' already exists" >&2
    exit 1
  fi

  if (( dry_run )); then
    echo "would create ${name}: ${branch} at ${path} from ${base_commit}"
    continue
  fi

  mkdir -p "$(dirname "$path")"
  git -C "$repo_root" worktree add -b "$branch" "$path" "$base_commit"
  echo "created ${name}: ${branch} at ${path} from ${base_commit}"
done
