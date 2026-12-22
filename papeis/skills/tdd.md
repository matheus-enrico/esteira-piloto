# Skill: tdd

O teste vem antes do código e prova que o código faz o que a issue pede.

## O ciclo
Um critério de aceite por vez:

1. **Vermelho.** Escreva um teste para o critério e rode só ele (`scripts/rodar.sh <pasta> ...`, com o comando de `memoria/<linguagem>.md`). Ele precisa falhar, e pelo motivo certo: o comportamento não existe. Erro de compilação ou de configuração não conta: se a classe ainda não existe, crie só a casca e rode de novo.
2. **Verde.** Escreva o mínimo de código para ele passar.
3. Vá para o próximo critério.

Não escreva todos os testes de uma vez: eles acabam testando o que você imaginou, e não o que o código mostrou.
Guarde uma linha da falha e uma do sucesso do teste principal: elas vão na sua resposta e viram a prova no PR.

Correção de erro começa igual: primeiro um teste que reproduz o erro.

## Onde testar
No lugar que a issue diz em "Onde testar". Se ela não disser, use a entrada mais de fora que exista, em geral a rota ou a tela. Teste de unidade só para regra com muitos casos.

## Quando um exemplo não basta
Dois ao mesmo tempo, sequência de estados, conta com dinheiro ou data, texto que chega de fora: ali o erro mora na combinação que ninguém imaginou. Escreva a regra que vale sempre ("nunca há duas reservas no mesmo horário") e um teste que sorteia centenas de sequências e a confere depois de cada passo. Mostre a semente do sorteio na falha, para dar para repetir. Use o que a linguagem já traz ou um sorteio simples: biblioteca nova, só se o projeto já tiver.

## O que é um bom teste
- Diz o que o sistema faz, não como. Se o código mudar por dentro e o comportamento for o mesmo, o teste continua passando.
- O resultado esperado é um valor escrito à mão, vindo do SPEC. Se o teste refaz a conta do código, ele nunca falha.
- Confere pela mesma porta que usou: cadastrou pela rota, consulta pela rota.
- Simula (mock) só o que está fora do projeto: serviço externo, relógio, sorteio. Nunca as classes do próprio projeto. A simulação responde como o serviço real responde, conforme a documentação dele.
- Não confere quantas vezes nem em que ordem um método interno foi chamado.
