# Vydání na GitHubu

1. Naklonujte existující repozitář do GitHub Desktop (File > Clone repository) nebo vytvořte nový. Před kopírováním si zálohujte současnou větev.
2. Do kořene repozitáře zkopírujte obsah složky `repository` z distribučního balíčku. Zachovejte `.github`, `assets`, `docs`, `tests`, `.gitignore` a `.gitattributes`. Nekopírujte samotnou nadřazenou složku `repository`. Nepřepisujte ani nemažte `.git`.
3. Zkontrolujte změny, odstraňte pouze prokazatelně zastaralé soubory předchozí verze, commitujte a pushněte. Pokud používáte prohlížeč, přetáhněte soubory i podsložky z Průzkumníka do Add file > Upload files; pokud to prohlížeč nepodporuje, použijte GitHub Desktop.
4. Zkontrolujte obsah README, zejména obrázky, `assets/speedtest.exe`, `assets/speedtest.md` a `.github/workflows/ci.yml`. V sekci Actions zkontrolujte výsledek workflow Build and test. Workflow nevytváří release samo. Dostupnost Actions závisí na nastavení repozitáře a plánu GitHubu.
5. Releases > Draft a new release. Zvolte nový tag `v2.1.1`, cílovou větev s aktualizovaným kódem a název `NetAnalystic 2.1.1 - Customer Edition`. Vložte text z `docs/release-notes.md`.
6. Připojte EXE, SHA256SUMS.txt a ukázkový PDF ze složky `release` distribučního balíčku. GitHub automaticky přidává zdrojový archiv z tagu. Celý distribuční balíček není nutné připojovat.
7. Dokud není ověřeno živé měření ve Windows, označte vydání jako pre-release. Publikujte v rozsahu práv k distribuci.

## Kontrola SHA-256 ve Windows (PowerShell)

```powershell
Get-FileHash .\NetAnalystic-2.1.1-x64.exe -Algorithm SHA256
```

Porovnejte s `SHA256SUMS.txt`. Kontrolní součet potvrzuje integritu, nenahrazuje digitální podpis.
