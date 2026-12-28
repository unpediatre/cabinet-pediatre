# Cabinet Pédiatrie multiposte — Guide d'installation

**Deux versions : Windows 10/11, et Windows 7 SP1 / 8 / 8.1 (fichier « Win7-8 »).**
La synchronisation se fait par le réseau local du cabinet : l'ordinateur du
médecin héberge les données, celui de la secrétaire s'y connecte.
**Aucune donnée ne sort du cabinet, aucun cloud, aucun abonnement.**

## L'idée en une phrase

L'ordinateur du médecin garde toutes les fiches, comme un classeur central.
L'ordinateur de la secrétaire lit et écrit dans ce classeur à travers le
Wi-Fi du cabinet. Quand la secrétaire ajoute un rendez-vous, le médecin le
voit immédiatement, et inversement.

## Ce qu'il faut

- [ ] Deux ordinateurs Windows connectés au **même Wi-Fi** du cabinet
      (ou reliés par câble)
- [ ] Le fichier `CabinetPediatrie-Multiposte-Installation.exe` (ou `-Win7-8.exe` sous Windows 7/8) sur les deux postes
- [ ] Rien d'autre : pas d'Internet nécessaire

## Étape 1 — Sur l'ordinateur du médecin

- [ ] Double-cliquez l'installeur. Si Windows affiche un écran bleu
      « Windows a protégé votre ordinateur » (application non signée),
      cliquez **« Informations complémentaires »** puis **« Exécuter quand même »**.
- [ ] Suivez l'assistant d'installation : accueil, **dossier d'installation**
      (chemin affiché, modifiable par **Parcourir…**), raccourcis, puis
      cochez la règle de pare-feu (poste du médecin) et acceptez la fenêtre
      d'autorisation Windows (réseaux **privés** uniquement).
- [ ] L'application s'ouvre dans **sa propre fenêtre** si Edge ou Chrome est
      installé (mode application, sans onglets) ; sinon elle s'ouvre dans le
      navigateur par défaut. Une fenêtre noire reste ouverte : **réduisez-la,
      ne la fermez pas** pendant le travail.
- [ ] Connectez-vous comme médecin (mot de passe par défaut **0000**,
      à changer ensuite dans 🗄️ Données).
- [ ] Cliquez le bouton **Multiposte** en bas à droite, puis
      **« Activer le partage du cabinet »**.
- [ ] Cliquez **« Publier / mettre à jour mes données sur le serveur »**
      pour y déposer vos fiches actuelles (migration, une seule fois).
- [ ] Notez l'**adresse** affichée (ex. `192.168.1.10:8765`) et le
      **code d'appairage** à 6 chiffres.

## Étape 2 — Sur l'ordinateur de la secrétaire

- [ ] Double-cliquez le même installeur et suivez l'assistant
      (ne cochez pas la règle de pare-feu : elle ne concerne que le poste du médecin).
- [ ] L'application s'ouvre dans sa propre fenêtre (Edge/Chrome) ou dans le
      navigateur ; laissez la fenêtre noire ouverte, réduite.
- [ ] Cliquez **🔄 Multiposte**, section « Sur l'ordinateur de la secrétaire ».
- [ ] Tapez l'**adresse** et le **code** affichés chez le médecin, puis le
      **mot de passe secrétaire** (0000 par défaut).
- [ ] Cliquez **« Se connecter au cabinet »**. C'est terminé : l'adresse est
      mémorisée, les fois suivantes la connexion est automatique.
- [ ] Connectez-vous ensuite comme secrétaire dans l'application.

## Au quotidien

- Le badge en bas à gauche indique l'état : **🟢 Cabinet connecté** ou
  **🔴 Hors-ligne**. En cas de coupure Wi-Fi, chacun continue à travailler
  en local et tout se resynchronise automatiquement au retour du réseau.
