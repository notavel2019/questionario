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
# data fixa: o mesmo código gera sempre o mesmo zip (e o mesmo hash)
def add(z, name, data):
    zi = zipfile.ZipInfo(name, date_time=(2026, 1, 1, 0, 0, 0))
    zi.compress_type = zipfile.ZIP_DEFLATED
    zi.external_attr = 0o644 << 16
    z.writestr(zi, data)
leia = '''Acesso Remoto - Windows

1) Instale o ffmpeg (uma vez): abra o Prompt de Comando e rode: winget install Gyan.FFmpeg
   Depois feche e abra o Prompt de novo. (Ou coloque o ffmpeg.exe nesta mesma pasta.)
2) Instale o Tailscale no PC e no celular (mesma conta) - opcional se usar so o Wi-Fi.
3) De dois cliques em tailremote.exe. Uma pagina com o QR Code abre no navegador.
   Se o Firewall do Windows perguntar, permita em "Redes privadas".
4) Escaneie o QR com a camera do celular. Com 2 monitores, escolha a tela no botao "Tela" da barra.

Se o Windows avisar "protegeu seu computador": Mais informacoes > Executar assim mesmo.
Para conferir se o arquivo e o original, compare o SHA-256 com o publicado no site:
  certutil -hashfile AcessoRemoto-Windows.zip SHA256
'''
with zipfile.ZipFile('site/downloads/AcessoRemoto-Windows.zip', 'w') as z:
    add(z, 'AcessoRemoto/tailremote.exe', open('dist/tailremote-windows-amd64.exe', 'rb').read())
    add(z, 'AcessoRemoto/LEIA-ME.txt', leia)
PY

( cd dist && sha256sum tailremote-* > SHA256SUMS )
( cd site/downloads && sha256sum AcessoRemoto-Windows.zip > SHA256.txt && cat SHA256.txt )
# Manifestos do winget (o hash vem do zip que será publicado em remoto.notavel.com.br)
python3 - <<'PY'
import os
ver = "1.1.1"
sha = open('site/downloads/SHA256.txt').read().split()[0].upper()
d = f'dist/winget/Notavel.AcessoRemoto/{ver}'
os.makedirs(d, exist_ok=True)
sch = 'https://aka.ms/winget-manifest.%s.1.6.0.schema.json'
open(f'{d}/Notavel.AcessoRemoto.yaml','w').write(f'''# yaml-language-server: $schema={sch % "version"}
PackageIdentifier: Notavel.AcessoRemoto
PackageVersion: {ver}
DefaultLocale: pt-BR
ManifestType: version
ManifestVersion: 1.6.0
''')
open(f'{d}/Notavel.AcessoRemoto.installer.yaml','w').write(f'''# yaml-language-server: $schema={sch % "installer"}
PackageIdentifier: Notavel.AcessoRemoto
PackageVersion: {ver}
InstallerType: zip
NestedInstallerType: portable
NestedInstallerFiles:
- RelativeFilePath: AcessoRemoto\\tailremote.exe
  PortableCommandAlias: acessoremoto
Commands:
- acessoremoto
Dependencies:
  PackageDependencies:
  - PackageIdentifier: Gyan.FFmpeg
Installers:
- Architecture: x64
  InstallerUrl: https://remoto.notavel.com.br/downloads/AcessoRemoto-Windows.zip
  InstallerSha256: {sha}
ManifestType: installer
ManifestVersion: 1.6.0
''')
open(f'{d}/Notavel.AcessoRemoto.locale.pt-BR.yaml','w').write(f'''# yaml-language-server: $schema={sch % "defaultLocale"}
PackageIdentifier: Notavel.AcessoRemoto
PackageVersion: {ver}
PackageLocale: pt-BR
Publisher: Notavel
PublisherUrl: https://notavel.com.br
PackageName: Acesso Remoto
PackageUrl: https://remoto.notavel.com.br
License: Proprietary
ShortDescription: Controle seu PC pelo navegador do celular, via Tailscale ou rede local.
Description: Transmite a tela do PC (um monitor por vez) para o navegador do celular e permite controlar mouse e teclado. Funciona na rede local ou pelo Tailscale e não envia dados para servidores externos.
Tags:
- remote-desktop
- tailscale
- remote-control
ManifestType: defaultLocale
ManifestVersion: 1.6.0
''')
print('winget:', d, sha)
PY

ls -lh dist site/downloads
