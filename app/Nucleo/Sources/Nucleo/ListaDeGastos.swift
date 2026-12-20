import Foundation
import Observation

/// O estado da tela principal: o formulário, os gastos e o total.
@MainActor
@Observable
public final class ListaDeGastos {
    public var valor = ""
    public var descricao = ""
    public private(set) var avisoDoValor: String?
    public private(set) var avisoDaDescricao: String?
    public private(set) var avisoAoGuardar: String?
    /// Do registro mais recente ao mais antigo. Vazio (`nil`) quando não deu para abrir os dados.
    public private(set) var gastos: [Gasto]?

    private let guarda: any GuardaDeGastos
    private let agora: () -> Date

    public init(guarda: any GuardaDeGastos, agora: @escaping () -> Date = { .now }) {
        self.guarda = guarda
        self.agora = agora
        carregar()
    }

    public var total: String {
        // Em Decimal, a soma de valores enormes não estoura.
        Reais.texto(centavos: (gastos ?? []).reduce(Decimal.zero) { $0 + Decimal($1.centavos) })
    }

    public func registrar() {
        avisoAoGuardar = nil
        let centavos = centavosDigitados()
        let descricao = descricaoDigitada()
        guard let centavos, let descricao else { return }

        let instante = agora()
        do {
            try guarda.guardar(
                Gasto(centavos: centavos, descricao: descricao, data: Dia(instante), registradoEm: instante))
        } catch {
            avisoAoGuardar = "Não foi possível guardar o gasto. Tente de novo."
            return
        }
        valor = ""
        self.descricao = ""
        carregar()
    }

    private func centavosDigitados() -> Int? {
        do throws(ErroNoValor) {
            let centavos = try Reais.centavos(de: valor)
            avisoDoValor = nil
            return centavos
        } catch {
            avisoDoValor = error.mensagem
            return nil
        }
    }

    private func descricaoDigitada() -> String? {
        let digitada = descricao.trimmingCharacters(in: .whitespacesAndNewlines)
        avisoDaDescricao = digitada.isEmpty ? "A descrição é obrigatória." : nil
        return digitada.isEmpty ? nil : digitada
    }

    private func carregar() {
        // A tela mostra o aviso quando não há lista.
        gastos = try? guarda.listar().sorted { $0.registradoEm > $1.registradoEm }
    }
}
