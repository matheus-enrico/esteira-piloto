package rotas

import "net/http"

// errosEmJSON troca o texto puro do ServeMux por JSON no campo erro (SPEC, seção 6).
// Só embrulha pedidos sem rota: as rotas da aplicação respondem os próprios erros.
func errosEmJSON(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, padrao := mux.Handler(r); padrao == "" {
			w = erroDoMux{ResponseWriter: w}
		}
		mux.ServeHTTP(w, r)
	})
}

// erroDoMux reescreve a resposta de um pedido sem rota. Nesse caso o ServeMux
// só responde 404 ou 405 (o redirecionamento de endereço já casa uma rota).
type erroDoMux struct {
	http.ResponseWriter
}

func (e erroDoMux) WriteHeader(codigo int) {
	mensagem := "rota não encontrada: confira o endereço"
	if codigo == http.StatusMethodNotAllowed {
		// O ServeMux já pôs no Allow os métodos que a rota aceita.
		mensagem = "método não aceito nesta rota: use " + e.Header().Get("Allow")
	}
	responder(e.ResponseWriter, codigo, respostaErro{Erro: mensagem})
}

// Write descarta o texto puro do ServeMux: o corpo em JSON já saiu no WriteHeader.
func (erroDoMux) Write(b []byte) (int, error) { return len(b), nil }
