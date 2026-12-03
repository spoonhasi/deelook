#!/usr/bin/env bash
# Builds the frontend (web/dist), embeds it into sdt-lab, and puts each
# target in its own folder under bin/ together with the FANUC FOCAS2
# library it loads for sampling, when that is in fwlib/ (it is not in the
# repository: see fwlib/README.md), and an sdt-lab.toml to edit. Copy a
# folder and run: sdt-lab keeps its settings (sdt-lab.toml) and data
# (sdt-lab-data/) in that folder.
# Needs Node (npm) and Go on PATH (Go fetches go-winres the first time).
#
# The Windows executable has no console window (it runs as a tray icon),
# and carries version information and a manifest
# (winres/winres.json; the version is VERSION's) and keeps
# its symbols: antivirus heuristics take a stripped Go executable without
# them for malware more readily.
#
# Sampling (cnc_sdt*) is required, so only targets with a FOCAS2 library
# that has it are built:
#
#   windows-amd64   Fwlib64.dll 7.3 and fwlibe64.dll (Ethernet)
#   linux-386       32-bit (also on 64-bit Linux with 32-bit libc, libstdc++)
#   linux-arm       32-bit ARM
set -euo pipefail
cd "$(dirname "$0")"

if [ ! -d web/node_modules ]; then
  (cd web && npm ci)
fi
(cd web && npm run build)

# the version is in VERSION: written into the executables (sdt-lab
# -version, the log, the help page) and the release archives (release.sh)
version="$(tr -d ' \r\n' < VERSION)"

# rsrc_windows_amd64.syso: linked into the windows/amd64 build only
trap 'rm -f rsrc_windows_*.syso' EXIT
go run github.com/tc-hib/go-winres@v0.3.3 make --in winres/winres.json --arch amd64 --out rsrc \
  --product-version "$version.0" --file-version "$version.0"

mkdir -p bin
for target in windows/amd64 linux/386 linux/arm; do
  os=${target%/*}
  arch=${target#*/}
  dir="bin/sdt-lab-$os-$arch"
  # replace only what the build puts there: a folder in use keeps its
  # sdt-lab.toml and sdt-lab-data/
  mkdir -p "$dir"
  rm -f "$dir/sdt-lab" "$dir/sdt-lab.exe" "$dir"/*.dll "$dir"/libfwlib32.so*
  exe="$dir/sdt-lab"
  [ "$os" = windows ] && exe="$exe.exe"
  ldflags="-X main.version=$version -s -w"
  # Windows: symbols kept (see above), and no console window: sdt-lab
  # runs as a tray icon (desktop_windows.go)
  [ "$os" = windows ] && ldflags="-X main.version=$version -H windowsgui"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch GOARM=7 go build -trimpath -ldflags "$ldflags" -o "$exe" .
  # the settings file with the default values; never over one in use
  [ -e "$dir/sdt-lab.toml" ] || cp sdt-lab.example.toml "$dir/sdt-lab.toml"
  # the licenses go with every copy: sdt-lab's, and the notices of what is
  # built into it (notices.sh; the executable also shows both at /licenses)
  cp LICENSE THIRD_PARTY_NOTICES.md "$dir/"
  case $target in
    windows/amd64) libs=(fwlib/windows-x64/Fwlib64.dll fwlib/windows-x64/fwlibe64.dll) ;;
    linux/386) libs=(fwlib/linux-x86/libfwlib32.so*) ;;
    linux/arm) libs=(fwlib/linux-arm/libfwlib32.so*) ;;
  esac
  if [ -e "${libs[0]}" ]; then
    cp "${libs[@]}" "$dir/"
    echo "built $dir"
  else
    echo "built $dir (no FOCAS2 library in ${libs[0]%/*}: put it next to the executable, see fwlib/README.md)"
  fi
done
