#!/usr/bin/env bash
# Writes THIRD_PARTY_NOTICES.md: the licenses of the open-source software
# that goes into sdt-lab's executables, as those licenses ask
# that their notices go with every copy:
#
#   - the Go modules linked into the windows-amd64, linux-386 and linux-arm
#     builds (go list -deps), and Go's own standard library and runtime
#   - the npm packages bundled into the web page: those its JavaScript is
#     built from (the sources of a source map, built into a scratch folder)
#     and those its code imports for CSS (the font)
#
# build.sh puts the file next to each executable, release.sh into each
# archive, and a running sdt-lab shows it at /licenses. Run this again
# when a dependency changes; TestNotices fails until then.
# Needs Go, Node and web/node_modules (cd web && npm ci).
set -euo pipefail
cd "$(dirname "$0")"

out=THIRD_PARTY_NOTICES.md
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

posix() { # a path from Go or Node, as this shell takes it
  if command -v cygpath >/dev/null; then cygpath -u "$1"; else printf '%s\n' "$1"; fi
}

# the license files at the top of a folder (not PATENTS: a grant, no notice)
license_files() {
  find "$1" -maxdepth 1 -type f \( -iname 'licen[cs]e*' -o -iname 'copying*' -o -iname 'notice*' \) | sort
}

# a guess at the SPDX name from the main license text, for the table
spdx() {
  local f
  f=$(license_files "$1" | head -1)
  if [ -z "$f" ]; then echo "?"; return; fi
  if grep -qi 'SIL OPEN FONT LICENSE' "$f"; then echo "OFL-1.1"
  elif grep -q 'Apache License' "$f"; then echo "Apache-2.0"
  elif grep -q 'Permission is hereby granted, free of charge' "$f"; then echo "MIT"
  elif grep -q 'Redistribution and use in source and binary forms' "$f"; then
    if grep -q 'Neither the name' "$f"; then echo "BSD-3-Clause"; else echo "BSD-2-Clause"; fi
  else echo "(아래 전문)"
  fi
}

# every license file of a folder, in full
texts() {
  local f
  while IFS= read -r f; do
    printf '\n`%s`\n\n````text\n' "$(basename "$f")"
    tr -d '\r' <"$f" | sed -e '$a\'
    printf '````\n'
  done < <(license_files "$1")
}

# the Go modules, with their folders in the module cache
go mod download
for target in windows/amd64 linux/386 linux/arm; do
  CGO_ENABLED=0 GOOS=${target%/*} GOARCH=${target#*/} go list -deps \
    -f '{{with .Module}}{{if not .Main}}{{.Path}}	{{.Version}}	{{.Dir}}{{end}}{{end}}' .
done | sort -u >"$tmp/go"
goroot=$(posix "$(go env GOROOT)")

# the npm packages in the web page
(cd web && npx vite build --sourcemap --outDir "$tmp/web" --emptyOutDir --logLevel error)
node - "$tmp/web" web/src >"$tmp/npm" <<'EOF'
const fs = require('fs'), path = require('path')
const [dist, src] = process.argv.slice(2)
const names = new Set()
const pkg = (spec) => spec.split('/').slice(0, spec.startsWith('@') ? 2 : 1).join('/')
for (const f of fs.readdirSync(path.join(dist, 'assets')).filter((n) => n.endsWith('.js.map'))) {
  for (const s of JSON.parse(fs.readFileSync(path.join(dist, 'assets', f))).sources) {
    const i = s.lastIndexOf('node_modules/')
    if (i >= 0) names.add(pkg(s.slice(i + 'node_modules/'.length)))
  }
}
const walk = (d) => fs.readdirSync(d, { withFileTypes: true }).flatMap((e) =>
  e.isDirectory() ? walk(path.join(d, e.name)) : [path.join(d, e.name)])
for (const f of walk(src)) {
  for (const m of fs.readFileSync(f, 'utf8').matchAll(/import\s+'([^.'][^']*\.css)'/g)) names.add(pkg(m[1]))
}
for (const n of [...names].sort()) {
  const j = JSON.parse(fs.readFileSync(path.join('web/node_modules', n, 'package.json')))
  console.log([j.name, j.version].join('\t'))
}
EOF

{
  cat <<'EOF'
# 제3자 라이선스 고지 (Third-party notices)

sdt-lab은 MIT 라이선스입니다([LICENSE](LICENSE)). sdt-lab의 실행 파일에는 아래 오픈소스도 들어 있고,
그 라이선스들이 사본마다 고지를 함께 두라고 하므로 이 파일을 함께 둡니다. 실행 중인 sdt-lab에서는 `/licenses`에서 볼 수 있습니다.

FANUC의 FOCAS2 라이브러리(`Fwlib64.dll`, `libfwlib32.so`)는 sdt-lab에 들어 있지 않습니다. 사용자가 실행 파일 옆에 둔 것을
실행 중에 불러옵니다.

이 파일은 `notices.sh`가 만듭니다. 손으로 고치지 말고, 의존성이 바뀌면 다시 실행합니다.

| 구성 요소 | 판 | 라이선스 | 들어가는 곳 |
|---|---|---|---|
EOF
  printf '| Go 표준 라이브러리·런타임 | | %s | 실행 파일 |\n' "$(spdx "$goroot")"
  while IFS=$'\t' read -r p v d; do
    printf '| %s | %s | %s | 실행 파일 |\n' "$p" "$v" "$(spdx "$(posix "$d")")"
  done <"$tmp/go"
  while IFS=$'\t' read -r n v; do
    printf '| %s | %s | %s | 웹 화면 (실행 파일에 포함) |\n' "$n" "$v" "$(spdx "web/node_modules/$n")"
  done <"$tmp/npm"

  printf '\n## Go 표준 라이브러리·런타임\n'
  texts "$goroot"
  while IFS=$'\t' read -r p v d; do
    printf '\n## %s %s\n' "$p" "$v"
    texts "$(posix "$d")"
  done <"$tmp/go"
  while IFS=$'\t' read -r n v; do
    printf '\n## %s %s\n' "$n" "$v"
    texts "web/node_modules/$n"
  done <"$tmp/npm"
} >"$out"
echo "wrote $out: $(($(wc -l <"$tmp/go") + 1)) Go parts, $(wc -l <"$tmp/npm") npm packages"
