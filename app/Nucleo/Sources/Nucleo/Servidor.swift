import Foundation
import Observation

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

/// Quem sabe se o servidor está no ar.
public protocol Servidor: Sendable {
    func situacao() async throws -> String
}

/// O servidor de verdade. Recebe quem faz o pedido, para ser testado sem rede.
public struct ServidorHTTP: Servidor {
    public typealias Pedido = @Sendable (URLRequest) async throws -> (Data, URLResponse)

    private struct Saude: Decodable { let situacao: String }

    private let endereco: URL
    private let pedir: Pedido

    public init(endereco: URL, pedir: @escaping Pedido) {
        self.endereco = endereco
        self.pedir = pedir
    }

    public func situacao() async throws -> String {
        let (dados, _) = try await pedir(URLRequest(url: endereco.appending(path: "saude")))
        return try JSONDecoder().decode(Saude.self, from: dados).situacao
    }
}

/// O que a tela inicial mostra sobre o servidor.
@MainActor
@Observable
public final class EstadoDoServidor {
    public private(set) var texto = "Procurando o servidor"
    private let servidor: any Servidor

    public init(servidor: any Servidor) {
        self.servidor = servidor
    }

    public func conferir() async {
        do {
            texto = "Servidor: \(try await servidor.situacao())"
        } catch {
            texto = "Não foi possível falar com o servidor"
        }
    }
}
