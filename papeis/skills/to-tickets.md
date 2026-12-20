# Skill: to-tickets

Divide o SPEC em issues que entregam algo inteiro.

## Como cortar
- Cada issue atravessa todas as camadas de que precisa (rota, regra, dados, teste) e, pronta, dá para ver funcionando. Nunca "só o banco" ou "só os controllers".
- Ela cabe numa conversa nova de um agente e numa revisão de poucos minutos.
- Se arrumar o código antes deixa a mudança fácil, essa arrumação é a primeira issue.
- Use as palavras de `memoria/glossario.md`. Não cite caminho de arquivo nem código: envelhecem rápido.
- Em "Onde testar", diga por onde se confere de fora, como está no SPEC. Ex.: `POST /usuarios`.

Exceção: mudança mecânica que toca o projeto todo, como renomear um campo usado em toda parte. Faça em três tempos, sempre com os testes verdes: criar o novo ao lado do velho, migrar por partes, apagar o velho.

## Dependências
Em "Depende de", cite só a issue que realmente impede esta de começar. "Seria bom vir depois" não é dependência.
Crie as issues na ordem: primeiro as que não dependem de nenhuma.

## Nada fica de fora
Antes de mostrar a lista, percorra cada critério de aceite da seção 4 e cada item de "Pronto quando" do SPEC:
- critério sem issue: falta issue;
- issue sem critério: ou está sobrando, ou é preparação de outra. Diga qual.

## O que mostrar ao dono
Ainda sem criar nada no GitHub, mostre para cada issue: título, do que depende, o que passa a funcionar e quais critérios do SPEC cobre.
Termine com "Todos os critérios do SPEC estão cobertos", ou com o que ficou de fora e por quê.
Pergunte se algo está grande demais, pequeno demais ou fora de ordem. Só crie as issues depois do ok.
