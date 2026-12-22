package rotas

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"app/internal/dados"
	"app/internal/negocio"
)

type recadoTeste struct {
	ID       int64  `json:"id"`
	Texto    string `json:"texto"`
	CriadoEm string `json:"criadoEm"`
}

func novaAplicacao() http.Handler {
	return Novas(negocio.NovoServico(dados.NovaMemoria()))
}

func pedir(t *testing.T, app http.Handler, metodo, caminho string, corpo io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	resposta := httptest.NewRecorder()
	app.ServeHTTP(resposta, httptest.NewRequestWithContext(t.Context(), metodo, caminho, corpo))
	return resposta
}

func gravar(t *testing.T, app http.Handler, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	return pedir(t, app, http.MethodPost, "/recados", strings.NewReader(corpo))
}

func lerRecado(t *testing.T, resposta *httptest.ResponseRecorder) recadoTeste {
	t.Helper()
	if resposta.Code != http.StatusCreated {
		t.Fatalf("esperava 201, veio %d: %s", resposta.Code, resposta.Body)
	}
	var recado recadoTeste
	if err := json.Unmarshal(resposta.Body.Bytes(), &recado); err != nil {
		t.Fatalf("resposta não é JSON: %v", err)
	}
	return recado
}

func TestGravaRecadoERespondeComIdTextoEData(t *testing.T) {
	app := novaAplicacao()
	antes := time.Now().UTC().Add(-time.Second)

	recado := lerRecado(t, gravar(t, app, `{"texto": "Comprar pão"}`))

	if recado.ID != 1 || recado.Texto != "Comprar pão" {
		t.Fatalf("recado inesperado: %+v", recado)
	}
	criadoEm, err := time.Parse(time.RFC3339Nano, recado.CriadoEm)
	if err != nil || !strings.HasSuffix(recado.CriadoEm, "Z") {
		t.Fatalf("criadoEm não está em UTC ISO 8601: %q", recado.CriadoEm)
	}
	if criadoEm.Before(antes) || criadoEm.After(time.Now().UTC().Add(time.Second)) {
		t.Fatalf("criadoEm fora da hora do pedido: %s", criadoEm)
	}
	if segundo := lerRecado(t, gravar(t, app, `{"texto": "Pagar luz"}`)); segundo.ID != 2 {
		t.Fatalf("esperava id 2 no segundo recado, veio %+v", segundo)
	}
}

func listar(t *testing.T, app http.Handler) []recadoTeste {
	t.Helper()
	resposta := pedir(t, app, http.MethodGet, "/recados", nil)
	if resposta.Code != http.StatusOK {
		t.Fatalf("lista: esperava 200, veio %d: %s", resposta.Code, resposta.Body)
	}
	var lista []recadoTeste
	if err := json.Unmarshal(resposta.Body.Bytes(), &lista); err != nil {
		t.Fatalf("lista não é JSON: %v", err)
	}
	return lista
}

func lerErro(t *testing.T, resposta *httptest.ResponseRecorder) string {
	t.Helper()
	var corpo struct {
		Erro string `json:"erro"`
	}
	if err := json.Unmarshal(resposta.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("erro não veio em JSON: %q", resposta.Body)
	}
	return corpo.Erro
}

func TestRecusaTextoInvalidoSemGravarNemGastarId(t *testing.T) {
	casos := []struct {
		nome, corpo, erro string
	}{
		{"texto ausente", `{}`, "texto: escreva o recado"},
		{"texto nulo", `{"texto": null}`, "texto: escreva o recado"},
		{"texto vazio", `{"texto": ""}`, "texto: escreva o recado"},
		{"só espaços", `{"texto": "  \t\n "}`, "texto: escreva o recado"},
		{"acima de 280 caracteres", `{"texto": "` + strings.Repeat("é", 281) + `"}`, "texto: use no máximo 280 caracteres"},
		{"corpo que não é JSON", `texto`, "corpo do pedido deve ser JSON"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			app := novaAplicacao()

			resposta := gravar(t, app, caso.corpo)

			if resposta.Code != http.StatusBadRequest {
				t.Fatalf("esperava 400, veio %d: %s", resposta.Code, resposta.Body)
			}
			if erro := lerErro(t, resposta); erro != caso.erro {
				t.Fatalf("erro esperado %q, veio %q", caso.erro, erro)
			}
			if lista := listar(t, app); len(lista) != 0 {
				t.Fatalf("nada devia ser gravado, a lista tem %+v", lista)
			}
			if recado := lerRecado(t, gravar(t, app, `{"texto": "válido"}`)); recado.ID != 1 {
				t.Fatalf("o recado inválido não devia gastar id: veio %+v", recado)
			}
		})
	}
}

