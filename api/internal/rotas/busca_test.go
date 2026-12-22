package rotas

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"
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

func TestBuscaEmMuralVazioDevolveListaVaziaCom200(t *testing.T) {
	app := novaAplicacao()

	for _, termo := range []string{"pão", ""} {
		codigo, corpo, _ := buscar(t, app, termo)
		if codigo != http.StatusOK || corpo != `[]` {
			t.Fatalf("busca %q em mural vazio: esperava 200 e [], veio %d e %s", termo, codigo, corpo)
		}
	}
}

func TestBuscaComRecadosRepetidosDevolveTodosNaOrdemSemAlterarLista(t *testing.T) {
	app := novaAplicacao()
	primeiro := lerRecado(t, gravar(t, app, `{"texto": "Comprar pão"}`))
	segundo := lerRecado(t, gravar(t, app, `{"texto": "Pagar luz"}`))
	terceiro := lerRecado(t, gravar(t, app, `{"texto": "Comprar pão"}`))

	codigo, _, achados := buscar(t, app, "pão")

	if codigo != http.StatusOK {
		t.Fatalf("esperava 200, veio %d", codigo)
	}
	if len(achados) != 2 || achados[0] != terceiro || achados[1] != primeiro {
		t.Fatalf("esperava [%+v %+v], veio %+v", terceiro, primeiro, achados)
	}
	completa := listar(t, app)
	if len(completa) != 3 || completa[0] != terceiro || completa[1] != segundo || completa[2] != primeiro {
		t.Fatalf("lista alterada depois da busca: %+v", completa)
	}
}

func TestBuscaComAcentosMaiusculasFrasesEEmoji(t *testing.T) {
	app := novaAplicacao()
	gravar(t, app, `{"texto": "AÇÚCAR E CAFÉ"}`)
	gravar(t, app, `{"texto": "Pãozinho de queijo"}`)
	gravar(t, app, `{"texto": "Tomar ☕ agora"}`)

	casos := []struct {
		nome, busca, esperado string
	}{
		{"minúscula acentuada acha maiúscula acentuada", "açúcar", "AÇÚCAR E CAFÉ"},
		{"sem acento não acha maiúscula acentuada", "acucar", ""},
		{"trecho dentro de palavra", "pão", "Pãozinho de queijo"},
		{"frase com espaço", "de queijo", "Pãozinho de queijo"},
		{"só espaços que não existem", "   ", ""},
		{"emoji", "☕", "Tomar ☕ agora"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			codigo, corpo, lista := buscar(t, app, caso.busca)
			if codigo != http.StatusOK {
				t.Fatalf("esperava 200, veio %d", codigo)
			}
			if got := strings.Join(textos(lista), "|"); got != caso.esperado {
				t.Fatalf("busca %q: esperava %q, veio %q (corpo %s)", caso.busca, caso.esperado, got, corpo)
			}
		})
	}
}

func TestBuscaTrataCaracteresEspeciaisComoTextoLiteral(t *testing.T) {
	app := novaAplicacao()
	gravar(t, app, `{"texto": "Comprar pão"}`)
	gravar(t, app, `{"texto": "Promoção 50% (.*) [a-z] & ="}`)

	casos := []struct {
		nome, busca, esperado string
	}{
		{"metacaractere de regex", ".*", "Promoção 50% (.*) [a-z] & ="},
		{"classe de regex", "[a-z]", "Promoção 50% (.*) [a-z] & ="},
		{"curinga SQL", "%", "Promoção 50% (.*) [a-z] & ="},
		{"e comercial e igual", "& =", "Promoção 50% (.*) [a-z] & ="},
		{"regex que não existe literalmente", "^Comprar$", ""},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			codigo, _, lista := buscar(t, app, caso.busca)
			if codigo != http.StatusOK {
				t.Fatalf("esperava 200, veio %d", codigo)
			}
			if got := strings.Join(textos(lista), "|"); got != caso.esperado {
				t.Fatalf("busca %q: esperava %q, veio %q", caso.busca, caso.esperado, got)
			}
		})
	}
}

func TestBuscaNoLimiteDe280CaracteresEAcimaDele(t *testing.T) {
	app := novaAplicacao()
	noLimite := strings.Repeat("a", 277) + "pão"
	gravado := lerRecado(t, gravar(t, app, `{"texto": "`+noLimite+`"}`))

	if codigo, _, lista := buscar(t, app, "pão"); codigo != http.StatusOK || len(lista) != 1 || lista[0] != gravado {
		t.Fatalf("busca no fim de 280 caracteres: código %d, lista %+v", codigo, lista)
	}
	if codigo, _, lista := buscar(t, app, noLimite); codigo != http.StatusOK || len(lista) != 1 || lista[0] != gravado {
		t.Fatalf("busca pelo texto inteiro de 280 caracteres: código %d, lista %+v", codigo, lista)
	}
	if codigo, corpo, _ := buscar(t, app, strings.Repeat("a", 281)); codigo != http.StatusOK || corpo != `[]` {
		t.Fatalf("busca acima de 280 caracteres: esperava 200 e [], veio %d e %s", codigo, corpo)
	}
}

func TestParametrosDeConsultaNaBusca(t *testing.T) {
	app := novaAplicacao()
	gravar(t, app, `{"texto": "Comprar pão"}`)
	gravar(t, app, `{"texto": "Pagar luz"}`)

	casos := []struct {
		nome, caminho, esperado string
	}{
		{"outro parâmetro sem busca lista tudo", "/recados?outro=xyz", "Pagar luz|Comprar pão"},
		{"busca sem sinal de igual lista tudo", "/recados?busca", "Pagar luz|Comprar pão"},
		{"busca acompanhada de outro parâmetro", "/recados?busca=" + url.QueryEscape("pão") + "&outro=luz", "Comprar pão"},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			resposta := pedir(t, app, http.MethodGet, caso.caminho, nil)
			if resposta.Code != http.StatusOK {
				t.Fatalf("esperava 200, veio %d: %s", resposta.Code, resposta.Body)
			}
			var lista []recadoTeste
			if err := json.Unmarshal(resposta.Body.Bytes(), &lista); err != nil {
				t.Fatalf("resposta não é lista JSON: %q", resposta.Body)
			}
			if got := strings.Join(textos(lista), "|"); got != caso.esperado {
				t.Fatalf("%s: esperava %q, veio %q", caso.caminho, caso.esperado, got)
			}
		})
	}
}

func TestBuscaAoMesmoTempoQueGravacoes(t *testing.T) {
	const total = 100
	app := novaAplicacao()
	var grupo sync.WaitGroup
	for range total {
		grupo.Go(func() {
			if resposta := gravar(t, app, `{"texto": "Comprar pão"}`); resposta.Code != http.StatusCreated {
				t.Errorf("esperava 201, veio %d", resposta.Code)
			}
		})
		grupo.Go(func() {
			if codigo, _, _ := buscar(t, app, "pão"); codigo != http.StatusOK {
				t.Errorf("busca concorrente: esperava 200, veio %d", codigo)
			}
		})
	}
	grupo.Wait()

	if _, _, lista := buscar(t, app, "pão"); len(lista) != total {
		t.Fatalf("esperava %d recados na busca final, vieram %d", total, len(lista))
	}
}
