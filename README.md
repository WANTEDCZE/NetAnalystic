# NetAnalystic 3.0 – Community Edition

![Version](https://img.shields.io/badge/version-3.0.0--rc.2.1-168a80) ![Platform](https://img.shields.io/badge/Windows-10%20%2F%2011%20x64-2563eb) ![Status](https://img.shields.io/badge/status-release%20candidate-orange)

**Desktopová aplikace pro diagnostiku internetového připojení.** Cílem Community Edition je bezplatné soukromé, nekomerční využití s dostupným zdrojovým kódem; nejde o open-source projekt. Návrh licenčních podmínek čeká na schválení oprávněným držitelem práv ([návrh](LICENSE-DRAFT.md)). Toto je kandidát na vydání, nikoliv certifikovaný měřicí nástroj.

## Přehled

NetAnalystic pomáhá rozlišit problémy místní sítě, DNS, síťové trasy a vzdálených služeb. Všechny výsledky jsou lokální, aplikace nemá vlastní telemetrii. Aktivní diagnostika komunikuje s testovanými cíli; volitelný speedtest komunikuje s Ooklou.

![Přehled aplikace – DEMO](docs/images/community-overview.png)

*Snímek skutečného rozhraní v Chromiu s vestavěnými syntetickými daty; nejde o naměřenou zákaznickou přípojku.*

## Opravné vydání RC2.1

- Statistiky cílů reagují na skutečnou šířku pracovní plochy vedle navigace: při menší šířce se každý cíl zobrazí jako přehledná karta se všemi metrikami; při dostatečné šířce zůstane tabulka.
- Před zahájením testu se namísto prázdné tabulky zobrazí informace a přechod do nastavení. Při prvních sondách se zobrazí stav čekání.
- Při změně rozměrů okna se stránkování statistik přepočte od první stránky. Žádné vodorovné posuvníky.
- Regresní test zahrnuje osm rozměrů okna a dvanáct ukázkových cílů s dlouhými IPv6 adresami. Měřicí jádro je beze změny. Nativní Windows WebView2 je nutné ověřit.

![Statistiky v nemaximalizovaném okně – RC2.1](docs/images/stats-compact-rc2.1.png)

*Syntetická zátěžová data pro ověření rozložení. Ostatní ukázky a PDF z RC2 jsou zachovány, protože se formát reportů neměnil.*

## Novinky v RC2

- Volitelné lokální automatické ukládání po 30 sekundách a při ukončení diagnostiky. Při pádu lze z archivu otevřít poslední úspěšný checkpoint, jasně označený jako neúplná relace. Nejde o automatické pokračování v měření.
- Délka monitoringu navíc 1, 2, 6 nebo 24 hodin. Uchovává se posledních 10 000 koncových vzorků, nikoliv neomezená historie; pro 24 h je i interval 10 s pouze orientační a při větším množství vzorků se nejstarší zahazují.
- Přechod z ICMP události přímo do grafu cíle, vybraný vzorek a okolních až 30 vzorků, vypnutí živého posunu. Výpočet mediánu výchozí odezvy se provádí jednou na cíl při odvozování událostí, nikoliv pro každý vzorek.
- Stav posledního úspěšného uložení a chyba zápisu jsou viditelné v Reportech. Kapacitní limity archivu zůstávají; žádné automatické mazání.

![Přechod z události do grafu – RC2 DEMO](docs/images/community-event-graph-rc2.png)

## Funkce

- ICMP dostupnost a RTT, TCP spojení na port 443, kontroly DNS, HTTPS a MTU.
- IPv4 a volitelné IPv6; vlastní IP/domény a referenční cíle ISP.
- Nepřetržitý ICMP traceroute, tři sondy na hop, nejvýše 30 hopů; historie tras, samostatné statistiky odpovídajících IP a korelace dokončených kol.
- Min, průměr, max, jitter, P50/P95/P99, směrodatná odchylka, série neodpovědí, počty platných a neplatných sond.
- Volitelný živý Ookla Speedtest s kontrolou podmínek a nezávislou referenční odezvou před/během/po testu. Binárka není součástí Community Edition.
- Časová osa událostí; lokální archiv, opětovné otevření, porovnání a mazání relací.
- Předvolby rychlé kontroly, kompletního testu, Gaming/VoIP a dlouhodobého monitoringu.
- Demo režim bez síťových sond, PDF s časovou historií a mapou hopů, ZIP s daty a omezený souhrn JSON bez identifikátorů.
- České desktopové GUI s levým panelem a stránkováním místo bočních posuvníků.

## Systémové požadavky a spuštění

Windows 10 nebo 11 x64, Microsoft Edge WebView2 Runtime. Aplikace se spouští samostatným EXE. Není nutná instalace Go pro koncového uživatele. Nepodepsaný kandidát může vyvolat upozornění systému; ověřte zdroj a SHA-256. Nativní provoz Windows zatím není ověřen v tomto testovacím prostředí.

1. Spusťte aplikaci. V sekci **Spustit a nastavit** nastavte délku, interval a případně IPv6 nebo vlastní cíle.
2. Klikněte **Spustit diagnostiku**, při nepravidelných výpadcích použijte delší test. Ruční zastavení je vždy dostupné.
3. Sledujte stav připojení, grafy, statistiky a trasy. Kliknutím na detail hopu nebo cíle otevřete historii.
4. V sekci **Reporty** uložte PDF, ZIP nebo omezený souhrn JSON. Pro uložení relace klikněte **Uložit relaci** až po ukončení testu.
5. Pro prohlídku bez měření zvolte **Otevřít demo** v nastavení. Demo nepoužívá síťové sondy.

### Režimy

| Režim | Délka monitoringu | Interval | Trasy |
|---|---:|---:|---|
| Rychlá kontrola | 18 s | 2 s | Ne |
| Kompletní test | 5 min | 2 s | Ano |
| Gaming / VoIP | 15 min | 1 s | Ano |
| Dlouhodobý monitoring | Do ručního zastavení | 5 s | Ano |

Předvolby pouze nastavují existující parametry. Speedtest je při jejich výběru vypnutý a lze jej zapnout ručně. Interval je cílový, nikoliv garantovaný.

### Volitelný Ookla Speedtest

Aplikace **neobsahuje** `speedtest.exe`. Stáhněte originální klient z [oficiální stránky](https://www.speedtest.net/apps/cli), seznamte se s jeho podmínkami a vložte `speedtest.exe` do stejné složky jako aplikaci. Používejte jej pouze v rozsahu svého oprávnění. Poté klikněte na spuštění měření v záložce Ookla. Výběr měřicího serveru a průběh probíhají v aplikaci, bez přesměrování na web. Neprovádí se automatické stahování ani instalace CLI.

## Ukázkové měření

Následující hodnoty pocházejí ze skutečných výpočtů měřicího jádra nad vestavěnou syntetickou relací. Adresy jsou dokumentační, nikoliv adresy skutečného zákazníka.

| Metrika | Ukázková brána | Ukázkový veřejný cíl |
|---|---:|---:|
| IP | 192.0.2.1 | 198.51.100.10 |
| Sondy / odpovědi | 120 / 120 | 120 / 118 |
| Min / průměr / max RTT | 1 / 1 / 1 ms | 8 / 16,6 / 72 ms |
| Jitter | 0 ms | 2,5 ms |
| P50 / P95 / P99 | 1 / 1 / 1 ms | 10 / 71 / 72 ms |
| Bez odpovědi | 0 % | 1,67 % |

Stabilní brána a výkyvy vzdáleného cíle naznačují možnou odchylku mimo lokální bránu. K určení příčiny jsou zapotřebí další nezávislé důkazy. ICMP neodpověď nemusí znamenat ztrátu přeposílaného provozu.

![Trasy a hopy – DEMO](docs/images/community-routes.png)

### Časová osa událostí

![Časová osa událostí – RC2 DEMO](docs/images/community-events-rc2.png)

Události vycházejí z uchované historie; první neodpověď a následná obnovená odpověď, zvýšená odezva vůči prvním deseti úspěšným vzorkům a návrat pod hranici, poslední změna odpovídající IP trasy a začátek/konec relace. Zvýšení RTT se vyhodnotí od trojnásobku výchozí hodnoty, nejméně však o 30 ms nad ni. Jde o orientační pravidlo, nikoliv klasifikaci závady. Nejvýše 200 nejnovějších událostí; neplatné a chybějící sondy přerušují návaznost.

### Archiv a porovnání

![Lokální archiv – DEMO](docs/images/community-archive.png)

![Porovnání relací – DEMO](docs/images/community-compare.png)

Archiv se ukládá ručně po ukončení testu nebo volitelně průběžně po zapnutí volby **Automaticky ukládat relaci** v nastavení. Automatické ukládání je standardně vypnuté. V Reportech lze načíst neúplný checkpoint po pádu; poslední úspěšný stav může být starší než 30 s při pomalém či neúspěšném zápisu. Ukládání není garancí obnovy po výpadku napájení. Doporučuje se spouštět pouze jednu instanci aplikace. Uloženou relaci lze otevřít, porovnat s aktuálně otevřenou relací (pouze shodné IP, nesrovnává se demo se skutečným měřením), znovu exportovat nebo smazat. Uložení používá JSON s dočasným souborem, nikoliv SQLite. Maximálně 30 relací, 32 MiB/relaci a 256 MiB celkem; při zaplnění se zobrazí chyba, nic se automaticky nemaže. Složka `%APPDATA%\NetAnalystic-Community\sessions`. Archiv není aplikačně šifrován. Při pádu se bez úspěšného checkpointu neuložená relace může ztratit. Při výběru jiné relace lze neuložená data nahradit.

## Reporty

[Ukázkový PDF report](docs/sample-report.pdf) · [ukázková data](docs/examples/)

![Časové grafy PDF](docs/images/community-pdf-history.png)

![Mapa hopů PDF](docs/images/community-pdf-hops.png)

PDF zobrazuje souhrn, zjištění, statistiky, časové grafy, histogram a mapu hopů. ZIP obsahuje detailní JSON a CSV. Souhrn bez identifikátorů (JSON) obsahuje jen číselné agregáty, pořadí cíle, verzi a příznak demo; neobsahuje původní adresy, názvy, časové značky, texty chyb, údaje o Wi-Fi, ISP ani výsledkové odkazy. Toto omezení není zárukou úplné anonymizace. [Ochrana soukromí](PRIVACY.md).

## Metodika a omezení

- ICMP RTT z Windows API má milisekundové rozlišení; doba TCP navázání se měří zvlášť. Jitter je průměr absolutních rozdílů sousedních úspěšných ICMP sond; u hopů jde o rozdíly průměrů sousedních kol se stejnou sadou IP. Percentily používají nearest-rank.
- Koncové statistiky používají nejvýše 10 000 posledních vzorků, trasy nejvýše 240 dokončených kol a mapa PDF posledních 60 kol. Agregáty hopů se počítají za relaci. Neúspěšná sonda není sama o sobě skutečný výpadek připojení.
- Nejde o TCP/UDP traceroute ani Paris Traceroute; TWAMP/STAMP/iPerf3, SQLite, úplná lokalizace, digitální podpis a laboratorní kalibrace jsou mimo toto vydání.

## Vývoj a kompilace

Go 1.23 nebo kompatibilní novější verze. Windows x64 sestavení: `build.cmd`. Bez Ookly lze sestavit celý projekt.

```powershell
 go test ./...
 .\build.cmd
```

GitHub Actions spouští Go testy, kompilaci Windows x64 a samostatné GUI testy. Pro lokální GUI test nainstalujte `pip install -r tests/requirements.txt`, následně `python -m playwright install chromium` a spusťte `python tests/ui_smoke.py`, `python tests/settings_poll_test.py`. Snímky jsou testovací, nikoliv měření živé sítě. Starší ilustrační snímky nesou označení RC1; nové snímky událostí a grafu pocházejí z RC2.

| Soubor | Účel |
|---|---|
| `main.go`, `platform_windows.go` | Diagnostické jádro, nativní Windows sondy |
| `precision.go`, `routes.go`, `history.go` | Statistiky, korelace a historie |
| `external.go`, `progress.go` | Volitelný Ookla CLI |
| `community.go`, `checkpoint.go` | Archiv, události, demo, checkpointy a omezený export |
| `ui.html`, `webview_windows.go` | Desktopové rozhraní |
| `pdf.go` | Generování PDF |

## Stav a publikování

[CHANGELOG](CHANGELOG.md) · [ROADMAP](ROADMAP.md) · [SECURITY](SECURITY.md) · [CONTRIBUTING](CONTRIBUTING.md) · [Licence komponent](THIRD-PARTY-NOTICES.md)

Aktualizovat lze stávající soukromý repozitář. Před veřejným vydáním ověřte práva k redistribuci všech historických verzí s Ookla CLI, nebo použijte čistý repozitář bez těchto souborů v historii. Před veřejným vydáním potvrďte oprávnění ke kódu a finální licenci, otestujte Windows 10 a 11 a projděte kontrolní seznam v [release guide](docs/release-guide.md). Aktuální kandidát není veřejně publikovaný.
