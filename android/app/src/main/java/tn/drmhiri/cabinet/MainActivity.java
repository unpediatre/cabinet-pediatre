package tn.drmhiri.cabinet;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Bundle;
import android.print.PrintAttributes;
import android.print.PrintDocumentAdapter;
import android.print.PrintManager;
import android.util.Base64;
import android.webkit.JavascriptInterface;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Toast;

import java.io.OutputStream;
import java.nio.charset.StandardCharsets;

/**
 * Cabinet Pédiatrie — enveloppe Android hors-ligne.
 * Aucune permission, aucun accès réseau : l'application web embarquée
 * (assets/index.html) stocke ses données dans IndexedDB/localStorage
 * de la WebView, persistants dans le stockage privé de l'application.
 * Ponts natifs : sélecteur de fichiers (import JSON, pièces jointes),
 * enregistrement via le sélecteur Android (export/sauvegarde),
 * impression Android (imprimante ou PDF).
 */
public class MainActivity extends Activity {
    private static final int REQ_FILE_CHOOSER = 1001;
    private static final int REQ_SAVE_FILE = 1002;

    private WebView webView;
    private ValueCallback<Uri[]> filePathCallback;
    private int pendingSaveId = -1;
    private byte[] pendingSaveBytes;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        webView = new WebView(this);
        WebSettings s = webView.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);          // localStorage persistant
        s.setDatabaseEnabled(true);            // IndexedDB persistant
        s.setAllowFileAccess(true);            // assets locaux
        s.setAllowContentAccess(true);         // fichiers choisis (import)
        s.setLoadWithOverviewMode(true);
        s.setUseWideViewPort(true);
        s.setBuiltInZoomControls(true);        // zoom pincement utile sur courbes
        s.setDisplayZoomControls(false);
        s.setSupportZoom(true);
        s.setTextZoom(100);
        // Aucun réseau : tout est local, on bloque toute navigation externe.
        webView.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                String url = request.getUrl().toString();
                if (url.startsWith("file:///android_asset/") || url.startsWith("about:")
                        || url.startsWith("data:") || url.startsWith("blob:")) {
                    return false;
                }
                // Lien externe éventuel : navigateur du téléphone, jamais dans l'app.
                try {
                    startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url)));
                } catch (Exception ignored) { }
                return true;
            }
        });
        webView.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback,
                                             FileChooserParams params) {
                if (filePathCallback != null) filePathCallback.onReceiveValue(null);
                filePathCallback = callback;
                Intent intent = new Intent(Intent.ACTION_OPEN_DOCUMENT);
                intent.addCategory(Intent.CATEGORY_OPENABLE);
                intent.setType("*/*");
                String[] accept = params.getAcceptTypes();
                if (accept != null && accept.length > 0 && accept[0] != null
                        && !accept[0].isEmpty()) {
                    // Types MIME seulement (les extensions .json ne sont pas des MIME).
                    java.util.List<String> mimes = new java.util.ArrayList<>();
                    for (String a : accept) {
                        if (a != null && a.contains("/")) mimes.add(a.trim());
                    }
                    if (!mimes.isEmpty()) {
                        intent.putExtra(Intent.EXTRA_MIME_TYPES,
                                mimes.toArray(new String[0]));
                    }
                }
                if (params.getMode() == FileChooserParams.MODE_OPEN_MULTIPLE) {
                    intent.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true);
                }
                try {
                    startActivityForResult(intent, REQ_FILE_CHOOSER);
                } catch (Exception e) {
                    filePathCallback = null;
                    return false;
                }
                return true;
            }
        });
        webView.addJavascriptInterface(new Bridge(), "AndroidBridge");
        setContentView(webView);
        if (savedInstanceState == null) {
            webView.loadUrl("file:///android_asset/index.html");
        } else {
            webView.restoreState(savedInstanceState);
        }
    }

    /** Pont appelé par bridge.js (injecté dans la copie APK de l'application). */
    public class Bridge {
        @JavascriptInterface
        public void saveText(final int id, final String name, final String contents) {
            runOnUiThread(() -> startSave(id, name,
                    contents.getBytes(StandardCharsets.UTF_8)));
        }

        @JavascriptInterface
        public void saveBytes(final int id, final String name, final String base64) {
            runOnUiThread(() -> {
                try {
                    startSave(id, name, Base64.decode(base64, Base64.DEFAULT));
                } catch (Exception e) {
                    saveDone(id, false, "Données illisibles");
                }
            });
        }

        @JavascriptInterface
        public void printHtml(final String html) {
            runOnUiThread(() -> printHtmlNative(html));
        }
    }

    private void startSave(int id, String name, byte[] bytes) {
        pendingSaveId = id;
        pendingSaveBytes = bytes;
        Intent intent = new Intent(Intent.ACTION_CREATE_DOCUMENT);
        intent.addCategory(Intent.CATEGORY_OPENABLE);
        intent.setType(mimeFor(name));
        intent.putExtra(Intent.EXTRA_TITLE, name);
        try {
            startActivityForResult(intent, REQ_SAVE_FILE);
        } catch (Exception e) {
            saveDone(id, false, "Aucune application d'enregistrement disponible");
            pendingSaveId = -1;
            pendingSaveBytes = null;
        }
    }

    private String mimeFor(String name) {
        String n = name == null ? "" : name.toLowerCase();
        if (n.endsWith(".json")) return "application/json";
        if (n.endsWith(".pdf")) return "application/pdf";
        if (n.endsWith(".txt")) return "text/plain";
        if (n.endsWith(".csv")) return "text/csv";
        if (n.endsWith(".html")) return "text/html";
        return "application/octet-stream";
    }

    private void saveDone(int id, boolean ok, String msg) {
        String js = "window.__cpSaveDone && window.__cpSaveDone(" + id + "," + ok
                + ",\"" + (msg == null ? "" : msg.replace("\\", "\\\\").replace("\"", "\\\""))
                + "\")";
        webView.evaluateJavascript(js, null);
        if (ok) Toast.makeText(this, "Fichier enregistré", Toast.LENGTH_SHORT).show();
    }

    private void printHtmlNative(String html) {
        final WebView printView = new WebView(this);
        printView.getSettings().setJavaScriptEnabled(true);
        printView.setWebViewClient(new WebViewClient() {
            @Override
            public void onPageFinished(WebView view, String url) {
                PrintManager pm = (PrintManager) getSystemService(PRINT_SERVICE);
                if (pm == null) return;
                PrintDocumentAdapter adapter =
                        view.createPrintDocumentAdapter("Cabinet Pédiatrie");
                pm.print("Cabinet Pédiatrie", adapter,
                        new PrintAttributes.Builder().build());
            }
        });
        printView.loadDataWithBaseURL("file:///android_asset/", html,
                "text/html", "UTF-8", null);
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == REQ_FILE_CHOOSER) {
            if (filePathCallback == null) return;
            Uri[] results = null;
            if (resultCode == RESULT_OK && data != null) {
                if (data.getClipData() != null) {
                    int count = data.getClipData().getItemCount();
                    results = new Uri[count];
                    for (int i = 0; i < count; i++) {
                        results[i] = data.getClipData().getItemAt(i).getUri();
                    }
                } else if (data.getData() != null) {
                    results = new Uri[]{data.getData()};
                }
            }
            filePathCallback.onReceiveValue(results);
            filePathCallback = null;
        } else if (requestCode == REQ_SAVE_FILE) {
            int id = pendingSaveId;
            byte[] bytes = pendingSaveBytes;
            pendingSaveId = -1;
            pendingSaveBytes = null;
            if (id < 0) return;
            if (resultCode != RESULT_OK || data == null || data.getData() == null
                    || bytes == null) {
                saveDone(id, false, "Enregistrement annulé");
                return;
            }
            try (OutputStream out = getContentResolver().openOutputStream(data.getData())) {
                if (out == null) throw new Exception("flux null");
                out.write(bytes);
                out.flush();
                saveDone(id, true, null);
            } catch (Exception e) {
                saveDone(id, false, "Écriture impossible : " + e.getMessage());
            }
        }
    }

    @Override
    public void onBackPressed() {
        // Ferme d'abord l'aperçu d'impression s'il est ouvert,
        // sinon navigation interne, sinon mise en arrière-plan sans tuer l'app.
        webView.evaluateJavascript(
                "(function(){var o=document.getElementById('cpPrintOv');"
                        + "if(o){o.remove();return 'closed';}return 'none';})()",
                value -> {
                    if (value != null && value.contains("closed")) return;
                    if (webView.canGoBack()) webView.goBack();
                    else moveTaskToBack(true);
                });
    }

    @Override
    protected void onSaveInstanceState(Bundle outState) {
        super.onSaveInstanceState(outState);
        if (webView != null) webView.saveState(outState);
    }

    @Override
    protected void onPause() {
        if (webView != null) webView.onPause();
        super.onPause();
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (webView != null) webView.onResume();
    }
}
