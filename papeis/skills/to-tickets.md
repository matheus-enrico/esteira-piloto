# Skill: to-tickets

Leia `docs/ARQUITETURA.md` antes: a ordem e as fronteiras de lá valem aqui. Cada regra de `nunca.txt` tem de cair no critério de alguma issue, com o nome da prova.

Divide o SPEC em issues que entregam algo inteiro.

## Como cortar
- Cada issue atravessa todas as camadas de que precisa (rota, regra, dados, teste) e, pronta, dá para ver funcionando. Nunca "só o banco" ou "só os controllers".
- Ela cabe numa conversa nova de um agente e numa revisão de poucos minutos.
- Se arrumar o código antes deixa a mudança fácil, essa arrumação é a primeira issue.
- Use as palavras de `memoria/glossario.md`. Não cite caminho de arquivo nem código: envelhecem rápido.
- Em "Onde testar", diga por onde se confere de fora, como está no SPEC. Ex.: `POST /usuarios`.

Exceção: mudança mecânica que toca o projeto todo, como renomear um campo usado em toda parte. Faça em três tempos, sempre com os testes verdes: criar o novo ao lado do velho, migrar por partes, apagar o velho.

## O que vem primeiro
- O caminho principal de ponta a ponta, na menor forma que já dá para usar.
- O projeto tem ou serve um agente de IA: os evals entram logo depois da primeira função, só com os casos dela. Cada issue seguinte que muda o que o modelo lê traz os seus casos.
- O que tem mais chance de dar errado ou de mudar o resto vem antes do que é certo.

## Dependências
Em "Depende de", cite só a issue que realmente impede esta de começar. "Seria bom vir depois" não é dependência.
Crie as issues na ordem: primeiro as que não dependem de nenhuma.

## Nada fica de fora
Antes de criar as issues, percorra cada critério de aceite da seção 4 e cada item de "Pronto quando" do SPEC:
- critério sem issue: falta issue;
- issue sem critério: ou está sobrando, ou é preparação de outra. Diga qual.
- ponto do CRITICO que você aceitou: vira critério de aceite da issue em que cai, com o jeito de conferir. O DEV só lê a issue: o que fica em `docs/DECISOES.md` volta depois como reprovação;
- critério que não diz como se confere: escreva na issue como será. Sem jeito confiável, chame o dono antes de criar.

## O que avisar ao dono
Para cada issue: título e o que passa a funcionar. Termine com "Todos os critérios do SPEC estão cobertos", ou com o que ficou de fora e por quê.
