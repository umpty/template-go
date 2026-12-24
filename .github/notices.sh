#!/usr/bin/env bash
set -euo pipefail

if [ ! -d cmd ]; then
  exit 0
fi

packages=$(for platform in "$@"; do
  GOOS=${platform%/*} GOARCH=${platform#*/} CGO_ENABLED=0 go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Version}}|{{.Dir}}|{{$.Dir}}{{end}}{{end}}' ./cmd/... || exit 1
done | sort -u)

missing=0
{
  while IFS='|' read -r path version directory; do
    if [ -z "$path" ]; then
      continue
    fi
    found=$(awk -F '|' -v path="$path" '$1 == path { print $4 }' <<< "$packages" | while IFS= read -r package; do
      while :; do
        find "$package" -maxdepth 1 -type f
        if [ "$package" = "$directory" ]; then
          break
        fi
        package=${package%/*}
      done
    done | grep -iE '/(licen[cs]e|copying|notice|patents|copyright)[^/]*$' | grep -v '\.go$' | sort -u || true)
    record=.github/notices/${path//\//_}.txt
    if [ -z "$found" ] && [ -f "$record" ]; then
      found=$record
    fi
    if [ -z "$found" ]; then
      echo "$path $version has no license text. Put it in $record" >&2
      missing=1
      continue
    fi
    printf '%s %s\n\n' "$path" "$version"
    while IFS= read -r text; do
      cat "$text"
      echo
    done <<< "$found"
    printf '%s\n\n' ----------------------------------------
  done < <(cut -d '|' -f 1-3 <<< "$packages" | sort -u)
  printf 'Go standard library %s\n\n' "$(go env GOVERSION)"
  root=$(go env GOROOT)
  if [ ! -f "$root/LICENSE" ]; then
    root=${root%/*}
  fi
  cat "$root/LICENSE" "$(go env GOROOT)/PATENTS"
} > NOTICES
exit "$missing"
