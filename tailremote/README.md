# TailRemote (clone caseiro)

Controle o PC pelo navegador do celular, via Tailscale ou LAN. Um único binário Go
(sem cgo) + `ffmpeg`.

```
PC (agente)                                     Celular (navegador)
 ffmpeg: captura + H.264 (x264/NVENC/QSV/AMF) ─► WebSocket ─► WebCodecs (decodifica em hardware) ─► canvas
 mouse/teclado ◄─ JSON ◄───────────────────────── toques (touchpad / toque direto / pinça / teclado)
```

## Uso

```sh
# no PC que será controlado (precisa do ffmpeg no PATH)
./tailremote            # ou: go run .
```

Ele mostra um **QR Code** no terminal e abre uma página em `http://127.0.0.1:8480` (só neste PC) com o QR de cada endereço; escaneie com a câmera do celular (`-no-open` desativa a abertura automática). Ele também imprime URLs `https://100.x.x.x:8443/?t=TOKEN` (Tailscale) e `https://192.168.x.x:8443/?t=TOKEN` (LAN).
Abra a do Tailscale no celular. O certificado é autoassinado: aceite o aviso uma vez
(o tráfego já viaja cifrado pelo WireGuard do Tailscale). Dica: "Adicionar à tela inicial" para tela cheia.

> HTTPS é obrigatório: navegadores só liberam o decodificador de vídeo (WebCodecs) em contexto seguro.
> Para um certificado válido: `tailscale cert SEU-PC.tailnet.ts.net` e rode com `-cert x.crt -key x.key`.

### Opções úteis
| Flag | Efeito |
|---|---|
| `-quality low\|med\|high\|ultra` | perfil inicial (854px, 1280px, 1920px, 2560px, todos a 24–30fps). Padrão: `high`. Também trocável pelo botão na barra (Baixa/Média/Alta/Nítida) |
| `-monitor N` | monitor inicial (1, 2, ...); padrão: o principal. No celular: botão **Tela** |
| `-x264-preset superfast` | `ultrafast` usa menos CPU; `superfast`/`veryfast` deixam o texto mais nítido |
| `-enc nvenc\|qsv\|amf\|videotoolbox` | encoder por GPU (menos CPU e latência). Padrão: `x264` |
| `-cursor` | desenha o cursor real do PC no vídeo |
| `-view-only` | só assistir |
| `-token XYZ` | token fixo (padrão: gerado e guardado em disco) |
| `-allow-any-ip` | desliga o bloqueio de IPs fora de LAN/Tailscale/localhost |

## Gestos
- **Touchpad** (padrão): 1 dedo move o cursor (com aceleração) · toque = clique · 2 dedos tocando = botão direito ·
  toque e arraste rápido (toque-segura-arrasta) = arrastar · segurar = botão direito · 2 dedos = rolar · pinça = zoom (a tela segue o cursor).
- **Toque direto**: o cursor vai onde você toca; arrastar = arrastar; segurar = botão direito; com zoom, 2 dedos movem a tela.
- Barra inferior: teclado, Esc/Tab, Ctrl/Alt/Shift/Win (toque para armar, vale para a próxima tecla), setas, zoom, qualidade, tela cheia.

## Por que é suave
- H.264 em tempo real (`ultrafast`/`zerolatency`, sem B-frames, keyframe a cada 1 s) decodificado pelo hardware do celular.
- Se o celular não acompanha, o servidor descarta quadros até o próximo keyframe em vez de acumular fila.
- O encoder só roda enquanto há alguém conectado.
- Cursor virtual desenhado no celular: resposta instantânea ao dedo, sem esperar o vídeo.

## Status por sistema
| | Vídeo | Mouse/teclado |
|---|---|---|
| Linux (X11) | testado | testado (XTEST, sem xdotool) |
| Windows | gdigrab, compila; **não testado em máquina real** | SendInput, compila; **não testado** |
| macOS | avfoundation, compila; não testado | ainda não implementado (só visualização) |
Wayland não é suportado (x11grab).

## Publicar a landing page (Firebase Hosting → remoto.notavel.com.br)
```sh
npm i -g firebase-tools && firebase login
cd tailremote
firebase hosting:sites:create remoto-notavel --project SEU_PROJETO   # site separado do app Next.js
firebase deploy --only hosting --project SEU_PROJETO
```
Depois, no Console do Firebase → Hosting → site `remoto-notavel` → **Adicionar domínio personalizado** →
`remoto.notavel.com.br`, e crie no DNS os registros que ele mostrar (TXT de verificação + A/CNAME). O SSL é automático.
O `.exe` vai em `site/downloads/tailremote-windows-amd64.exe` (gere com `./build.sh`).

## Girar a tela (paisagem)
O celular acompanha a rotação automática. Se ela estiver travada (comum no iPhone), toque em **↻ Girar** na barra: a interface gira 90° (toque de novo para girar para o outro lado e de novo para voltar). Como o teclado do sistema só gira com o aparelho, no modo girado o botão **⌨** abre um **teclado próprio** (em português: `ç`, acentos `´ ` ^ ~` + letra, maiúsculas, números e símbolos), que gira junto com a tela. Na vertical continua o teclado do sistema. Em paisagem a barra fica mais compacta, e **Tela cheia** tenta travar em paisagem no Android.

## Vários monitores
O agente lista os monitores (número, tamanho, posição, "Principal") e o celular mostra uma miniatura ao vivo de cada um
(botão **Tela**). Só o monitor escolhido é capturado e controlado; o mouse é mapeado para as coordenadas dele.

## Zoom nítido
Ao dar zoom, o celular pede o recorte visível e o servidor captura esse trecho em resolução nativa
(em vez de esticar a imagem reduzida). A troca leva ~0,5 s; enquanto isso a imagem antiga continua na tela.

## Windows: DPI e confiança
- O ffmpeg roda com `__COMPAT_LAYER=HIGHDPIAWARE` para capturar pixels reais em telas com escala 125%/150%.
- Sem `-s -w` no build do Windows (menos falso positivo de antivírus). `build.sh` gera `SHA256.txt` para o site.
- O programa **não é assinado**. Só um certificado de assinatura de código remove o aviso do SmartScreen.
