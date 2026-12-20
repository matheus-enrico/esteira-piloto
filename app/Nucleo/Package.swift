// swift-tools-version: 6.2
import PackageDescription

let package = Package(
    name: "Nucleo",
    platforms: [.iOS(.v26), .macOS(.v26)],
    products: [.library(name: "Nucleo", targets: ["Nucleo"])],
    targets: [
        .target(name: "Nucleo"),
        .testTarget(name: "NucleoTests", dependencies: ["Nucleo"]),
    ]
)
