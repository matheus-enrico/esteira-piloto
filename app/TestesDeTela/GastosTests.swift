import XCTest

final class GastosTests: TesteDeTela {
    func testSemGastosMostraAListaVaziaEOTotalZerado() {
        abrir()
        conferirListaVazia()
    }

    func testRegistraComVirgulaOuPontoDoMaisRecenteAoMaisAntigo() {
        abrir()
        registrar(valor: "12,50", descricao: "Mercado")
        conferirGastos([("Mercado", "12,50")], total: "12,50")

        registrar(valor: "7.05", descricao: "Cinema")
        conferirGastos([("Cinema", "7,05"), ("Mercado", "12,50")], total: "19,55")
        XCTAssertFalse(texto("Nenhum gasto registrado").exists)
    }

    func testRecusaValorInvalido() {
        abrir()
        escrever("Mercado", em: "Descrição")

        var anterior = ""
        for valor in ["0", "-5", "abc", "12,345"] {
            escrever(valor, em: "Valor em reais", apagando: anterior)
            tocarEmRegistrar()
            conferirAviso("O valor deve ser maior que zero e ter no máximo duas casas decimais.", valor)
            conferirListaVazia(valor)
            anterior = valor
        }

        escrever("99999999999999999999", em: "Valor em reais", apagando: anterior)
        tocarEmRegistrar()
        conferirAviso("O valor é grande demais para ser registrado.")
        conferirListaVazia()
    }

    func testRecusaDescricaoVaziaOuSoComEspacos() {
        abrir()
        for descricao in ["", "   "] {
            escrever(descricao, em: "Descrição")
            escrever("5", em: "Valor em reais", apagando: "5")
            tocarEmRegistrar()
            conferirAviso("A descrição é obrigatória.")
            conferirListaVazia()
        }
    }

    func testFecharEAbrirMantemOsGastosAOrdemEOTotal() {
        let gastos = [("Cinema", "30,00"), ("Mercado", "12,50")]
        abrir()
        registrar(valor: "12,50", descricao: "Mercado")
        registrar(valor: "30", descricao: "Cinema")
        conferirGastos(gastos, total: "42,50")

        abrir()
        conferirGastos(gastos, total: "42,50")
    }

    func testAvisaQuandoNaoConsegueAbrirNemGuardar() {
        // "." é uma pasta, e não um arquivo: abrir os dados ali sempre falha.
        abrir(["-teste", "."])
        conferirAviso("Não foi possível abrir os gastos salvos neste aparelho. Feche o app e abra de novo.")
        XCTAssertFalse(texto("Nenhum gasto registrado").exists)

        registrar(valor: "5", descricao: "Mercado")
        conferirAviso("Não foi possível guardar o gasto. Tente de novo.")
        XCTAssertEqual(campo("Valor em reais").value as? String, "5")
        XCTAssertEqual(campo("Descrição").value as? String, "Mercado")
        XCTAssertEqual(textos("descrição do gasto"), [])
        fotografar("falha ao abrir e guardar")
    }
}
