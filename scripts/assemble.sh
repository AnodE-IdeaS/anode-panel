#!/usr/bin/env bash
# Assemble the AnodE Panel source tree: S-UI and its frontend at pinned commits,
# Hiddify's Sudoku transport, TrustTunnel, CottenDNS, then AnodE Panel's files
# and patches.
#
#   scripts/assemble.sh [out-dir]      (default: ./src)
#
# AnodE Panel keeps only its own work in this repository; everything else comes
# from upstream at the commits in UPSTREAM, so following S-UI is a matter of
# moving SUI_COMMIT and refreshing patches/*.patch (applied in name order).
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
OUT=${1:-$ROOT/src}
# shellcheck source=/dev/null
. "$ROOT/UPSTREAM"
# The GitHub repository releases and updates come from: the one being built
# on GitHub Actions, or ANODE_PANEL_REPO=owner/name for a build elsewhere.
ANODE_PANEL_REPO=${ANODE_PANEL_REPO:-${FUI_REPO:-${GITHUB_REPOSITORY:-AnodE-IdeaS/anode-panel}}}

fetch() { # repo commit dir
  rm -rf "$3"; mkdir -p "$3"
  git -C "$3" init -q
  git -C "$3" fetch -q --depth 1 "$1" "$2"
  git -C "$3" -c advice.detachedHead=false checkout -q FETCH_HEAD
  rm -rf "$3/.git"
}

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
fetch "$SUI_REPO" "$SUI_COMMIT" "$WORK/s-ui"
fetch "$FRONTEND_REPO" "$FRONTEND_COMMIT" "$WORK/frontend"
fetch "$HSB_REPO" "$HSB_COMMIT" "$WORK/hsb"
fetch "$COTTEN_REPO" "$COTTEN_COMMIT" "$WORK/cotten"
fetch "$TT_REPO" "$TT_COMMIT" "$WORK/tt"
fetch "$GFK_REPO" "$GFK_COMMIT" "$WORK/gfk"
fetch "$PAQET_REPO" "$PAQET_COMMIT" "$WORK/paqet"

rm -rf "$OUT"
mv "$WORK/s-ui" "$OUT"
cd "$OUT"
rm -rf frontend .gitmodules .github/workflows/docker.yml .github/workflows/release.yml .github/workflows/test.yml
mv "$WORK/frontend" frontend

# --- Sudoku: Hiddify's transport, bounded recvqueue, and inbound fallback (GPL-3.0)
mkdir -p core/protocol/sudoku/internal/recvqueue
cp -r "$WORK/hsb/transport/sudoku" core/protocol/sudoku/transport
cp "$WORK/hsb/transport/internal/recvqueue/h_queue.go" core/protocol/sudoku/internal/recvqueue/h_queue.go
find core/protocol/sudoku/transport -name '*_test.go' -delete
grep -rl 'github.com/sagernet/sing-box/transport/sudoku' core/protocol/sudoku/transport \
  | xargs sed -i 's#github.com/sagernet/sing-box/transport/sudoku#github.com/alireza0/s-ui/core/protocol/sudoku/transport#g'
{ grep -rl 'github.com/sagernet/sing-box/transport/internal/recvqueue' core/protocol/sudoku/transport || true; } \
  | xargs -r sed -i 's#github.com/sagernet/sing-box/transport/internal/recvqueue#github.com/alireza0/s-ui/core/protocol/sudoku/internal/recvqueue#g'
cp "$WORK/hsb/protocol/sudoku/h_fallback.go" core/protocol/sudoku/fallback.go

