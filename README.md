# Cabinet Pédiatrie

Application **gratuite et open source** de gestion de cabinet pédiatrique, pensée pour la Tunisie et utilisable ailleurs. Elle fonctionne **entièrement hors ligne** : aucune donnée patient ne quitte l'ordinateur ou le téléphone du cabinet, aucun serveur cloud, aucune publicité, aucune collecte de données. Le code est public pour que chaque confrère puisse vérifier que les données restent chez lui.

Créée par le **Dr Kais Mhiri**, pédiatre à Hammam Sousse, d'abord pour son propre cabinet, puis partagée avec les confrères. Vos retours et suggestions l'améliorent.

> ⚠️ **Outil d'aide à la pratique.** Cabinet Pédiatrie ne remplace ni le jugement clinique, ni les référentiels en vigueur. Il est fourni tel quel, sans garantie. Vérifiez toujours les doses et les informations avant prescription.

## Fonctionnalités

- **Fiches patients** : identité, antécédents, consultations datées, suivi de croissance (courbes OMS 2006/2007 et Sempé-Pédron, percentiles, IMC, périmètre crânien), calendrier vaccinal tunisien et retards.
- **Outils cliniques** : hémogramme, ictère néonatal, tension artérielle, fréquence cardiaque.
- **Rendez-vous et rappels**, congés, jardins d'enfants et cliniques partenaires.
- **Espace secrétaire séparé** : la secrétaire gère rendez-vous et fiches administratives, sans accès aux données médicales.
- **CNAM** : bordereau tiers-payant intégré (fichier `Medecin.txt` et note d'honoraires PDF, consultations ordinaires).
- **💊 Médicaments** : base des AMM tunisiennes embarquée (voir ci-dessous), recherche par nom commercial ou DCI, formes pédiatriques mises en évidence, insertion dans le traitement prescrit.
- **Sauvegarde complète en un clic** (export/import JSON), mode sombre, mots de passe médecin et secrétaire modifiables.
- **Choix de l'aspect dès le premier lancement** (Plat chaleureux, Glass clair, Plat professionnel, Chaleureux pédiatrique), mémorisé par poste et modifiable dans Données, icônes Tabler professionnelles.

## Versions

| Version | Pour qui | Détails |
|---|---|---|
| **Windows 10/11** | Poste médecin et/ou secrétaire | Fenêtre propre, multiposte sur le réseau du cabinet |
| **Windows 7/8** | Anciens postes encore en service | Même application, compatibilité étendue (voir limites) |
| **Android** | Téléphone ou tablette | Hors ligne, zéro permission, monoposte |
| **macOS** | Intel et Apple Silicon | Application universelle, multiposte possible |
| **iOS** | iPhone et iPad | Hors ligne, monoposte, installation par sideload (voir limites) |
| **Web** | Essai rapide | Un seul fichier `app/index.html`, données dans le navigateur |

Les installateurs prêts à l'emploi sont publiés dans les **Releases** de ce dépôt quand ils sont disponibles. Version actuelle : **1.5.4** (Windows, Android, macOS, iOS) — correctifs multiposte, choix d'aspect au premier lancement, installateur moderne. Sinon, les sources et scripts de ce dépôt permettent de les reconstruire (voir « Construire »).

## Installation

### Windows 10/11
1. Téléchargez l'installateur depuis les Releases et lancez-le.
2. L'exécutable n'est pas signé : Windows SmartScreen peut afficher un avertissement. Cliquez **« Informations complémentaires »** puis **« Exécuter quand même »**.
3. Au premier lancement, choisissez l'aspect de l'interface, puis connectez-vous : mot de passe par défaut **`0000`** — changez-le immédiatement (menu Données), pour le médecin et la secrétaire. La mise à jour depuis une version précédente se fait en lançant le nouvel installateur : seul le programme est remplacé, données et appairage sont conservés.

### Windows 7/8
Même procédure avec l'installateur Windows 7/8. Windows 7 n'a plus de correctifs de sécurité depuis 2020 : gardez ce poste hors d'Internet (le réseau local du cabinet suffit), n'y lisez pas vos e-mails, et migrez vers Windows 10/11 dès que possible, surtout pour le poste médecin.

### Android
Installez l'APK (installation manuelle, avertissement Android possible : l'APK est signé en clé de développement). Android 8.0 minimum. Aucune permission demandée, aucun accès réseau. Échange avec le cabinet par export/import JSON. Pensez aux sauvegardes : désinstaller l'application efface ses données.

