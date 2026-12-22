# Skill: code-review

Duas revisões separadas da mesma mudança. Código bonito pode fazer a coisa errada, e código certo pode estar mal escrito: uma não compensa a outra.

## 1. Pedido: fez o que foi pedido?
Compare com a issue e com as seções do SPEC que ela cita. Para cada problema, cite a linha do pedido.
- O que foi pedido e falta, ou está pela metade, ou só existe no teste.
- O que parece pronto, mas faz outra coisa: erro de lógica, caso não tratado, concorrência, recurso que fica aberto.
- O que está na mudança e ninguém pediu.

## 2. Padrões: está bem escrito?
Compare com `memoria/convencoes.md`, `memoria/arquitetura.md`, o `memoria/<linguagem>.md` da parte que mudou e `memoria/glossario.md`. Para cada problema, cite a regra.

Leia cada comentário novo da mudança. Reprova também a **gambiarra justificada**, mesmo que os testes passem: comentário que explica por que o certo não foi feito, ou espera e nova tentativa no lugar de resolver a corrida. Peça a correção da causa. Comentário que explica um limite real, de fora do projeto, pode ficar.

Sinais abaixo são opinião, não regra: viram sugestão e nunca reprovam. O que está escrito nas convenções vale mais que eles.
- nome que não diz o que a coisa é;
- a mesma lógica repetida em dois pontos da mudança;
- método que usa mais os dados de outra classe do que os da sua;
- os mesmos campos andando sempre juntos, sem um tipo próprio;
- texto ou número solto no lugar de um conceito do negócio;
- abstração, parâmetro ou opção para uma necessidade que ainda não existe;
- classe que só repassa chamadas.

Não aponte o que as ferramentas já conferem: formatação, complexidade, linhas repetidas e cobertura.

## Resposta
A primeira linha é o veredito: `REPROVADO` se qualquer uma das duas tiver problema que reprova. Depois, sempre as três partes, mesmo vazias ("nada"):

    APROVADO ou REPROVADO
    ## Pedido
    ## Padrões
    ## Sugestões
