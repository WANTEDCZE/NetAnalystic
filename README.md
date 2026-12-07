# NetAnalystic 2.1.1

![Version](https://img.shields.io/badge/version-2.1.1-0f766e) ![Platform](https://img.shields.io/badge/Windows-10%20%2F%2011%20x64-2563eb) ![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8) ![Status](https://img.shields.io/badge/status-testing-orange)

**Desktopový nástroj pro diagnostiku internetového připojení.** NetAnalystic pomáhá zákazníkovi zaznamenat výpadky, kolísání odezvy a problémy s dostupností služeb i v situaci, kdy běžný dohled poskytovatele nezobrazuje jednoznačnou závadu. Technik získá podrobný report pro další analýzu.

![Stav připojení – ukázková data](docs/images/overview.png)

## Obsah

- [Funkce](#funkce)
- [Novinky 2.1.1](#novinky-211)
- [Požadavky a spuštění](#požadavky-a-spuštění)
- [Jak měřit](#jak-měřit)
- [Výsledky a reporty](#výsledky-a-reporty)
- [Kompilace](#kompilace)
- [Testy](#testy)
- [Soukromí, licence a omezení](#soukromí-licence-a-omezení)

## Funkce

| Oblast | Popis |
| --- | --- |
| Diagnostika | Síťová konfigurace, brána, veřejné cíle, DNS, TCP, HTTPS, MTU a dostupné Wi-Fi údaje |
| Monitoring | Průběžné měření do ručního zastavení nebo časovaný test |
| Statistiky | Min./prům./max. RTT, jitter, neodpovědi, počty sond |
| Trasy | Opakovaný traceroute, až 30 hopů, 3 sondy na hop, změny IP a detail historie |
| Cíle | Automatické cíle a až pět vlastních IP adres nebo domén; volitelné IPv6 |
| Speedtest | Živé měření Ookla, automatický server, rychlosti, ping, jitter a dostupná odezva pod zátěží; Ookla CLI 1.2.0 je zabudována přímo do EXE |
| GUI | Samostatné Win32/WebView2 okno, tmavý vzhled, levý panel, adaptivní stránkování |
| Export | PDF s grafy a technický ZIP s podrobnými údaji |

## Novinky 2.1.1

Toto vydání vychází z 2.1.0, nikoliv z 2.2. Prioritou je srozumitelný stav připojení, jednodušší zahájení diagnostiky a vizualizace časové historie v PDF. Přibyla samostatná sekce Reporty. Archiv relací, profily a korelace ISP z 2.2 nejsou součástí.

![Nastavení měření](docs/images/settings.png)

## Požadavky a spuštění

- Windows 10 nebo 11, x64.
- Microsoft Edge [WebView2 Evergreen Runtime](https://developer.microsoft.com/microsoft-edge/webview2/).
- Aplikace se spouští bez instalace; běžný prohlížeč pro měření není potřeba.
- Ookla Speedtest CLI 1.2.0 pro Windows x64 je součástí tohoto oprávněného sestavení. Není nutné samostatně instalovat nebo kopírovat `speedtest.exe`. Stáhněte hlavní EXE v sekci [Releases](../../releases).

Balíček je připraven podle potvrzení provozovatele, že jde o oprávněné sestavení. Rozsah zveřejnění a distribuce musí odpovídat uděleným právům.

## Jak měřit

1. Otevřete **Spustit a nastavit**. Zvolte délku, interval, IPv6, analýzu tras a případně vlastní cíle.
2. Klikněte na **Spustit diagnostiku**. Nechte měření běžet během projevů potíží.
3. Sledujte **Stav připojení**, **Graf odezvy**, **Statistiky cílů** a **Trasy a hopy**. Kliknutí na graf nebo hop otevře podrobnou historii.
4. Volitelně spusťte **Ookla Speedtest** – průběh i výsledek jsou přímo v aplikaci. Test zatěžuje linku.
5. Ukončete měření a v sekci **Reporty** uložte PDF nebo ZIP. Před sdílením zkontrolujte citlivé síťové údaje.

Výchozí monitoring běží do ručního zastavení s intervalem 2 s. Traceroute se opakuje po dokončení předchozího průchodu, takže skutečný čas mezi koly může být delší.

## Výsledky a reporty

Hodnoty na hlavní obrazovce pro odezvu vycházejí z cíle Cloudflare DNS IPv4 (1.1.1.1). V podrobných statistikách jsou samostatné cíle a hopy. Cloudflare zde slouží jen jako diagnostický cíl, nikoliv speedtest.

- **Ping / RTT:** doba odezvy v milisekundách. Min., průměr a max. vycházejí z odpovědí.
- **Jitter:** kolísání odezvy; přesná metodika koncových cílů a hopů v [technickém návodu](docs/technical-guide.md).
- **Neodpovědi:** podíl sond bez odpovědi. Neodpovídající mezilehlý hop sám o sobě neprokazuje závadu; důležitá je dostupnost koncového cíle a ostatních služeb.
- **Pomlčka:** hodnota není dostupná, nejde o nulu.

PDF obsahuje skutečné časové rozestupy odezvy jednotlivých cílů, graf RTT cíle traceroute a barevnou mapu hopů. Neodpovědi jsou odlišeny od nezměřených hodnot. Historie koncových cílů má limit 10 000 vzorků celé relace; historie každé trasy 240 dokončených kol, mapa PDF posledních 60 kol. Statistiky hopů jsou agregovány za relaci. Historie není trvale archivována, uložte si report před zahájením dalšího měření.

**[Ukázkový PDF report se syntetickými daty](docs/sample-report.pdf)** · [Podrobný návod](docs/technical-guide.md)

### Ookla Speedtest

Živé hodnoty a fáze se načítají ze strojově čitelných událostí CLI. Následující snímky jsou z verze 2.1.0 s testovacími daty; funkcionalita zůstala v 2.1.1 zachována.

![Průběh měření v 2.1.0](docs/images/ookla-progress-2.1.0.png)

![Výsledek měření v 2.1.0](docs/images/ookla-result-2.1.0.png)

## Kompilace

Vyžaduje Go 1.23 nebo novější. Projekt nemá externí Go závislosti.

**Windows:** v kořeni projektu spusťte `build.cmd`.

**Linux / macOS (cross-build):**

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o NetAnalystic-2.1.1-x64.exe .
```

Oba příkazy vytvoří kompletní přenosné EXE se zabudovaným Ookla CLI. Soubory `assets/speedtest.exe` a `assets/speedtest.md` jsou povinnou součástí zdrojového stromu. Zkompilované EXE patří do sekce Releases, nikoli do kořene repozitáře.

| Soubor | Účel |
| --- | --- |
| `main.go`, `routes.go`, `custom.go` | Diagnostické jádro, cíle a trasy |
| `history.go`, `desktop_model.go` | Historie a statistiky |
| `platform_windows.go` | Síťové API Windows |
| `external.go`, `progress.go` | Ookla CLI a zpracování průběhu |
| `assets/speedtest.exe`, `assets/speedtest.md` | Původní Ookla CLI 1.2.0 x64 a dokumentace |
| `webview_windows.go`, `desktop_windows.go` | Desktopový host a nativní dialogy |
| `ui.html` | Uživatelské rozhraní |
| `pdf.go` | Lokální PDF reporty |
| `tests/ui_smoke.py` | Offline test GUI v Chromiu |
| `docs/` | Dokumentace, obrázky, ukázkový report |

## Testy

```sh
go test ./...
go test -race ./...  # Linux s podporou race detektoru
```

Offline test GUI (Python a Chromium):

```sh
pip install -r tests/requirements.txt
python -m playwright install chromium
python tests/ui_smoke.py
```

GitHub Actions je nakonfigurováno pro Go testy, offline GUI test a kompilaci Windows x64 s integrovaným Ookla CLI. Výsledné EXE a kontrolní součet jsou k dispozici jako artefakt úspěšného běhu. Vydání se nepublikuje automaticky. Testovací data nejsou reálná zákaznická měření. Živé Windows síťové API, WebView2 a Ookla musí být ověřeny na skutečných Windows před produkční distribucí.

## Soukromí, licence a omezení

NetAnalystic generuje reporty lokálně. Reporty mohou obsahovat IP adresy, síťové konfigurace a Wi-Fi údaje. Ookla je externí měřicí služba s vlastními podmínkami a zásadami zpracování údajů. Její standardní CLI licence omezuje nekomerční použití; komerční nasazení a redistribuce vyžadují odpovídající oprávnění. Toto sestavení zahrnuje originální CLI a jeho dokumentaci podle potvrzení provozovatele; konkrétní smluvní oprávnění nejsou součástí repozitáře. Viz [Ookla EULA](https://www.speedtest.net/about/eula), [podmínky](https://www.speedtest.net/about/terms) a [soukromí](https://www.speedtest.net/about/privacy).

Licence NetAnalystic nebyla stanovena; tento repozitář neuděluje automaticky open-source licenci. Ověřte vlastnictví a distribuční práva před zveřejněním. Aplikace není digitálně podepsaná. Pokud chybí oficiální `WebView2Loader.dll`, používá experimentální cestu načtení runtime; pro produkční vydání doporučujeme oficiální loader a test na čistých Windows 10/11. Nejde o garantovaný produkční build ani certifikované měření.

Další informace: [Technický návod](docs/technical-guide.md) · [Changelog](CHANGELOG.md) · [Příprava vydání](docs/release-guide.md)
