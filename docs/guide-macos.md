# Cabinet Pédiatrie — version macOS

Application de gestion du cabinet pour Mac, **Intel et Apple Silicon**
(binaire universel), avec la section **💊 Médicaments** (base AMM DPM
embarquée, recherche nom/DCI hors-ligne) et le **multiposte** : ce Mac
peut héberger les données du cabinet, le poste secrétaire s'y connecte
par le réseau local avec un code d'appairage. Aucun cloud, aucune donnée
ne sort du cabinet.

## Installation

1. Décompressez `CabinetPediatrie-macOS.zip` (double-clic).
2. Glissez **Cabinet Pédiatrie.app** dans le dossier **Applications**.
3. **Premier lancement — avertissement Gatekeeper.** L'application n'est
   pas signée par un compte développeur Apple payant, macOS affichera
   donc « impossible d'ouvrir car le développeur ne peut pas être
   vérifié ». Ce n'est pas un virus, c'est l'absence de signature Apple.
   Pour l'autoriser, une seule fois :
   - **Clic droit** (ou Ctrl + clic) sur l'application → **Ouvrir** →
     confirmez **Ouvrir** ; ou, sur les macOS récents :
   - **Réglages Système → Confidentialité et sécurité**, descendez
     jusqu'au message concernant Cabinet Pédiatrie → **Ouvrir quand même**.
4. L'application s'ouvre dans sa propre fenêtre si Google Chrome,
   Microsoft Edge, Brave ou Chromium est installé ; sinon dans votre
   navigateur par défaut (Safari). Dans ce second cas, laissez
   l'application ouverte pendant l'utilisation.

## Premier usage

- Mot de passe par défaut : **0000** — changez-le dès la première
  ouverture (🗄️ Données), pour le médecin et pour la secrétaire.
- Pour reprendre vos données d'un autre poste : export JSON depuis
  l'ancien poste, import JSON ici.
- **Multiposte** : sur ce Mac, activez le partage dans le panneau
  Multiposte ; l'adresse locale et le code d'appairage à 6 chiffres
  s'affichent. La secrétaire ouvre cette adresse dans son navigateur et
  saisit le code. Elle ne reçoit jamais les données médicales ni la
  CNAM : le filtrage est fait côté serveur. Le rôle médecin n'est
  accessible que sur ce Mac. Laissez l'application ouverte sur le Mac
  du médecin pendant que la secrétaire travaille.
- macOS peut demander l'autorisation d'accès au **réseau local** :
  acceptez-la, elle ne sert qu'à la connexion de la secrétaire.

## Où vivent les données

Dans votre dossier personnel :
`~/Library/Application Support/CabinetPediatrie/`
(fichier `cabinet-data.json` et journal). Rien n'est envoyé sur
Internet. Faites régulièrement une **sauvegarde JSON** depuis
l'application (🗄️ Données) et gardez-la sur une clé USB débranchée.

## Limites honnêtes

- Application **non signée et non notarisée** : d'où l'étape Gatekeeper
  ci-dessus. La notarisation exige un compte développeur Apple payant
  (99 USD/an) au nom du Dr Smart.
- Testée par compilation et suite de tests complète sur le binaire
  équivalent, mais **pas encore sur un Mac réel** : premier lancement à
  confirmer, capture d'écran bienvenue si quelque chose bloque.
- Échanges avec la secrétaire en HTTP clair sur le réseau du cabinet :
  réservez le partage au réseau de confiance du cabinet.
- Base médicaments : liste AMM DPM de janvier 2024, sans prix,
  indications reprises telles quelles ; mise à jour par import d'une
  liste plus récente dans la section Médicaments.
- macOS 10.13 ou plus récent.