func TestAceitaTextoComExatamente280Caracteres(t *testing.T) {
	texto := strings.Repeat("é", 280)

	if recado := lerRecado(t, gravar(t, novaAplicacao(), `{"texto": "`+texto+`"}`)); recado.Texto != texto {
		t.Fatalf("texto gravado diferente do enviado: %d caracteres", len([]rune(recado.Texto)))
	}
}

func TestListaVaziaSaiComoColchetes(t *testing.T) {
	resposta := pedir(t, novaAplicacao(), http.MethodGet, "/recados", nil)

	if resposta.Code != http.StatusOK {
		t.Fatalf("esperava 200, veio %d", resposta.Code)
	}
	if corpo := strings.TrimSpace(resposta.Body.String()); corpo != `[]` {
		t.Fatalf("esperava [], veio %s", corpo)
	}
}

func TestListaDoMaisNovoParaOMaisAntigo(t *testing.T) {
	app := novaAplicacao()
	gravar(t, app, `{"texto": "Comprar pão"}`)
	gravar(t, app, `{"texto": "Pagar luz"}`)

	lista := listar(t, app)

	if len(lista) != 2 || lista[0].ID != 2 || lista[0].Texto != "Pagar luz" || lista[1].ID != 1 || lista[1].Texto != "Comprar pão" {
		t.Fatalf("ordem inesperada: %+v", lista)
	}
	if lista[0].CriadoEm == "" || lista[1].CriadoEm == "" {
		t.Fatalf("criadoEm faltando: %+v", lista)
	}
}

func TestRecusaCorpoAcimaDe16KBSemGravar(t *testing.T) {
	app := novaAplicacao()
	// 17 KB de JSON válido: só o tamanho do corpo deve barrar o pedido.
	corpo := `{"texto": "Comprar pão", "sobra": "` + strings.Repeat("a", 17*1024) + `"}`

	resposta := gravar(t, app, corpo)

	if resposta.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("esperava 413, veio %d: %s", resposta.Code, resposta.Body)
	}
	if erro := lerErro(t, resposta); erro != "corpo do pedido: use no máximo 16 KB" {
		t.Fatalf("erro inesperado: %q", erro)
	}
	if lista := listar(t, app); len(lista) != 0 {
		t.Fatalf("nada devia ser gravado, a lista tem %d recados", len(lista))
	}
}

func TestGravacoesAoMesmoTempoNaoPerdemRecadosNemRepetemId(t *testing.T) {
	const total = 200
	app := novaAplicacao()
	var grupo sync.WaitGroup
	for range total {
		grupo.Go(func() {
			if resposta := gravar(t, app, `{"texto": "ao mesmo tempo"}`); resposta.Code != http.StatusCreated {
				t.Errorf("esperava 201, veio %d", resposta.Code)
			}
		})
		grupo.Go(func() { pedir(t, app, http.MethodGet, "/recados", nil) })
	}
	grupo.Wait()

	lista := listar(t, app)

	if len(lista) != total {
		t.Fatalf("esperava %d recados, vieram %d", total, len(lista))
	}
	vistos := map[int64]bool{}
	for _, recado := range lista {
		if vistos[recado.ID] || recado.ID < 1 || recado.ID > total {
			t.Fatalf("id repetido ou fora da faixa: %d", recado.ID)
		}
		vistos[recado.ID] = true
	}
}
