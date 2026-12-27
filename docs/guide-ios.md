# Cabinet Pédiatrie sur iPhone / iPad — installation par sideloading

L'application iOS est la même Cabinet Pédiatrie que Windows/Android (section
Médicaments incluse), 100 % hors ligne, données sur l'appareil uniquement.
Elle n'est pas sur l'App Store : elle s'installe par **sideloading**, signée
avec votre propre Apple ID via AltStore ou SideStore.

## Étape 1 — Obtenir le fichier IPA

L'IPA est produit par GitHub Actions (machine macOS de GitHub), car la
compilation iOS exige Xcode, indisponible hors Mac :

1. Ouvrez https://github.com/unpediatre/cabinet-pediatre → onglet **Actions**.
2. Choisissez **« Build iOS (IPA non signé pour sideloading) »** →
   **Run workflow** → Run workflow.
3. Attendez la fin (quelques minutes), ouvrez l'exécution terminée et
   téléchargez l'artefact **CabinetPediatrie-IPA** ; décompressez-le pour
   obtenir `CabinetPediatrie.ipa`.

## Étape 2 — Installer AltStore ou SideStore (une fois)

- **AltStore** (altstore.io) : installez AltServer sur un ordinateur
  (Windows ou Mac) sur le même Wi-Fi que l'iPhone, puis AltStore sur l'iPhone
  en suivant leur guide. Connexion avec votre Apple ID.
- **SideStore** (sidestore.io) : variante sans ordinateur après installation
  initiale, re-signature sur l'appareil via VPN local.

Utilisez votre Apple ID personnel. Un Apple ID secondaire dédié est possible
si vous préférez ne pas utiliser le principal.

## Étape 3 — Installer Cabinet Pédiatrie

1. Transférez `CabinetPediatrie.ipa` sur l'iPhone (AirDrop, Fichiers, e-mail).
2. Dans AltStore/SideStore : **Mes apps → +** → choisissez l'IPA.
3. L'app est signée avec votre Apple ID et installée. Mot de passe par
   défaut de l'application : **0000**, à changer dès la première ouverture.

## Limites à connaître (Apple ID gratuit)

- **Re-signature tous les 7 jours** : avec un Apple ID gratuit, la signature
  expire après 7 jours ; AltStore/SideStore re-signe automatiquement si les
  conditions sont réunies (même Wi-Fi + AltServer pour AltStore, VPN local
  pour SideStore), sinon rouvrez l'outil et touchez « Refresh ».
- **3 applications maximum** signées ainsi par Apple ID gratuit.
- **Compte développeur Apple payant** (99 $/an) : signature valable 1 an,
  sans limite de 3 apps.
- **Données** : conservées lors des re-signatures et des mises à jour tant
  que l'app n'est pas désinstallée et garde le même identifiant
  (tn.drmhiri.cabinet). **Désinstallation = données perdues** : faites des
  sauvegardes JSON régulières depuis l'application (bouton d'export, puis
  « Enregistrer dans Fichiers »).
- Impression : AirPrint ou PDF via le bouton Imprimer des ordonnances.

## Mise à jour de l'application

Récupérez le nouvel IPA (étape 1) et installez-le par-dessus via
AltStore/SideStore : les données sont conservées. Par prudence, exportez une
sauvegarde JSON avant chaque mise à jour.
