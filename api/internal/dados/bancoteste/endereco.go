package bancoteste

import (
	"net/url"
	"testing"
)

func trocarBanco(t *testing.T, endereco, nome string) string {
	t.Helper()
	partes, err := url.Parse(endereco)
	if err != nil {
		t.Fatal(err)
	}
	partes.Path = "/" + nome
	return partes.String()
}
