import XCTest

final class TelaInicialTests: TesteDeTela {
    func testMostraATelaInicial() throws {
        abrir()

        XCTAssertTrue(texto("Projeto novo").waitForExistence(timeout: 20))
        fotografar("tela inicial")
        try conferirAcessibilidade()
    }
}
