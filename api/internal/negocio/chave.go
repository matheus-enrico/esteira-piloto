package negocio

import (
	"bytes"
	"crypto/sha256"
	"strconv"
	"unicode/utf8"
)

// chaveMax é o mesmo limite do CHECK do banco, que conta caracteres (runas), não bytes.
const chaveMax = 64

const regraChave = "Chave-Pedido deve ter de 1 a 64 caracteres, sem caracteres de controle"

// ChaveGuardada é o que ficou gravado do primeiro pedido com a chave: o resumo do conteúdo e a reserva
// que ele criou, mesmo que ela já tenha sido cancelada.
type ChaveGuardada struct {
	Resumo  []byte
	Reserva Reserva
}

// validarChave confere a chave antes de ela ir ao banco: o Postgres recusa UTF-8 inválido e NUL (22021).
func validarChave(chave string) error {
	if !utf8.ValidString(chave) {
		return ErrValidacao{Regra: regraChave}
	}
	n := 0
	for _, r := range chave {
		if r < 0x20 || r == 0x7f {
			return ErrValidacao{Regra: regraChave}
		}
		n++
	}
	if n < 1 || n > chaveMax {
		return ErrValidacao{Regra: regraChave}
	}
	return nil
}

// resumir identifica o conteúdo pelos instantes, não pelo texto: o mesmo horário escrito de outro jeito
// é o mesmo pedido.
func resumir(r Reserva) []byte {
	conteudo := r.Sala + "|" + strconv.FormatInt(r.Inicio.Unix(), 10) + "|" + strconv.FormatInt(r.Fim.Unix(), 10)
	soma := sha256.Sum256([]byte(conteudo))
	return soma[:]
}

// respostaGuardada devolve a reserva do primeiro pedido, ou ErrChaveOutroConteudo se o conteúdo mudou.
func respostaGuardada(g ChaveGuardada, resumo []byte) (Reserva, error) {
	if !bytes.Equal(g.Resumo, resumo) {
		return Reserva{}, ErrChaveOutroConteudo
	}
	r := g.Reserva
	r.Inicio, r.Fim = r.Inicio.In(Fuso), r.Fim.In(Fuso)
	return r, nil
}
