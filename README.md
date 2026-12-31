# Firebase Studio

This is a NextJS starter in Firebase Studio.

To get started, take a look at src/app/page.tsx.
# questionario

## Configuração

A variável `NEXT_PUBLIC_WHATSAPP_NUMBER` define o número de WhatsApp que recebe os briefings (DDI + DDD + número, só dígitos, sem `+`).

- Local: copie `.env.example` para `.env.local` e preencha.
- Firebase App Hosting: descomente o bloco `env:` em `apphosting.yaml` e preencha.

O valor é embutido no build: depois de alterá-lo, reinicie o servidor ou refaça o build. Sem ele, o botão "Enviar via WhatsApp" apenas avisa que o WhatsApp não está configurado.
