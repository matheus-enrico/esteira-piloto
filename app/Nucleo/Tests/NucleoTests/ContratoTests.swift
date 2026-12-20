import Foundation
import Nucleo
import Testing

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

private let endereco = ProcessInfo.processInfo.environment["URL_SERVIDOR"]

@Suite("Contrato com o servidor", .enabled(if: endereco != nil))
struct ContratoTests {
    @Test("a situação vem no formato que o aplicativo entende")
    func situacao() async throws {
        let url = try #require(URL(string: endereco ?? ""))
        let servidor = ServidorHTTP(endereco: url) { try await URLSession.shared.data(for: $0) }

        #expect(try await servidor.situacao() == "ok")
    }
}
