package rotas_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"app/internal/dados/bancoteste"
)

// Cada sala recebe reservas de 15 min em todos os horários de 07:00 a 22:00, dia após dia, até 50 mil:
// é o pior caso para livres, com 60 trechos por dia a subtrair.
const gravarCinquentaMil = `
INSERT INTO reservas (sala, pessoa, periodo)
SELECT s.nome, 'p' || n % 1000,
       tstzrange(inicio, inicio + interval '15 minutes', '[)')
FROM (SELECT nome, row_number() OVER (ORDER BY nome) - 1 AS i FROM salas) s,
     generate_series(0, 279) AS d,
     generate_series(0, 59) AS q,
     LATERAL (SELECT ((date '2027-03-02' + d) + time '07:00' + q * interval '15 minutes')
                     AT TIME ZONE 'America/New_York' AS inicio,
                     s.i * 16800 + d * 60 + q AS n) x
WHERE x.n < 50000`

func TestLivresCom50MilReservasE20PessoasAoMesmoTempoResponde95PorCentoEmAte150ms(t *testing.T) {
	endereco := bancoteste.Endereco(t)
	app := aplicacao(t, bancoteste.Abrir(t, endereco), agoraPadrao)
	gravar50Mil(t, endereco)
	servidor := httptest.NewServer(app)
	t.Cleanup(servidor.Close)

	lista := medirLivres(t, servidor.URL, 20, 50)

	p95 := lista[len(lista)*95/100-1]
	t.Logf("%d respostas, p95 %v, a mais lenta %v", len(lista), p95, lista[len(lista)-1])
	if p95 > 150*time.Millisecond {
		t.Fatalf("p95 de %v passou de 150 ms", p95)
	}
}

func gravar50Mil(t *testing.T, endereco string) {
	t.Helper()
	direto, err := sql.Open("pgx", endereco)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = direto.Close() }()
	if _, err := direto.ExecContext(t.Context(), gravarCinquentaMil); err != nil {
		t.Fatal(err)
	}
	var total int
	if err := direto.QueryRowContext(t.Context(), "SELECT count(*) FROM reservas").Scan(&total); err != nil || total != 50000 {
		t.Fatalf("gravou %d reservas: %v", total, err)
	}
}

// medirLivres põe as pessoas a pedir livres ao mesmo tempo, em dias e salas variados, e devolve as
// durações em ordem crescente. Resposta que não é 200 faz o teste falhar.
func medirLivres(t *testing.T, url string, pessoas, pedidosPorPessoa int) []time.Duration {
	t.Helper()
	salas := []string{"azul", "verde", "amarela"}
	var trava sync.Mutex
	lista := make([]time.Duration, 0, pessoas*pedidosPorPessoa)
	var grupo sync.WaitGroup
	for p := range pessoas {
		grupo.Go(func() {
			for i := range pedidosPorPessoa {
				dia := time.Date(2027, 3, 2, 0, 0, 0, 0, time.UTC).AddDate(0, 0, (p*7+i*13)%280).Format("2006-01-02")
				caminho := fmt.Sprintf("%s/salas/%s/livres?dia=%s", url, salas[(p+i)%3], dia)
				duracao, codigo := pedirTempo(t, caminho, fmt.Sprintf("pessoa-%d", p))
				if codigo != http.StatusOK {
					t.Errorf("%s: %d", caminho, codigo)
				}
				trava.Lock()
				lista = append(lista, duracao)
				trava.Unlock()
			}
		})
	}
	grupo.Wait()
	slices.Sort(lista)
	return lista
}

func pedirTempo(t *testing.T, caminho, pessoa string) (time.Duration, int) {
	pedido, err := http.NewRequestWithContext(t.Context(), http.MethodGet, caminho, nil)
	if err != nil {
		t.Error(err)
		return 0, 0
	}
	pedido.Header.Set("X-Pessoa", pessoa)
	comeco := time.Now()
	resposta, err := http.DefaultClient.Do(pedido)
	if err != nil {
		t.Error(err)
		return 0, 0
	}
	corpo, err := io.ReadAll(resposta.Body)
	_ = resposta.Body.Close()
	duracao := time.Since(comeco)
	if err != nil {
		t.Error(err)
		return 0, 0
	}
	var lista []struct{ Inicio, Fim string }
	if resposta.StatusCode == http.StatusOK && json.Unmarshal(corpo, &lista) != nil {
		t.Errorf("resposta inválida: %s", corpo)
	}
	return duracao, resposta.StatusCode
}
