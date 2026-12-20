import Nucleo
import Testing

@Test(
    "cumprimenta conforme a hora", arguments: [(5, "Bom dia"), (12, "Boa tarde"), (18, "Boa noite"), (4, "Boa noite")])
func cumprimentaConformeAHora(hora: Int, esperado: String) {
    #expect(Saudacao.texto(hora: hora) == esperado)
}
