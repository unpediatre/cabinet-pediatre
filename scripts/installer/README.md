# Assistant d'installation Windows

Assistant graphique en étapes (accueil, dossier d'installation modifiable,
options, terminé), sans droit administrateur. Si une installation existante
est détectée (registre `HKCU\Software\CabinetPediatrie` ou ancien
emplacement), l'assistant fait une **mise à jour en place** : seul le
programme est remplacé, données (`%APPDATA%\CabinetPediatrie`), réglages et
appairage multiposte sont conservés. Désinstalleur intégré qui conserve les
données sauf case explicitement cochée.

Construction (l'application compilée doit être placée en `app.exe` à côté
des sources) :

    # Windows 10/11
    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w -H windowsgui -X 'main.variant=Windows 10/11'" -o CabinetPediatrie-Multiposte-Installation.exe .
    # Windows 7/8 : même commande avec Go 1.20 et variant=Windows 7/8
