package rotas_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"app/internal/dados/bancoteste"
)

const quatroKB = 4096

func TestMetodoCaminhoECorpoSorteadosDaoErroEmJSON(t *testing.T) {
	t.Parallel()
	app := aplicacao(t, bancoteste.Novo(t), agoraPadrao)
	for range 2000 {
		metodo := umDe(t, "GET", "GET", "POST", "POST", "DELETE", "DELETE", "HEAD", "PUT", "PATCH", "OPTIONS", "TRACE", "CONNECT", "QUALQUER", "get")
		caminho, aceitos := sortearCaminho(t)
		corpo := sortearCorpo(t)
		pedido := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpo))
		if sortear(t, 2) == 0 {
			pedido.ContentLength = -1 // corpo em pedaços, sem dizer o tamanho antes
		}
		pedido.Header.Set("X-Pessoa", "ana")
		veio := httptest.NewRecorder()

		app.ServeHTTP(veio, pedido)

		if erro := conferirErro(veio, metodo, aceitos, len(corpo)); erro != "" {
			t.Fatalf("%s\n%s %s com %d bytes (tamanho declarado %d) => %d %v %s\ncorpo mandado: %q",
				erro, metodo, caminho, len(corpo), pedido.ContentLength, veio.Code, veio.Header(), corpoDe(veio), corpo)
		}
	}
}

// conferirErro devolve o que está errado, ou "".
func conferirErro(veio *httptest.ResponseRecorder, metodo string, aceitos []string, tamanho int) string {
	switch esperado := erroEsperado(metodo, aceitos, tamanho); {
	case esperado != 0 && veio.Code != esperado:
		return fmt.Sprintf("esperava %d", esperado)
	case esperado == 0 && !slices.Contains([]int{200, 201, 204, 404, 409, 422}, veio.Code):
		return "a rota existe e o corpo cabe"
	case veio.Code >= 300 && !soErroEmJSON(veio):
		return `esperava o erro em JSON, só com o campo "erro"`
	}
	return ""
}

// erroEsperado é 0 quando o pedido chega à rota. aceitos são os métodos que o SPEC dá ao caminho.
func erroEsperado(metodo string, aceitos []string, tamanho int) int {
	if metodo == http.MethodHead {
		metodo = http.MethodGet
	}
	switch {
	case len(aceitos) == 0:
		return http.StatusNotFound
	case !slices.Contains(aceitos, metodo):
		return http.StatusMethodNotAllowed
	case tamanho > quatroKB:
		return http.StatusRequestEntityTooLarge
	}
	return 0
}

func soErroEmJSON(veio *httptest.ResponseRecorder) bool {
	var campos map[string]string
	return veio.Header().Get("Content-Type") == "application/json" && json.Unmarshal(veio.Body.Bytes(), &campos) == nil &&
		campos["erro"] != "" && len(campos) == 1
}

// sortearCaminho devolve um caminho e os métodos que ele aceita; nenhum, se a rota não existe.
func sortearCaminho(t *testing.T) (string, []string) {
	t.Helper()
	solto := umDe(t, "x", "azul", "verde", idQueNaoExiste, "%ff", "%00", "a%2Fb", "'", "%22", "livres", "reservas", letras(t, 300))
	switch sortear(t, 8) {
	case 0:
		return "/saude", []string{http.MethodGet}
	case 1, 2:
		return "/reservas", []string{http.MethodGet, http.MethodPost}
	case 3:
		return "/reservas/" + solto, []string{http.MethodDelete}
	case 4:
		return "/salas/" + solto + "/livres" + umDe(t, "", "?dia=2027-03-10", "?dia=%ff", "?dia"), []string{http.MethodGet}
	}
	return umDe(t, "/", "/"+letras(t, 9), "/"+letras(t, 9)+"/"+solto, "/reservas/", "/reservas/"+solto+"/"+solto, "/salas", "/salas/"+solto,
		"/salas/"+solto+"/livres/", "/salas/"+solto+"/"+letras(t, 9), "/saude/"+solto, "/RESERVAS", "/saude%20", "/%ff"), nil
}

// sortearCorpo devolve de 0 a 8 KB, muitas vezes na beira dos 4 KB: um pedido certo completado com espaços, ou lixo.
func sortearCorpo(t *testing.T) string {
	t.Helper()
	tamanho := umDe(t, 0, 1, quatroKB-1, quatroKB, quatroKB+1, 2*quatroKB, entre(t, 0, 2*quatroKB), entre(t, 0, 2*quatroKB))
	recheio := strings.Repeat(umDe(t, " ", "a", "\x00", "\xff", "[", `{"sala":`), tamanho)[:tamanho]
	if certo := umDe(t, corpoChave, "null", "[]", "{}"); len(certo) <= tamanho && sortear(t, 2) == 0 {
		return certo + strings.Repeat(" ", tamanho-len(certo))
	}
	return recheio
}
