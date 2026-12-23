package rotas_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
)

const erroInterno = `{"erro":"erro interno"}`

// Restrições que a aplicação não conhece: cada uma faz o banco responder um erro não previsto, com a linha no texto.
const restricoesDesconhecidas = `
ALTER TABLE reservas ADD CONSTRAINT sem_verde CHECK (sala <> 'verde');
CREATE UNIQUE INDEX uma_chave_na_amarela ON chaves (sala) WHERE sala = 'amarela';
INSERT INTO chaves (pessoa, chave, resumo, reserva_id, sala, periodo)
VALUES ('primeira', 'k', '', gen_random_uuid(), 'amarela', '[2027-03-10 09:00-05, 2027-03-10 10:00-05)');
CREATE TABLE presas (reserva uuid REFERENCES reservas (id));`

// cenarioDeFalha é a aplicação com um banco que falha, e uma porta direta para conferir o que ficou gravado.
type cenarioDeFalha struct {
	app           http.Handler
	intermediario *bancoteste.Intermediario
	direto        *sql.DB
	log           *bytes.Buffer
	separados     trechosSeparados
	historia      string // o caso atual inteiro
}

func TestFalhaSorteadaDoBancoNuncaRepeteReservaNemMostraSQLOuPessoa(t *testing.T) {
	log := gravarLog(t)
	intermediario := bancoteste.NovoIntermediario(t, bancoteste.Encaminha)
	c := &cenarioDeFalha{aplicacao(t, bancoteste.Abrir(t, intermediario.Endereco()), agoraPadrao),
		intermediario, conectar(t, intermediario.Direto()), log, trechosSeparados{}, ""}
	if _, err := c.direto.ExecContext(t.Context(), restricoesDesconhecidas); err != nil {
		t.Fatal(err)
	}
	caidas := 0
	for range 400 {
		c.historia = ""
		log.Reset()
		p := pedidoDeReserva{"segredo-" + letras(t, 12), umDe(t, "", "sigilo "+letras(t, 12), "sigilo "+letras(t, 12)), c.separados.sortear(t)}
		if umDe(t, c.falharAoReservar, c.falharAoReservar, c.falharAoCancelar, c.falharAoVer)(t, p) {
			caidas++
		}
	}
	if caidas < 100 {
		t.Fatalf("só %d respostas 503 em 400 casos: o sorteio não prova o que acontece nelas", caidas)
	}
}

// falharAoReservar corta a conexão em qualquer mensagem ou esbarra numa restrição, e repete o pedido. Como os
// outros falhar..., devolve se a resposta foi 503.
func (c *cenarioDeFalha) falharAoReservar(t *testing.T, p pedidoDeReserva) bool {
	t.Helper()
	certo, cabem := http.StatusCreated, 1
	if p.Sala == "verde" || p.Sala == "amarela" && p.Chave != "" { // esbarra numa das restrições
		certo, cabem = http.StatusInternalServerError, 0
	}
	mandar := func() retorno { return c.mandar(t, http.MethodPost, "/reservas", p) }

	primeiro := c.comCorte(t, 16, certo, mandar)

	caiu := primeiro.Codigo == http.StatusServiceUnavailable
	c.conferirGravadas(t, p.Pessoa, primeiro, cabem)
	if p.Chave != "" {
		repetido := mandar()
		c.exigir(t, repetido.Codigo == certo && (caiu || repetido == primeiro), "a repetição com a chave mudou a resposta")
		c.conferirGravadas(t, p.Pessoa, repetido, cabem)
	}
	return caiu
}

// conferirGravadas confere que a pessoa não tem reserva a mais e que o 201 é o da única que ela tem.
func (c *cenarioDeFalha) conferirGravadas(t *testing.T, pessoa string, veio retorno, cabem int) {
	t.Helper()
	n, id := c.gravadas(t, pessoa)
	c.exigir(t, n <= cabem, fmt.Sprintf("%d reservas gravadas", n))
	if veio.Codigo == http.StatusCreated {
		c.exigir(t, n == 1 && idDe(t, veio) == id, "o 201 não é o da única reserva gravada")
	}
}

