import XCTest

/// Usa o aplicativo do começo ao fim, como uma pessoa, e fotografa cada momento. É o único teste que roda
/// também no iPhone, onde cada passo é lento: continua sendo um só, e cresce com o aplicativo.
final class Passeio: TesteDeTela {
    func testPasseio() throws {
        abrir()
        conferirListaVazia()
        fotografar("vazio")
        try conferirAcessibilidadeAoAbrir()

        escrever("0", em: "Valor em reais")
        tocarEmRegistrar()
        conferirAviso("O valor deve ser maior que zero e ter no máximo duas casas decimais.")
        conferirAviso("A descrição é obrigatória.")
        conferirListaVazia()
        fotografar("erros")
        try conferirAcessibilidade()

        let gastos = [("Cinema", "30,00"), ("Mercado", "12,50")]
        escrever("12,50", em: "Valor em reais", apagando: "0")
        escrever("Mercado", em: "Descrição")
        tocarEmRegistrar()
        conferirGastos([("Mercado", "12,50")], total: "12,50")
        registrar(valor: "30", descricao: "Cinema")
        conferirGastos(gastos, total: "42,50")
        fotografar("preenchido")
        try conferirAcessibilidade()

        abrir()
        conferirGastos(gastos, total: "42,50")
        fotografar("reaberto")
        try conferirAcessibilidadeAoAbrir()
    }

    /// Ao abrir no Mac, o cursor já está no primeiro campo, e o sistema mostra na Touch Bar um botão dele sem
    /// descrição, que reprova. O mesmo conteúdo é conferido no Mac em "erros" e "preenchido", sem o cursor.
    private func conferirAcessibilidadeAoAbrir() throws {
        #if os(iOS)
            try conferirAcessibilidade()
        #endif
    }
}
