# Installateur Cabinet Pédiatrie 1.5.0

Modernisation de l'installateur Windows (remplace celui de `../installer/`,
conservé tel quel). Même principe qu'avant — un seul exécutable autonome,
programme embarqué, mise à jour en place préservant les données — mais
interface contemporaine et installation fluide, sans gel.

## Ce qui change par rapport à la 1.4.0

- **Windows 10/11 : interface moderne HTML/CSS dans WebView2** (le même
  moteur que Tauri, déjà utilisé par l'application) : barre latérale avec
  étapes, cartes, interrupteurs, progression animée avec liste d'étapes,
  confirmations en fenêtre intégrée. Accent teal `#1F6F78`.
- **Windows 7/8 : interface native modernisée** (WebView2 n'y est plus
  supporté) : styles visuels Windows actuels (comctl32 v6), conscience DPI
  (plus de fenêtre floue à 125/150 %), icône, barre de progression,
  fenêtre centrée. Même repli automatique sous Windows 10/11 si le runtime
  WebView2 est absent.
- **Plus aucun gel** : l'installation tourne hors du thread d'interface,
  avec progression réelle (copie par blocs). La 1.4 installait de façon
  synchrone dans le gestionnaire de clic.
- **Plus de fenêtres console fugaces ni d'attentes PowerShell** : registre,
  détection/fermeture de l'application et raccourcis passent par les API
  Windows directes (advapi32, Toolhelp, IShellLink). PowerShell ne sert
  plus qu'à l'élévation pare-feu (attendue et vérifiée) et en repli
  raccourci. La 1.4 lançait `reg`, `tasklist`, `taskkill` et deux
  PowerShell (un par raccourci, ~1 s chacun).
- **Sélecteur de dossier moderne** (IFileOpenDialog, repli ancien dialogue),
  raccourcis bureau/menu Démarrer résolus via les dossiers connus Windows
  (redirections OneDrive prises en compte).
- **Fermeture propre de l'application** avant mise à jour (WM_CLOSE, comme
  un clic sur la croix ; forcée seulement après 5 s sans réponse), avec
  confirmation explicite. Réessais si l'exécutable reste verrouillé un
  instant (antivirus).
- **Validation du dossier** : refus des dossiers système, de la racine du
  disque, des partages réseau et du dossier des données patients.
- Enregistrement Windows enrichi (taille estimée, désinstallation
  silencieuse déclarée), une seule fenêtre d'installation à la fois,
  désinstalleur qui ne se supprime que s'il est bien `Desinstaller.exe`.

## Comportement conservé

- Détection de l'installation existante (registre
  `HKCU\Software\CabinetPediatrie`, sinon ancien emplacement
  `%LOCALAPPDATA%\CabinetPediatrie`) et **mise à jour en place** : seul le
  programme est remplacé, `%APPDATA%\CabinetPediatrie` (données, réglages,
  mots de passe, appairage) n'est jamais touché.
- Choix du dossier (Parcourir), raccourcis bureau/menu Démarrer, option
  pare-feu port 8765 (réseau privé, confirmation UAC), lancement immédiat
  en fin d'installation.
- Désinstallation propre, **données conservées sauf case explicite**
  (avec confirmation renforcée).
- Silencieux : `Installateur.exe /S [/D=<dossier>]`,
  `Desinstaller.exe /uninstall [/S] [/DELETEDATA]`.
  Codes de sortie : 0 succès, 1 échec, 2 application impossible à fermer.

## Sécurité de l'interface WebView2

Mini-serveur local éphémère : écoute `127.0.0.1` uniquement, port
aléatoire, jeton aléatoire de 32 octets exigé sur la page et chaque appel
API (comparaison en temps constant), corps JSON bornés à champs typés
(aucune commande arbitraire depuis l'interface), chemin validé côté
serveur, lancement limité à l'exécutable qui vient d'être installé,
profil WebView2 temporaire supprimé à la fermeture, CSP stricte.

## Construire

```sh
./build_installer.sh
```

Produit dans `dist/` :

- `CabinetPediatrie-Installation-1.5.0-Windows10-11.exe`
- `CabinetPediatrie-Installation-1.5.0-Windows7-8.exe` (Go 1.20, vérifié
  sans `GetSystemTimePreciseAsFileTime`)

Le script lance les tests (Go récent et Go 1.20), l'analyse statique des
deux variantes Windows, puis vérifie les PE produits (amd64, sous-système
GUI, icône embarquée).

**Avant publication** : remplacer `app.exe` par l'application finale 1.5.0
Windows 10/11 et `app-win7.exe` par sa variante Windows 7/8, puis relancer
le script. Les fichiers actuels sont des placeholders (copies des
`app.exe` 1.4.0 des installateurs existants).

## Tester l'interface sans Windows

```sh
go run . -mode update        # ou install / uninstall, -running pour simuler l'app ouverte
./make_captures.sh           # régénère captures/ (Chromium headless)
```

## Fichiers

| Fichier | Rôle |
|---|---|
| `logic.go` | Version, détection, arguments, validation des chemins (pur, testé) |
| `core.go` | Moteur install/désinstall asynchrone avec progression |
| `server.go` + `ui.html` | Interface moderne WebView2 (serveur local à jeton) |
| `webview_windows.go` | Fenêtre WebView2 Windows 10/11 |
| `native_windows.go` | Interface native modernisée (Windows 7/8, repli) |
| `platform_windows.go` | Actions système Windows réelles |
| `win32_windows.go` | Registre, processus, COM (raccourcis, sélecteur) |
| `platform_other.go` + `main_other.go` | Démo Linux (tests, captures) |
| `logic_test.go`, `server_test.go` | Tests unitaires et de flux complet |

## Limites connues

- Pas de Windows réel dans l'environnement de développement : les deux
  exécutables sont compilés et vérifiés statiquement, l'interface et le
  flux complet sont testés via la démo Linux, mais l'installation réelle
  (WebView2, COM, UAC pare-feu, Windows 7/8) reste à valider sur poste.
- Exécutables non signés (comme avant) : SmartScreen peut avertir.
- Pourquoi pas Tauri ici : pas de chaîne Rust dans l'environnement, et
  Tauri ne cible plus Windows 7/8. Go + WebView2 donne le même rendu que
  Tauri sous Windows 10/11 (même moteur) tout en gardant un seul code
  pour le repli Windows 7/8 et le mode silencieux.
