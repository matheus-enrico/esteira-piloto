package rotas_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"app/internal/dados/bancoteste"
)

type produto struct {
	ID         int64  `json:"id"`
	Nome       string `json:"nome"`
	Quantidade int    `json:"quantidade"`
}

func TestCriaProdutoEDevolveNaConsulta(t *testing.T) {
	app := aplicacao(t)

	codigo, corpo := pedir(t, app, http.MethodPost, "/produtos", `{"nome":"Caneta azul","quantidade":5}`)

	var criado produto
	if err := json.Unmarshal([]byte(corpo), &criado); err != nil || codigo != http.StatusCreated {
		t.Fatalf("esperava 201 com o produto, veio %d %s", codigo, corpo)
	}
	if criado.ID <= 0 || criado.Nome != "Caneta azul" || criado.Quantidade != 5 {
		t.Fatalf("veio %s", corpo)
	}
	codigo, consultado := pedir(t, app, http.MethodGet, fmt.Sprintf("/produtos/%d", criado.ID), "")
	if codigo != http.StatusOK || consultado != corpo {
		t.Fatalf("esperava 200 %s, veio %d %s", corpo, codigo, consultado)
	}
}

func TestRespondeNaoEncontradoParaProdutoQueNaoExiste(t *testing.T) {
	app := aplicacao(t)
	for _, id := range []string{"1", "0", "-1", "abc", "99999999999999999999"} {
		t.Run(id, func(t *testing.T) {
			codigo, corpo := pedir(t, app, http.MethodGet, "/produtos/"+id, "")
			if codigo != http.StatusNotFound || corpo != `{"erro":"produto não encontrado"}` {
				t.Fatalf("veio %d %s", codigo, corpo)
			}
		})
	}
}

func TestAceitaOsLimitesDoCadastro(t *testing.T) {
	app := aplicacao(t)
	for caso, corpo := range map[string]string{
		"nome de 1 letra e quantidade 0":          `{"nome":"é","quantidade":0}`,
		"nome de 100 letras e quantidade 1000000": `{"nome":"` + strings.Repeat("ç", 100) + `","quantidade":1000000}`,
	} {
		t.Run(caso, func(t *testing.T) {
			if codigo, resposta := pedir(t, app, http.MethodPost, "/produtos", corpo); codigo != http.StatusCreated {
				t.Fatalf("veio %d %s", codigo, resposta)
			}
		})
	}
}

func TestRecusaCadastroInvalido(t *testing.T) {
	const (
		erroNome       = `{"erro":"nome: informe de 1 a 100 letras"}`
		erroQuantidade = `{"erro":"quantidade: informe um número inteiro de 0 a 1000000"}`
		erroCorpo      = `{"erro":"corpo: envie um JSON com nome (texto) e quantidade (número inteiro)"}`
	)
	app := aplicacao(t)
	for caso, c := range map[string]struct{ corpo, erro string }{
		"nome vazio":                 {`{"nome":"","quantidade":1}`, erroNome},
		"nome só com espaços":        {`{"nome":"  ","quantidade":1}`, erroNome},
		"nome com caractere nulo":    {`{"nome":"a\u0000b","quantidade":1}`, erroNome},
		"nome de 101 letras":         {`{"nome":"` + strings.Repeat("ç", 101) + `","quantidade":1}`, erroNome},
		"sem nome":                   {`{"quantidade":1}`, erroNome},
		"quantidade negativa":        {`{"nome":"Caneta","quantidade":-1}`, erroQuantidade},
		"quantidade acima do limite": {`{"nome":"Caneta","quantidade":1000001}`, erroQuantidade},
		"sem quantidade":             {`{"nome":"Caneta"}`, erroQuantidade},
		"quantidade quebrada":        {`{"nome":"Caneta","quantidade":1.5}`, erroCorpo},
		"quantidade em texto":        {`{"nome":"Caneta","quantidade":"1"}`, erroCorpo},
		"corpo que não é JSON":       {`nome=Caneta`, erroCorpo},
		"corpo vazio":                {``, erroCorpo},
		"corpo grande demais":        {`{"nome":"` + strings.Repeat("a", 70000) + `","quantidade":1}`, erroCorpo},
	} {
		t.Run(caso, func(t *testing.T) {
			codigo, corpo := pedir(t, app, http.MethodPost, "/produtos", c.corpo)
			if codigo != http.StatusBadRequest || corpo != c.erro {
				t.Fatalf("esperava 400 %s, veio %d %s", c.erro, codigo, corpo)
			}
		})
	}
}

func TestNaoMostraOErroInternoQuandoOBancoCai(t *testing.T) {
	banco := bancoteste.Novo(t)
	app := montar(banco)
	_ = banco.Close()

	for _, p := range []struct{ metodo, caminho, corpo string }{
		{http.MethodGet, "/produtos/1", ""},
		{http.MethodPost, "/produtos", `{"nome":"Caneta","quantidade":1}`},
	} {
		codigo, corpo := pedir(t, app, p.metodo, p.caminho, p.corpo)
		if codigo != http.StatusInternalServerError || corpo != `{"erro":"erro interno"}` {
			t.Fatalf("%s: veio %d %s", p.metodo, codigo, corpo)
		}
	}
}
