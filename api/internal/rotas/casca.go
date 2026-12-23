package rotas

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

// casca põe em JSON as respostas que o próprio ServeMux daria em texto puro: rota e método que não existem.
type casca struct{ mux *http.ServeMux }

func (c casca) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h, padrao := c.mux.Handler(r)
	if padrao != "" {
		// Pelo mux, e não por h, para o PathValue chegar preenchido.
		c.mux.ServeHTTP(w, r)
		return
	}
	// Sem padrão, o mux responde 404, 405 ou um redirecionamento (caminho a limpar, como "//"); só os dois
	// primeiros viram JSON, e o 405 traz no Allow os métodos que a rota aceita. O resto passa como veio.
	gravado := &gravador{cabecalho: http.Header{}}
	h.ServeHTTP(gravado, r)
	switch gravado.codigo {
	case http.StatusNotFound:
		responderErro(w, http.StatusNotFound, "rota não encontrada")
	case http.StatusMethodNotAllowed:
		allow := gravado.cabecalho.Get("Allow")
		w.Header().Set("Allow", allow)
		responderErro(w, http.StatusMethodNotAllowed, "método não permitido nesta rota: use "+allow)
	default:
		gravado.repetir(w)
	}
}

// gravador guarda a resposta do mux para decidir depois o que mandar.
type gravador struct {
	cabecalho http.Header
	codigo    int
	corpo     bytes.Buffer
}

func (g *gravador) Header() http.Header { return g.cabecalho }

func (g *gravador) WriteHeader(codigo int) {
	if g.codigo == 0 {
		g.codigo = codigo
	}
}

func (g *gravador) Write(b []byte) (int, error) {
	g.WriteHeader(http.StatusOK)
	return g.corpo.Write(b)
}

func (g *gravador) repetir(w http.ResponseWriter) {
	for nome, valores := range g.cabecalho {
		w.Header()[nome] = valores
	}
	w.WriteHeader(g.codigo)
	if _, err := w.Write(g.corpo.Bytes()); err != nil {
		slog.Error("resposta não enviada", "erro", err)
	}
}

// corpoIgnorado descarta o corpo das rotas que não o usam, mas recusa acima de 4 KB como o POST.
func corpoIgnorado(w http.ResponseWriter, r *http.Request) bool {
	_, err := io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, corpoMax))
	if err == nil {
		return true
	}
	var grande *http.MaxBytesError
	if errors.As(err, &grande) {
		responderErro(w, http.StatusRequestEntityTooLarge, "corpo maior que 4 KB")
	} else {
		responderErro(w, http.StatusBadRequest, "corpo não pôde ser lido")
	}
	return false
}