- La secrétaire voit les rendez-vous, rappels, congés et les informations
  administratives des patients (nom, naissance, téléphone…). **Elle ne
  reçoit jamais les données médicales** : le serveur les filtre avant
  l'envoi, ce n'est pas un simple masquage d'écran.
- Le rôle médecin n'est accessible que sur l'ordinateur du médecin.
- Sauvegarde : continuez la **sauvegarde complète JSON** régulière
  (🗄️ Données) sur le poste du médecin, comme aujourd'hui.

## Les trois règles à retenir

1. **L'ordinateur du médecin doit être allumé** pour que la secrétaire
   travaille : c'est lui le classeur.
2. **Les deux postes sur le même Wi-Fi** du cabinet.
3. **Sauvegarde régulière** sur le poste du médecin.

## Dépannage

| Problème | Solution |
|---|---|
| Écran bleu Windows à l'installation | « Informations complémentaires » → « Exécuter quand même » (application non signée, c'est normal). |
| « Code d'appairage incorrect » | Vérifiez le code affiché chez le médecin ; il change si on clique « Générer un nouveau code ». 5 échecs = attente de quelques minutes. |
| La secrétaire ne se connecte pas | Même Wi-Fi ? Ordinateur du médecin allumé, fenêtre de l'application et fenêtre noire ouvertes, partage activé ? Adresse retapée (elle peut changer après un redémarrage de la box : l'écran du médecin affiche toujours la bonne). |
| Fenêtre pare-feu Windows | Cliquez « Autoriser l'accès », réseaux **privés** uniquement. |
| Badge 🔴 Hors-ligne | Travaillez normalement : la resynchronisation est automatique dès le retour du réseau. |
| Données absentes chez la secrétaire | Sur le poste médecin : 🔄 Multiposte → « Publier / mettre à jour mes données sur le serveur ». |

## Confidentialité

- Les données circulent uniquement entre les deux ordinateurs, sur le
  réseau local du cabinet. Pas d'Internet, pas de cloud.
- L'appairage par code empêche un autre poste du réseau de se connecter.
- Changez les mots de passe par défaut 0000 (🗄️ Données, poste médecin).
- Les données du serveur sont dans
  `%APPDATA%\CabinetPediatrie\cabinet-data.json` sur le poste du médecin,
  avec un journal `journal.log` (connexions, fusions, conflits).

## Windows 7 et 8 : ce qu'il faut savoir

La version **Win7-8** (`CabinetPediatrie-Multiposte-Installation-Win7-8.exe`)
fonctionne sous **Windows 7 SP1, 8, 8.1, 10 et 11** (64 bits). Elle corrige
l'erreur « point d'entrée GetSystemTimePreciseAsFileTime introuvable » que
recevaient les postes sous Windows 7 avec les versions récentes.

- [ ] **Fenêtre propre** : si **Edge** ou **Chrome** est installé, l'application
      s'ouvre dans sa propre fenêtre (mode application). Sous Windows 7, les
      dernières versions compatibles sont **Edge/Chrome 109** (plus mises à
      jour, mais suffisantes pour cette fenêtre locale). Si ni Edge ni Chrome
      n'est présent, l'application s'ouvre dans le navigateur par défaut :
      utilisez alors **Firefox ESR 115** (dernière version compatible Windows 7,
      encore maintenue en correctifs de sécurité). Internet Explorer et
      l'ancien Edge ne conviennent pas.
