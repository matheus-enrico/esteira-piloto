package negocio

import "context"

// Listar devolve as reservas futuras da pessoa, da mais próxima para a mais distante.
func (s *Reservas) Listar(ctx context.Context, pessoa string) ([]Reserva, error) {
	if err := ValidarPessoa(pessoa); err != nil {
		return nil, err
	}
	lista, err := s.repo.ListarFuturas(ctx, pessoa, s.relogio())
	if err != nil {
		return nil, err
	}
	for i := range lista {
		lista[i].Inicio, lista[i].Fim = lista[i].Inicio.In(Fuso), lista[i].Fim.In(Fuso)
	}
	return lista, nil
}

// Cancelar apaga a reserva futura da pessoa. Id fora do formato e reserva alheia dão o mesmo
// ErrNaoEncontrada da inexistente: a resposta não pode dizer que a reserva existe.
func (s *Reservas) Cancelar(ctx context.Context, pessoa, id string) error {
	if err := ValidarPessoa(pessoa); err != nil {
		return err
	}
	if !formatoID.MatchString(id) {
		return ErrNaoEncontrada
	}
	apagou, err := s.repo.ApagarFutura(ctx, pessoa, id, s.relogio())
	if err != nil {
		return err
	}
	if apagou {
		return nil
	}
	// Não apagou: ou não é dela (ou não existe), ou já começou. Só a dona fica sabendo que existe.
	existe, err := s.repo.ExisteDaPessoa(ctx, pessoa, id)
	if err != nil {
		return err
	}
	if existe {
		return ErrJaComecou
	}
	return ErrNaoEncontrada
}
