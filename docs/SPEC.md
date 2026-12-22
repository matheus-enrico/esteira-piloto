# SPEC: mural de recados

Situação: aprovado em 2026-12-22

## 1. Objetivo
Um mural simples: qualquer pessoa da casa deixa um recado e acha os recados pelo texto. Projeto de ensaio.

Pronto quando (o que dá para ver de fora, com a aplicação rodando, sem olhar código nem teste):
- [ ] A pessoa grava um recado e o vê no topo da lista.
- [ ] A pessoa busca uma palavra e recebe só os recados que a contêm.

## 2. Fora do escopo
Login, edição, apagar recado e guardar os dados depois de reiniciar (ficam na memória).

## 3. Stack
- `api` em Go: uma parte só, por ser um serviço pequeno.

## 4. Funcionalidades

### 4.1 Gravar e listar
- [ ] `POST /recados` com `{"texto": "Comprar pão"}` responde 201 com `id`, `texto` e `criadoEm`.
- [ ] Texto ausente, vazio, só com espaços ou acima de 280 caracteres responde 400, dizendo o que corrigir, e nada é gravado.
- [ ] `GET /recados` devolve os recados do mais novo para o mais antigo; sem recados, uma lista vazia.

### 4.2 Buscar
- [ ] `GET /recados?busca=pão` devolve só os recados que contêm o texto buscado, na mesma ordem.
- [ ] Busca sem resultado devolve uma lista vazia, com 200.

### 4.3 Aviso ao subir
- [ ] Ao rodar `scripts/aplicacao.sh subir`, a última linha que o próprio script escreve na tela é `Mural de recados no ar`.

## 5. Integrações
Nenhuma.

## 6. Dados e endpoints
Recado: `id` (inteiro crescente), `texto`, `criadoEm` (data e hora em UTC, ISO 8601). Rotas da seção 4. Erros em JSON, no campo `erro`.

## 7. Segurança
Sem dado pessoal. Corpo do pedido com mais de 16 KB é recusado.

## 8. Qualidade
Cobertura mínima de 80%. Pedidos ao mesmo tempo não perdem recados nem repetem `id`.

## 9. Perguntas em aberto
Nenhuma.
