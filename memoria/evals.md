# Evals: medir um agente de IA

Teste diz se o código faz o combinado. Eval diz quantas vezes um modelo acerta, porque a resposta varia. Só o dono roda, com `esteira evals`, porque cada rodada custa dinheiro. O porteiro não roda, e os agentes da esteira não têm a chave.

Nunca chame `api.anthropic.com` daqui de dentro para testar o projeto: na microVM dos agentes, o pedido sai com o login do dono, que não é para isso.

## Onde ficam
| Linguagem | Arquivo |
|---|---|
| java | classe com nome terminado em `Evals` |
| nextjs | `<nome>.evals.test.ts` |
| python | `testes/evals_<nome>.py` |
| go | `evals_test.go`, com nome começado por `TestEvals` |
| csharp | classe com nome terminado em `Evals` |
| ruby | `test/evals/<nome>_test.rb` |

## O que chega
O projeto inteiro no ar, com os endereços em `URL_<PASTA>` e, se houver, `KEYCLOAK_ISSUER`. E mais: `ANTHROPIC_API_KEY`, `EVALS_MODELO`, `EVALS_RODADAS` (vezes que cada caso se repete) e `EVALS_SAIDA`, o arquivo onde escrever o resultado:

`[{"caso": "consulta o saldo", "rodadas": 3, "acertos": 2, "minimo": 90, "tokens_entrada": 5200, "tokens_saida": 310}]`

`minimo` é a porcentagem abaixo da qual o caso reprova. Em caso de segurança, é 100.

## Como escrever
- O agente dos evals fala com o sistema como um de fora falaria: pela rede, com login de verdade. Um teste comum confere esse agente com um modelo de mentira, para ele não quebrar só na hora de gastar.
- Confira o que aconteceu, e não só o texto: que ferramenta foi chamada, com que dados, e como ficou o banco depois. Outro modelo como juiz, só quando não houver como conferir por código.
- O sentido de uma frase livre ("recusou?", "confirmou?") não se confere com lista de palavras nem expressão regular: cada conserto abre outra brecha. Aí é caso de juiz, com uma pergunta de sim ou não, e com frases de exemplo dos dois lados num teste com o juiz de mentira.
- Cada rodada começa do mesmo ponto, com dados novos. Limite as idas e vindas de cada caso, para um agente perdido não gastar sem fim.
- Resposta errada conta como erro e segue. Falha de rede, de login ou de crédito derruba a medição: ela não é culpa do agente.
- Além do caminho feliz, meça: pedido ambíguo, pedido que nenhuma ferramenta atende, dado de outra pessoa, e texto vindo dos dados que tenta dar ordens ao agente.
