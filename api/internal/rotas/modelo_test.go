package rotas_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	erroTarde        = `{"erro":"a reserva não pode começar no passado"}`
	erroSala         = `{"erro":"sala não encontrada"}`
	erroNaoExiste    = `{"erro":"reserva não encontrada"}`
	erroJaComecou    = `{"erro":"a reserva já começou e não pode ser cancelada"}`
	salaQueNaoExiste = "roxa"
	abreEmMinutos    = 7 * 60
	fechaEmMinutos   = 22 * 60
	quartoDeHora     = 15
	limiteDaPessoa   = 3
)

type reservaDoModelo struct {
	id string
	pedidoDeReserva
}

// modelo é a reserva de salas em memória, escrita a partir do SPEC: diz o que a aplicação deve responder.
type modelo struct {
	agora    time.Time
	reservas []reservaDoModelo           // as que existem
	chaves   map[[2]string]reservaCriada // por pessoa e chave
	ids      []string                    // todos os que já existiram, para tentar cancelar de novo
}

type reservaCriada struct {
	trecho trecho
	corpo  string
}

func (m *modelo) futura(r reservaDoModelo) bool { return instante(r.Inicio).After(m.agora) }

func (m *modelo) futurasDe(pessoa string) []reservaDoModelo {
	var futuras []reservaDoModelo
	for _, r := range m.reservas {
		if r.Pessoa == pessoa && m.futura(r) {
			futuras = append(futuras, r)
		}
	}
	return futuras
}

func (m *modelo) ocupado(t trecho) bool {
	return slices.ContainsFunc(m.reservas, func(r reservaDoModelo) bool { return t.colide(r.trecho) })
}

// respostaAoPedido é a resposta esperada; o Corpo vem vazio quando a reserva é nova e o id ainda não se sabe.
func (m *modelo) respostaAoPedido(p pedidoDeReserva) retorno {
	usada, ja := m.chaves[[2]string{p.Pessoa, p.Chave}]
	switch {
	case ja && usada.trecho == p.trecho:
		return retorno{http.StatusCreated, usada.corpo}
	case ja:
		return retorno{http.StatusUnprocessableEntity, erroChave}
	case !instante(p.Inicio).After(m.agora):
		return retorno{http.StatusUnprocessableEntity, erroTarde}
	case p.Sala == salaQueNaoExiste:
		return retorno{http.StatusNotFound, erroSala}
	case len(m.futurasDe(p.Pessoa)) >= limiteDaPessoa:
		return retorno{http.StatusConflict, erroLimite}
	case m.ocupado(p.trecho):
		return retorno{http.StatusConflict, erroHorario}
	}
	return retorno{http.StatusCreated, ""}
}

// reservar compara a resposta com a esperada e guarda a reserva nova. Devolve o que está errado, ou "".
func (m *modelo) reservar(p pedidoDeReserva, veio retorno) string {
	esperado := m.respostaAoPedido(p)
	nova := esperado == retorno{http.StatusCreated, ""}
	var r resposta
	if nova {
		if err := json.Unmarshal([]byte(veio.Corpo), &r); err != nil || !formatoUUID.MatchString(r.ID) || slices.Contains(m.ids, r.ID) {
			return "esperava uma reserva nova"
		}
		esperado.Corpo = fmt.Sprintf(`{"id":"%s","sala":"%s","inicio":"%s","fim":"%s","pessoa":"%s"}`,
			r.ID, p.Sala, comFuso(p.Inicio), comFuso(p.Fim), p.Pessoa)
	}
	if veio != esperado {
		return fmt.Sprintf("esperava %+v", esperado)
	}
	if nova {
		m.reservas = append(m.reservas, reservaDoModelo{r.ID, p})
		m.ids = append(m.ids, r.ID)
		if p.Chave != "" {
			m.chaves[[2]string{p.Pessoa, p.Chave}] = reservaCriada{p.trecho, veio.Corpo}
		}
	}
	return ""
}

func (m *modelo) cancelar(pessoa, id string, veio retorno) string {
	esperado := retorno{http.StatusNotFound, erroNaoExiste}
	i := slices.IndexFunc(m.reservas, func(r reservaDoModelo) bool { return r.id == id && r.Pessoa == pessoa })
	if i >= 0 {
		esperado = retorno{http.StatusConflict, erroJaComecou}
		if m.futura(m.reservas[i]) {
			esperado = retorno{http.StatusNoContent, ""}
			m.reservas = slices.Delete(m.reservas, i, i+1)
		}
	}
	if veio != esperado {
		return fmt.Sprintf("esperava %+v", esperado)
	}
	return ""
}

func (m *modelo) listar(pessoa string, veio retorno) string {
	esperada := []resposta{}
	for _, r := range m.futurasDe(pessoa) {
		esperada = append(esperada, resposta{ID: r.id, Sala: r.Sala, Inicio: comFuso(r.Inicio), Fim: comFuso(r.Fim), Pessoa: pessoa})
	}
	var lista []resposta
	if veio.Codigo != http.StatusOK || json.Unmarshal([]byte(veio.Corpo), &lista) != nil || lista == nil {
		return "esperava 200 com uma lista"
	}
	if !slices.IsSortedFunc(lista, func(a, b resposta) int { return cmp.Compare(a.Inicio, b.Inicio) }) {
		return "fora de ordem"
	}
	// Duas salas no mesmo horário podem vir em qualquer ordem: compara sem ela.
	porID := func(a, b resposta) int { return cmp.Compare(a.ID, b.ID) }
	slices.SortFunc(lista, porID)
	slices.SortFunc(esperada, porID)
	if !slices.Equal(lista, esperada) {
		return fmt.Sprintf("esperava %+v", esperada)
	}
	return ""
}

// livres olha o dia de 15 em 15 minutos e junta os quartos de hora livres vizinhos.
func (m *modelo) livres(sala, dia string, veio retorno) string {
	esperado := retorno{http.StatusNotFound, erroSala}
	if sala != salaQueNaoExiste {
		esperado = retorno{http.StatusOK, "[" + strings.Join(m.intervalosLivres(sala, dia), ",") + "]"}
	}
	if veio != esperado {
		return fmt.Sprintf("esperava %+v", esperado)
	}
	return ""
}

func (m *modelo) intervalosLivres(sala, dia string) []string {
	var intervalos []string
	comeco := -1
	for minuto := abreEmMinutos; minuto <= fechaEmMinutos; minuto += quartoDeHora {
		livre := minuto < fechaEmMinutos && !m.ocupado(novoTrecho(sala, dia, minuto, minuto+quartoDeHora))
		if livre && comeco < 0 {
			comeco = minuto
		}
		if !livre && comeco >= 0 {
			t := novoTrecho(sala, dia, comeco, minuto)
			intervalos = append(intervalos, `{"inicio":"`+comFuso(t.Inicio)+`","fim":"`+comFuso(t.Fim)+`"}`)
			comeco = -1
		}
	}
	return intervalos
}
