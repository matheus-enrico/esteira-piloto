import Foundation
import Nucleo
import Testing

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

private struct SemServidor: Servidor {
    func situacao() async throws -> String { throw URLError(.cannotConnectToHost) }
}

@MainActor
@Test("mostra a situação que o servidor respondeu")
func mostraASituacao() async throws {
    let endereco = try #require(URL(string: "http://exemplo.test"))
    let servidor = ServidorHTTP(endereco: endereco) { pedido in
        #expect(pedido.url?.absoluteString == "http://exemplo.test/saude")
        let resposta = URLResponse(url: endereco, mimeType: nil, expectedContentLength: 0, textEncodingName: nil)
        return (Data(#"{"situacao":"ok"}"#.utf8), resposta)
    }
    let estado = EstadoDoServidor(servidor: servidor)

    await estado.conferir()

    #expect(estado.texto == "Servidor: ok")
}

@MainActor
@Test("avisa quando o servidor não responde")
func avisaSemServidor() async {
    let estado = EstadoDoServidor(servidor: SemServidor())

    await estado.conferir()

    #expect(estado.texto == "Não foi possível falar com o servidor")
}
