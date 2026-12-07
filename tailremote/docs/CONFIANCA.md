# Como fazer o Windows confiar no Acesso Remoto

O Windows (SmartScreen), o Chrome e o Edge bloqueiam arquivos que ainda não têm **assinatura digital** nem **reputação**.
Isso acontece com qualquer programa novo, mesmo sem vírus. Não desligue o SmartScreen nem o antivírus: faça o caminho abaixo.

> Nada aqui garante resultado nem prazo: a Microsoft decide. Os formulários e as telas podem mudar com o tempo.

## Ordem recomendada
1. **Publicar o site** com o zip e o `SHA256.txt` novos (o hash do zip é o mesmo em todo build: o build é reproduzível).
2. **Enviar o programa à Microsoft** (passo A).
3. **Publicar no winget** (passo B), usando o mesmo zip já no ar.
4. **(Depois) Assinar o programa** (passo C), que é o que realmente remove o aviso.

## A) Enviar à análise da Microsoft (gratuito)
1. Extraia o zip e use o arquivo `tailremote.exe`.
2. Abra https://www.microsoft.com/en-us/wdsi/filesubmission e entre com uma conta Microsoft.
3. Escolha **Software developer** e envie o `tailremote.exe` (e, se pedir, o zip).
4. Se o formulário pedir um motivo, use algo como:

> This is "Acesso Remoto" (Remote Access) v1.1.0, an in-house remote desktop tool. It captures the screen with ffmpeg and
> streams it over a private network (LAN/Tailscale) to a phone browser, and injects mouse/keyboard input on request.
> It only listens on the local network and requires a secret token; it makes no outbound connections and collects no data.
> The file is unsigned and flagged as uncommon/unknown by SmartScreen. Please review and, if appropriate, clear it.
> Download: https://remoto.notavel.com.br  ·  SHA-256 of the zip: (cole o conteúdo de SHA256.txt)

5. Guarde o número da submissão. A resposta chega por e-mail e pode levar dias.
6. Ajuda também: enviar o zip ao https://www.virustotal.com e guardar o link do resultado, para mostrar a quem for usar.

Limite: a reputação do SmartScreen é por arquivo (hash). Cada versão nova pode precisar de novo envio. Por isso o passo C vale a pena.

## B) Publicar no winget
Resultado: `winget install Notavel.AcessoRemoto` (também instala o ffmpeg como dependência).

Os arquivos já estão em `dist/winget/Notavel.AcessoRemoto/1.1.0/` (gerados pelo `build.sh`, com o hash correto).
No Windows:
```powershell
# 1) validar localmente
winget validate --manifest .\Notavel.AcessoRemoto\1.1.0
winget settings --enable LocalManifestFiles
winget install --manifest .\Notavel.AcessoRemoto\1.1.0

# 2) enviar: faça fork de https://github.com/microsoft/winget-pkgs, copie a pasta para
#    manifests\n\Notavel\AcessoRemoto\1.1.0\ e abra um Pull Request.
#    Alternativa automática:  winget install wingetcreate ; wingetcreate submit <pasta>
```
Requisitos: a URL do zip precisa estar no ar e o hash precisa ser igual ao do arquivo publicado (confira com `certutil -hashfile`).
O PR passa por validação automática (inclui análise de segurança) e revisão; pode levar de dias a semanas.
Se o zip mudar, rode `./build.sh` de novo e atualize o hash no manifesto.

### Microsoft Store (opcional, mais trabalhoso)
Empacotar como MSIX e publicar pelo Partner Center. Pacotes da Store são assinados pela Microsoft e não mostram o aviso.
Exige conta de desenvolvedor (confira a taxa atual), empacotamento e revisão. Posso preparar o MSIX depois, mas exige testes no Windows.

## C) Assinar o programa (a solução definitiva)
- **Azure Trusted Signing** (assinatura gerenciada, em torno de US$10/mês): confira se aceita sua conta/país e a verificação de identidade.
- **Certificado de assinatura de código** (OV/EV) de uma autoridade certificadora: custa por ano e a chave fica em token/HSM.
- **SignPath Foundation**: gratuito, mas só para projetos de código aberto públicos.

Depois de assinado, o `build.sh` passa a assinar o `.exe` antes de zipar (`signtool sign /fd SHA256 /tr <timestamp> ...`). A reputação
do SmartScreen passa a acompanhar o **editor** (certificado), e não cada arquivo; pode haver um período curto de "aquecimento".

## Enquanto isso: como baixar com segurança
- Baixe só de https://remoto.notavel.com.br.
- Confira o hash: `certutil -hashfile AcessoRemoto-Windows.zip SHA256` deve ser igual ao `SHA256.txt` do site.
- No Chrome: `chrome://downloads` → ⋮ no arquivo → **Manter**. No Windows: **Mais informações → Executar assim mesmo**.