# --- TrustTunnel: Hiddify's sing-trusttunnel (GPL-3.0), built in as a package
# like Sudoku's transport, so it uses the QUIC and HTTP/2 code AnodE Panel
# already carries and adds no modules. Its go.mod (newer QUIC) is not used: the
# two QUIC calls it makes are written back to the API of the sing-box we follow.
TT=core/protocol/trusttunnel/tt
mkdir -p "$TT/tturl" "$TT/internal/http2client"
for f in "$WORK"/tt/*.go; do case "$f" in *_test.go) ;; *) cp "$f" "$TT/" ;; esac; done
for f in "$WORK"/tt/tturl/*.go; do case "$f" in *_test.go) ;; *) cp "$f" "$TT/tturl/" ;; esac; done
for f in "$WORK"/tt/internal/http2client/*.go; do case "$f" in *_test.go) ;; *) cp "$f" "$TT/internal/http2client/" ;; esac; done
cp "$WORK/tt/LICENSE" "$TT/LICENSE"
echo "$TT_COMMIT" > "$TT/UPSTREAM_COMMIT"
{ grep -rl 'github.com/xchacha20-poly1305/sing-trusttunnel' "$TT" || true; } \
  | xargs -r sed -i 's#github.com/xchacha20-poly1305/sing-trusttunnel#github.com/alireza0/s-ui/core/protocol/trusttunnel/tt#g'
if ! grep -q 'qtls.DialEarly(ctx, rawConn, c.tlsConfig, c.quicConfig, nil)' "$TT/quic.go" || ! grep -q '}, qtls.ListenOptions{})' "$TT/quic.go"; then
  echo "TrustTunnel's quic.go changed upstream: check its QUIC calls against sing-quic" >&2
  exit 1
fi
sed -i 's#qtls.DialEarly(ctx, rawConn, c.tlsConfig, c.quicConfig, nil)#qtls.DialEarly(ctx, rawConn, c.tlsConfig, c.quicConfig)#; s#}, qtls.ListenOptions{})#})#' "$TT/quic.go"

# --- CottenDNS (MIT): only its server package is built
mkdir -p third_party
cp -a "$WORK/cotten" third_party/cottendns
rm -rf third_party/cottendns/assets third_party/cottendns/docs/*.png third_party/cottendns/go.sum
echo "$COTTEN_COMMIT" > third_party/cottendns/UPSTREAM_COMMIT

# --- GFW-Resist Raw-TCP (gfk, GPL-3.0): pure-Go Linux carrier, firewall, transport, tunnel
GFK=core/protocol/gfk/upstream
mkdir -p "$GFK"
for pkg in carrier config firewall logx transport tunnel; do
  cp -r "$WORK/gfk/go implementation/internal/$pkg" "$GFK/$pkg"
done
find "$GFK" \( -name '*_test.go' -o -name '*_windows.go' \) -delete
cp "$WORK/gfk/LICENSE" "$GFK/LICENSE"
echo "$GFK_COMMIT" > "$GFK/UPSTREAM_COMMIT"
{ grep -rl 'github.com/GFW-knocker/gfw_resist_tcp_proxy/internal/' "$GFK" || true; } \
  | xargs -r sed -i 's#github.com/GFW-knocker/gfw_resist_tcp_proxy/internal/#github.com/alireza0/s-ui/core/protocol/gfk/upstream/#g'
# Reuse sing-box's sagernet/quic-go instead of pulling a second quic-go stack into the binary
{ grep -rl 'github.com/quic-go/quic-go' "$GFK" || true; } \
  | xargs -r sed -i 's#github.com/quic-go/quic-go#github.com/sagernet/quic-go#g'

# --- Paqet (MIT): raw-TCP KCP server, wired to pure-Go Linux AF_PACKET socket (zero libpcap CGo)
PAQ=core/protocol/paqet/upstream
mkdir -p "$PAQ"
for pkg in conf datagram flog pkg protocol server socket tnet; do
  cp -r "$WORK/paqet/internal/$pkg" "$PAQ/$pkg"
done
find "$PAQ" \( -name '*_test.go' -o -name '*_windows.go' \) -delete
# Replaced by pure-Go AF_PACKET socket files in fui/core/protocol/paqet/upstream/socket/
rm -f "$PAQ/socket/handle.go" "$PAQ/socket/handle_other.go" "$PAQ/socket/recv_handle.go" "$PAQ/socket/send_handle.go" "$PAQ/socket/socket.go"
cp "$WORK/paqet/LICENSE" "$PAQ/LICENSE"
echo "$PAQET_COMMIT" > "$PAQ/UPSTREAM_COMMIT"
{ grep -rl 'paqet/internal/' "$PAQ" || true; } \
  | xargs -r sed -i 's#paqet/internal/#github.com/alireza0/s-ui/core/protocol/paqet/upstream/#g'
python3 - third_party/cottendns/go.mod <<'PY'
import sys
p = sys.argv[1]
keep = {'github.com/BurntSushi/toml', 'github.com/klauspost/compress', 'github.com/klauspost/reedsolomon',
        'github.com/pierrec/lz4/v4', 'golang.org/x/crypto', 'golang.org/x/net', 'golang.org/x/sys',
        'github.com/klauspost/cpuid/v2', 'golang.org/x/text'}
out = []
for line in open(p).read().splitlines():
    t = line.strip()
    if t and not t.startswith(('//', 'module', 'go ', 'require', '(', ')', 'toolchain')) and t.split()[0] not in keep:
        continue
    out.append(line)
open(p, 'w').write('\n'.join(out) + '\n')
PY

# --- Inter (SIL OFL 1.1): the panel's Latin typeface, bundled so text sits the
# same way on every system
curl -fsSL --retry 3 -o "$WORK/inter.tgz" "$INTER_URL"
echo "$INTER_SHA256  $WORK/inter.tgz" | sha256sum -c --quiet -
mkdir -p "$WORK/inter"
tar -xzf "$WORK/inter.tgz" -C "$WORK/inter"
for f in inter-latin-wght-normal.woff2 inter-latin-ext-wght-normal.woff2; do
  cp "$WORK/inter/package/files/$f" "frontend/src/assets/$f"
done
cp "$WORK/inter/package/LICENSE" frontend/src/assets/Inter-LICENSE.txt

# --- Vazirmatn (SIL OFL 1.1): the panel's and client page's Persian variable
# typeface (weights 100-900), bundled so Persian renders identically everywhere
curl -fsSL --retry 3 -o "$WORK/vazirmatn.tgz" "$VAZIR_URL"
echo "$VAZIR_SHA256  $WORK/vazirmatn.tgz" | sha256sum -c --quiet -
mkdir -p "$WORK/vazirmatn"
tar -xzf "$WORK/vazirmatn.tgz" -C "$WORK/vazirmatn"
for f in vazirmatn-arabic-wght-normal.woff2 vazirmatn-extra-wght-normal.woff2 vazirmatn-latin-wght-normal.woff2 vazirmatn-latin-ext-wght-normal.woff2; do
  cp "$WORK/vazirmatn/package/files/$f" "frontend/src/assets/$f"
done
cp "$WORK/vazirmatn/package/files/vazirmatn-arabic-wght-normal.woff2" sub/fuiVazirmatn.woff2
cp "$WORK/vazirmatn/package/LICENSE" frontend/src/assets/Vazirmatn-LICENSE.txt
rm -f frontend/src/assets/Vazirmatn-UI-NL-Regular.woff2

# --- names: S-UI -> AnodE Panel (anode-panel)
printf 'anode-panel' > config/name
printf '1.7.2.1' > config/version
sed -i 's#C:\\\\Program Files\\\\s-ui\\\\db#C:\\\\Program Files\\\\anode-panel\\\\db#; s#/usr/local/s-ui/db#/usr/local/anode-panel/db#' config/config.go
sed -i "s#https://api.github.com/repos/alireza0/s-ui/releases/latest#https://api.github.com/repos/$ANODE_PANEL_REPO/releases/latest#" service/update.go
sed -i "s#https://github.com/alireza0/s-ui/releases/download/#https://github.com/$ANODE_PANEL_REPO/releases/download/#" service/upgrade.go
sed -i 's#systemdUnit = "s-ui.service"#systemdUnit = "anode-panel.service"#; s#archiveName := "s-ui-linux-" + arch + ".tar.gz"#archiveName := "anode-panel-linux-" + arch + ".tar.gz"#; s#filepath.Join(stage, "s-ui.sh"), "/usr/bin/s-ui"#filepath.Join(stage, "anode-panel.sh"), "/usr/bin/anode-panel"#; s#unable to replace /usr/bin/s-ui#unable to replace /usr/bin/anode-panel#; s#wanted := map\[string\]os.FileMode{"sui": 0755, "s-ui.sh": 0755#wanted := map[string]os.FileMode{"sui": 0755, "anode-panel.sh": 0755#; s#if dir != "s-ui/" || !ok#if dir != "anode-panel/" || !ok#; s#no s-ui/sui in the archive#no anode-panel/sui in the archive#' service/upgrade.go
sed -i '50,90{s#"s-ui/sui"#"anode-panel/sui"#; s#"s-ui/s-ui.sh"#"anode-panel/anode-panel.sh"#; s#"s-ui/../../x"#"anode-panel/../../x"#; s#"other/s-ui.sh"#"other/anode-panel.sh"#; s#"s-ui/s-ui.service"#"anode-panel/anode-panel.service"#; s#filepath.Join(out, "s-ui.sh")#filepath.Join(out, "anode-panel.sh")#; s#s-ui.sh = %q#anode-panel.sh = %q#}' service/update_test.go
for f in s-ui.sh s-ui.service install.sh; do
  sed -e "s#alireza0/s-ui#$ANODE_PANEL_REPO#g" -e 's#s-ui#anode-panel#g' -e 's#S-UI#AnodE Panel#g' -e 's#\bSUI\b#ANODE#g' "$f" > "${f/s-ui/anode-panel}.new"
done
rm s-ui.sh s-ui.service
mv anode-panel.sh.new anode-panel.sh; mv anode-panel.service.new anode-panel.service; mv install.sh.new install.sh
chmod 755 anode-panel.sh install.sh
mv README.md README.s-ui.md
sed -i 's#"S-UI Panel\\t"#"AnodE Panel\\t"#' cmd/cmd.go
sed -i 's#^frontend/$#frontend/node_modules/\nfrontend/dist/\nanode-panel/#; s#^s-ui-windows/#anode-panel-windows/#' .gitignore
for f in frontend/src/App.vue frontend/src/components/Main.vue frontend/src/layouts/modals/Update.vue frontend/src/locales/*.ts \
         frontend/index.html frontend/src/layouts/default/Drawer.vue frontend/public/assets/manifest.webmanifest; do
  sed -i -e 's/S-UI/AnodE Panel/g' -e 's/\bs-ui\b/anode-panel/g' "$f"
done
sed -i 's#"theme_color": "[^"]*"#"theme_color": "\#141B29"#; s#"background_color": "[^"]*"#"background_color": "\#F1F2EF"#' frontend/public/assets/manifest.webmanifest
sed -i 's#<link rel="icon" href="assets/favicon.ico" />#<link rel="icon" type="image/svg+xml" href="assets/favicon.svg?v=anode" />\n  <link rel="icon" href="assets/favicon.ico?v=anode" sizes="any" />#; s#<meta name="theme-color" content="[^"]*" />#<meta name="theme-color" content="\#141B29" />#' frontend/index.html
for f in Inbounds Outbounds Endpoints Services Tls Admins Dns Rules; do
  sed -i 's/^\(\s*\)lg="2"$/\1lg="3"\n\1xl="2"/; s/rounded="xl"/rounded="lg"/' "frontend/src/views/$f.vue"
done
sed -i 's/:width="reloadItems.length>0 ? 100 : 200"/:width="reloadItems.length>0 ? 56 : 96"/' frontend/src/components/Main.vue

# --- AnodE Panel's strings, appended to the English and Persian locales
for lang in en fa; do
  python3 - "frontend/src/locales/$lang.ts" "$ROOT/i18n/$lang.block" <<'PY'
import sys
path, block = sys.argv[1], open(sys.argv[2]).read()
s = open(path).read().rstrip()
assert s.endswith('}'), path
s = s[:-1].rstrip()
if not s.endswith(','):
    s += ','
open(path, 'w').write(s + '\n' + block.rstrip('\n') + '\n}\n')
PY
done

# --- AnodE Panel's own files, then its edits to upstream files
cp -a "$ROOT/fui/." .
cp "$ROOT/README.md" "$ROOT/README.fa.md" .
for p in "$ROOT"/patches/*.patch; do
  patch -p1 -l --no-backup-if-mismatch -s < "$p"
done
cp "$ROOT/.github/workflows/build.yml" .github/workflows/build.yml 2>/dev/null || true
sed -i "s#__ANODE_PANEL_REPO__#$ANODE_PANEL_REPO#" anode-panel-install.sh
chmod 755 anode-panel-install.sh

# --- icons & favicon from the AnodE Panel vector logo
cp frontend/src/assets/logo.svg frontend/public/assets/favicon.svg
if command -v rsvg-convert >/dev/null; then
  for s in 192 512; do rsvg-convert -w $s -h $s frontend/src/assets/logo.svg -o frontend/public/assets/icon-$s.png; done
  rsvg-convert -w 128 -h 128 frontend/src/assets/logo.svg -o frontend/src/assets/logo.png
  if command -v convert >/dev/null; then
    for s in 16 32 48 64; do rsvg-convert -w $s -h $s frontend/src/assets/logo.svg -o "$WORK/l$s.png"; done
    convert "$WORK/l16.png" "$WORK/l32.png" "$WORK/l48.png" "$WORK/l64.png" frontend/public/assets/favicon.ico
  fi
fi

if command -v gofmt >/dev/null; then
  gofmt -w core/register.go core/protocol util cmd/migration service sub
fi
echo "assembled AnodE Panel in $OUT"
