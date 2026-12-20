import Nucleo
import Testing

@Test("sem a chave de teste, os dados ficam sempre no aparelho", arguments: [nil, "abc"])
func semTesteFicaNoAparelho(arquivo: String?) {
    #expect(LugarDosDados.escolher(teste: false, arquivoDeTeste: arquivo) == .aparelho)
}

@Test("em teste, os dados ficam na memória ou no arquivo de teste")
func emTesteNaoTocaNosDadosDaPessoa() {
    #expect(LugarDosDados.escolher(teste: true, arquivoDeTeste: nil) == .memoria)
    #expect(LugarDosDados.escolher(teste: true, arquivoDeTeste: "abc") == .arquivoDeTeste("abc"))
}