func (c *cenarioDeFalha) falharAoCancelar(t *testing.T, p pedidoDeReserva) bool {
	t.Helper()
	for p.Sala == "verde" { // nela a restrição não deixa gravar
		p.trecho = c.separados.sortear(t)
	}
	var id string
	if err := c.direto.QueryRowContext(t.Context(), `INSERT INTO reservas (sala, pessoa, periodo)
		VALUES ($1, $2, tstzrange($3::timestamptz, $4::timestamptz)) RETURNING id`, p.Sala, p.Pessoa, comFuso(p.Inicio), comFuso(p.Fim)).Scan(&id); err != nil {
		t.Fatal(err)
	}
	certo, sobram := http.StatusNoContent, 0
	if sortear(t, 3) == 0 {
		certo, sobram = http.StatusInternalServerError, 1
		if _, err := c.direto.ExecContext(t.Context(), "INSERT INTO presas VALUES ($1)", id); err != nil {
			t.Fatal(err)
		}
	}

	veio := c.comCorte(t, 5, certo, func() retorno { return c.mandar(t, http.MethodDelete, "/reservas/"+id, p) })

	n, _ := c.gravadas(t, p.Pessoa)
	caiu := veio.Codigo == http.StatusServiceUnavailable
	c.exigir(t, caiu || n == sobram, "a resposta não bate com o que ficou gravado")
	return caiu
}

func (c *cenarioDeFalha) falharAoVer(t *testing.T, p pedidoDeReserva) bool {
	t.Helper()
	caminho := umDe(t, "/reservas", "/salas/"+p.Sala+"/livres?dia="+p.Inicio[:len(time.DateOnly)])
	mandar := func() retorno { return c.mandar(t, http.MethodGet, caminho, p) }

	veio := c.comCorte(t, 5, http.StatusOK, mandar)

	c.exigir(t, mandar().Codigo == http.StatusOK, "depois da falha: esperava 200")
	return veio.Codigo == http.StatusServiceUnavailable
}

// comCorte faz o pedido com a conexão caindo numa das primeiras mensagens, sorteada, ou sem corte nenhum. A
// resposta é a certa ou, só se houve corte, 503. Com corte a certa também vale: o driver confere a conexão
// parada antes de usá-la e, se ela caiu ali, abre outra.
func (c *cenarioDeFalha) comCorte(t *testing.T, mensagens, certo int, mandar func() retorno) retorno {
	t.Helper()
	cortou := false
	var veio retorno
	if sortear(t, 4) == 0 {
		veio = mandar()
	} else {
		n := entre(t, 1, mensagens)
		c.historia += fmt.Sprintf("corta na mensagem %d\n", n)
		c.intermediario.CortaNaMensagem(n)
		veio = mandar()
		cortou = c.intermediario.Cortou()
	}
	c.exigir(t, veio.Codigo == certo || cortou && veio.Codigo == http.StatusServiceUnavailable,
		fmt.Sprintf("esperava %d, ou 503 se a conexão caiu (caiu: %v)", certo, cortou))
	return veio
}

// mandar faz o pedido e confere que nem a resposta com erro nem o log mostram SQL, a pessoa ou a chave.
func (c *cenarioDeFalha) mandar(t *testing.T, metodo, caminho string, p pedidoDeReserva) retorno {
	t.Helper()
	codigo, corpo := pedir(t, c.app, metodo, caminho, p.corpo(), p.cabecalhos())
	c.historia += fmt.Sprintf("%s %s %+v => %d %s\n", metodo, caminho, p, codigo, corpo)
	visivel := c.log.String()
	if codigo >= 400 {
		visivel += corpo
		c.exigir(t, codigo < 500 || corpo == erroInterno || corpo == indisponivel, "mensagem de erro fora do combinado")
	}
	for _, proibido := range []string{"INSERT", "SELECT", "DELETE", "pg_advisory", "commit;", "Failing row", "violates", "Key (", "segredo-", "sigilo"} {
		c.exigir(t, !strings.Contains(visivel, proibido), "aparece "+proibido)
	}
	return retorno{codigo, corpo}
}

func (c *cenarioDeFalha) exigir(t *testing.T, certo bool, erro string) {
	t.Helper()
	if !certo {
		t.Fatalf("%s\n%slog: %s", erro, c.historia, c.log)
	}
}

func (c *cenarioDeFalha) gravadas(t *testing.T, pessoa string) (int, string) {
	t.Helper()
	var n int
	var id string
	if err := c.direto.QueryRowContext(t.Context(),
		"SELECT count(*), coalesce(min(id::text), '') FROM reservas WHERE pessoa = $1", pessoa).Scan(&n, &id); err != nil {
		t.Fatal(err)
	}
	return n, id
}

func idDe(t *testing.T, r retorno) string {
	t.Helper()
	var reserva resposta
	if err := json.Unmarshal([]byte(r.Corpo), &reserva); err != nil {
		t.Fatalf("resposta não é JSON: %+v", r)
	}
	return reserva.ID
}
