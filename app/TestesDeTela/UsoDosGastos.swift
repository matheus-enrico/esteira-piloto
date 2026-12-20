import XCTest

/// O que a pessoa faz e vê na tela dos gastos.
extension TesteDeTela {
    func registrar(valor: String, descricao: String) {
        escrever(valor, em: "Valor em reais")
        escrever(descricao, em: "Descrição")
        tocarEmRegistrar()
    }

    func tocarEmRegistrar() {
        app.buttons["Registrar gasto"].firstMatch.tocar()
    }

    func escrever(_ conteudo: String, em nome: String, apagando anterior: String = "") {
        XCTAssertTrue(campo(nome).waitForExistence(timeout: 20))
        campo(nome).tocar()
        let apagar = String(repeating: XCUIKeyboardKey.delete.rawValue, count: anterior.count)
        if !(apagar + conteudo).isEmpty { campo(nome).typeText(apagar + conteudo) }
    }

    func campo(_ nome: String) -> XCUIElement {
        app.textFields[nome].firstMatch
    }

    func conferirAviso(_ aviso: String, _ caso: String = "") {
        XCTAssertTrue(texto(aviso).waitForExistence(timeout: 20), "não avisou: \(aviso) \(caso)")
    }

    func conferirListaVazia(_ caso: String = "") {
        XCTAssertTrue(texto("Nenhum gasto registrado").waitForExistence(timeout: 20), "a lista não está vazia \(caso)")
        conferirTotal("0,00")
    }

    /// Todos os gastos da tela, na ordem em que aparecem, com a data de hoje.
    func conferirGastos(_ gastos: [(descricao: String, valor: String)], total: String) {
        for gasto in gastos {
            XCTAssertTrue(texto(gasto.descricao).waitForExistence(timeout: 20), "não achei o gasto \(gasto.descricao)")
        }
        XCTAssertEqual(textos("descrição do gasto"), gastos.map(\.descricao))
        XCTAssertEqual(textos("valor do gasto"), gastos.map { "R$\u{A0}\($0.valor)" })
        XCTAssertEqual(textos("data do gasto"), gastos.map { _ in hoje })
        conferirTotal(total)
    }

    func conferirTotal(_ valor: String) {
        XCTAssertEqual(textos("total"), ["R$\u{A0}\(valor)"])
    }

    /// No iPhone o texto é o rótulo do elemento; no Mac, o valor.
    func textos(_ identificador: String) -> [String] {
        app.staticTexts.matching(identifier: identificador).allElementsBoundByIndex.map { elemento in
            elemento.label.isEmpty ? elemento.value as? String ?? "" : elemento.label
        }
    }

    private var hoje: String {
        let formato = DateFormatter()
        formato.locale = Locale(identifier: "pt_BR")
        formato.dateFormat = "dd/MM/yyyy"
        return formato.string(from: .now)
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
