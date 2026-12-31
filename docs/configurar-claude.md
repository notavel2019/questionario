# Configurar o Claude Code (desktop e notebook)

Objetivo: o Opus planeja e confere, o Sonnet escreve código e o Haiku faz tarefas pequenas.
Repita os passos em **cada computador**.

## 1. Abrir o Claude Code
No app do Claude, abra a aba **Code** e escolha uma pasta **local** do computador (não a nuvem).

## 2. Colar este pedido
```
Configure meu Claude Code para todos os projetos, sem apagar o que já existe:
1. Em ~/.claude/settings.json: "model": "opus" e "autoCompactWindow": 400000.
2. Crie ~/.claude/agents/construtor.md (name: construtor, model: sonnet, description: escreve e altera código)
   e ~/.claude/agents/miudo.md (name: miudo, model: haiku, description: buscas e tarefas pequenas).
3. Em ~/.claude/CLAUDE.md: "A conversa principal planeja, delega ao construtor
   e ao miudo, e confere o resultado. Tarefa muito pequena, faça direto."
Depois me mostre o que mudou.
```

## 3. Instalar o Ponytail (opcional)
Envie um comando de cada vez:
```
/plugin marketplace add DietrichGebert/ponytail
```
```
/plugin install ponytail@ponytail
```
É um plugin de terceiros que executa scripts próprios (hooks). Revise em `/hooks`.
Os hooks precisam do Node.js instalado.

## 4. Reiniciar
Feche a sessão e abra uma nova.

## 5. Conferir
```
Sem alterar nada: diga qual modelo você está usando, liste os subagentes e o modelo de cada um,
se o Ponytail está ativo e qual é a janela de autocompact.
```
Esperado: Opus; `construtor` (sonnet) e `miudo` (haiku); autocompact 400 mil.

## Observações
- Subagentes também consomem o limite do plano.
- O projeto `questionario` já tem a própria configuração em `.claude/` e `CLAUDE.md`.
