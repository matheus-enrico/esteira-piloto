import Foundation

public enum ErroNoValor: Error, Equatable {
    case invalido
    case grandeDemais

    public var mensagem: String {
        switch self {
        case .invalido: "O valor deve ser maior que zero e ter no máximo duas casas decimais."
        case .grandeDemais: "O valor é grande demais para ser registrado."
        }
    }
}

/// Dinheiro é contado em centavos inteiros, para não perder precisão.
public enum Reais {
    /// Lê o que a pessoa digitou: vírgula ou ponto nos centavos, sem separador de milhar.
    public static func centavos(de texto: String) throws(ErroNoValor) -> Int {
        let digitado = texto.trimmingCharacters(in: .whitespaces)
        guard let partes = digitado.wholeMatch(of: /([0-9]+)(?:[.,]([0-9]{1,2}))?/) else { throw .invalido }
        // "12,5" são 50 centavos, e não 5.
        let fracao = (partes.2 ?? "").padding(toLength: 2, withPad: "0", startingAt: 0)
        // Só há algarismos: se não vira Int, é porque não cabe.
        guard let centavos = Int(partes.1 + fracao) else { throw .grandeDemais }
        guard centavos > 0 else { throw .invalido }
        return centavos
    }

    public static func texto(centavos: Decimal) -> String {
        (centavos / 100).formatted(.currency(code: "BRL").locale(Locale(identifier: "pt_BR")))
    }
}
