import XCTest

final class GastosTests: TesteDeTela {
    private let avisoDoValor = "O valor deve ser maior que zero e ter no máximo duas casas decimais."

    func testSemGastosMostraAListaVaziaEOTotalZerado() throws {
        abrir()

        XCTAssertTrue(texto("Nenhum gasto registrado").waitForExistence(timeout: 20))
        conferirTotal("0,00")
        fotografar("lista vazia")
        try conferirAcessibilidade()
    }

    func testRegistraGastosDoMaisRecenteAoMaisAntigoComOTotal() throws {
        abrir()
        registrar(valor: "12,50", descricao: "Mercado")
        conferirGastos([("Mercado", "12,50")], total: "12,50")

        registrar(valor: "7.05", descricao: "Cinema")
        conferirGastos([("Cinema", "7,05"), ("Mercado", "12,50")], total: "19,55")
        XCTAssertFalse(texto("Nenhum gasto registrado").exists)
        fotografar("lista com gastos")
        try conferirAcessibilidade()
    }

    func testRecusaValorInvalido() throws {
        abrir()
        escrever("Mercado", em: "Descrição")

        var anterior = ""
        for valor in ["0", "-5", "abc", "12,345"] {
            escrever(valor, em: "Valor em reais", apagando: anterior)
            app.buttons["Registrar gasto"].firstMatch.tocar()
            XCTAssertTrue(texto(avisoDoValor).waitForExistence(timeout: 5), valor)
            XCTAssertTrue(texto("Nenhum gasto registrado").exists, valor)
            anterior = valor
        }
        conferirTotal("0,00")
        fotografar("valor recusado")
        try conferirAcessibilidade()

        escrever("99999999999999999999", em: "Valor em reais", apagando: anterior)
        app.buttons["Registrar gasto"].firstMatch.tocar()
        XCTAssertTrue(texto("O valor é grande demais para ser registrado.").waitForExistence(timeout: 5))
        XCTAssertTrue(texto("Nenhum gasto registrado").exists)
    }

    func testRecusaDescricaoVaziaOuSoComEspacos() throws {
        abrir()
        registrar(valor: "5", descricao: "")
        XCTAssertTrue(texto("A descrição é obrigatória.").waitForExistence(timeout: 5))

        escrever("   ", em: "Descrição")
        app.buttons["Registrar gasto"].firstMatch.tocar()
        XCTAssertTrue(texto("A descrição é obrigatória.").waitForExistence(timeout: 5))
        XCTAssertTrue(texto("Nenhum gasto registrado").exists)
        conferirTotal("0,00")
        fotografar("descrição recusada")
        try conferirAcessibilidade()
    }

    func testFecharEAbrirMantemOsGastosAOrdemEOTotal() throws {
        // Um arquivo só deste teste: os outros continuam guardando só na memória.
        let arquivo = ["-arquivoDeTeste", "gastos-\(UUID().uuidString)"]
        let gastos = [("Cinema", "30,00"), ("Mercado", "12,50")]
        abrir(arquivo)
        registrar(valor: "12,50", descricao: "Mercado")
        registrar(valor: "30", descricao: "Cinema")
        conferirGastos(gastos, total: "42,50")

        app.terminate()
        abrir(arquivo)

        conferirGastos(gastos, total: "42,50")
        fotografar("depois de fechar e abrir")
    }

    func testAvisaQuandoNaoConsegueAbrirNemGuardar() throws {
        // "." é uma pasta, e não um arquivo: abrir os dados ali sempre falha.
        abrir(["-arquivoDeTeste", "."])
        let aviso = "Não foi possível abrir os gastos salvos neste aparelho. Feche o app e abra de novo."
        XCTAssertTrue(texto(aviso).waitForExistence(timeout: 20))
        XCTAssertFalse(texto("Nenhum gasto registrado").exists)

        registrar(valor: "5", descricao: "Mercado")
        XCTAssertTrue(texto("Não foi possível guardar o gasto. Tente de novo.").waitForExistence(timeout: 5))
        XCTAssertEqual(campo("Valor em reais").value as? String, "5")
        XCTAssertEqual(campo("Descrição").value as? String, "Mercado")
        XCTAssertEqual(textos("descrição do gasto"), [])
        fotografar("falha ao abrir e guardar")
        try conferirAcessibilidade()
    }

    // MARK: - O que a pessoa faz

    private func registrar(valor: String, descricao: String) {
        escrever(valor, em: "Valor em reais")
        escrever(descricao, em: "Descrição")
        app.buttons["Registrar gasto"].firstMatch.tocar()
    }

    private func escrever(_ conteudo: String, em nome: String, apagando anterior: String = "") {
        XCTAssertTrue(campo(nome).waitForExistence(timeout: 20))
        campo(nome).tocar()
        let apagar = String(repeating: XCUIKeyboardKey.delete.rawValue, count: anterior.count)
        if !(apagar + conteudo).isEmpty { campo(nome).typeText(apagar + conteudo) }
    }

    // MARK: - O que a pessoa vê

    private func conferirGastos(_ gastos: [(descricao: String, valor: String)], total: String) {
        XCTAssertTrue(texto(gastos[0].descricao).waitForExistence(timeout: 20))
        XCTAssertEqual(textos("descrição do gasto"), gastos.map(\.descricao))
        XCTAssertEqual(textos("valor do gasto"), gastos.map { "R$\u{A0}\($0.valor)" })
        XCTAssertEqual(textos("data do gasto"), gastos.map { _ in hoje })
        conferirTotal(total)
    }

    private func conferirTotal(_ valor: String) {
        XCTAssertEqual(textos("total"), ["R$\u{A0}\(valor)"])
    }

    private var hoje: String {
        let formato = DateFormatter()
        formato.locale = Locale(identifier: "pt_BR")
        formato.dateFormat = "dd/MM/yyyy"
        return formato.string(from: .now)
    }

    private func campo(_ nome: String) -> XCUIElement {
        app.textFields[nome].firstMatch
    }

    /// No iPhone o texto é o rótulo do elemento; no Mac, o valor.
    private func textos(_ identificador: String) -> [String] {
        app.staticTexts.matching(identifier: identificador).allElementsBoundByIndex.map { elemento in
            elemento.label.isEmpty ? elemento.value as? String ?? "" : elemento.label
        }
    }
}

extension XCUIElement {
    fileprivate func tocar() {
        #if os(macOS)
            click()
        #else
            tap()
        #endif
    }
}
