// Package dados guarda os recados.
package dados

import (
	"context"
	"sync"
	"time"

	"app/internal/negocio"
)

// Memoria guarda os recados só enquanto a aplicação está no ar (SPEC, seção 2).
type Memoria struct {
	mu      sync.Mutex
	ultimo  int64
	recados []negocio.Recado
	agora   func() time.Time
}

// NovaMemoria cria um mural vazio.
func NovaMemoria() *Memoria { return &Memoria{agora: time.Now} }

// Gravar guarda o recado com o próximo id.
func (m *Memoria) Gravar(_ context.Context, texto string) (negocio.Recado, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ultimo++
	recado := negocio.Recado{ID: m.ultimo, Texto: texto, CriadoEm: m.agora().UTC()}
	m.recados = append(m.recados, recado)
	return recado, nil
}

// Listar devolve uma cópia dos recados, do mais novo para o mais antigo.
func (m *Memoria) Listar(_ context.Context) ([]negocio.Recado, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Cópia nova, para quem recebe não mexer na fatia guardada nem disputar a trava com ela.
	lista := make([]negocio.Recado, 0, len(m.recados))
	for i := len(m.recados) - 1; i >= 0; i-- {
		lista = append(lista, m.recados[i])
	}
	return lista, nil
}
