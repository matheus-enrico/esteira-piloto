package rotas

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func buscar(t *testing.T, app http.Handler, texto string) (int, string, []recadoTeste) {
	t.Helper()
	resposta := pedir(t, app, http.MethodGet, "/recados?busca="+url.QueryEscape(texto), nil)
	var lista []recadoTeste
	if err := json.Unmarshal(resposta.Body.Bytes(), &lista); err != nil {
		t.Fatalf("busca não devolveu lista JSON: %q", resposta.Body)
	}
	return resposta.Code, strings.TrimSpace(resposta.Body.String()), lista
}

func textos(lista []recadoTeste) []string {
	saida := make([]string, 0, len(lista))
	for _, recado := range lista {
		saida = append(saida, recado.Texto)
	}
	return saida
}

func TestBuscaDevolveSoOsQueContemOTextoDoMaisNovoParaOMaisAntigo(t *testing.T) {
	app := novaAplicacao()
	gravar(t, app, `{"texto": "Comprar pão"}`)
	gravar(t, app, `{"texto": "Pagar luz"}`)
	gravar(t, app, `{"texto": "Pão de queijo"}`)

	codigo, _, lista := buscar(t, app, "pão")

	if codigo != http.StatusOK {
		t.Fatalf("esperava 200, veio %d", codigo)
	}
	if got := strings.Join(textos(lista), "|"); got != "Pão de queijo|Comprar pão" {
		t.Fatalf("busca por pão: esperava [Pão de queijo Comprar pão], veio %q", got)
	}
	if lista[0].ID != 3 || lista[1].ID != 1 || lista[0].CriadoEm == "" {
		t.Fatalf("recados com id ou data errados: %+v", lista)
	}
}

func TestBuscaSemResultadoDevolveListaVaziaCom200(t *testing.T) {
	app := novaAplicacao()
	gravar(t, app, `{"texto": "Comprar pão"}`)

	codigo, corpo, _ := buscar(t, app, "xyz")

	if codigo != http.StatusOK || corpo != `[]` {
		t.Fatalf("esperava 200 e [], veio %d e %s", codigo, corpo)
	}
}

func TestBuscaIgnoraMaiusculasMasNaoAcentos(t *testing.T) {
	app := novaAplicacao()
	gravar(t, app, `{"texto": "Comprar pão"}`)
	gravar(t, app, `{"texto": "Pão de queijo"}`)

	casos := []struct {
		busca, esperado string
	}{
		{"PÃO", "Pão de queijo|Comprar pão"},
		{"queijo", "Pão de queijo"},
		{"pao", ""},
	}
	for _, caso := range casos {
		t.Run(caso.busca, func(t *testing.T) {
			_, _, lista := buscar(t, app, caso.busca)
			if got := strings.Join(textos(lista), "|"); got != caso.esperado {
				t.Fatalf("busca por %q: esperava %q, veio %q", caso.busca, caso.esperado, got)
			}
		})
	}
}

func TestSemBuscaOuBuscaVaziaListaTudoComoAntes(t *testing.T) {
	app := novaAplicacao()
	gravar(t, app, `{"texto": "Comprar pão"}`)
	gravar(t, app, `{"texto": "Pagar luz"}`)

	if got := strings.Join(textos(listar(t, app)), "|"); got != "Pagar luz|Comprar pão" {
		t.Fatalf("sem busca: esperava a lista inteira, veio %q", got)
	}
	if _, _, lista := buscar(t, app, ""); strings.Join(textos(lista), "|") != "Pagar luz|Comprar pão" {
		t.Fatalf("busca vazia: esperava a lista inteira, veio %+v", lista)
	}
}
