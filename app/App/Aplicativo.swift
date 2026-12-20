import Nucleo
import SwiftUI

@main
struct Aplicativo: App {
    @State private var lista = ListaDeGastos(
        guarda: GuardaDeGastosNoAparelho(teste: UserDefaults.standard.string(forKey: "teste")))

    var body: some Scene {
        WindowGroup {
            TelaInicial(lista: lista)
        }
    }
}
