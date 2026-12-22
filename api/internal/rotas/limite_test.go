package rotas

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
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

func conferirMuralCheio(t *testing.T, resposta *httptest.ResponseRecorder) {
	t.Helper()
	if resposta.Code != http.StatusInsufficientStorage {
		t.Fatalf("esperava 507, veio %d: %s", resposta.Code, resposta.Body)
	}
	if erro := lerErro(t, resposta); erro != "mural cheio: o limite é 10000 recados" {
		t.Fatalf("erro inesperado: %q", erro)
	}
}

func TestRecadosInvalidosNaoGastamVagaDoLimiteEDecimoMilesimoEntraCom201(t *testing.T) {
	app := novaAplicacao()
	encherMural(t, app, limiteMural-1)

	invalidos := []struct {
		nome, corpo string
		codigo      int
	}{
		{"texto ausente", `{}`, http.StatusBadRequest},
		{"texto vazio", `{"texto": ""}`, http.StatusBadRequest},
		{"só espaços", `{"texto": "   "}`, http.StatusBadRequest},
		{"acima de 280 caracteres", `{"texto": "` + strings.Repeat("a", 281) + `"}`, http.StatusBadRequest},
		{"texto nulo", `{"texto": null}`, http.StatusBadRequest},
		{"corpo não JSON", `nao-json`, http.StatusBadRequest},
		{"corpo acima de 16 KB", `{"texto": "ok", "sobra": "` + strings.Repeat("a", 17*1024) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, caso := range invalidos {
		t.Run(caso.nome, func(t *testing.T) {
			resposta := gravar(t, app, caso.corpo)
			if resposta.Code != caso.codigo {
				t.Fatalf("esperava %d, veio %d: %s", caso.codigo, resposta.Code, resposta.Body)
			}
			if erro := lerErro(t, resposta); erro == "" {
				t.Fatal("esperava mensagem no campo erro")
			}
		})
	}

	ultimo := lerRecado(t, gravar(t, app, `{"texto": "último do limite"}`))
	if ultimo.ID != limiteMural || ultimo.Texto != "último do limite" {
		t.Fatalf("décimo milésimo recado inesperado: %+v", ultimo)
	}
	if _, err := time.Parse(time.RFC3339Nano, ultimo.CriadoEm); err != nil || !strings.HasSuffix(ultimo.CriadoEm, "Z") {
		t.Fatalf("criadoEm inválido no décimo milésimo recado: %q", ultimo.CriadoEm)
	}
	conferirMuralCheio(t, gravar(t, app, `{"texto": "passou do limite"}`))
}

func conferirBuscaUnica(t *testing.T, app http.Handler, termo string, esperado recadoTeste) {
	t.Helper()
	codigo, _, achados := buscar(t, app, termo)
	if codigo != http.StatusOK || len(achados) != 1 || achados[0] != esperado {
		t.Fatalf("busca %q: esperava 200 e [%+v], veio %d e %+v", termo, esperado, codigo, achados)
	}
}

func TestMuralCheioPreservaRecadosExistentesEMantemListagemEBusca(t *testing.T) {
	app := novaAplicacao()
	primeiro := lerRecado(t, gravar(t, app, `{"texto": "primeiro do mural"}`))
	encherMural(t, app, limiteMural-2)
	ultimo := lerRecado(t, gravar(t, app, `{"texto": "último do mural"}`))

	conferirMuralCheio(t, gravar(t, app, `{"texto": "barrado 1"}`))
	conferirMuralCheio(t, gravar(t, app, `{"texto": "barrado 2"}`))

	lista := listar(t, app)
	if len(lista) != limiteMural || lista[0] != ultimo || lista[limiteMural-1] != primeiro {
		t.Fatalf("mural cheio alterou recados: total=%d, topo=%+v, fundo=%+v", len(lista), lista[0], lista[len(lista)-1])
	}
	if codigo, corpo, _ := buscar(t, app, "barrado"); codigo != http.StatusOK || corpo != `[]` {
		t.Fatalf("recado barrado apareceu na busca: %d %s", codigo, corpo)
	}
	conferirBuscaUnica(t, app, "primeiro do mural", primeiro)
	conferirBuscaUnica(t, app, "último do mural", ultimo)
}

func TestPedidosInvalidosComMuralCheioNaoAlteramOsRecados(t *testing.T) {
	app := novaAplicacao()
	primeiro := lerRecado(t, gravar(t, app, `{"texto": "primeiro guardado"}`))
	encherMural(t, app, limiteMural-2)
	ultimo := lerRecado(t, gravar(t, app, `{"texto": "último guardado"}`))

	casos := []struct {
		nome, corpo string
		codigo      int
	}{
		{"texto vazio", `{"texto": ""}`, http.StatusBadRequest},
		{"acima de 280 caracteres", `{"texto": "` + strings.Repeat("é", 281) + `"}`, http.StatusBadRequest},
		{"texto nulo", `{"texto": null}`, http.StatusBadRequest},
		{"corpo não JSON", `nao-json`, http.StatusBadRequest},
		{"corpo acima de 16 KB", `{"texto": "ok", "sobra": "` + strings.Repeat("a", 17*1024) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			resposta := gravar(t, app, caso.corpo)
			if resposta.Code != caso.codigo {
				t.Fatalf("esperava %d, veio %d: %s", caso.codigo, resposta.Code, resposta.Body)
			}
			if erro := lerErro(t, resposta); erro == "" {
				t.Fatal("esperava mensagem no campo erro")
			}
		})
	}

	lista := listar(t, app)
	if len(lista) != limiteMural || lista[0] != ultimo || lista[limiteMural-1] != primeiro {
		t.Fatalf("pedidos inválidos alteraram o mural cheio: total=%d", len(lista))
	}
}

func TestPedidosSimultaneosNoLimiteComLeiturasGarantemIdsE507EmJSON(t *testing.T) {
	const vagas = 10
	const gravacoes = 40
	const leituras = 10
	app := novaAplicacao()
	encherMural(t, app, limiteMural-vagas)

	respostas := make([]*httptest.ResponseRecorder, gravacoes)
	var grupo sync.WaitGroup
	for i := range gravacoes {
		grupo.Go(func() { respostas[i] = gravar(t, app, `{"texto": "concorrente"}`) })
	}
	for range leituras {
		grupo.Go(func() {
			if resp := pedir(t, app, http.MethodGet, "/recados", nil); resp.Code != http.StatusOK {
				t.Errorf("listagem concorrente: esperava 200, veio %d", resp.Code)
			}
		})
		grupo.Go(func() {
			if codigo, _, _ := buscar(t, app, "concorrente"); codigo != http.StatusOK {
				t.Errorf("busca concorrente: esperava 200, veio %d", codigo)
			}
		})
	}
	grupo.Wait()

	conferirRespostasSimultaneasNoLimite(t, respostas)
	conferirListaCheiaEmOrdemDecrescente(t, listar(t, app))
}

func conferirRespostasSimultaneasNoLimite(t *testing.T, respostas []*httptest.ResponseRecorder) {
	t.Helper()
	ids := map[int64]bool{}
	cheios := 0
	for _, resposta := range respostas {
		if resposta.Code == http.StatusCreated {
			recado := lerRecado(t, resposta)
			if recado.ID < limiteMural-9 || recado.ID > limiteMural || ids[recado.ID] {
				t.Fatalf("id fora da faixa [%d,%d] ou repetido: %d", limiteMural-9, limiteMural, recado.ID)
			}
			ids[recado.ID] = true
			continue
		}
		conferirMuralCheio(t, resposta)
		cheios++
	}
	if len(ids) != 10 || cheios != 30 {
		t.Fatalf("esperava 10 gravados e 30 recusados, veio %d e %d", len(ids), cheios)
	}
}

func conferirListaCheiaEmOrdemDecrescente(t *testing.T, lista []recadoTeste) {
	t.Helper()
	if len(lista) != limiteMural {
		t.Fatalf("esperava %d recados, veio %d", limiteMural, len(lista))
	}
	for i, recado := range lista {
		esperado := int64(limiteMural - i)
		if recado.ID != esperado {
			t.Fatalf("posição %d: esperava id %d, veio %d", i, esperado, recado.ID)
		}
	}
}