### macOS
Décompressez l'archive, glissez **Cabinet Pédiatrie.app** dans Applications. L'application n'est pas notarisée par Apple : au premier lancement, clic droit → **Ouvrir**, ou Réglages Système → Confidentialité et sécurité → **Ouvrir quand même**.

### iOS

L'IPA fourni dans les Releases n'est pas signé par Apple : il s'installe par sideload, par exemple avec AltStore ou SideStore, en le signant avec votre propre identifiant Apple. Avec un identifiant Apple gratuit, la signature expire au bout de 7 jours et l'application doit être re-signée ; un compte développeur payant porte ce délai à un an. Hors ligne et monoposte, comme la version Android : échange avec le cabinet par export/import JSON, et désinstaller l'application efface ses données, pensez aux sauvegardes.

## Multiposte médecin ↔ secrétaire

Le poste médecin héberge les données ; la secrétaire s'y connecte sur le réseau local du cabinet (Wi-Fi ou câble) avec un **code d'appairage à 6 chiffres**. Rien ne sort du cabinet.

- Le filtrage est fait **côté serveur** : la secrétaire ne reçoit jamais les données médicales ni les données CNAM, seulement l'administratif et les rendez-vous.
- Le rôle médecin est refusé depuis le réseau : il n'est accessible que sur le poste qui héberge.
- Le poste médecin doit rester allumé pendant les heures de secrétariat.
- Les échanges sur le réseau local sont en HTTP clair : utilisez un réseau de cabinet de confiance, protégé par mot de passe Wi-Fi.
- En cas de coupure, chaque poste continue en mode dégradé et se resynchronise, conflits fusionnés sans perte silencieuse.

Guides détaillés : [`docs/guide-multiposte.md`](docs/guide-multiposte.md), [`docs/guide-windows7-8.md`](docs/guide-windows7-8.md), [`docs/guide-android.md`](docs/guide-android.md), [`docs/guide-macos.md`](docs/guide-macos.md).

## 💊 Base médicaments

La section Médicaments embarque la **liste officielle des AMM de la Direction de la Pharmacie et du Médicament (DPM), fichier de janvier 2024** : 6 053 présentations (spécialité, DCI, dosage, forme, présentation, laboratoire, classe, indications, générique/princeps, n° AMM). Recherche insensible aux accents, formes pédiatriques (sirops, suspensions, gouttes, suppositoires, sachets) affichées en premier.

Limites à connaître : la liste date de janvier 2024 (AMM récentes absentes, certaines spécialités disparues), elle ne contient pas les prix (liste CNAM séparée), et les indications sont reprises telles quelles du document officiel. La posologie reste toujours écrite par le médecin. Vous pouvez importer une liste plus récente depuis l'application (bouton « Mettre à jour ») ; les scripts de conversion sont dans [`medicaments/`](medicaments/).

## Personnaliser

L'en-tête et le pied de page d'ordonnance contiennent des coordonnées d'exemple (`XX XX XX XX`, `votre@email.tn`, « Adresse de votre cabinet ») : remplacez-les par les vôtres dans `app/index.html` avant de construire votre version.

## Construire depuis les sources

- **Application web** : `app/index.html` est autonome, ouvrez-le dans un navigateur.
- **Serveur multiposte (Windows/macOS/Linux)** : code Go dans [`server/`](server/) (`go build`). La variante Windows 7/8 se compile avec Go 1.20.
- **Android** : projet et scripts dans [`android/`](android/).
- **macOS** : `scripts/build_macos.py`.
- **Tests multiposte** : [`tests/test_multiposte.py`](tests/test_multiposte.py).

## Confidentialité

- Aucune donnée ne quitte le cabinet : pas de cloud, pas de compte, pas de télémétrie.
- Sauvegardez régulièrement (export JSON) sur un support gardé hors ligne.
- Ne partagez jamais une sauvegarde contenant de vraies données patients, y compris dans une issue GitHub : utilisez des données fictives pour signaler un bug.

## Contribuer

Les signalements d'erreurs et suggestions sont bienvenus dans les **Issues**. Voir [`CONTRIBUTING.md`](CONTRIBUTING.md). Pour une faille de sécurité, voir [`SECURITY.md`](SECURITY.md).

## Licence

[MIT](LICENSE) — © Dr Kais Mhiri. Gratuit, y compris pour un usage professionnel ; gardez simplement la mention de licence.
