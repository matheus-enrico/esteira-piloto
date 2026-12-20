import XCTest

/// Usa o aplicativo do começo ao fim, como uma pessoa, e fotografa cada momento. É o único teste que roda
/// também no iPhone, onde cada passo é lento: continua sendo um só, e cresce com o aplicativo.
final class Passeio: TesteDeTela {
    func testPasseio() throws {
        abrir()

        XCTAssertTrue(texto("Projeto novo").waitForExistence(timeout: 20))
        XCTAssertTrue(texto("Servidor: de mentira").waitForExistence(timeout: 20))
        fotografar("tela inicial")
        try conferirAcessibilidade()
    }
}
