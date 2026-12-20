/// Quem guarda os gastos no aparelho.
@MainActor
public protocol GuardaDeGastos {
    /// Todos os gastos, em qualquer ordem.
    func listar() throws -> [Gasto]
    /// Se der erro, o gasto não foi guardado.
    func guardar(_ gasto: Gasto) throws
}
