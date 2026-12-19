# SPEC: esteira-piloto

Situação: rascunho <!-- mude para "aprovado em AAAA-MM-DD" quando concordar com tudo -->

## 1. Objetivo
Testar a esteira do começo ao fim com um sistema pequeno: uma API que cadastra e consulta usuários.

Pronto quando (o que dá para ver de fora, com a aplicação rodando, sem olhar código nem teste):
- [ ] quem usa a API consegue cadastrar um usuário e, com o id recebido, consultar os mesmos dados
- [ ] quem erra um campo entende, só pela resposta, o que precisa corrigir

## 2. Fora do escopo
Login, senha, tela e banco de dados. Os usuários ficam em memória e somem quando a aplicação reinicia.

## 3. Stack
Java 21 e Spring Boot 4.2, como já está no `pom.xml`. Nenhuma dependência nova.

## 4. Funcionalidades

### 4.1 Cadastrar usuário
Recebe nome e e-mail e guarda o usuário.

Critérios de aceite:
- [ ] `POST /usuarios` com nome e e-mail válidos resulta em 201, com id, nome e e-mail no corpo
- [ ] e-mail já cadastrado, mesmo com outra combinação de maiúsculas, resulta em 409
- [ ] nome vazio, nome com mais de 100 caracteres ou e-mail inválido resulta em 400, dizendo qual campo está errado

### 4.2 Consultar usuário
Devolve um usuário pelo id.

Critérios de aceite:
- [ ] `GET /usuarios/{id}` de um usuário cadastrado resulta em 200, com id, nome e e-mail
- [ ] id que não existe resulta em 404

## 5. Integrações
Nenhuma.

## 6. Dados e endpoints
Usuário: `id` (UUID, gerado pela aplicação), `nome` (até 100 caracteres), `email` (único).

| Rota | Entrada | Respostas |
|---|---|---|
| `POST /usuarios` | `{"nome": "...", "email": "..."}` | 201, 400, 409 |
| `GET /usuarios/{id}` | id na rota | 200, 404 |

## 7. Segurança
- Nome e e-mail são dados pessoais: não aparecem em log nem em mensagem de erro.
- Não há autenticação. A aplicação roda só na sua máquina e não deve ser publicada.

## 8. Qualidade
Cada critério de aceite tem um teste. Cobertura mínima de 80% das linhas.

## 9. Perguntas em aberto
Nenhuma.
