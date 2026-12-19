# Etapa MEMÓRIA

Quem faz é o MAESTRO, depois que QA, CLIENTE, REVIEW e SEC aprovaram e antes do push.

1. Crie `memoria/tarefas/<número>-<resumo>.md`, com 5 a 10 linhas: o que foi feito, o que voltou para o DEV e por quê.
2. Houve uma escolha que vale para as próximas tarefas? `memoria/decisoes/<NNNN>-<resumo>.md`, com decisão, motivo e consequência.
3. Houve um erro que pode se repetir? `memoria/licoes/<AAAA-MM>-<resumo>.md`, com o erro, a causa e como evitar.
4. Mudou um padrão ou uma camada? Atualize `convencoes.md` ou `arquitetura.md`.
5. Nota nova em `decisoes/` ou `licoes/` ganha uma linha no `INDEX.md`, dizendo quando ler.
6. Ligue as notas relacionadas: `[[decisoes/0001-memoria-no-mesmo-pr]]`.

A maioria das tarefas só precisa do item 1. Não invente lição para preencher.

Limites: 40 linhas por nota e 40 no `INDEX.md`. Se o índice passar disso, junte linhas parecidas.
Nunca copie conversa, senha ou chave.

Antes do commit, rode `scripts/checar-memoria.sh`. Se o código mudar depois, revise a nota antes do próximo push.
