#!/bin/sh
# Bump the latest Minecraft Java and Bedrock versions in every place that references them.
#
# Usage: JAVA=<ver> JDK=<n> BEDROCK=<ver> hack/bump-versions.sh
#    or: make bump-versions JAVA=<ver> JDK=<n> BEDROCK=<ver>
#
# versions.yaml is the single source of truth. The script reads the current values from it,
# replaces them in the files below and then writes the new values back to versions.yaml.
# Any argument left empty keeps its current value.
#
#   config/java/*.yaml     the `version:` and `openjdk:` lines
#   config/bedrock/*.yaml  the `version:` line
#   README.md, docs/editions.md, docs/configuration.md, minectl-skill/SKILL.md,
#   minectl-skill/references/manifest-schema.md
#                          exact matches of the old version strings only
#
# Only POSIX sh and sed are used. `sed -i.bak` works with both GNU and BSD sed.
set -eu

cd "$(dirname "$0")/.."

VERSIONS_FILE=versions.yaml
DOC_FILES="README.md docs/editions.md docs/configuration.md minectl-skill/SKILL.md minectl-skill/references/manifest-schema.md"

die() {
	echo "bump-versions: $*" >&2
	exit 1
}

usage() {
	die "usage: make bump-versions JAVA=<version> JDK=<n> BEDROCK=<version> (set at least one)"
}

# read_version <section> <key> prints the value of <section>.<key> in versions.yaml.
read_version() {
	sed -n "/^$1:/,/^[^[:space:]#]/ s/^[[:space:]][[:space:]]*$2:[[:space:]]*\"\{0,1\}\([^\"]*\)\"\{0,1\}[[:space:]]*\$/\1/p" "$VERSIONS_FILE"
}

# regex_escape escapes the dots of a version so sed matches them literally.
regex_escape() {
	printf '%s' "$1" | sed 's/\./\\./g'
}

# sed_in_place <script> <file>... edits the files in place, portable across GNU and BSD sed.
sed_in_place() {
	script=$1
	shift
	for f in "$@"; do
		sed -E -i.bak "$script" "$f"
		rm -f "$f.bak"
	done
}

# replace_version_line <old> <new> <file>... rewrites `version: <old>` lines, keeping any quotes.
replace_version_line() {
	old=$(regex_escape "$1")
	new=$2
	shift 2
	sed_in_place "s/^([[:space:]]*version:[[:space:]]*\"?)${old}(\"?[[:space:]]*)\$/\1${new}\2/" "$@"
}

# replace_jdk_line <old> <new> <file>... rewrites `openjdk: <old>` lines.
replace_jdk_line() {
	old=$1
	new=$2
	shift 2
	sed_in_place "s/^([[:space:]]*openjdk:[[:space:]]*)${old}([[:space:]]*)\$/\1${new}\2/" "$@"
}

# replace_in_text <old> <new> <file>... replaces <old> where it is not part of a longer
# version, so "26.3" does not match "1.26.3" or "26.31". The substitution runs twice
# because adjacent matches share the separator character.
replace_in_text() {
	old=$(regex_escape "$1")
	new=$2
	shift 2
	pattern="(^|[^0-9.])${old}(\.?[^0-9.]|\.?\$)"
	sed_in_place "s/${pattern}/\1${new}\2/g; s/${pattern}/\1${new}\2/g" "$@"
}

# check_value <name> <value> <regex> fails unless value matches regex.
check_value() {
	if [ -z "$(printf '%s\n' "$2" | sed -En "/^$3\$/p")" ]; then
		die "invalid $1 '$2'"
	fi
}

JAVA=${JAVA:-}
JDK=${JDK:-}
BEDROCK=${BEDROCK:-}
[ -n "$JAVA$JDK$BEDROCK" ] || usage

[ -f "$VERSIONS_FILE" ] || die "missing $VERSIONS_FILE"
for f in $DOC_FILES; do
	[ -f "$f" ] || die "missing $f"
done
set -- config/java/*.yaml
[ -f "$1" ] || die "no Java example manifests in config/java"
set -- config/bedrock/*.yaml
[ -f "$1" ] || die "no Bedrock example manifests in config/bedrock"

OLD_JAVA=$(read_version java version)
OLD_JDK=$(read_version java jdk)
OLD_BEDROCK=$(read_version bedrock version)
[ -n "$OLD_JAVA" ] || die "java.version not found in $VERSIONS_FILE"
[ -n "$OLD_JDK" ] || die "java.jdk not found in $VERSIONS_FILE"
[ -n "$OLD_BEDROCK" ] || die "bedrock.version not found in $VERSIONS_FILE"

JAVA=${JAVA:-$OLD_JAVA}
JDK=${JDK:-$OLD_JDK}
BEDROCK=${BEDROCK:-$OLD_BEDROCK}
check_value JAVA "$JAVA" '[0-9]+(\.[0-9]+)*'
check_value JDK "$JDK" '[0-9]+'
check_value BEDROCK "$BEDROCK" '[0-9]+(\.[0-9]+)*'

if [ "$JAVA" != "$OLD_JAVA" ]; then
	echo "Java:    $OLD_JAVA -> $JAVA"
	replace_version_line "$OLD_JAVA" "$JAVA" config/java/*.yaml
	# shellcheck disable=SC2086 # DOC_FILES is a space-separated list of paths without spaces
	replace_in_text "$OLD_JAVA" "$JAVA" $DOC_FILES
fi

if [ "$JDK" != "$OLD_JDK" ]; then
	echo "JDK:     $OLD_JDK -> $JDK"
	replace_jdk_line "$OLD_JDK" "$JDK" config/java/*.yaml
fi

if [ "$BEDROCK" != "$OLD_BEDROCK" ]; then
	echo "Bedrock: $OLD_BEDROCK -> $BEDROCK"
	replace_version_line "$OLD_BEDROCK" "$BEDROCK" config/bedrock/*.yaml
	# shellcheck disable=SC2086
	replace_in_text "$OLD_BEDROCK" "$BEDROCK" $DOC_FILES
fi

sed_in_place "/^java:/,/^[^[:space:]#]/ {
s/^([[:space:]]+version:[[:space:]]*).*\$/\1\"${JAVA}\"/
s/^([[:space:]]+jdk:[[:space:]]*).*\$/\1${JDK}/
}
/^bedrock:/,/^[^[:space:]#]/ s/^([[:space:]]+version:[[:space:]]*).*\$/\1\"${BEDROCK}\"/" "$VERSIONS_FILE"

echo "Updated $VERSIONS_FILE. Review the diff: prose may spell a version in another form (for example 1.21 without a patch)."
