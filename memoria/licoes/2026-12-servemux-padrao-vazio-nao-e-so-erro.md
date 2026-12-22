# Pedido sem rota no ServeMux não é só 404 ou 405

**Erro:** na #32, o envoltório que põe em JSON os erros do `http.ServeMux` supunha que `mux.Handler(r)` com padrão vazio sempre termina em 404 ou 405. `DELETE //recados` saía como 307 com `Content-Type` de JSON e corpo de 404.

**Causa:** o mux também devolve padrão vazio quando redireciona para o endereço limpo (barra dupla, `..`, barra no fim). O código de status só se sabe quando o mux o escreve.

**Como evitar:** decida pelo código que chega ao `WriteHeader`, não pela suposição: reescreva só 404 e 405 e deixe o resto passar como veio. Teste `//rota`, `/x/../rota` e um método errado em `//rota`.

Ligada a [[go]] e a [[tarefas/32-erros-em-json]].
