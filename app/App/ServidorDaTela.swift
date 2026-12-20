import Foundation
import Nucleo

/// Nos testes de tela não há servidor: este responde no lugar dele.
private struct ServidorDeMentira: Servidor {
    func situacao() async throws -> String { "de mentira" }
}

enum ServidorDaTela {
    static func escolhido() -> any Servidor {
        let opcoes = UserDefaults.standard
        guard opcoes.string(forKey: "teste") == nil,
            let endereco = URL(string: opcoes.string(forKey: "URL_SERVIDOR") ?? "https://servidor.exemplo.com")
        else { return ServidorDeMentira() }
        return ServidorHTTP(endereco: endereco) { try await URLSession.shared.data(for: $0) }
    }
}
