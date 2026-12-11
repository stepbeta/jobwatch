#!/usr/bin/env bash
#
# Build the lean Agent Skill package attached to every v* release.
#
# The archive contains SKILL.md, references/, scripts/ and the root LICENSE
# under a top-level jobwatch/ folder. The maintainer-only evals/ tree is
# never copied. The same script is used by `make skill`, CI and the release
# workflow, so the local and released archives have the same structure.
#
# Usage:
#   scripts/package-skill.sh [vX.Y.Z]
#   scripts/package-skill.sh --check-frontmatter <SKILL.md>
#
# The optional version is only used in the log output; the asset name stays
# stable as dist/jobwatch.skill and the release tag identifies the version.
# `--check-frontmatter` validates one file and exits, so CI can prove that a
# malformed frontmatter is rejected.

set -euo pipefail

die() { printf 'package-skill: %s\n' "$*" >&2; exit 1; }

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
skill_dir="$root/skill/jobwatch"
license="$root/LICENSE"
out_dir="$root/dist"
archive="$out_dir/jobwatch.skill"
skill_md="$skill_dir/SKILL.md"

# --- Validate the SKILL.md frontmatter -------------------------------------

frontmatter_field() {
  local key="$1" block="$2"
  printf '%s\n' "$block" | sed -n "s/^$key:[[:space:]]*//p" | head -n 1
}

assert_single_field() {
  local key="$1" block="$2" count
  count="$(printf '%s\n' "$block" | grep -c "^$key:" || true)"
  [ "$count" -eq 1 ] ||
    die "SKILL.md frontmatter must declare '$key' exactly once (found $count)"
}

validate_plain_scalar() {
  local key="$1" value="$2"
  [ -n "$value" ] || die "SKILL.md $key is missing or empty"
  case "$value" in
    \"*|\'*|\[*|\{*|\**|\&*|\|*|\>*|%*|@*|\`*|\#*|\!*|"- "*|"? "*|"]"*|"}"*|","*)
      die "SKILL.md $key must be a plain scalar (leading YAML indicator)"
      ;;
  esac
  case "$value" in
    *": "*)
      die "SKILL.md $key contains ': ', which is invalid YAML in a plain scalar"
      ;;
    *" #"*)
      die "SKILL.md $key contains ' #', which YAML reads as a comment"
      ;;
    *$'\t'*)
      die "SKILL.md $key contains a tab"
      ;;
    *$'\r'*)
      die "SKILL.md $key contains a carriage return"
      ;;
    *[[:space:]])
      die "SKILL.md $key has trailing whitespace"
      ;;
  esac
}

validate_frontmatter() {
  local file="$1" first_line closing_line block name description
  local license_field compatibility
  [ -f "$file" ] || die "missing $file"
  first_line="$(sed -n '1p' "$file")"
  [ "$first_line" = "---" ] ||
    die "SKILL.md must start with a '---' frontmatter delimiter"
  closing_line="$(awk 'NR > 1 && $0 == "---" { print NR; exit }' "$file")"
  [ -n "$closing_line" ] || die "SKILL.md frontmatter is not closed with '---'"
  block="$(sed -n "2,$((closing_line - 1))p" "$file")"
  [ -n "$block" ] || die "SKILL.md frontmatter is empty"

  assert_single_field name "$block"
  assert_single_field description "$block"
  assert_single_field license "$block"
  assert_single_field compatibility "$block"

  name="$(frontmatter_field name "$block")"
  description="$(frontmatter_field description "$block")"
  license_field="$(frontmatter_field license "$block")"
  compatibility="$(frontmatter_field compatibility "$block")"

  validate_plain_scalar name "$name"
  validate_plain_scalar description "$description"
  validate_plain_scalar license "$license_field"
  validate_plain_scalar compatibility "$compatibility"

  [ "$name" = "jobwatch" ] ||
    die "SKILL.md name must be 'jobwatch' (got '${name:-<missing>}')"
  [ "${#description}" -le 1024 ] ||
    die "SKILL.md description exceeds 1024 characters (${#description})"
  [ "$license_field" = "Apache-2.0" ] ||
    die "SKILL.md license must be 'Apache-2.0' (got '${license_field:-<missing>}')"
  [ "${#compatibility}" -le 500 ] ||
    die "SKILL.md compatibility exceeds 500 characters (${#compatibility})"
}

case "${1:-}" in
  --check-frontmatter)
    [ "$#" -eq 2 ] ||
      die "usage: scripts/package-skill.sh --check-frontmatter <SKILL.md>"
    validate_frontmatter "$2"
    exit 0
    ;;
  "")
    version=""
    ;;
  v[0-9]*)
    version="$1"
    ;;
  *)
    die "version argument must be a v-prefixed tag (got '$1')"
    ;;
esac

for tool in zip unzip; do
  command -v "$tool" >/dev/null 2>&1 ||
    die "required tool '$tool' is not installed (install the zip package)"
done

[ -f "$skill_md" ] || die "missing $skill_md"
[ -f "$license" ] || die "missing $license (the root Apache-2.0 text)"
[ -d "$skill_dir/references" ] || die "missing $skill_dir/references"
[ -d "$skill_dir/scripts" ] || die "missing $skill_dir/scripts"

validate_frontmatter "$skill_md"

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
