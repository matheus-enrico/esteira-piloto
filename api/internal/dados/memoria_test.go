package dados

import "testing"

func TestListaNaoMudaQuandoQuemRecebeuAlteraACopia(t *testing.T) {
	memoria := NovaMemoria()
	if _, err := memoria.Gravar(t.Context(), "original"); err != nil {
		t.Fatal(err)
	}

	primeira, err := memoria.Listar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	primeira[0].Texto = "alterado"

	segunda, err := memoria.Listar(t.Context())
	if err != nil || segunda[0].Texto != "original" {
		t.Fatalf("Listar devolveu a fatia interna: %+v (%v)", segunda, err)
	}
}
