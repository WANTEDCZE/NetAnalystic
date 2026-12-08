# NetAnalystic 2.2.1 – Precision Engine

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

## Použití

1. Spusťte diagnostiku za podmínek, při kterých se problém objevuje.
2. Zvolte délku a cílový interval (1, 2, 5 nebo 10 sekund), IPv6, průběžnou analýzu tras a volitelný speedtest.
3. Podle potřeby vložte až 5 vlastních cílů a až 3 referenční cíle ISP. Pro referenční cíle vybírejte oprávněně používané servery s ICMP a službou TCP/443. Neúspěšný TCP test na uzavřeném portu není porucha připojení.
4. Nechte test běžet během výpadku, v případě potřeby otevřete historii jednotlivého hopu nebo cíle.
5. Zastavte test a exportujte PDF nebo ZIP. ZIP obsahuje JSON, CSV jednotlivých sond a je-li k dispozici, `speed-latency.csv` s nezávislou odezvou během Ookly.

### Ukázka

[Ukázkový PDF report (syntetická data, verze 2.2.0; formát nezměněn)](docs/sample-report.pdf)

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
