#!/bin/sh
# Install gmr (https://github.com/zparmley/GetMostRecent) from a prebuilt
# release binary.
#
#   curl -fsSL https://raw.githubusercontent.com/zparmley/GetMostRecent/main/install.sh | sh
#
# Environment:
#   GMR_INSTALL_DIR    Directory to install into (default: ~/.local/bin)
#   GMR_VERSION        Release to install, for example v0.1.0 (default: latest)
#   GMR_DOWNLOAD_URL   Base URL that holds the archives and checksums.txt.
#                      Overrides GMR_VERSION. Used to test this script.
set -eu

REPO="zparmley/GetMostRecent"

say() {
	echo "gmr install: $*"
}

die() {
	echo "gmr install: $*" >&2
	exit 1
}

need() {
	command -v "$1" >/dev/null 2>&1 || die "'$1' is required but was not found"
}

# download URL FILE
download() {
	case $1 in
	https://*) curl --proto '=https' --tlsv1.2 -fsSL -o "$2" "$1" ;;
	*) curl -fsSL -o "$2" "$1" ;;
	esac
}

# The whole script is in main, and main is called on the last line. If the
# download of this script is cut short, the shell runs nothing.
main() {
	need curl
	need tar
	need shasum
	need uname

	os=$(uname -s)
	case $os in
	Darwin) os=darwin ;;
	*)
		die "no prebuilt binary for $os yet (macOS only). See https://github.com/$REPO"
		;;
	esac

	arch=$(uname -m)
	case $arch in
	arm64 | aarch64) arch=arm64 ;;
	x86_64 | amd64)
		arch=amd64
		# A shell that runs under Rosetta on Apple Silicon reports x86_64.
		if [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || echo 0)" = 1 ]; then
			arch=arm64
		fi
		;;
	*) die "no prebuilt binary for CPU type $arch" ;;
	esac

	if [ -n "${GMR_DOWNLOAD_URL:-}" ]; then
		base=${GMR_DOWNLOAD_URL%/}
	elif [ -n "${GMR_VERSION:-}" ]; then
		base="https://github.com/$REPO/releases/download/$GMR_VERSION"
	else
		base="https://github.com/$REPO/releases/latest/download"
	fi
	install_dir=${GMR_INSTALL_DIR:-$HOME/.local/bin}
	archive="gmr_${os}_${arch}.tar.gz"

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	trap 'exit 1' INT TERM

	say "downloading $archive"
	download "$base/$archive" "$tmp/$archive" ||
		die "could not download $base/$archive"
	download "$base/checksums.txt" "$tmp/checksums.txt" ||
		die "could not download $base/checksums.txt"

	want=$(awk -v name="$archive" '$2 == name { print $1 }' "$tmp/checksums.txt")
	[ -n "$want" ] || die "checksums.txt has no entry for $archive"
	got=$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')
	[ "$want" = "$got" ] ||
		die "checksum mismatch for $archive (expected $want, got $got); nothing installed"

	tar -xzf "$tmp/$archive" -C "$tmp" gmr || die "could not extract gmr from $archive"

	mkdir -p "$install_dir" || die "could not create $install_dir"
	# Copy to a temporary name, then rename, so that an existing gmr is
	# replaced in one step.
	cp "$tmp/gmr" "$install_dir/.gmr.new" || die "could not write to $install_dir"
	chmod 755 "$install_dir/.gmr.new"
	mv -f "$install_dir/.gmr.new" "$install_dir/gmr"

	version=$("$install_dir/gmr" --version 2>/dev/null) ||
		die "installed $install_dir/gmr, but it does not run"
	say "installed $version to $install_dir/gmr"

	case ":$PATH:" in
	*":$install_dir:"*) ;;
	*)
		echo
		echo "$install_dir is not on your PATH. To add it, run:"
		echo
		echo "  echo 'export PATH=\"$install_dir:\$PATH\"' >> ~/.zshrc"
		echo
		echo "Then open a new terminal."
		;;
	esac
}

main "$@"
