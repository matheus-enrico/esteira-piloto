package rotas

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// limiteMural vem da issue #33 e de docs/DECISOES.md, escrito à mão de propósito.
const limiteMural = 10000

func encherMural(t *testing.T, app http.Handler, quantos int) {
	t.Helper()
	for i := range quantos {
		if resposta := gravar(t, app, `{"texto": "recado"}`); resposta.Code != http.StatusCreated {
			t.Fatalf("recado %d: esperava 201, veio %d: %s", i+1, resposta.Code, resposta.Body)
		}
	}
}

func contarRecados(t *testing.T, app http.Handler) int {
	t.Helper()
	resposta := pedir(t, app, http.MethodGet, "/recados", nil)
	var lista []recadoTeste
	if err := json.Unmarshal(resposta.Body.Bytes(), &lista); err != nil {
		t.Fatalf("lista não é JSON: %v", err)
	}
	return len(lista)
}

func TestMuralCheioRecusaRecadoNovoCom507ENaoGrava(t *testing.T) {
	app := novaAplicacao()
	encherMural(t, app, limiteMural)

	resposta := gravar(t, app, `{"texto": "o que passa do limite"}`)

	if resposta.Code != http.StatusInsufficientStorage {
		t.Fatalf("esperava 507, veio %d: %s", resposta.Code, resposta.Body)
	}
	var erro struct {
		Erro string `json:"erro"`
	}
	if err := json.Unmarshal(resposta.Body.Bytes(), &erro); err != nil {
		t.Fatalf("resposta não é JSON: %v", err)
	}
	if erro.Erro != "mural cheio: o limite é 10000 recados" {
		t.Fatalf("erro inesperado: %q", erro.Erro)
	}
	if total := contarRecados(t, app); total != limiteMural {
		t.Fatalf("esperava %d recados, veio %d", limiteMural, total)
	}
}

func TestPedidosSimultaneosPertoDoLimiteNaoPassamDeleNemRepetemId(t *testing.T) {
	app := novaAplicacao()
	encherMural(t, app, limiteMural-10)

	const pedidos = 50
	respostas := make([]*httptest.ResponseRecorder, pedidos)
	var grupo sync.WaitGroup
	for i := range pedidos {
		grupo.Go(func() { respostas[i] = gravar(t, app, `{"texto": "ao mesmo tempo"}`) })
	}
	grupo.Wait()

	ids := map[int64]bool{}
	cheios := 0
	for _, resposta := range respostas {
		switch resposta.Code {
		case http.StatusCreated:
			recado := lerRecado(t, resposta)
			if ids[recado.ID] {
				t.Fatalf("id repetido: %d", recado.ID)
			}
			ids[recado.ID] = true
		case http.StatusInsufficientStorage:
			cheios++
		default:
			t.Fatalf("resposta inesperada %d: %s", resposta.Code, resposta.Body)
		}
	}
	if len(ids) != 10 || cheios != 40 {
		t.Fatalf("esperava 10 gravados e 40 recusados, veio %d e %d", len(ids), cheios)
	}
	if total := contarRecados(t, app); total != limiteMural {
		t.Fatalf("esperava %d recados, veio %d", limiteMural, total)
	}
}
