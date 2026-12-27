# Cabinet Pédiatrie — version Android (APK)

Application de gestion de cabinet du Dr MHIRI Kais, version Android hors-ligne.
Aucun accès Internet, aucune permission demandée : tout reste sur le téléphone.

## Installation

1. Transférez `cabinet-pediatrie.apk` sur le téléphone (câble, WhatsApp, e-mail…).
2. Touchez le fichier. Android demandera d'autoriser l'installation depuis
   cette source : acceptez (« Autoriser depuis cette source », puis retour).
3. Touchez « Installer », puis « Ouvrir ». L'icône « Cabinet Pédiatrie »
   apparaît sur l'écran d'accueil.
4. Connexion : mot de passe par défaut **0000** (médecin et secrétaire).
   **Changez-le dès la première ouverture** dans 🗄️ Données.

Android peut afficher un avertissement « application inconnue » : c'est normal
pour une application installée directement, hors Play Store. Cette version est
signée avec une clé de développement (debug) : installation manuelle uniquement,
pas de publication Play Store en l'état.

## Vos données

- Elles vivent **dans le téléphone uniquement** (stockage privé de
  l'application), et survivent à la fermeture de l'application.
- Elles sont **perdues si vous désinstallez l'application** ou effacez ses
  données dans les réglages Android.
- Faites une **sauvegarde JSON régulière** : 🗄️ Données → Exporter, puis
  choisissez l'emplacement dans le sélecteur Android (Documents, carte SD…).
  Gardez ce fichier ailleurs que sur le téléphone.
- Pour reprendre vos fiches existantes : 🗄️ Données → Importer, choisissez
  votre fichier JSON de sauvegarde (exporté depuis la version Windows ou web).

## Au quotidien

- **Import** (JSON, images, PDF en pièces jointes) : le sélecteur de fichiers
  Android s'ouvre normalement.
- **Export / sauvegarde** : le sélecteur Android demande où enregistrer.
- **Impression** (ordonnance, courbes, dossier) : aperçu intégré, puis bouton
  « Imprimer / PDF » → imprimante du réseau ou enregistrement en PDF.
- **Bouton retour** : ferme l'aperçu d'impression, sinon revient en arrière,
  sinon met l'application en arrière-plan sans la fermer.
- **Rotation** : portrait et paysage acceptés, sans perte de saisie.
- **Hors-ligne total** : aucune connexion requise, rien ne sort du téléphone.

## Limites honnêtes

- **Pas de synchronisation multiposte** dans cette version Android : c'est
  l'application monoposte. La synchronisation secrétaire–médecin reste la
  version Windows multiposte sur le réseau du cabinet. Entre le téléphone et
  le cabinet, l'échange se fait par export/import JSON.
- Signée en clé de développement : installation manuelle, avertissement
  Android possible, pas de Play Store.
- Android 8.0 minimum. Testée de notre côté par contrôles automatisés
  complets ; le test réel sur votre HONOR reste à confirmer — signalez tout
  comportement anormal, il sera corrigé.
- Pensez à la sauvegarde JSON : c'est votre seule copie si le téléphone est
  perdu ou réinitialisé.
