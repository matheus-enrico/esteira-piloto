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
        escrever("Mercado", em: campo("Descrição"))

        for valor in ["0", "-5", "abc", "12,345"] {
            escrever(valor, em: campo("Valor em reais"))
            tocarEmRegistrar()
            conferirAviso("O valor deve ser maior que zero e ter no máximo duas casas decimais.", valor)
            conferirListaVazia(valor)
        }

        escrever("99999999999999999999", em: campo("Valor em reais"))
        tocarEmRegistrar()
        conferirAviso("O valor é grande demais para ser registrado.")
        conferirListaVazia()
    }

    func testRecusaDescricaoVaziaOuSoComEspacos() {
        abrir()
        escrever("5", em: campo("Valor em reais"))
        tocarEmRegistrar()
        conferirAviso("A descrição é obrigatória.")
        conferirListaVazia()

        // Tira o aviso da tela, para o próximo ser mesmo o dos espaços.
        registrar(valor: "0", descricao: "Mercado")
        conferirAviso("O valor deve ser maior que zero e ter no máximo duas casas decimais.")
        XCTAssertFalse(texto("A descrição é obrigatória.").exists)

        registrar(valor: "5", descricao: "   ")
        conferirAviso("A descrição é obrigatória.")
        conferirListaVazia()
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

    func testLimpaCamposEAvisosEMantemGastosExistentesDianteDeEntradasInvalidas() {
        abrir()
        tocarEmRegistrar()
        conferirAviso("O valor deve ser maior que zero e ter no máximo duas casas decimais.")
        conferirAviso("A descrição é obrigatória.")
        conferirListaVazia()
        XCTAssertEqual(textos("descrição do gasto"), [])

        registrar(valor: "0,01", descricao: "Bala")
        conferirGastos([("Bala", "0,01")], total: "0,01")
        XCTAssertFalse(texto("O valor deve ser maior que zero e ter no máximo duas casas decimais.").exists)
        XCTAssertFalse(texto("A descrição é obrigatória.").exists)
        XCTAssertFalse(texto("Nenhum gasto registrado").exists)
        XCTAssertEqual(campo("Valor em reais").value as? String ?? "", "")
        XCTAssertEqual(campo("Descrição").value as? String ?? "", "")

        escrever("Teste", em: campo("Descrição"))
        tocarEmRegistrar()
        conferirAviso("O valor deve ser maior que zero e ter no máximo duas casas decimais.", "vazio")
        conferirGastos([("Bala", "0,01")], total: "0,01")

        for valor in ["0,00", "0.00", "-0,01", "1.234,56", "12.345"] {
            escrever(valor, em: campo("Valor em reais"))
            tocarEmRegistrar()
            conferirAviso("O valor deve ser maior que zero e ter no máximo duas casas decimais.", valor)
            conferirGastos([("Bala", "0,01")], total: "0,01")
        }

        registrar(valor: "5", descricao: "   ")
        conferirAviso("A descrição é obrigatória.")
        XCTAssertFalse(texto("O valor deve ser maior que zero e ter no máximo duas casas decimais.").exists)
        XCTAssertEqual(campo("Valor em reais").value as? String, "5")
        conferirGastos([("Bala", "0,01")], total: "0,01")
    }

    func testAceitaRepetidosUmaCasaDecimalValorAltoEDescricaoLonga() {
        let longa = String(repeating: "Compra do mes no mercado do bairro ", count: 5)
            .trimmingCharacters(in: .whitespaces)
        let esperados = [
            (longa, "0,01"),
            ("Aluguel", "1.234,56"),
            ("Lanche", "5,50"),
            ("Lanche", "5,50"),
        ]
        abrir()
        registrar(valor: "5,5", descricao: "Lanche")
        conferirGastos([("Lanche", "5,50")], total: "5,50")

        registrar(valor: "5.5", descricao: "Lanche")
        XCTAssertTrue(texto("R$\u{A0}11,00").waitForExistence(timeout: 20))
        conferirGastos([("Lanche", "5,50"), ("Lanche", "5,50")], total: "11,00")

        registrar(valor: " 1234,56 ", descricao: " Aluguel ")
        registrar(valor: "0.01", descricao: longa)
        conferirGastos(esperados, total: "1.245,57")

        abrir()
        conferirGastos(esperados, total: "1.245,57")
    }

    func testContinuarRegistrandoAposReabrirMantemOrdemETotal() {
        abrir()
        registrar(valor: "10,00", descricao: "Primeiro")
        conferirGastos([("Primeiro", "10,00")], total: "10,00")

        abrir()
        conferirGastos([("Primeiro", "10,00")], total: "10,00")

        registrar(valor: "20,00", descricao: "Segundo")
        conferirGastos([("Segundo", "20,00"), ("Primeiro", "10,00")], total: "30,00")

        abrir()
        conferirGastos([("Segundo", "20,00"), ("Primeiro", "10,00")], total: "30,00")
    }
}
