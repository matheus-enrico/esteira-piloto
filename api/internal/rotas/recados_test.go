package rotas

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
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
	if tipo := resposta.Header().Get("Content-Type"); tipo != "application/json" {
		t.Fatalf("esperava Content-Type de JSON no erro, veio %q", tipo)
	}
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
		{"texto nulo", `{"texto": null}`, "texto: deve ser um texto, entre aspas"},
		{"texto nulo com espaços", "{\n \"texto\" : \t null \n}", "texto: deve ser um texto, entre aspas"},
		{"texto nulo com outro campo", `{"outro": 1, "texto": null}`, "texto: deve ser um texto, entre aspas"},
		{"texto válido seguido de nulo", `{"texto": "Comprar pão", "texto": null}`, "texto: deve ser um texto, entre aspas"},
		{"texto nulo com lixo depois do JSON", `{"texto": null} lixo`, "corpo do pedido deve ser JSON"},
		{"texto vazio", `{"texto": ""}`, "texto: escreva o recado"},
		{"só espaços", `{"texto": "  \t\n "}`, "texto: escreva o recado"},
		{"acima de 280 caracteres", `{"texto": "` + strings.Repeat("é", 281) + `"}`, "texto: use no máximo 280 caracteres"},
		{"corpo que não é JSON", `texto`, "corpo do pedido deve ser JSON"},
		{"corpo número", `123`, "corpo do pedido deve ser JSON"},
		{"corpo texto solto", `"Comprar pão"`, "corpo do pedido deve ser JSON"},
		{"corpo lista", `[]`, "corpo do pedido deve ser JSON"},
		{"corpo booleano", `true`, "corpo do pedido deve ser JSON"},
		{"corpo nulo", `null`, "texto: escreva o recado"},
		{"texto que é número", `{"texto": 123}`, "texto: deve ser um texto, entre aspas"},
		{"texto que é zero", `{"texto": 0}`, "texto: deve ser um texto, entre aspas"},
		{"texto que é decimal", `{"texto": 1.5}`, "texto: deve ser um texto, entre aspas"},
		{"texto que é booleano", `{"texto": true}`, "texto: deve ser um texto, entre aspas"},
		{"texto que é lista", `{"texto": ["a"]}`, "texto: deve ser um texto, entre aspas"},
		{"texto que é lista vazia", `{"texto": []}`, "texto: deve ser um texto, entre aspas"},
		{"texto que é objeto", `{"texto": {"a": 1}}`, "texto: deve ser um texto, entre aspas"},
		{"texto que é objeto vazio", `{"texto": {}}`, "texto: deve ser um texto, entre aspas"},
		{"texto inválido com outro campo", `{"outro": 1, "texto": false}`, "texto: deve ser um texto, entre aspas"},
		{"texto número seguido de texto válido", `{"texto": 123, "texto": "Comprar pão"}`, "texto: deve ser um texto, entre aspas"},
		{"texto válido seguido de número", `{"texto": "Comprar pão", "texto": 123}`, "texto: deve ser um texto, entre aspas"},
		{"texto número com lixo depois do JSON", `{"texto": 123} lixo`, "corpo do pedido deve ser JSON"},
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

func TestRecusaCorpoInvalidoSemGravarNemGastarId(t *testing.T) {
	casos := []struct {
		nome, corpo string
	}{
		{"corpo vazio", ""},
		{"texto com tipo errado", `{"texto": 123}`},
		{"JSON que não é objeto", `[]`},
		{"lixo depois do JSON", `{"texto": "Comprar pão"} lixo`},
		{"dois JSONs no mesmo corpo", `{"texto": "um"}{"texto": "dois"}`},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			app := novaAplicacao()

			resposta := gravar(t, app, caso.corpo)

			if resposta.Code != http.StatusBadRequest {
				t.Fatalf("esperava 400, veio %d: %s", resposta.Code, resposta.Body)
			}
			if erro := lerErro(t, resposta); erro == "" {
				t.Fatal("esperava mensagem no campo erro")
			}
			if lista := listar(t, app); len(lista) != 0 {
				t.Fatalf("nada devia ser gravado, a lista tem %+v", lista)
			}
			if recado := lerRecado(t, gravar(t, app, `{"texto": "válido"}`)); recado.ID != 1 {
				t.Fatalf("o pedido inválido não devia gastar id: veio %+v", recado)
			}
		})
	}
}

func TestAceitaCorpoComExatamente16KB(t *testing.T) {
	const limite = 16 * 1024
	prefixo := `{"texto":"ok","p":"`
	sufixo := `"}`
	app := novaAplicacao()
	corpo := prefixo + strings.Repeat("a", limite-len(prefixo)-len(sufixo)) + sufixo

	recado := lerRecado(t, gravar(t, app, corpo))

	if recado.Texto != "ok" {
		t.Fatalf("texto inesperado: %q", recado.Texto)
	}
	if lista := listar(t, app); len(lista) != 1 || lista[0] != recado {
		t.Fatalf("lista inesperada: %+v", lista)
	}
}

