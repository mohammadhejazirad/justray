#!/usr/bin/env bash
# Run in the full Actions checkout. Reuse an existing tag on a retry.
set -euo pipefail

version=$(awk -F '"' '/^var Version = / { print $2 }' internal/version/version.go)
pattern='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
if [[ ! v$version =~ $pattern ]]; then
    echo "Expected a major.minor.patch version in internal/version/version.go" >&2
    exit 1
fi

# Only consider releases on this history. A local checkout may also have upstream tags.
tags=$(git tag --merged HEAD --sort=-version:refname --list 'v[0-9]*')
while IFS= read -r tag; do
    [[ $tag =~ $pattern ]] || continue
    if [[ $(git rev-list -n1 "$tag") == "$(git rev-parse HEAD)" ]]; then
        echo "$tag"
    elif [[ $(printf '%s\n' "$tag" "v$version" | sort -V | tail -1) == "$tag" ]]; then
        echo "${tag%.*}.$((${tag##*.} + 1))"
    else
        echo "v$version"
    fi
    exit 0
done <<< "$tags"
echo "v$version"
