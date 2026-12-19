#!/bin/bash
# Builds the documentation book (mdBook, with the theme The Rust Reference uses).
#
#   ./scripts/book.sh            build into pages (the whole website)
#   ./scripts/book.sh serve      build, serve on http://localhost:3000 and rebuild on change
#
# mdBook is a single binary: https://github.com/rust-lang/mdBook/releases
# (or `cargo install mdbook`). The chapters are gathered from where the markdown
# already lives, with the links that point at the repository rather than at
# another chapter made to point at GitHub, because the book cannot see the repo.
set -euo pipefail

cd "$(dirname "$0")/.."

if ! command -v mdbook >/dev/null 2>&1; then
	echo "book.sh: mdbook is not installed. get it from https://github.com/rust-lang/mdBook/releases" >&2
	exit 1
fi

repo="https://github.com/zenobiatranoss/GonvertJS/blob/main"
src=.book-src

rm -rf "$src"
mkdir -p "$src"

cp docs/*.md "$src"/
cp book/SUMMARY.md book/index.md "$src"/
cp go2jslog.png "$src"/ 2>/dev/null || true

# the readme is the guide; the changelog and the contributing notes get a chapter each
cp README.md "$src/guide.md"
cp CHANGELOG.md "$src/changelog.md"
cp CONTRIBUTING.md "$src/contributing.md"
cp examples/README.md "$src/examples.md"
cp book/robots.txt "$src"/

# links between chapters stay links between chapters, and anything else that
# names a path in the repository goes to that path on GitHub
for file in "$src"/*.md; do
	case "$(basename "$file")" in
	SUMMARY.md | index.md) continue ;;
	esac

	sed -E -i \
		-e 's#\]\((\./)?docs/([A-Za-z0-9_-]+\.md)#](\2#g' \
		-e 's#\]\((\./|\.\./)?CHANGELOG\.md#](changelog.md#g' \
		-e 's#\]\((\./|\.\./)?CONTRIBUTING\.md#](contributing.md#g' \
		-e 's#\]\(([0-9][0-9]-[a-z0-9-]+)\)#](__REPO__/examples/\1)#g' \
		-e 's#\]\((\.\./)?(backend|bench|bind|bindings|cmd|compiler|docs|examples|LICENSE|playground|runtime|scripts|site|tests|tools|types)([^)]*)\)#](__REPO__/\2\3)#g' \
		"$file"
	sed -i "s#__REPO__#$repo#g" "$file"
done

if [ "${1:-}" = "serve" ]; then
	exec mdbook serve --open
fi

mdbook build
echo "book.sh: built into pages"
