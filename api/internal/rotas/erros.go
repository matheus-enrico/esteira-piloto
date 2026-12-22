package rotas

import "net/http"

// errosEmJSON troca o texto puro do ServeMux por JSON no campo erro (SPEC, seção 6).
// Só embrulha pedidos sem rota: as rotas da aplicação respondem os próprios erros.
func errosEmJSON(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, padrao := mux.Handler(r); padrao == "" {
			w = erroDoMux{ResponseWriter: w, trocado: new(bool)}
		}
		mux.ServeHTTP(w, r)
	})
}

// erroDoMux reescreve só os erros 404 e 405 que o ServeMux escreve para um pedido
// sem rota; o resto, como o 307 para o endereço limpo, passa como o mux mandou.
type erroDoMux struct {
	http.ResponseWriter
	trocado *bool
}

func (e erroDoMux) WriteHeader(codigo int) {
	var mensagem string
	switch codigo {
	case http.StatusNotFound:
		mensagem = "rota não encontrada: confira o endereço"
	case http.StatusMethodNotAllowed:
		// O ServeMux já pôs no Allow os métodos que a rota aceita.
		mensagem = "método não aceito nesta rota: use " + e.Header().Get("Allow")
	default:
		e.ResponseWriter.WriteHeader(codigo)
		return
	}
	*e.trocado = true
	responder(e.ResponseWriter, codigo, respostaErro{Erro: mensagem})
}

func (e erroDoMux) Write(b []byte) (int, error) {
	if *e.trocado {
		// Descarta o texto puro do ServeMux: o corpo em JSON já saiu no WriteHeader.
		return len(b), nil
	}
	return e.ResponseWriter.Write(b)
}
