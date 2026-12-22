# SPEC: reserva de salas

Situação: aprovado em 2026-12-22

## 1. Objetivo
As pessoas de um prédio reservam salas por horário, sem duas reservas na mesma sala ao mesmo tempo. Projeto de ensaio.

Pronto quando (o que dá para ver de fora, com a aplicação rodando, sem olhar código nem teste):
- [ ] A pessoa vê os horários livres de uma sala num dia e reserva um deles.
- [ ] Cem pessoas pedem o mesmo horário ao mesmo tempo e só uma consegue.
- [ ] A pessoa cancela a própria reserva, e o horário volta a ficar livre.

## 2. Fora do escopo
Tela, cadastro de pessoas, senha, reserva que se repete toda semana, aviso por e-mail, cadastro de salas pela API.

## 3. Stack
- `api` em Go, com PostgreSQL: uma parte só, e o banco garante o que não pode se repetir.

## 4. Funcionalidades
Quem pede vem no cabeçalho `X-Pessoa`, um texto de 1 a 40 letras minúsculas, números ou hífen. Num produto real viria do login; aqui não há login, de propósito. Sem o cabeçalho, ou com ele fora do formato: 401.
As salas `azul`, `verde` e `amarela` já existem quando a aplicação sobe. Os horários são do fuso `America/New_York`.

### 4.1 Reservar
- [ ] `POST /reservas` com `{"sala": "azul", "inicio": "2027-03-10T09:00", "fim": "2027-03-10T10:30"}` responde 201 com `id`, `sala`, `inicio`, `fim` e `pessoa`. `inicio` e `fim` voltam com o deslocamento do fuso: `2027-03-10T09:00:00-05:00`.
- [ ] Horários de 15 em 15 minutos, entre 07:00 e 22:00, no mesmo dia, com duração de 15 minutos a 4 horas, até 90 dias à frente e nunca no passado. Fora disso: 422, dizendo qual regra não foi cumprida.
- [ ] Horário que se sobrepõe a outra reserva da sala: 409. Uma que começa quando a outra termina é aceita.
- [ ] Cada pessoa tem no máximo 3 reservas futuras. A quarta: 409, com outra mensagem.
- [ ] Cem pedidos simultâneos para a mesma sala e horário, de pessoas diferentes: exatamente um 201 e 99 respostas 409. Dez pedidos simultâneos da mesma pessoa, para horários diferentes: exatamente três 201.
- [ ] Com o cabeçalho `Chave-Pedido` (1 a 64 caracteres), repetir o mesmo pedido, até ao mesmo tempo, devolve a mesma reserva e não cria outra. A mesma chave com outro conteúdo: 422. A chave vale por pessoa.

### 4.2 Ver
- [ ] `GET /salas/{sala}/livres?dia=2027-03-10` devolve os intervalos livres entre 07:00 e 22:00, em ordem, já juntando os vizinhos. Dia sem reserva: um intervalo só. Sala que não existe: 404.
- [ ] `GET /reservas` devolve só as reservas futuras de quem pede, da mais próxima para a mais distante.
- [ ] Nenhuma resposta mostra a uma pessoa quem reservou os outros horários.

### 4.3 Cancelar
- [ ] `DELETE /reservas/{id}` da própria reserva futura: 204, e o horário volta a aparecer livre. Repetir: 404.
- [ ] Reserva de outra pessoa e reserva que não existe dão exatamente a mesma resposta: 404.
- [ ] Reserva que já começou não se cancela: 409.

## 5. Integrações
Nenhuma. Banco fora do ar: 503 em até 3 segundos, com mensagem simples, e a aplicação volta sozinha quando ele volta.

## 6. Dados e endpoints
As rotas da seção 4, em JSON. Todo erro, inclusive rota e método que não existem, sai em JSON, no campo `erro`, em português. As reservas continuam lá depois de reiniciar.

## 7. Segurança
Uma pessoa nunca vê nem muda a reserva de outra. Corpo acima de 4 KB é recusado com 413. Erro e log não mostram SQL nem o cabeçalho `X-Pessoa` inteiro.

## 8. Qualidade
Cobertura mínima de 80%.
Com 50 mil reservas gravadas e 20 pessoas ao mesmo tempo, 95% das respostas de `GET /salas/{sala}/livres` saem em até 150 ms.

## 9. Perguntas em aberto
Nenhuma.