- [ ] Windows 7 doit être à jour du **Service Pack 1**.
- [ ] L'installation et l'utilisation sont ensuite identiques aux étapes
      ci-dessus (pare-feu, code d'appairage, badge de connexion).

### Avertissement de sécurité — à lire

**Windows 7 ne reçoit plus aucun correctif de sécurité depuis janvier 2020,
et Windows 8.1 depuis janvier 2023.** Un ordinateur sous Windows 7 qui
contient des données patients est donc exposé aux virus et ransomwares
récents, sans protection de Microsoft.

- Cette version Win7-8 est un **dépannage** pour ne pas bloquer un cabinet,
  pas une solution durable.
- **Migrez vers Windows 10 ou 11 dès que possible**, surtout sur le poste du
  médecin qui héberge toutes les fiches.
- En attendant : gardez le poste Windows 7 **hors d'Internet** si possible
  (le réseau local du cabinet suffit pour la synchronisation), n'y ouvrez ni
  e-mails ni pièces jointes, et faites des **sauvegardes JSON régulières**
  sur une clé USB débranchée ensuite.
- Les navigateurs compatibles Windows 7 ne gèrent plus les derniers
  standards de chiffrement du Web (TLS récent) : c'est une raison de plus de
  ne pas naviguer sur Internet depuis ce poste.

## Nouveauté — Section 💊 Médicaments (26/12/2026)

- Menu **Référence → 💊 Médicaments** (médecin) et onglet **💊 Médicaments**
  (secrétaire) : recherche par nom commercial ou DCI dans la base AMM
  officielle de la DPM embarquée (**6 053 présentations**, fichier de
  janvier 2024), fiches complètes (dosage, forme, présentation,
  laboratoire, classe, indications, générique/princeps, n° AMM), formes
  pédiatriques 🧒 en premier, filtre « formes pédiatriques seulement ».
- Dans une consultation, la même recherche apparaît au-dessus du champ
  **Traitement prescrit** : un clic insère le médicament, la posologie
  reste à écrire par le médecin.
- La base est **locale à chaque poste** : elle fonctionne hors-ligne,
  n'est pas synchronisée et ne contient aucune donnée patient.
  Bouton **⬆ Mettre à jour** pour importer une liste plus récente
  (JSON/CSV/XLSX), bouton **Hippocrate ↗** pour la fiche complète en ligne.
- Limite : liste de janvier 2024, sans prix (liste CNAM séparée).
  Vérifiez toujours la notice ; la prescription reste sous la
  responsabilité du médecin.

## L'assistant d'installation et les mises à jour (version 1.4.0)

L'installateur est un **assistant graphique en étapes** :

1. **Accueil** : version installée et présentation. Si Cabinet Pédiatrie
   est déjà installé, l'assistant le détecte et annonce une **mise à jour**
   (« de la version X vers la version Y, vos données sont conservées »).
2. **Dossier d'installation** : le chemin est affiché et modifiable
   (bouton **Parcourir…**). Par défaut, dans votre dossier utilisateur
   (`%LOCALAPPDATA%\Programs\CabinetPediatrie`) : aucun droit
   administrateur requis. En mise à jour, le dossier existant est repris
   automatiquement.
3. **Options** : raccourcis bureau et menu Démarrer, règle de pare-feu
   (poste du médecin uniquement).
4. **Terminé** : lancement immédiat proposé.

**Mise à jour** : relancez simplement le nouvel installateur. Il détecte
l'installation existante, remplace **seul le programme** et conserve
données patients, réglages, mots de passe et appairage multiposte.
Si l'application est ouverte, l'assistant demande de la fermer avant de
continuer (vérifiez qu'aucune synchronisation secrétaire n'est en cours).

**Désinstallation** : par les Paramètres Windows (Applications) ou
`Desinstaller.exe` dans le dossier d'installation. Les données sont
conservées par défaut ; leur suppression définitive n'a lieu que si vous
cochez explicitement la case prévue.


## Version 1.5.0 — recherche multiposte corrigée

Si le badge « Cabinet connecté » s'affichait mais que la recherche de
patient ne trouvait rien sur le poste connecté, c'était un bug corrigé en
1.5.0 : les données synchronisées arrivaient bien, mais la recherche
lisait une copie figée au démarrage. Après mise à jour des deux postes en
1.5.0, la recherche trouve immédiatement les patients créés sur l'autre
poste, sans recharger. Au premier lancement, choisissez l'aspect de
l'interface (modifiable ensuite dans Données).
