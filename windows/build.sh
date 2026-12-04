#!/usr/bin/env bash
# Sestaví Moje penize.exe pro Windows a šablonu ZIPu (dist/program.zip),
# do které živá stránka při stahování přidá zápisy.
set -euo pipefail
cd "$(dirname "$0")"
VERSION="${VERSION:-1.0.0}"
mkdir -p build dist

python3 tools/make_page.py ../moje-penize-live.html web/index.html
python3 tools/make_icon.py build/icon.png web/icon.png

WINRES="$(go env GOPATH)/bin/go-winres"
[ -x "$WINRES" ] || go install github.com/tc-hib/go-winres@v0.3.3
"$WINRES" simply --arch amd64 --out rsrc --icon build/icon.png --manifest gui \
  --product-name "Moje peníze" --file-description "Moje peníze" \
  --product-version "$VERSION" --file-version "$VERSION" --original-filename "Moje penize.exe"

rm -rf "dist/Moje penize" dist/program.zip
mkdir -p "dist/Moje penize"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H windowsgui" \
  -o "dist/Moje penize/Moje penize.exe" .
sed 's/$/\r/' Navod.txt > "dist/Moje penize/Navod.txt"

(cd dist && zip -q -X -r program.zip "Moje penize")
ls -la dist/program.zip "dist/Moje penize"

# Živá stránka nemůže nést .zip, proto ho dostane zakódovaný jako text (JSON).
python3 -c "import base64,json,sys; json.dump({'zip': base64.b64encode(open(sys.argv[1],'rb').read()).decode()}, open(sys.argv[2],'w'))" dist/program.zip dist/program.json
ls -la dist/program.json
