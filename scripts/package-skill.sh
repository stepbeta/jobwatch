#!/usr/bin/env bash
#
# Build the lean Agent Skill package attached to every v* release.
#
# The archive contains SKILL.md, references/, scripts/ and the root LICENSE
# under a top-level jobwatch/ folder. The maintainer-only evals/ tree is
# never copied. The same script is used by `make skill`, CI and the release
# workflow, so the local and released archives have the same structure.
#
# Usage: scripts/package-skill.sh [vX.Y.Z]
#
# The optional version is only used in the log output; the asset name stays
# stable as dist/jobwatch.skill and the release tag identifies the version.

set -euo pipefail

die() { printf 'package-skill: %s\n' "$*" >&2; exit 1; }

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
skill_dir="$root/skill/jobwatch"
license="$root/LICENSE"
out_dir="$root/dist"
archive="$out_dir/jobwatch.skill"
skill_md="$skill_dir/SKILL.md"

version="${1:-}"
case "$version" in
  "") ;;
  v[0-9]*) ;;
  *) die "version argument must be a v-prefixed tag (got '$version')" ;;
esac

for tool in zip unzip; do
  command -v "$tool" >/dev/null 2>&1 ||
    die "required tool '$tool' is not installed (install the zip package)"
done

[ -f "$skill_md" ] || die "missing $skill_md"
[ -f "$license" ] || die "missing $license (the root Apache-2.0 text)"
[ -d "$skill_dir/references" ] || die "missing $skill_dir/references"
[ -d "$skill_dir/scripts" ] || die "missing $skill_dir/scripts"

# --- Validate the SKILL.md frontmatter -------------------------------------
first_line="$(sed -n '1p' "$skill_md")"
[ "$first_line" = "---" ] || die "SKILL.md must start with a '---' frontmatter delimiter"

closing_line="$(awk 'NR > 1 && $0 == "---" { print NR; exit }' "$skill_md")"
[ -n "$closing_line" ] || die "SKILL.md frontmatter is not closed with '---'"
frontmatter="$(sed -n "2,$((closing_line - 1))p" "$skill_md")"

field() {
  printf '%s\n' "$frontmatter" | sed -n "s/^$1:[[:space:]]*//p" | head -n 1
}

name="$(field name)"
description="$(field description)"
license_field="$(field license)"
compatibility="$(field compatibility)"

[ "$name" = "jobwatch" ] || die "SKILL.md name must be 'jobwatch' (got '${name:-<missing>}')"
[ -n "$description" ] || die "SKILL.md description is missing or empty"
[ "${#description}" -le 1024 ] || die "SKILL.md description exceeds 1024 characters (${#description})"
[ "$license_field" = "Apache-2.0" ] || die "SKILL.md license must be 'Apache-2.0' (got '${license_field:-<missing>}')"
[ -n "$compatibility" ] || die "SKILL.md compatibility is missing or empty"
[ "${#compatibility}" -le 500 ] || die "SKILL.md compatibility exceeds 500 characters (${#compatibility})"

# --- Stage the lean package ------------------------------------------------
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

mkdir -p "$tmp/jobwatch"
cp "$skill_md" "$tmp/jobwatch/SKILL.md"
cp -R "$skill_dir/references" "$tmp/jobwatch/references"
cp -R "$skill_dir/scripts" "$tmp/jobwatch/scripts"
cp "$license" "$tmp/jobwatch/LICENSE"

# Python may have left bytecode behind while the helper was tested locally.
find "$tmp/jobwatch" -type d -name '__pycache__' -prune -exec rm -rf {} +

# --- Build the archive -----------------------------------------------------
mkdir -p "$out_dir"
rm -f "$archive"
( cd "$tmp" && zip -qrX "$archive" jobwatch )

unzip -tq "$archive" >/dev/null || die "archive '$(basename "$archive")' failed its integrity check"

# --- Check the manifest ----------------------------------------------------
manifest="$(unzip -Z1 "$archive")"
[ -n "$manifest" ] || die "archive manifest is empty"

for required in jobwatch/SKILL.md jobwatch/LICENSE; do
  printf '%s\n' "$manifest" | grep -Fxq "$required" ||
    die "archive is missing $required"
done
printf '%s\n' "$manifest" | grep -q '^jobwatch/references/' ||
  die "archive is missing jobwatch/references/"
printf '%s\n' "$manifest" | grep -q '^jobwatch/scripts/' ||
  die "archive is missing jobwatch/scripts/"

if printf '%s\n' "$manifest" | grep -q '^jobwatch/evals/'; then
  die "archive must not contain jobwatch/evals/"
fi
if printf '%s\n' "$manifest" | grep -q '__pycache__'; then
  die "archive must not contain Python bytecode"
fi

while IFS= read -r entry; do
  [ -n "$entry" ] || continue
  case "$entry" in
    jobwatch/|jobwatch/SKILL.md|jobwatch/LICENSE|jobwatch/references/*|jobwatch/scripts/*) ;;
    *) die "unexpected archive entry: $entry" ;;
  esac
done <<< "$manifest"

version_note=""
[ -z "$version" ] || version_note=" for $version"
printf 'built %s%s (%s bytes)\n' "$archive" "$version_note" "$(wc -c < "$archive")"
