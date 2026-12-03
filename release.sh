#!/usr/bin/env bash
# Publishes a version of sdt-lab on GitHub Releases: builds every target
# (build.sh), packs each one (Windows .zip, Linux .tar.gz) with only what
# may be handed out (no FANUC library, no settings in use), checks the
# executables for private strings, tags the commit v<version>, pushes main
# and the tag, and makes the release with the archives.
#
#   ./release.sh 0.2.0     VERSION becomes 0.2.0 (committed), then publish
#   ./release.sh           publish the version in VERSION
#   ./release.sh -n 0.2.0  try it: build and pack into dist/, nothing
#                          committed, pushed or published
#
# Needs what build.sh needs, and gh signed in to GitHub. A list of strings
# that must never be published (one per line, kept outside the repository)
# is checked against what goes into the archives when it is there:
# SDT_LAB_FORBIDDEN, by default ~/.sdt-lab/forbidden.txt.
set -euo pipefail
cd "$(dirname "$0")"

die() {
  echo "release: $*" >&2
  exit 1
}

dry=false
if [ "${1:-}" = -n ]; then
  dry=true
  shift
fi
want=${1:-}
[ -z "$want" ] || [[ $want =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "version $want: want x.y.z"

# a release is of main as pushed, plus at most the version change
[ "$(git rev-parse --abbrev-ref HEAD)" = main ] || die "not on main"
if [ -n "$(git status --porcelain)" ]; then
  $dry || die "uncommitted changes: commit them first"
  echo "release: uncommitted changes (trying only)"
fi
git fetch -q origin main
git merge-base --is-ancestor origin/main HEAD || die "origin/main has commits this main has not: pull first"
$dry || gh auth status >/dev/null 2>&1 || die "gh is not signed in (gh auth login)"

old=$(tr -d ' \r\n' <VERSION)
if [ -n "$want" ] && [ "$want" != "$old" ]; then
  printf '%s\n' "$want" >VERSION
  if $dry; then
    trap 'printf "%s\n" "$old" >VERSION' EXIT
  else
    git commit -q -m "sdt-lab $want" -- VERSION
  fi
fi
version=$(tr -d ' \r\n' <VERSION)
tag=v$version
if git rev-parse -q --verify "refs/tags/$tag" >/dev/null || git ls-remote --exit-code -q --tags origin "$tag"; then
  die "$tag exists: give a new version"
fi

./build.sh

# each archive holds one folder: the executable, a settings file with the
# defaults, the licenses. Never the bin/ folder itself: it may hold FANUC's
# library, settings with real addresses, data.
forbidden=${SDT_LAB_FORBIDDEN:-$HOME/.sdt-lab/forbidden.txt}
[ -s "$forbidden" ] || echo "release: no $forbidden, the executables are not checked for private strings"
rm -rf dist/release
mkdir -p dist/release
archives=()
for target in windows-amd64 linux-386 linux-arm; do
  exe=sdt-lab
  [ "$target" = windows-amd64 ] && exe=sdt-lab.exe
  name=sdt-lab-$version-$target
  dir=dist/release/$name
  mkdir -p "$dir"
  cp "bin/sdt-lab-$target/$exe" LICENSE THIRD_PARTY_NOTICES.md "$dir/"
  cp sdt-lab.example.toml "$dir/sdt-lab.toml"
  if [ -s "$forbidden" ] && grep -aqF -f <(grep -v '^[[:space:]]*$' "$forbidden") "$dir"/*; then
    die "$dir holds a string from $forbidden"
  fi
  if [ "$target" = windows-amd64 ]; then
    if command -v zip >/dev/null; then
      (cd dist/release && zip -qr "../$name.zip" "$name")
    elif [ -x /c/Windows/System32/tar.exe ]; then
      /c/Windows/System32/tar.exe -a -cf "dist/$name.zip" -C dist/release "$name"
    else
      die "no zip (nor Windows tar) to pack $name"
    fi
    archives+=("dist/$name.zip")
  else
    # the executable 0755, the rest 0644 (Windows has no mode bits to keep)
    common=(-C dist/release --owner=0 --group=0 --numeric-owner)
    rm -f "dist/$name.tar"
    tar "${common[@]}" --mode=a+rX,u+w,go-w --exclude="$name/$exe" -cf "dist/$name.tar" "$name"
    tar "${common[@]}" --mode=0755 -rf "dist/$name.tar" "$name/$exe"
    gzip -9nf "dist/$name.tar"
    archives+=("dist/$name.tar.gz")
  fi
done
rm -rf dist/release
ls -l "${archives[@]}"

if $dry; then
  echo "release: tried $version (nothing committed, pushed or published)"
  exit 0
fi

git tag -a "$tag" -m "sdt-lab $version"
if ! git push -q --atomic origin main "refs/tags/$tag"; then
  git tag -d "$tag" >/dev/null # nothing went out: run again after fixing
  die "push failed"
fi
notes="sdt-lab $version

- Windows (64비트): \`sdt-lab-$version-windows-amd64.zip\`을 풀고 \`sdt-lab.exe\`를 실행합니다(알림 영역 아이콘).
- Linux x86 (32비트, 64비트 Linux에서도 됨): \`sdt-lab-$version-linux-386.tar.gz\`를 풀고 \`./sdt-lab\`을 실행합니다.
- Linux ARM (32비트): \`sdt-lab-$version-linux-arm.tar.gz\` (빌드만 하고 기기에서 시험하지 않음).

FANUC의 FOCAS2 라이브러리는 들어 있지 않습니다. 구해서 실행 파일 옆에 두거나 시계열 수집 화면에서 올립니다
([fwlib/README.md](https://github.com/spoonhasi/sdt-lab/blob/$tag/fwlib/README.md)).
사용법은 [README](https://github.com/spoonhasi/sdt-lab/blob/$tag/README.md)와 실행 중인 sdt-lab의 \`/help\`에 있습니다."
if ! gh release create "$tag" "${archives[@]}" --verify-tag --title "sdt-lab $version" --notes "$notes"; then
  die "$tag is pushed but the release was not made: run gh release create $tag ${archives[*]} --verify-tag --title \"sdt-lab $version\""
fi
echo "release: sdt-lab $version is on $(gh release view "$tag" --json url --jq .url)"
