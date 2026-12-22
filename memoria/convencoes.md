# Convenções

Valem para qualquer linguagem. O que é próprio de cada uma está em `memoria/<linguagem>.md`, e ela vence se discordar daqui.

## Nomes
- Negócio em português, com as palavras de `glossario.md`; termos da linguagem e do framework em inglês.
- Rotas no plural: `/clientes`.

## Código
- Três camadas: entrada (rota ou tela), regra de negócio, dados. A entrada não acessa dados direto, e a regra não sabe se o pedido veio por HTTP.
- O que entra e sai da aplicação tem um tipo próprio, separado da entidade.
- Toda entrada é validada. A resposta de erro diz o campo e o que corrigir, sem repetir dado pessoal.
- Erro nunca some em silêncio.
- Comentário conta o porquê que o código não mostra: uma decisão, um limite externo, um caso estranho. Nunca repete o que a linha já diz.
- Arquivo com mais de 400 linhas não pode crescer: separe a responsabilidade nova.
- Endereço, senha e chave vêm de variável de ambiente, nunca do código.

## Testes
- Nome diz o comportamento: "recusa e-mail já cadastrado".
- Todo critério de aceite da issue tem pelo menos um teste.
- Teste pela rota ou pela tela, com a aplicação inteira. Teste de unidade só para regra com muitos casos.
