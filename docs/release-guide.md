# Příprava vydání Community Edition

1. Ověřit právní oprávnění ke kódu, schválit finální licenci a identitu držitele práv. Nepoužívat označení open source.
2. Použít stávající soukromý repozitář, případně nový čistý repozitář. Historii Ookla ponechat neveřejnou, pokud práva k veřejné redistribuci nejsou potvrzena.
3. V GitHub Desktop otevřít nebo naklonovat repozitář, přes Repository → Show in Explorer otevřít jeho složku a zkopírovat obsah `repository`. Nepřepisovat `.git`. Commit a Push origin.
4. Ověřit Actions, testy na Windows 10 a 11, lokální archiv, ovládací prvky, exporty, demo a živý speedtest s oprávněně získanou CLI. Vytvořit tag `v3.0.0-rc.2.1`, označit jako pre-release.
5. Po schválení licence a ověření nahrát pouze Community EXE a SHA256SUMS.txt. Nezahrnovat binárky Ookla. Nepublikovat zákaznické reporty.
