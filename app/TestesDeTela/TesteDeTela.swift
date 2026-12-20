import XCTest

/// Base dos testes de tela: abre o aplicativo, toca, escreve, fotografa e confere a acessibilidade.
@MainActor
class TesteDeTela: XCTestCase {
    let app = XCUIApplication()
    private let lugar = UUID().uuidString

    override func setUp() async throws {
        continueAfterFailure = false
    }

    /// Se o teste falhou, guarda o que havia na tela: sem isso, quem não tem um Mac não sabe o que aconteceu.
    override func tearDown() async throws {
        guard let testRun, testRun.failureCount > 0 else { return }
        let tela = XCTAttachment(string: app.debugDescription)
        tela.name = "tela na hora da falha"
        tela.lifetime = .keepAlways
        add(tela)
    }

    /// Abre o aplicativo. Ele recebe em "teste" o nome de um lugar só deste teste para guardar os dados, que
    /// começa vazio. Chamar de novo é fechar e abrir: o que foi guardado tem de continuar lá.
    /// Opção nova também vai em par, nome e valor. Solta, o Mac a entende como arquivo e não abre a janela.
    @discardableResult
    func abrir(_ opcoes: [String] = []) -> XCUIApplication {
        app.launchArguments = ["-teste", lugar, "-AppleLanguages", "(pt-BR)", "-AppleLocale", "pt_BR"] + opcoes
        app.launch()
        return app
    }

    /// Um texto na tela. No iPhone ele é o rótulo do elemento; no Mac, o valor.
    func texto(_ conteudo: String) -> XCUIElement {
        app.staticTexts.matching(NSPredicate(format: "label == %@ OR value == %@", conteudo, conteudo)).firstMatch
    }

    /// Toca, no iPhone, ou clica, no Mac.
    func tocar(_ elemento: XCUIElement) {
        XCTAssertTrue(elemento.firstMatch.waitForExistence(timeout: 20), "não achei \(elemento)")
        #if os(macOS)
            elemento.firstMatch.click()
        #else
            elemento.firstMatch.tap()
        #endif
    }

    /// Troca o que está no campo. Num iPhone lento o cursor demora, e às vezes o primeiro toque se perde.
    func escrever(_ conteudo: String, em elemento: XCUIElement) {
        let campo = elemento.firstMatch
        let cursor = NSPredicate(format: "hasKeyboardFocus == true")
        for _ in 1...3 {
            tocar(campo)
            let espera = XCTNSPredicateExpectation(predicate: cursor, object: campo)
            if XCTWaiter.wait(for: [espera], timeout: 10) == .completed { break }
        }
        let anterior = campo.value as? String ?? ""
        let apagar = anterior == campo.placeholderValue ? 0 : anterior.count
        campo.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: apagar) + conteudo)
    }

    /// A foto vai para o PR e para o CLIENTE, que julga a tela por ela. O nome diz o momento: "lista vazia".
    func fotografar(_ nome: String) {
        let foto = XCTAttachment(screenshot: app.screenshot())
        foto.name = nome
        foto.lifetime = .keepAlways
        add(foto)
    }

    /// Contraste, texto cortado, botão pequeno demais ou sem nome para quem usa leitor de tela.
    func conferirAcessibilidade() throws {
        let problemas: [String]
        // Num iPhone lento, às vezes a conferência estoura o prazo dela mesma.
        do { problemas = try problemasDeAcessibilidade() } catch { problemas = try problemasDeAcessibilidade() }
        XCTAssertTrue(problemas.isEmpty, "problemas de acessibilidade\n" + problemas.joined(separator: "\n"))
    }

    private func problemasDeAcessibilidade() throws -> [String] {
        // O sistema põe caixas sem nome em volta do conteúdo. Só conta o que a pessoa lê ou toca.
        let caixas: [XCUIElement.ElementType] = [
            .application, .window, .group, .other, .scrollView, .table, .collectionView, .menuBar,
        ]
        let touchBar = app.touchBars.allElementsBoundByIndex.map(\.frame)  // o que há nela também é do sistema
        #if os(macOS)
            // A tela do Mac do GitHub tem resolução baixa, e nela a conta do contraste reprova até preto no branco.
            let conferencias = XCUIAccessibilityAuditType.all.subtracting(.contrast)
        #else
            let conferencias = XCUIAccessibilityAuditType.all
        #endif
        var problemas: [String] = []
        try app.performAccessibilityAudit(for: conferencias) { problema in
            guard let elemento = problema.element, !caixas.contains(elemento.elementType),
                !touchBar.contains(where: elemento.frame.intersects)
            else { return true }
            // "Nearly passed" é o cinza do próprio sistema. "Partially unsupported" é o item de uma lista que saiu
            // da tela quando a conferência aumentou a letra. Letra de tamanho fixo vem como "unsupported".
            let tolerados = ["nearly passed", "partially unsupported"]
            if tolerados.contains(where: problema.compactDescription.contains) { return true }
            let nomes = [elemento.label, elemento.value as? String ?? "", elemento.identifier]
            let nome = nomes.first { !$0.isEmpty } ?? "elemento sem nome"
            problemas.append("- \(problema.compactDescription): \(nome), em \(elemento.frame)")
            return true
        }
        return problemas
    }
}
