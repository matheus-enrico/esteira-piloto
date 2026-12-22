# Skill: grill-with-docs

Uma entrevista que só termina quando não sobra nada suposto.

## A entrevista
Pense no projeto como uma árvore: cada decisão abre outras, que dependem dela.

1. Trabalhe em rodadas. Em cada uma, pergunte só o que já dá para decidir. O que depende de uma resposta ainda aberta fica para a próxima.
2. No máximo 5 perguntas por rodada, começando pelas que mais mudam o projeto. Espere as respostas.
3. Toda pergunta traz a sua recomendação e o motivo, em linguagem de quem não programa. Escreva de um jeito que "sim" aceite a recomendação:

       **P1 - E-mail repetido:** recuso o segundo cadastro com o mesmo e-mail?
       → Recomendo que sim, para uma pessoa não virar duas.

4. Fato se procura; decisão se pergunta. O que dá para descobrir no projeto, descubra sozinho.
5. Resposta vaga não fecha a pergunta. Dê um caso concreto ("a pessoa digita ANA@x.com e já existe ana@x.com: e aí?") e pergunte de novo.
6. Para cada funcionalidade, pergunte também o que acontece quando dá errado, quanto a pessoa espera por isso, e por onde dá para conferir de fora: uma rota, uma tela, um arquivo. É ali que ela será testada. Quanto menos lugares, melhor.
7. Pergunta sem resposta vai para a seção 9 do SPEC. Não decida por ele.

Acabou quando não resta decisão em aberto. Resuma o que entendeu e espere ele confirmar, antes de dar o SPEC por pronto.

## O glossário
Enquanto conversa, mantenha `memoria/glossario.md`: as palavras do negócio, com um sentido só.

- Palavra com dois sentidos, ou duas palavras para a mesma coisa: aponte e peça para ele escolher uma.
- Anote assim que decidir: `- **Pedido**: o que o cliente confirmou e vai pagar. Não usar: compra, ordem.`
- Só entra termo próprio deste projeto. Nada de tecnologia nem de decisão de código.
- Use essas palavras no SPEC inteiro.

## O motivo das escolhas
Decisão difícil de desfazer, que tinha outra opção razoável: escreva o motivo em uma frase, na seção do SPEC que ela afeta.
