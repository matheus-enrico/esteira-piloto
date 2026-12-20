import XCTest

/// Base dos testes de tela: abre o aplicativo, fotografa e confere a acessibilidade.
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

    /// A foto vai para o PR e para o CLIENTE, que julga a tela por ela. O nome diz o momento: "lista vazia".
    func fotografar(_ nome: String) {
        let foto = XCTAttachment(screenshot: app.screenshot())
        foto.name = nome
        foto.lifetime = .keepAlways
        add(foto)
    }

    /// Contraste, texto cortado, botão pequeno demais ou sem nome para quem usa leitor de tela.
    func conferirAcessibilidade() throws {
        #if os(macOS)
            // No Mac, o sistema põe caixas sem nome em volta do conteúdo. Só conta o que a pessoa usa.
            let caixas: [XCUIElement.ElementType] = [
                .application, .window, .group, .other, .scrollView, .touchBar, .menuBar,
            ]
            try app.performAccessibilityAudit { problema in
                problema.element.map { caixas.contains($0.elementType) } ?? true
            }
        #else
            try app.performAccessibilityAudit()
        #endif
    }
}
