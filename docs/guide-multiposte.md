# Cabinet Pédiatrie multiposte — Guide d'installation

**Pour Windows 10 ou 11 uniquement** (ne fonctionne pas sous Windows 7/8).
La synchronisation se fait par le réseau local du cabinet : l'ordinateur du
médecin héberge les données, celui de la secrétaire s'y connecte.
**Aucune donnée ne sort du cabinet, aucun cloud, aucun abonnement.**

## L'idée en une phrase

L'ordinateur du médecin garde toutes les fiches, comme un classeur central.
L'ordinateur de la secrétaire lit et écrit dans ce classeur à travers le
Wi-Fi du cabinet. Quand la secrétaire ajoute un rendez-vous, le médecin le
voit immédiatement, et inversement.

## Ce qu'il faut

- [ ] Deux ordinateurs Windows 10/11 connectés au **même Wi-Fi** du cabinet
      (ou reliés par câble)
- [ ] Le fichier `CabinetPediatrie-Multiposte-Installation.exe` sur les deux postes
- [ ] Rien d'autre : pas d'Internet nécessaire

## Étape 1 — Sur l'ordinateur du médecin

- [ ] Double-cliquez l'installeur. Si Windows affiche un écran bleu
      « Windows a protégé votre ordinateur » (application non signée),
      cliquez **« Informations complémentaires »** puis **« Exécuter quand même »**.
- [ ] Répondez **o** à la question du pare-feu et acceptez la fenêtre
      d'autorisation Windows (réseaux **privés** uniquement).
- [ ] L'application s'ouvre dans **sa propre fenêtre** (comme l'application
      d'origine, sans Chrome). Sur le poste du médecin, **laissez cette
      fenêtre ouverte** pendant le travail de la secrétaire : la fermer
      arrête le partage.
- [ ] Connectez-vous comme médecin (mot de passe par défaut **0000**,
      à changer ensuite dans 🗄️ Données).
- [ ] Cliquez le bouton **🔄 Multiposte** en bas à gauche, puis
      **« Activer le partage du cabinet »**.
- [ ] Cliquez **« Publier / mettre à jour mes données sur le serveur »**
      pour y déposer vos fiches actuelles (migration, une seule fois).
- [ ] Notez l'**adresse** affichée (ex. `192.168.1.10:8765`) et le
      **code d'appairage** à 6 chiffres.

## Étape 2 — Sur l'ordinateur de la secrétaire

- [ ] Double-cliquez le même installeur (répondez **N** à la question du
      pare-feu : elle ne concerne que le poste du médecin).
- [ ] L'application s'ouvre dans sa propre fenêtre.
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
| La secrétaire ne se connecte pas | Même Wi-Fi ? Ordinateur du médecin allumé, fenêtre de l'application ouverte, partage activé ? Adresse retapée (elle peut changer après un redémarrage de la box : l'écran du médecin affiche toujours la bonne). |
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
