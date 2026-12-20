/// Quem guarda os gastos no aparelho.
@MainActor
public protocol GuardaDeGastos {
    /// Todos os gastos, em qualquer ordem.
    func listar() throws -> [Gasto]
    /// Se der erro, o gasto não foi guardado.
    func guardar(_ gasto: Gasto) throws
}

/// Onde os gastos ficam: no aparelho ou, nos testes, longe dos dados da pessoa.
public enum LugarDosDados: Equatable, Sendable {
    case aparelho
    case memoria
    case arquivoDeTeste(String)

    public static func escolher(teste: Bool, arquivoDeTeste: String?) -> LugarDosDados {
        guard teste else { return .aparelho }
        return arquivoDeTeste.map(LugarDosDados.arquivoDeTeste) ?? .memoria
    }
}
