import SwiftUI

@main
struct CabinetPediatrieApp: App {
    var body: some Scene {
        WindowGroup {
            ContentView()
                .ignoresSafeArea(.container, edges: .bottom)
        }
    }
}

struct ContentView: View {
    var body: some View {
        WebViewContainer()
    }
}
