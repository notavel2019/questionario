# Como trabalhar neste projeto

Responda em português.

## Divisão do trabalho
A conversa principal (Opus) planeja, delega e confere. Ela está autorizada e deve usar subagentes:
- `construtor` (Sonnet): escrever e alterar código.
- `miudo` (Haiku): buscas, leituras, ajustes simples e comandos.

Depois de cada entrega, confira o diff antes de dar como pronto.
Se a tarefa for menor que o texto para delegá-la, faça direto.

## Mapa (método ICM: leia só a pasta da tarefa)
- `src/app/`: página, layout, estilos e `actions.ts` (ações do servidor)
- `src/components/briefing-form.tsx`: o questionário
- `src/components/ui/`: componentes prontos; só abra o que for usar
- `src/lib/`, `src/hooks/`: utilitários
- `docs/blueprint.md`: o que o app deve ser

## Comandos
`npm run dev` (porta 9002), `npm run typecheck`, `npm run build`
