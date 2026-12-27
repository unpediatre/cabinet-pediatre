<script>
/* Pont Android Cabinet Pédiatrie — injecté dans la copie APK uniquement.
   Branche l'application sur les fonctions natives : enregistrement de fichiers
   (sélecteur Android), impression/PDF Android. Aucune logique métier modifiée. */
(function () {
  var seq = 0, pending = {};
  window.__cpSaveDone = function (id, ok, msg) {
    var p = pending[id]; if (!p) return; delete pending[id];
    if (ok) p.resolve(true); else p.reject(new Error(msg || 'Enregistrement annulé'));
  };
  function b64(bytes) {
    var s = '', CH = 0x8000;
    for (var i = 0; i < bytes.length; i += CH)
      s += String.fromCharCode.apply(null, bytes.slice(i, i + CH));
    return btoa(s);
  }
  window.__TAURI__ = { core: { invoke: function (cmd, args) {
    return new Promise(function (resolve, reject) {
      var id = ++seq; pending[id] = { resolve: resolve, reject: reject };
      try {
        if (cmd === 'save_text') AndroidBridge.saveText(id, args.name, args.contents);
        else if (cmd === 'save_bytes') AndroidBridge.saveBytes(id, args.name, b64(args.bytes));
        else { delete pending[id]; reject(new Error('Commande inconnue')); }
      } catch (e) { delete pending[id]; reject(e); }
    });
  } } };
  /* Impression : aperçu intégré (même principe que la version Tauri),
     bouton Imprimer -> impression Android (imprimante ou PDF). */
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
        try {
          var html = '<!DOCTYPE html>\n' + fr.contentDocument.documentElement.outerHTML;
          AndroidBridge.printHtml(html);
        } catch (e) { alert('Impression impossible : ' + e.message); }
      };
      ov.querySelector('[data-a=c]').onclick = function () { ov.remove(); };
      try { w.close = function () { ov.remove(); }; } catch (e) {}
      return w;
    };
    window.print = function () {
      try { AndroidBridge.printHtml('<!DOCTYPE html>\n' + document.documentElement.outerHTML); }
      catch (e) {}
    };
  });
})();
</script>
