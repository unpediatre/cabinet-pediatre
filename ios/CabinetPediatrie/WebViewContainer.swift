import SwiftUI
import WebKit
import UIKit
import UniformTypeIdentifiers

/// Enveloppe WKWebView de Cabinet Pédiatrie.
/// - Application web embarquée (index.html), 100 % hors ligne.
/// - Stockage persistant par défaut (IndexedDB / localStorage survivent
///   à la fermeture ; ils sont perdus si l'app est désinstallée).
/// - Ponts natifs : enregistrement de sauvegarde (feuille de partage iOS),
///   impression AirPrint/PDF. L'import de fichiers passe par les
///   <input type="file"> natifs de WKWebView.
/// Aucune donnée ne sort de l'appareil, aucun tracker, aucun réseau requis.
struct WebViewContainer: UIViewControllerRepresentable {
    func makeUIViewController(context: Context) -> WebViewController {
        WebViewController()
    }
    func updateUIViewController(_ controller: WebViewController, context: Context) {}
}

final class WebViewController: UIViewController, WKNavigationDelegate, WKUIDelegate,
                               WKScriptMessageHandlerWithReply {

    private var webView: WKWebView!

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .systemBackground

        let config = WKWebViewConfiguration()
        config.websiteDataStore = .default()          // persistant
        config.preferences.javaScriptCanOpenWindowsAutomatically = true
        if #available(iOS 14.0, *) {
            config.defaultWebpagePreferences.allowsContentJavaScript = true
        }
        let ucc = WKUserContentController()
        ucc.addScriptMessageHandler(self, contentWorld: .page, name: "cabinetBridge")
        ucc.addUserScript(WKUserScript(source: Self.bridgeJS,
                                       injectionTime: .atDocumentStart,
                                       forMainFrameOnly: true))
        config.userContentController = ucc

        webView = WKWebView(frame: view.bounds, configuration: config)
        webView.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        webView.navigationDelegate = self
        webView.uiDelegate = self
        webView.allowsBackForwardNavigationGestures = true
        view.addSubview(webView)

        if let url = Bundle.main.url(forResource: "index", withExtension: "html") {
            webView.loadFileURL(url, allowingReadAccessTo: url.deletingLastPathComponent())
        }
    }

    // MARK: - Pont natif (équivalent Android : save_text / save_bytes / print)
    func userContentController(_ userContentController: WKUserContentController,
                               didReceive message: WKScriptMessage,
                               replyHandler: @escaping (Any?, String?) -> Void) {
        guard let body = message.body as? [String: Any],
              let cmd = body["cmd"] as? String else {
            replyHandler(nil, "Commande invalide"); return
        }
        switch cmd {
        case "save_text":
            let name = (body["name"] as? String) ?? "sauvegarde.json"
            let contents = (body["contents"] as? String) ?? ""
            share(data: Data(contents.utf8), name: name, reply: replyHandler)
        case "save_bytes":
            let name = (body["name"] as? String) ?? "fichier.bin"
            let b64 = (body["base64"] as? String) ?? ""
            guard let data = Data(base64Encoded: b64) else {
                replyHandler(nil, "Données illisibles"); return
            }
            share(data: data, name: name, reply: replyHandler)
        case "print_html":
            printHTML((body["html"] as? String) ?? "")
            replyHandler(true, nil)
        default:
            replyHandler(nil, "Commande inconnue")
        }
    }

    /// Enregistrement via la feuille de partage iOS : « Enregistrer dans
    /// Fichiers », AirDrop, e-mail… L'utilisateur choisit la destination.
    private func share(data: Data, name: String,
                       reply: @escaping (Any?, String?) -> Void) {
        let tmp = FileManager.default.temporaryDirectory.appendingPathComponent(name)
        do { try data.write(to: tmp, options: .atomic) }
        catch { reply(nil, "Écriture impossible : \(error.localizedDescription)"); return }
        let picker = UIActivityViewController(activityItems: [tmp], applicationActivities: nil)
        picker.completionWithItemsHandler = { _, completed, _, error in
            if let error = error { reply(nil, error.localizedDescription) }
            else if completed { reply(true, nil) }
            else { reply(nil, "Enregistrement annulé") }
        }
        if let pop = picker.popoverPresentationController {
            pop.sourceView = view
            pop.sourceRect = CGRect(x: view.bounds.midX, y: view.bounds.midY, width: 1, height: 1)
        }
        present(picker, animated: true)
    }

    private func printHTML(_ html: String) {
        let info = UIPrintInfo(dictionary: nil)
        info.outputType = .general
        info.jobName = "Cabinet Pédiatrie"
        let controller = UIPrintInteractionController.shared
        controller.printInfo = info
        controller.printFormatter = UIMarkupTextPrintFormatter(markupText: html)
        controller.present(animated: true, completionHandler: nil)
    }

    // MARK: - Navigation : liens externes (ex. Hippocrate) dans Safari,
    // l'application embarquée reste dans la WebView.
    func webView(_ webView: WKWebView,
                 decidePolicyFor navigationAction: WKNavigationAction,
                 decisionHandler: @escaping (WKNavigationActionPolicy) -> Void) {
        if let url = navigationAction.request.url,
           let scheme = url.scheme?.lowercased(),
           scheme == "http" || scheme == "https" {
            UIApplication.shared.open(url)
            decisionHandler(.cancel)
            return
        }
        decisionHandler(.allow)
    }

    func webView(_ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration,
                 for navigationAction: WKNavigationAction,
                 windowFeatures: WKWindowFeatures) -> WKWebView? {
        if let url = navigationAction.request.url,
           let scheme = url.scheme?.lowercased(),
           scheme == "http" || scheme == "https" {
            UIApplication.shared.open(url)
        }
        return nil
    }

    // MARK: - Pont JavaScript injecté (même contrat que la version Android)
    private static let bridgeJS = """
    (function () {
      function b64(bytes) {
        var s = '', CH = 0x8000;
        for (var i = 0; i < bytes.length; i += CH)
          s += String.fromCharCode.apply(null, bytes.slice(i, i + CH));
        return btoa(s);
      }
      window.__TAURI__ = { core: { invoke: function (cmd, args) {
        if (cmd === 'save_text')
          return window.webkit.messageHandlers.cabinetBridge
            .postMessage({cmd: 'save_text', name: args.name, contents: args.contents});
        if (cmd === 'save_bytes')
          return window.webkit.messageHandlers.cabinetBridge
            .postMessage({cmd: 'save_bytes', name: args.name, base64: b64(args.bytes)});
        return Promise.reject(new Error('Commande inconnue'));
      } } };
      document.addEventListener('DOMContentLoaded', function () {
        window.open = function () {
          var ov = document.createElement('div');
          ov.className = 'cp-print-ov'; ov.id = 'cpPrintOv';
          ov.innerHTML = '<div class="cp-print-bar"><button type="button" class="cp-btn" data-a="p">🖨️ Imprimer / PDF</button><button type="button" class="cp-btn alt" data-a="c">✕ Fermer</button></div>';
          var fr = document.createElement('iframe');
          fr.style.cssText = 'flex:1;width:100%;border:none;background:#fff';
          ov.appendChild(fr); document.body.appendChild(ov);
          var w = fr.contentWindow;
          ov.querySelector('[data-a=p]').onclick = function () {
            var html = '<!DOCTYPE html>\\n' + fr.contentDocument.documentElement.outerHTML;
            window.webkit.messageHandlers.cabinetBridge
              .postMessage({cmd: 'print_html', html: html});
          };
          ov.querySelector('[data-a=c]').onclick = function () { ov.remove(); };
          try { w.close = function () { ov.remove(); }; } catch (e) {}
          return w;
        };
        window.print = function () {
          window.webkit.messageHandlers.cabinetBridge.postMessage(
            {cmd: 'print_html', html: '<!DOCTYPE html>\\n' + document.documentElement.outerHTML});
        };
      });
    })();
    """
}
