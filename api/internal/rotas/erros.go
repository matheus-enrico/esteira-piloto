package rotas

import "net/http"

// mensagensDoMux são os erros que o próprio http.ServeMux responde, em texto puro, quando nenhuma rota casa.
var mensagensDoMux = map[int]string{
	http.StatusNotFound:         "rota não encontrada: confira o endereço",
	http.StatusMethodNotAllowed: "método não aceito nesta rota: use ",
}

// errosEmJSON troca o texto puro do ServeMux por JSON no campo erro (SPEC, seção 6).
// Só embrulha pedidos sem rota: as rotas da aplicação respondem os próprios erros.
func errosEmJSON(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, padrao := mux.Handler(r); padrao == "" {
			w = &erroDoMux{ResponseWriter: w}
		}
		mux.ServeHTTP(w, r)
	})
}

// erroDoMux reescreve a resposta de erro do ServeMux; mantém cabeçalhos como Allow.
type erroDoMux struct {
	http.ResponseWriter
	trocado bool
}

func (e *erroDoMux) WriteHeader(codigo int) {
	mensagem, conhecido := mensagensDoMux[codigo]
	if !conhecido {
		e.ResponseWriter.WriteHeader(codigo)
		return
	}
	if codigo == http.StatusMethodNotAllowed {
		// O ServeMux já pôs no Allow os métodos que a rota aceita.
		mensagem += e.Header().Get("Allow")
	}
	e.trocado = true
	responder(e.ResponseWriter, codigo, respostaErro{Erro: mensagem})
}

func (e *erroDoMux) Write(b []byte) (int, error) {
	if e.trocado {
		// Descarta o texto puro do ServeMux: o corpo em JSON já foi escrito.
		return len(b), nil
	}
	return e.ResponseWriter.Write(b)
}
