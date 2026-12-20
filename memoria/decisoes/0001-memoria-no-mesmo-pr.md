# 0001: a memória vai no mesmo PR do código

**Decisão.** O MAESTRO escreve a nota da tarefa antes de abrir o PR, e ela é aprovada junto com o código.

**Por quê.**
- Os problemas que QA, REVIEW e SEC encontram ficam no Mac, não no GitHub. Só quem coordenou sabe o que deu errado, e é isso que vira lição.
- Uma aprovação por tarefa, em vez de duas.
- Se o PR for recusado, a nota vai embora junto: a memória nunca descreve código que não existe.
- Dispensa chave de API e conta de faturamento só para escrever dez linhas.

**Consequência.** Se o código mudar depois da nota, a nota precisa ser revista antes do próximo push.
