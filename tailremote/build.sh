#!/usr/bin/env sh
# Gera os binários em ./dist, o zip do Windows e o hash SHA-256 para a landing page.
set -e
mkdir -p dist site/downloads
for t in linux/amd64 linux/arm64 windows/amd64 darwin/arm64 darwin/amd64; do
  os=${t%/*}; arch=${t#*/}; ext=""; ld="-s -w"
  # No Windows não removemos símbolos: binários "stripados" têm mais falsos positivos em antivírus.
  [ "$os" = windows ] && ext=".exe" && ld=""
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "$ld" -o "dist/tailremote-$os-$arch$ext" .
done

python3 - <<'PY'
import zipfile
with zipfile.ZipFile('site/downloads/AcessoRemoto-Windows.zip', 'w', zipfile.ZIP_DEFLATED) as z:
    z.write('dist/tailremote-windows-amd64.exe', 'AcessoRemoto/tailremote.exe')
    z.writestr('AcessoRemoto/LEIA-ME.txt', '''Acesso Remoto - Windows

1) Instale o ffmpeg (uma vez): abra o Prompt de Comando e rode: winget install Gyan.FFmpeg
   Depois feche e abra o Prompt de novo. (Ou coloque o ffmpeg.exe nesta mesma pasta.)
2) Instale o Tailscale no PC e no celular (mesma conta) - opcional se usar so o Wi-Fi.
3) De dois cliques em tailremote.exe. Uma pagina com o QR Code abre no navegador.
   Se o Firewall do Windows perguntar, permita em "Redes privadas".
4) Escaneie o QR com a camera do celular. Com 2 monitores, escolha a tela no botao "Tela" da barra.

Se o Windows avisar "protegeu seu computador": Mais informacoes > Executar assim mesmo.
Para conferir se o arquivo e o original, compare o SHA-256 com o publicado no site:
  certutil -hashfile AcessoRemoto-Windows.zip SHA256
''')
PY

( cd dist && sha256sum tailremote-* > SHA256SUMS )
( cd site/downloads && sha256sum AcessoRemoto-Windows.zip > SHA256.txt && cat SHA256.txt )
ls -lh dist site/downloads