func TestRecusaCorpoAcimaDe16KBEmBordaEEspacos(t *testing.T) {
	const limite = 16 * 1024
	prefixo := `{"texto":"ok","p":"`
	sufixo := `"}`
	recusados := []struct {
		nome, corpo string
	}{
		{"16 KB mais 1 byte", prefixo + strings.Repeat("a", limite+1-len(prefixo)-len(sufixo)) + sufixo},
		{"17 KB com espaços após o JSON", `{"texto": "Comprar pão"}` + strings.Repeat(" ", 17*1024)},
		{"17 KB com texto que não é texto", `{"texto": 123, "p": "` + strings.Repeat("a", 17*1024) + `"}`},
	}
	for _, caso := range recusados {
		t.Run(caso.nome, func(t *testing.T) {
			app := novaAplicacao()

			resposta := gravar(t, app, caso.corpo)

			if resposta.Code != http.StatusRequestEntityTooLarge {
				t.Fatalf("esperava 413, veio %d: %s", resposta.Code, resposta.Body)
			}
			if erro := lerErro(t, resposta); erro == "" {
				t.Fatal("esperava mensagem no campo erro")
			}
			if lista := listar(t, app); len(lista) != 0 {
				t.Fatalf("nada devia ser gravado, a lista tem %+v", lista)
			}
			if recado := lerRecado(t, gravar(t, app, `{"texto": "válido"}`)); recado.ID != 1 {
				t.Fatalf("o pedido recusado não devia gastar id: veio %+v", recado)
			}
		})
	}
}

func TestAceitaRecadosRepetidosEListaNaOrdem(t *testing.T) {
	app := novaAplicacao()

	primeiro := lerRecado(t, gravar(t, app, `{"texto": "Comprar pão"}`))
	segundo := lerRecado(t, gravar(t, app, `{"texto": "Comprar pão"}`))

	if primeiro.ID != 1 || segundo.ID != 2 {
		t.Fatalf("ids inesperados: %+v, %+v", primeiro, segundo)
	}
	lista := listar(t, app)
	if len(lista) != 2 || lista[0] != segundo || lista[1] != primeiro {
		t.Fatalf("lista inesperada: %+v", lista)
	}
}

func TestLimitesDeTextoComEmojisEEspacoUnicode(t *testing.T) {
	t.Run("aceita 280 emojis", func(t *testing.T) {
		texto := strings.Repeat("😀", 280)
		recado := lerRecado(t, gravar(t, novaAplicacao(), `{"texto": "`+texto+`"}`))
		if recado.Texto != texto {
			t.Fatalf("texto gravado diferente do enviado: %d caracteres", len([]rune(recado.Texto)))
		}
	})

	recusados := []struct {
		nome, corpo string
	}{
		{"281 emojis", `{"texto": "` + strings.Repeat("😀", 281) + `"}`},
		{"espaço unicode", `{"texto": "\u00a0"}`},
	}
	for _, caso := range recusados {
		t.Run("recusa "+caso.nome, func(t *testing.T) {
			app := novaAplicacao()
			resposta := gravar(t, app, caso.corpo)
			if resposta.Code != http.StatusBadRequest {
				t.Fatalf("esperava 400, veio %d: %s", resposta.Code, resposta.Body)
			}
			if erro := lerErro(t, resposta); erro == "" {
				t.Fatal("esperava mensagem no campo erro")
			}
			if lista := listar(t, app); len(lista) != 0 {
				t.Fatalf("nada devia ser gravado, a lista tem %+v", lista)
			}
		})
	}
}

func TestRotaEMetodoInexistentesSaoRecusados(t *testing.T) {
	app := novaAplicacao()
	if resp := pedir(t, app, http.MethodGet, "/nao-existe", nil); resp.Code != http.StatusNotFound {
		t.Fatalf("esperava 404 para rota inexistente, veio %d", resp.Code)
	}
	if resp := pedir(t, app, http.MethodDelete, "/recados", nil); resp.Code != http.StatusMethodNotAllowed {
		t.Fatalf("esperava 405 para método não suportado, veio %d", resp.Code)
	}
}

func TestRecusaCorpoQueFalhaNoMeioDaLeituraSemGravar(t *testing.T) {
	app := novaAplicacao()
	corpo := io.MultiReader(strings.NewReader(`{"texto": "Comprar pão"}`), iotest.ErrReader(io.ErrUnexpectedEOF))

	resposta := pedir(t, app, http.MethodPost, "/recados", corpo)

	if resposta.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, veio %d: %s", resposta.Code, resposta.Body)
	}
	if erro := lerErro(t, resposta); erro == "" {
		t.Fatal("esperava mensagem no campo erro")
	}
	if lista := listar(t, app); len(lista) != 0 {
		t.Fatalf("nada devia ser gravado, a lista tem %+v", lista)
	}
}

func TestAceitaTextoComPalavraNullOuNumeroEntreAspas(t *testing.T) {
	for _, texto := range []string{"null", "123"} {
		t.Run(texto, func(t *testing.T) {
			recado := lerRecado(t, gravar(t, novaAplicacao(), `{"texto": "`+texto+`"}`))
			if recado.Texto != texto {
				t.Fatalf("esperava texto %q, veio %q", texto, recado.Texto)
			}
		})
	}
}
