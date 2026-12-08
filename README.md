# NetAnalystic 2.2.1 – Precision Engine

![Verze](https://img.shields.io/badge/verze-2.2.1-169c92) ![Platforma](https://img.shields.io/badge/Windows-10%20%2F%2011%20x64-0078d4) ![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8) ![Stav](https://img.shields.io/badge/stav-testovací%20vydání-d97706)

**Zjistěte, kde a za jakých podmínek se projevuje problém s internetovým připojením.**

NetAnalystic je přenosný diagnostický nástroj pro zákazníky, technickou podporu a poskytovatele internetu. Sleduje dostupnost a odezvu sítě, analyzuje jednotlivé uzly trasy a měří rychlost připojení pomocí integrované Ookly. Výsledky lze předat technikovi v přehledném PDF nebo v podrobném datovém exportu.

![Stav připojení v NetAnalystic 2.2.1 – syntetická data](docs/images/overview-2.2.1.png)

*Skutečné rozhraní verze 2.2.1 vykreslené v Chromiu s připravenými testovacími daty; nejde o měření skutečné zákaznické přípojky.*

**Obsah:** [Spuštění](#stažení-a-spuštění) · [Funkce](#co-je-nové) · [Použití](#použití) · [Ukázkové měření](#ukázkové-měření) · [Exporty](#reporty-a-ukázková-data) · [Metodika](#metodika) · [Sestavení](#sestavení) · [Omezení](#známá-omezení-a-plán)

**Oprava 2.2.1:** automatická aktualizace již nepřestránkovává nezměněné nastavení a neruší výběr délky monitoringu ani intervalu sond. Živý detail historie odkládá překreslení při výběru rozsahu.

Desktopová diagnostická aplikace pro Windows 10/11 x64. Tato větev vychází z **2.1.1 Customer Edition**, nikoli z dřívější experimentální verze 2.2 s archivem relací. Prioritou je kvalita měření a interpretace výsledků, nikoli větší počet záložek.

## Stažení a spuštění

V GitHub Releases vyberte `NetAnalystic-2.2.1-Precision-x64.exe`. Program je přenosný, vyžaduje Microsoft Edge WebView2 Runtime. V běžném provozu nepotřebuje administrátorská práva. Ookla CLI 1.2.0 je zabudováno podle potvrzení držitele distribučního oprávnění. Spuštění speedtestu zůstává výslovným úkonem uživatele s informací o podmínkách a údajích zpracovávaných Ooklou.

## Co je nové

| Oblast | Implementace |
| --- | --- |
| Časování | Čas zahájení jednotlivé ICMP/TCP sondy, monotónní měření doby volání, skutečný RTT z Windows API |
| TCP 443 | Výsledek připojení, doba navázání, timeout, odmítnutí, další chyby; nejedná se o ICMP RTT |
| Statistika | Min/průměr/max/jitter, P50/P95/P99 (nearest-rank), směrodatná odchylka populace, počty sérií neodpovědí a nejdelší série |
| Spolehlivost | Lokální chyby ICMP se nezahrnují do jmenovatele; neúplné a zrušené sondy nejsou důkazem nedostupnosti |
| Traceroute | Korelace sousedních dokončených kol, stejných sad IP a změn RTT; samostatná statistika odpovídajících IP v detailu historie |
| Ookla | Snímek provozu a chyb fyzických adaptérů před testem; nezávislé referenční ICMP sondy před, během a po testu, oddělené od běžného monitoringu |
| ISP | Až tři volitelné IP adresy/domény poskytovatele, ICMP, TCP/443 a trasa; bez přednastavených interních adres |
| Report | Rozšířené metriky, skutečné časové značky, mapa hopů, histogram RTT hlavního veřejného cíle, grafy nezávislé odezvy a značky fází speedtestu |

## Hlavní funkce

| Funkce | Přínos pro zákazníka a technika |
| --- | --- |
| Nepřetržité monitorování IPv4 a volitelného IPv6 | Zachycení nepravidelných výpadků a výkyvů odezvy |
| ICMP a TCP/443 | Rozlišení neodpovídajícího pingu od výsledku navázání TCP spojení |
| DNS, HTTPS, MTU a síťová konfigurace | Kontrola různých vrstev připojení |
| Opakovaný ICMP traceroute | Analýza hopů, historie odezvy, změny IP a časová korelace |
| Vlastní cíle a referenční cíle ISP | Porovnání lokální sítě, dostupných serverů ISP a internetu |
| Ookla Speedtest | Živý download, upload, ping, jitter a dostupné hodnoty latence pod zátěží |
| Nezávislé sondy během speedtestu | Porovnání klidové odezvy a odezvy při vytížení |
| PDF a ZIP | Přehledná dokumentace a strojově zpracovatelná data |
| Desktopové GUI | Levá navigace, adaptivní rozložení a stránkování bez bočních posuvníků |

## Použití

1. Spusťte diagnostiku za podmínek, při kterých se problém objevuje.
2. Zvolte délku a cílový interval (1, 2, 5 nebo 10 sekund), IPv6, průběžnou analýzu tras a volitelný speedtest.
3. Podle potřeby vložte až 5 vlastních cílů a až 3 referenční cíle ISP. Pro referenční cíle vybírejte oprávněně používané servery s ICMP a službou TCP/443. Neúspěšný TCP test na uzavřeném portu není porucha připojení.
4. Nechte test běžet během výpadku, v případě potřeby otevřete historii jednotlivého hopu nebo cíle.
5. Zastavte test a exportujte PDF nebo ZIP. ZIP obsahuje JSON, CSV jednotlivých sond a je-li k dispozici, `speed-latency.csv` s nezávislou odezvou během Ookly.

![Nastavení diagnostiky](docs/images/settings-2.2.1.png)

## Ukázkové měření

> **Všechna čísla v této kapitole jsou syntetická.** Ukázková relace používá 120 časových vzorků monitoringu s krokem 2 s, 24 modelových kol traceroute a 30 nezávislých vzorků odezvy při speedtestu. Stejná data byla zpracována funkcemi verze 2.2.1 a vložena do jejího rozhraní. Nejde o reálný síťový provoz ani o certifikovaný výsledek Ookla.

### 1. Stav připojení a statistiky

| Metrika | Místní brána (192.168.1.1) | Veřejný cíl (1.1.1.1) |
| --- | ---: | ---: |
| Platné sondy | 120 | 119 |
| Přijaté odpovědi | 120 | 117 |
| Bez odpovědi | 0 (0 %) | 2 (1,68 %) |
| Minimum RTT | 1 ms | 8 ms |
| Průměr RTT | 1 ms | 18,69 ms |
| Maximum RTT | 1 ms | 73 ms |
| Jitter | 0 ms | 2,67 ms |
| Medián P50 | 1 ms | 11 ms |
| P95 | 1 ms | 71 ms |
| P99 | 1 ms | 73 ms |
| Směrodatná odchylka | 0 ms | 20,69 ms |
| Série neodpovědí | 0 | 1 |
| Nejdelší série | 0 | 2 sondy (rozpětí 2 s) |
| TCP/443 navázáno | Neměřeno | 118/120 |
| Průměr navázání TCP | — | 13,5 ms |

Jedna chybějící ICMP sonda veřejného cíle není započítána jako ztráta. Rozpětí 2 s mezi neodpověďmi nepředstavuje přesně změřenou délku výpadku. Stabilní brána spolu s výkyvy veřejného cíle je důvodem k další analýze cesty za bránou, nikoliv důkazem závady poskytovatele.

### 2. Analýza trasy a historie hopu

![Přehled trasy s jednotlivými hopy](docs/images/routes-2.2.1.png)

V ukázce se v několika kolech zvyšuje odezva od třetího hopu a odchylka pokračuje k cíli. Kliknutím na hop lze otevřít detail historie, změnit rozsah a zobrazit jednotlivé sondy.

![Detail grafu třetího hopu](docs/images/history-2.2.1.png)

Částečná nebo úplná neodpověď mezilehlého hopu sama o sobě neprokazuje ztrátu přeposílaného provozu. Při hodnocení je důležité sledovat i následující uzly a koncový cíl.

### 3. Živé měření rychlosti

![Ookla – syntetický průběh downloadu](docs/images/ookla-progress-2.2.1.png)

![Ookla – dokončený syntetický výsledek](docs/images/ookla-result-2.2.1.png)

| Metrika Ookla | Ukázková hodnota |
| --- | ---: |
| Download | 480 Mb/s |
| Upload | 240 Mb/s |
| Klidová odezva | 10 ms |
| Jitter | 2 ms |
| Odezva při downloadu | 36 ms |
| Odezva při uploadu | 91 ms |
| Ztrátovost hlášená Ooklou | Neuvedena |

### 4. Nezávislá odezva při zatížení (bufferbloat)

| Fáze | Medián RTT brány | Medián RTT veřejného cíle | Změna proti klidu (veřejný cíl) |
| --- | ---: | ---: | ---: |
| Před testem | 1 ms | 11 ms | — |
| Download | 1 ms | 36 ms | +25 ms |
| Upload | 1 ms | 91 ms | +80 ms |
| Po testu | 1 ms | 11 ms | 0 ms |

V tomto modelovém případu je výrazný nárůst RTT při uploadu slučitelný s frontováním paketů (bufferbloatem). Odezva se po skončení zatížení vrací na výchozí hodnotu. Nezávislé sondy a Ookla používají odlišné cíle a metodiku; jejich výsledky nemusí být stejné.

## Reporty a ukázková data

**[Otevřít celý čtyřstránkový PDF report (2.2.1)](docs/sample-report.pdf)**

| Časová historie a mapa hopů | Odezva během speedtestu |
| --- | --- |
| [![Náhled grafů a mapy hopů](docs/images/pdf-history-2.2.1.png)](docs/sample-report.pdf) | [![Náhled grafů bufferbloatu](docs/images/pdf-speed-2.2.1.png)](docs/sample-report.pdf) |

PDF generované aplikací obsahuje souhrn, výsledky Ookla, statistiky, histogram RTT, grafy na časové ose a barevnou mapu hopů. V mapě jsou orientační pásma RTT do 20 ms, 20–50 ms a nad 50 ms; neodpovědi, částečné odpovědi a neměřené hodnoty jsou odlišeny.

### Ukázkový datový export

Následující soubory pocházejí z exportních funkcí aplikace nad stejnou syntetickou relací. CSV používá oddělovač středník a kódování UTF-8 s BOM.

| Soubor | Obsah |
| --- | --- |
| [summary.txt](docs/examples/summary.txt) | Čitelný souhrn |
| [report.json](docs/examples/report.json) | Strukturovaný stav relace, statistiky, trasy a speedtest |
| [samples.csv](docs/examples/samples.csv) | ICMP a TCP vzorky s časovými značkami |
| [dns-routes.csv](docs/examples/dns-routes.csv) | Jednotlivé sondy traceroute |
| [traceroute-cf4.txt](docs/examples/traceroute-cf4.txt) | Textový přehled trasy |
| [speed-latency.csv](docs/examples/speed-latency.csv) | Nezávislé sondy během jednotlivých fází Ookla |

### Jak interpretovat výsledky

| Pozorování | Možné vysvětlení / další krok |
| --- | --- |
| Nestabilní brána i veřejný cíl | Ověřit Wi-Fi, Ethernet a router |
| Brána stabilní, veřejný cíl nestabilní | Porovnat více cílů a průběh tras, případně předat ISP |
| Mezilehlý hop neodpovídá, cíl odpovídá | Možné omezení odpovědí ICMP, nikoli nutně závada |
| ICMP neodpovídá, TCP spojení se naváže | Možná filtrace ICMP; ověřit konkrétní službu |
| Veřejná IP dostupná, DNS dotaz selhává | Prověřit DNS server nebo konfiguraci |
| RTT roste zejména při speedtestu | Prověřit frontování a souběžný provoz |

Pro technickou podporu je ideální test během projevu potíží, s dostatečným počtem vzorků a informací o tom, zda bylo připojení přes Ethernet nebo Wi-Fi. Samotné časové souběhy neprokazují příčinu závady.

## Metodika

- ICMP RTT je z Windows API a má milisekundové rozlišení. Doba volání API zahrnuje režii a není přesnější náhradou RTT. TCP je doba navázání spojení měřená monotónními hodinami.
- ICMP/TCP koncové sondy běží souběžně s omezením na 8 rozpracovaných sond v jednom vzorku. Interval je cílová hodnota s náhodnou odchylkou ±10 %; další kolo nezačíná, dokud předchozí nedoběhne. Skutečné intervaly mohou být delší, zejména při timeoutech a větším počtu cílů. Aplikační kontrola DNS/HTTPS se opakuje přibližně po 15 sekundách; při dlouhé kontrole se interval prodlužuje.
- Trasy používají nativní ICMP sondy, 3 na TTL, až 30 TTL a nejvýše 4 souběžné trasy. Pauza mezi koly je nejméně 10 sekund. IP adresy se mohou měnit; kumulativní statistika podle TTL může kombinovat různé uzly, zatímco detail seskupuje úspěšné sondy podle skutečného respondéra. Neodpovědi nelze spolehlivě přiřadit konkrétní IP.
- Jitter koncového cíle = průměr absolutních rozdílů RTT mezi sousedními úspěšnými sondami bez mezery. Jitter hopu = rozdíl průměrného RTT sousedních úspěšných kol se stejnou sadou IP. Jde o odlišné agregace, ne o jednosměrnou latenci. Percentily zahrnují jen úspěšné RTT; P99 při malém počtu vzorků je nestabilní. Rozpětí série neodpovědí je rozdíl časů prvního a posledního vzorku, nikoli přesná délka výpadku.
- Korelace tras: mezilehlá neodpověď při plné odpovědi cíle ve stejném kole může znamenat omezené ICMP odpovědi. Společný nárůst RTT o nejméně 20 ms se porovnává u sousedních kol se stejnou sadou respondentů. Sondy jednotlivých TTL nejsou současné; výsledky jsou indicie, ne důkaz vadného routeru.
- Kontrola před Ooklou je krátký snímek počitadel aktivních fyzických adaptérů; nad 5 Mb/s či při přírůstku chyb je vydáno orientační upozornění. Neslouží k určení tarifu ani identifikaci procesu. V průběhu Ookly se nezávisle měří ICMP k bráně, veřejným IPv4 cílům a dostupným referenčním cílům. Kola protínající změnu pozorované fáze jsou označena jako transition a nepočítají se do fázových mediánů. Fáze vychází z přijatých událostí Ookla CLI; nejde o přesné hranice na úrovni paketů. Porovnání mediánů se zobrazuje při nejméně třech úspěšných sondách v každé porovnávané fázi.
- Statistika cílů: posledních 10 000 vzorků, live náhled posledních 180. Historie tras: 240 dokončených kol, mapa PDF posledních 60. Kumulativní statistika TTL za relaci. Trvalý archiv relací není v této větvi.

## Sestavení

Go 1.23+, `assets/speedtest.exe` originální autorizovaný soubor.

```powershell
.\build.cmd
```

nebo `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o NetAnalystic-2.2.1-Precision-x64.exe .` na Linuxu.

`go test -race ./...` testuje diagnostické výpočty a modelové případy. `python tests/ui_smoke.py` s Playwright Chromium testuje rozhraní s testovacími daty. GitHub Actions je připravené v `.github/workflows/ci.yml`. Vydání se nepublikuje automaticky.

## Známá omezení a plán

Toto je testovací sestavení, ne kalibrovaný měřicí přístroj. Kompilace, automatické testy a offline GUI byly provedeny na Linuxu. Skutečné Windows ICMP/IPv6, PowerShell počitadla, WebView2 a živý Ookla vyžadují praktické ověření. TCP/UDP traceroute, Paris traceroute/ECMP řízení toku, iPerf3, TWAMP/STAMP, měření CPU/VPN, samostatné kontinuální sledování Wi-Fi a adaptérů, automatické korelace s externím dohledem a laboratorní kalibrace nejsou v této verzi implementovány. DNS a HTTPS metody z 2.1.1 zůstávají zachovány. Nelze potvrdit přesné místo poruchy pouze z klientské perspektivy. Samotné EXE není digitálně podepsané.

## Soukromí a licence

Aplikace reporty automaticky neposílá. Obsahují IP adresy, síťovou konfiguraci, cíle, údaje o Wi-Fi a výsledky; sdílejte pouze s oprávněnou podporou. Ookla komunikuje s vlastní měřicí infrastrukturou. Před publikováním ověřte, že distribuční oprávnění pokrývá zvolený způsob zveřejnění a CI. Licence projektu NetAnalystic nebyla stanovena; bez rozhodnutí vlastníka ji neměníme.
