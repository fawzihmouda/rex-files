#!/bin/sh
# Installs rex-files into ~/.config/rex/rex-files, loads it from Rex's
# init.lua and binds Cmd+E. Run it again to update.
set -eu

url=${REX_FILES_URL:-https://github.com/fawzihmouda/rex-files/releases/latest/download/rex-files-aarch64-darwin.tar.gz}
key=${REX_FILES_KEY:-cmd+e}

fail() {
	echo "rex-files: $*" >&2
	exit 1
}

[ "$(uname -s)" = Darwin ] || fail "Rex runs on macOS only"
[ "$(uname -m)" = arm64 ] || fail "only Apple silicon Macs have a prebuilt release"

config=${XDG_CONFIG_HOME:-}
case $config in /*) ;; *) config=$HOME/.config ;; esac
micro=${MICRO_CONFIG_HOME:-$config/micro}
init=${REX_CONFIG:-$config/rex/init.lua}
dir=$config/rex/rex-files
lua=$dir/share/rex-files/rex-files.lua

if command -v rex >/dev/null 2>&1; then
	rex=rex
else
	rex="/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex"
	[ -x "$rex" ] || fail "can't find Rex. Install it in /Applications first"
fi

if [ -L "$init" ]; then
	case $(readlink "$init") in
	/nix/store/*) fail "$init is managed by Home Manager. Use the Home Manager module instead" ;;
	esac
fi

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
archive=$work/rex-files.tar.gz
echo "Downloading $url"
curl -fsSL -o "$archive" "$url"
curl -fsSL -o "$archive.sha256" "$url.sha256"
want=$(awk '{ print $1 }' "$archive.sha256")
got=$(shasum -a 256 "$archive" | awk '{ print $1 }')
[ -n "$want" ] && [ "$want" = "$got" ] || fail "the download doesn't match its SHA-256 checksum"

mkdir "$work/new"
tar -xzf "$archive" -C "$work/new"
chmod -R u+w "$work/new"
[ -x "$work/new/bin/rex-files" ] || fail "the download has no bin/rex-files"

mkdir -p "$config/rex"
if [ -e "$dir" ]; then mv "$dir" "$work/old"; fi
mv "$work/new" "$dir"
if [ -f "$init" ]; then cp "$init" "$work/init.lua"; fi

rollback() {
	rm -rf "$dir"
	if [ -e "$work/old" ]; then mv "$work/old" "$dir"; fi
	if [ -f "$work/init.lua" ]; then cp "$work/init.lua" "$init"; else rm -f "$init"; fi
}

if [ -f "$init" ] && grep -q 'rex-files\.lua' "$init"; then
	echo "$init already loads rex-files"
else
	if [ -f "$init" ]; then cp "$init" "$init.bak-rex-files"; fi
	cat >>"$init" <<EOF

-- rex-files: the file tree
dofile("$lua")
rex.bind("$key", "rex_files_toggle")
EOF
	echo "Added rex-files to $init"
fi

if ! REX_CONFIG=$init "$rex" config check >"$work/check" 2>&1; then
	rollback
	cat "$work/check" >&2
	fail "Rex reported errors in $init, so the install was undone"
fi

mkdir -p "$micro/plug" "$micro/colorschemes"
rm -rf "$micro/plug/rexfiles"
cp -R "$dir/share/rex-files/micro/rexfiles" "$micro/plug/"
cp "$dir/share/rex-files/micro/colorschemes/"*.micro "$micro/colorschemes/"

"$rex" config reload >/dev/null 2>&1 || echo "Run 'rex config reload' or restart Rex to load rex-files"
echo "Done. Press $key in a Rex tab to open the tree"
