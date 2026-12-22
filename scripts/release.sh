#!/bin/sh
# Create and push the next version tag. The pushed tag starts the `release`
# workflow (`.github/workflows/release.yml`), which publishes the release.
#
# Usage: scripts/release.sh <patch|minor|major>
#
# The version is the latest `vX.Y.Z` tag; no file holds the version. If no
# version tag exists, the first release is v0.1.0.
#
# Environment:
#   DRY_RUN=1   Do all checks and print the next version; do not tag or push.
#   YES=1       Do not ask for confirmation.
set -eu

die() {
	echo "release: $*" >&2
	exit 1
}

bump=${1:-}
case $bump in
patch | minor | major) ;;
*)
	echo "Usage: $0 <patch|minor|major>" >&2
	exit 2
	;;
esac

cd "$(git rev-parse --show-toplevel)"

# The release must be the pushed tip of `main`, with nothing uncommitted.
branch=$(git rev-parse --abbrev-ref HEAD)
[ "$branch" = main ] || die "on branch '$branch'; releases are made from 'main'"
[ -z "$(git status --porcelain)" ] || die "the working tree has uncommitted changes"
git fetch --quiet --tags origin main
[ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] ||
	die "'main' and 'origin/main' are different; push or pull first"

# Find the latest version tag and compute the next version.
latest=$(git tag --list 'v*' --sort=-v:refname |
	grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -n 1 || true)
if [ -z "$latest" ]; then
	next=v0.1.0
else
	[ "$(git rev-parse "$latest^{commit}")" != "$(git rev-parse HEAD)" ] ||
		die "HEAD is already released as $latest; nothing new to release"
	version=${latest#v}
	major=${version%%.*}
	rest=${version#*.}
	minor=${rest%%.*}
	patch=${rest#*.}
	# TODO: Go requires a module path that ends in /vN for v2.0.0 and later.
	# This script does not check or change the module path yet.
	case $bump in
	major) next="v$((major + 1)).0.0" ;;
	minor) next="v$major.$((minor + 1)).0" ;;
	patch) next="v$major.$minor.$((patch + 1))" ;;
	esac
fi

# A version tag is permanent: the Go module proxy caches each version. Never
# move or reuse a tag; fix a bad release with a new version.
if git rev-parse --quiet --verify "refs/tags/$next" >/dev/null; then
	die "tag $next already exists"
fi

go vet ./...
go test ./...

echo
echo "Release: ${latest:-(none)} -> $next"
if [ -n "$latest" ]; then
	echo "Commits since $latest:"
	git log --oneline "$latest..HEAD" | sed 's/^/  /'
else
	echo "This is the first release ('$bump' is ignored; the first version is v0.1.0)."
fi
echo

if [ "${DRY_RUN:-}" = 1 ]; then
	echo "Dry run: no tag created."
	exit 0
fi

if [ "${YES:-}" != 1 ]; then
	[ -t 0 ] || die "not a terminal; set YES=1 to release without confirmation"
	printf 'Create and push tag %s? [y/N] ' "$next"
	read -r answer
	case $answer in
	y | Y | yes) ;;
	*) die "cancelled" ;;
	esac
fi

git tag -a "$next" -m "$next"
git push origin "$next"

echo
echo "Pushed $next. The release workflow is now running."
echo "Follow it with: task release:watch"
