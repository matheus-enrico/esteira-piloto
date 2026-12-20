import Foundation
import Nucleo
import Testing

@Test(
    "aceita vírgula ou ponto nos centavos",
    arguments: [
        ("12,50", 1250), ("12.50", 1250), ("12", 1200), ("12,5", 1250), ("12.5", 1250), ("0,01", 1), ("0.01", 1),
        (" 7,00 ", 700), ("0012,50", 1250), ("1000", 100_000), ("00000000000000000000000001,00", 100),
        ("92233720368547758,07", Int.max),
    ])
func aceitaVirgulaOuPonto(digitado: String, esperado: Int) throws {
    #expect(try Reais.centavos(de: digitado) == esperado)
}

@Test(
    "recusa zero, negativo, formato inválido e mais de duas casas",
    arguments: [
        "0", "0,00", "0.00", "0,0", "0.0", "000", "00000000000000000000000000,00", "-0", "-0,01", "-5", "-12.50", "",
        " ", "\t\n", "abc", "12,345", "12.345", "1.234", "1.234,56", "1,234.56", "12,", "12.", ",50", ".50", "1,2,3",
        "1.2.3", "+5", "1 000", "1e3", "١٢", "R$ 5",
    ])
func recusaValorInvalido(digitado: String) {
    #expect(throws: ErroNoValor.invalido) { try Reais.centavos(de: digitado) }
}

@Test(
    "recusa valor que não cabe em centavos",
    arguments: ["92233720368547758,08", "92233720368547759", "99999999999999999999999999999"])
func recusaValorGrandeDemais(digitado: String) {
    #expect(throws: ErroNoValor.grandeDemais) { try Reais.centavos(de: digitado) }
}

@Test(
    "escreve o valor em reais",
    arguments: [
        (0, "R$\u{A0}0,00"), (1, "R$\u{A0}0,01"), (5, "R$\u{A0}0,05"), (123_456, "R$\u{A0}1.234,56"),
        (100_000_000, "R$\u{A0}1.000.000,00"),
    ])
func escreveEmReais(centavos: Int, esperado: String) {
    #expect(Reais.texto(centavos: Decimal(centavos)) == esperado)
}
