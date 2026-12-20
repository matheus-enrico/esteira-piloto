# Skill: pr

O texto do PR é para o dono decidir em dois minutos, sem abrir o código. Sem introdução, frases curtas, com as palavras de `memoria/glossario.md`. Preencha todas as partes de `.github/pull_request_template.md`.

## Resumo
Uma ou duas frases dizendo o que passa a ser possível. Depois, o menor desenho que mostre a mudança. Escolha um, raramente dois:
- fluxo entre partes: diagrama `mermaid` (`sequenceDiagram` ou `flowchart`), com até 8 passos;
- regra ou decisão: pseudocódigo curto;
- mudança de comportamento ou de pastas: bloco `diff`, com `-` no que era e `+` no que ficou.

Mudança de uma linha não precisa de desenho.

## Antes e depois
Prova, não promessa. Cole a saída real, curta:
- **Antes:** o teste falhando, como o DEV mostrou, ou a resposta antiga da aplicação.
- **Depois:** o mesmo teste passando, ou a resposta nova, e o total de testes do `verify`.

Não invente nem reescreva saída. Se não houver prova de uma parte, escreva que não há.

## Risco do merge
- **Dá para desfazer?** "Sim" se reverter o PR resolve tudo. "Não" se apaga ou transforma dados, muda algo que outro sistema já usa ou publica algo. Se não dá, diga o que fazer antes do merge.
- **Alcance:** pequeno, médio ou grande, e o que pode ser afetado se estiver errado.

## Para você olhar com atenção
Os 1 a 3 pontos em que o julgamento do dono faz diferença. Se não houver, escreva "Nada em especial".
