/// A saudação da tela inicial, conforme a hora do dia.
public enum Saudacao {
    public static func texto(hora: Int) -> String {
        switch hora {
        case 5..<12: "Bom dia"
        case 12..<18: "Boa tarde"
        default: "Boa noite"
        }
    }
}
