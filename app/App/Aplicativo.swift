import Nucleo
import SwiftUI

@main
struct Aplicativo: App {
    @State private var lista = ListaDeGastos(
        guarda: GuardaDeGastosNoAparelho(
            .escolher(
                teste: UserDefaults.standard.bool(forKey: "teste"),
                arquivoDeTeste: UserDefaults.standard.string(forKey: "arquivoDeTeste"))))

    var body: some Scene {
        WindowGroup {
            TelaInicial(lista: lista)
        }
    }
}
