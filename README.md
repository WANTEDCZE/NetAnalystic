# NetAnalystic 2.1

**Desktopový nástroj pro komplexní diagnostiku internetového připojení ve Windows.**

![Verze](https://img.shields.io/badge/verze-2.1.0-0d9488) ![Platforma](https://img.shields.io/badge/Windows-10%20%2F%2011%20x64-0078D4) ![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8) ![Stav](https://img.shields.io/badge/stav-testovac%C3%AD%20sestaven%C3%AD-orange)

NetAnalystic pomáhá zákazníkům a technické podpoře poskytovatelů internetu odhalit a zdokumentovat nestabilitu, výpadky, vysokou latenci, ztrátovost paketů, problémy s DNS a nízkou rychlost připojení. Je určen zejména pro situace, kdy zákazník pozoruje problém, ale centrální monitoring poskytovatele neukazuje zjevnou poruchu.

Aplikace kombinuje průběžné měření dostupnosti, opakovaný traceroute, interaktivní historii jednotlivých síťových uzlů a integrovaný Ookla Speedtest. Výsledky přehledně vyhodnotí a umožní uložit do PDF nebo podrobného ZIP reportu pro technickou podporu.

NetAnalystic není pouze speedtest. Sleduje také kvalitu a stabilitu připojení v čase, aby bylo možné rozlišit příznaky problému v místní síti od problémů na trase do internetu. Přesné místo nebo příčinu závady však nelze vždy určit pouze měřením z koncového počítače.

> **Stav vydání:** 2.1.0 je testovací sestavení. Před nasazením u zákazníků je nutné ověřit skutečné měření a běh WebView2 ve Windows a zajistit oprávnění k použití a distribuci Ookla CLI.

![Hlavní rozhraní NetAnalystic](docs/images/overview.png)

*Náhled rozhraní s testovacími daty; nejde o měření konkrétní zákaznické přípojky.*

## Obsah

- [Hlavní funkce](#hlavní-funkce)
- [Novinky ve verzi 2.1](#novinky-ve-verzi-21)
- [Systémové požadavky](#systémové-požadavky)
- [Spuštění a používání](#spuštění-a-používání)
- [Uživatelské rozhraní](#uživatelské-rozhraní)
- [Diagnostické testy](#diagnostické-testy)
- [Průběžná analýza tras](#průběžná-analýza-tras)
- [Historie a statistiky](#historie-a-statistiky)
- [Integrovaný Ookla Speedtest](#integrovaný-ookla-speedtest)
- [Vyhodnocení výsledků](#vyhodnocení-výsledků)
- [Export reportů](#export-reportů)
- [Ochrana dat a síťová komunikace](#ochrana-dat-a-síťová-komunikace)
- [Architektura a kompilace](#architektura-a-kompilace)
- [Testování a známá omezení](#testování-a-známá-omezení)
- [Řešení problémů](#řešení-problémů)
- [Licenční podmínky](#licenční-podmínky)
- [Plán dalšího vývoje](#plán-dalšího-vývoje)

## Hlavní funkce

| Oblast | Funkcionalita |
| --- | --- |
| Desktopová aplikace | Samostatné okno Windows, moderní tmavé rozhraní, levý navigační panel. |
| Síťová konfigurace | Adaptéry, IP adresy, stav a linková rychlost, výchozí trasy, DNS, MTU, Wi-Fi a dostupné chybové čítače. |
| Dostupnost | Opakovaný ICMP ping místní brány, veřejných referenčních serverů a vlastních cílů. |
| TCP a HTTPS | Dostupnost portu TCP 443 u veřejných referencí, kontrola HTTPS/TLS a očekávaného HTTP kódu. |
| DNS | Systémové překlady domén a přímé dotazy na veřejné i nakonfigurované DNS servery. |
| MTU | Orientační IPv4 test s příznakem DF a více velikostmi paketů. |
| Traceroute | Opakované měření jednotlivých hopů s průběžnou aktualizací, odezvou, neodpověďmi a změnami adres. |
| Statistiky | Minimální, průměrný a maximální RTT, jitter, ztrátovost, počty sond. |
| Historie | Živé grafy, detail hopu i cíle, výběr rozsahu a konkrétních časových vzorků. |
| Vlastní cíle | Až pět IP adres nebo domén; volitelné IPv6. |
| Speedtest | Zabudovaná Ookla CLI 1.2.0 x64, automatický server, živý průběh a výsledky. |
| Vyhodnocení | Pravidla pro detekci podezřelých stavů, rozlišení neodpovědí ICMP od dalších síťových příznaků. |
| Reporty | Přímý export PDF a ZIP s JSON, CSV a textovými přehledy. |

## Novinky ve verzi 2.1

Verze 2.1 rozšiřuje samostatnou sekci **Ookla speedtest** o živý průběh měření a úplný přehled výsledků. Již není nutné přecházet do sekce Přehled.

- Zobrazení aktuální fáze: výběr serveru, ping, download a upload.
- Průběžné rychlosti a ukazatel postupu aktuální fáze, pokud jej CLI poskytuje.
- Konečný ping, jitter, ztrátovost, download, upload a odezva pod zátěží.
- Identifikace měřicího serveru, jeho lokality, ISP, času a odkazu na výsledek.
- Výsledek se nadále zobrazuje v Přehledu a ukládá do reportu.
- Průběžné a nedokončené hodnoty nejsou vydávány za platný konečný výsledek.

![Živý průběh Ookla Speedtestu](docs/images/ookla-progress.png)

![Dokončený Ookla Speedtest](docs/images/ookla-result.png)

*Náhledy obou stavů využívají simulované události a testovací hodnoty.*

Moderní vzhled, levý panel z verze 2.0, adaptivní stránkování, historie tras a diagnostické jádro zůstávají zachovány. Ookla je jediný integrovaný speedtest; ČTÚ a Cloudflare speedtesty již nejsou součástí programu.

## Systémové požadavky

| Požadavek | Specifikace |
| --- | --- |
| Operační systém | Windows 10 nebo Windows 11 |
| Architektura | x64 (AMD64 / Intel 64) |
| Grafické prostředí | Microsoft Edge WebView2 Evergreen Runtime x64 |
| Instalace aplikace | Není nutná; přenosné EXE |
| Administrátorská oprávnění | Pro běžný provoz nejsou plánována; dostupnost některých údajů závisí na oprávněních a politice Windows. |
| Další programy | Není třeba instalovat Go, Python ani samostatný Ookla CLI pro spuštění hotového EXE. |
| Připojení | Pro veřejné diagnostické cíle a speedtest je nutný přístup k příslušným internetovým službám. |

WebView2 Runtime je nezbytnou závislostí, nikoli součástí EXE. Pokud chybí, stáhněte jej z [oficiální stránky Microsoft WebView2](https://developer.microsoft.com/microsoft-edge/webview2/). Aplikace sama runtime neinstaluje a neotevírá náhradní okno běžného prohlížeče.

## Spuštění a používání

1. Z důvěryhodného zdroje získejte `NetAnalystic-2.1-x64.exe` a spusťte jej. Instalace aplikace není potřeba.
2. V sekci **Nastavení a spuštění** vyberte délku testu, interval sond, případně IPv6, analýzu tras a vlastní cíle.
3. Pokud chcete zahrnout měření rychlosti, seznamte se s podmínkami Ookla a zvolte příslušnou možnost. Speedtest může přenést značné množství dat a dočasně vytížit linku.
4. Klikněte na **Spustit test**. V sekcích Graf odezvy, Statistiky cílů a Trasy a hopy sledujte průběh. Pokud se problém objevuje jen občas, nechte měření běžet během jeho výskytu.
5. Kliknutím na hop nebo jeho graf otevřete podrobnou historii. Koncový cíl lze otevřít tlačítkem Otevřít graf nebo z legendy.
6. Ukončete měření tlačítkem **Zastavit**. Uložte PDF pro snadné předání a ZIP pro technickou analýzu.
7. Aplikaci ukončete křížkem okna nebo tlačítkem Ukončit aplikaci. Před novým diagnostickým testem uložte potřebné výsledky; nová relace nahradí předchozí diagnostická data.

### Nastavení měření

| Parametr | Možnosti |
| --- | --- |
| Délka monitoringu | Do ručního zastavení (výchozí), rychlý test 18 s, 1, 5, 15, 30 min |
| Interval sond cílů | 2 s (výchozí), 5 s, 10 s |
| IPv6 | Volitelné; výchozí vypnuto |
| Analýza tras | Volitelná; výchozí zapnuto |
| Vlastní cíle | Nejvýše 5 položek, každá na samostatném řádku |
| Speedtest | Volitelná součást diagnostiky nebo samostatné měření |

Délka časovaného testu označuje především fázi monitoringu; úvodní konfigurace, dokončení kontrol a případný speedtest mohou celkovou dobu prodloužit. Rychlý test nemusí zachytit nepravidelné výpadky ani dokončit všechny trasy.

### Vlastní cíle

Do pole vlastních cílů se zadávají IP adresy nebo názvy hostitelů, nikoli celé URL s protokolem, cestou či portem. Příklad:

```text
seznam.cz
9.9.9.9
192.168.1.100
2001:4860:4860::8844
```

Pro IPv6 adresu je nutné zapnout IPv6. Domény se překládají při startu relace; použije se jedna dostupná adresa z každé povolené rodiny IP, s preferencí IPv4. Neprovádí se průběžné překládání každého vlastního názvu. Vlastní cíle se měří pomocí ICMP a volitelného traceroute; jejich TCP porty, HTTP služby ani DNS služba se automaticky netestují.

## Uživatelské rozhraní

| Sekce | Účel |
| --- | --- |
| Přehled | Souhrnný stav, automatická zjištění a výsledky měření rychlosti. |
| Nastavení a spuštění | Délka testu, interval, IPv6, trasy a vlastní cíle. |
| Ookla speedtest | Samostatné spuštění, živý průběh a výsledné metriky. |
| Graf odezvy | Vývoj RTT v čase pro koncové cíle. |
| Statistiky cílů | Agregované hodnoty odezvy, ztrátovosti a dostupnosti. |
| Trasy a hopy | Jednotlivé síťové uzly, jejich statistiky, stav trasy a historie. |
| Kontroly a konfigurace | Síťová konfigurace a výsledky DNS, HTTPS, MTU a dalších kontrol. |

Rozhraní je v češtině, používá moderní tmavý design a je navrženo pro přizpůsobení šířce i výšce okna bez bočních posuvníků stránky. Dlouhé tabulky se stránkují; při menší šířce se převádějí na popsané bloky. Levý panel se při šířce do 900 CSS px zúží na ikony s nápovědou. Grafy se přizpůsobují dostupné ploše. Časový posuvník v detailu grafu slouží pouze k navigaci historií.

## Diagnostické testy

### 1. Místní síť a konfigurace Windows

Aplikace načítá dostupné informace o síťových adaptérech, IP adresách, indexech rozhraní, MTU, výchozích trasách, DNS serverech, linkové rychlosti, čítačích chyb a Wi-Fi. Pro IPv4 a případně IPv6 zvolí výchozí trasu a měří dostupnou místní bránu. Konfigurace se zjišťuje při spuštění, nikoli jako průběžný audit změn nastavení.

### 2. Referenční cíle a dostupnost internetu

| Cíl | IPv4 | IPv6 (volitelně) |
| --- | --- | --- |
| Výchozí brána | Automatická detekce | Automatická detekce, pokud existuje |
| Cloudflare | `1.1.1.1` | `2606:4700:4700::1111` |
| Google | `8.8.8.8` | `2001:4860:4860::8888` |
| Vlastní cíle | Podle zadání | Podle zadání a nastavení |

U veřejných referencí se vedle ICMP provádí kontrola připojení na TCP 443. Díky tomu lze odlišit některé případy omezení ICMP od nedostupnosti služby. TCP kontrola se automaticky nepoužívá pro bránu a vlastní cíle. Interval se snaží odpovídat nastavení, ale skutečný čas mezi vzorky závisí na trvání sond.

### 3. DNS

- Systémový překlad názvů `www.cloudflare.com` a `www.google.com`.
- Přímý dotaz na referenční DNS Cloudflare a Google a až osm dalších jedinečných serverů z konfigurace rozhraní s vybranými výchozími trasami.
- Vyhodnocení úspěšnosti a délky DNS dotazu na portu 53 nezávisle na výsledku ICMP.
- Opakovaná systémová DNS kontrola přibližně po 30 sekundách; přímé dotazy jsou součástí úvodních kontrol.

Nedostupnost klasického DNS na portu 53 nemusí znamenat, že nefunguje systémový překlad domén; systém může používat odlišný resolver nebo DNS over HTTPS.

### 4. HTTPS a TLS

Kontroluje se přímé HTTPS spojení s očekávanými HTTP kódy na `https://www.cloudflare.com/cdn-cgi/trace` (200) a `https://www.google.com/generate_204` (204). Při povoleném IPv6 se testují obě rodiny IP. Opakovaná kontrola Google probíhá přibližně po 30 sekundách. Test může upozornit na problémy s DNS, TLS, filtrováním, směrováním či přihlašovacím portálem. Nejde o kompletní audit zabezpečení nebo emulaci všech prohlížečů a proxy.

### 5. MTU

Orientační IPv4 test s příznakem DF (Don't Fragment) zkouší ICMP payload 1472, 1464, 1400 a 1200 bajtů, odpovídající velikostem IPv4 paketu 1500, 1492, 1428 a 1228 bajtů. Neúspěšná sonda může souviset s MTU i s filtrováním ICMP. Nejde o automatickou změnu MTU ani o přesné změření Path MTU v každém prostředí.

## Průběžná analýza tras

Traceroute se při aktivované analýze tras opakuje po celou dobu monitoringu, a to k veřejným DNS, vybraným nakonfigurovaným DNS serverům a vlastním cílům. Hopy se zveřejňují průběžně, jakmile jsou změřeny.

| Parametr | Hodnota |
| --- | --- |
| Maximální počet hopů | 30 na průchod |
| Sondy na hop | 3, spouštěné souběžně |
| Časový limit sondy | 900 ms |
| Maximální souběžnost | 4 průchody různými trasami |
| Opakování | Po dokončení průchodu a pauze dle nastaveného intervalu |

Traceroute využívá ICMP s rostoucí hodnotou TTL (IPv4) nebo Hop Limit (IPv6). V každém kole zaznamenává odpovídající adresy, jednotlivé sondy a dosažení cíle. Počet kol jednotlivých tras se může lišit; nastavený interval není garantovaná délka celého traceroute.

Statistiky hopů jsou agregovány podle pozice TTL, nikoli podle jednoho konkrétního fyzického routeru. Změny odpovídajících IP adres se zaznamenávají; mohou vzniknout například kvůli změně směrování nebo vyvažování zátěže. Samotná změna adresy nebo neodpovídající mezilehlý hop není důkaz poruchy.

## Historie a statistiky

| Metrika | Význam |
| --- | --- |
| Min. RTT | Nejnižší úspěšná naměřená odezva v ms. |
| Prům. RTT | Aritmetický průměr úspěšných odezev v ms. |
| Max. RTT | Nejvyšší úspěšná naměřená odezva v ms. |
| Jitter cíle | Průměr absolutních rozdílů RTT sousedních úspěšných vzorků bez přemostění neúspěšné sondy. |
| Jitter hopu | Průměr absolutních rozdílů průměrného RTT sousedních úspěšných kol se stejnou sadou odpovídajících IP adres. |
| Bez odpovědi / ztrátovost ICMP | Podíl sond bez úspěšné odpovědi; není automaticky totožný se ztrátovostí přeposílaného provozu. |
| Počty sond | Odeslané sondy a přijaté platné odpovědi. |

RTT (Round Trip Time) zahrnuje cestu k cíli a zpět; nejde o jednosměrnou latenci. Nedostupné hodnoty jsou označeny pomlčkou. Nulový jitter z dostatečného počtu shodných vzorků se liší od situace, kdy jitter nelze vypočítat. Jitter poskytovaný Ooklou je vlastní metrika jejího měření.

### Interaktivní detail

![Detail historie měření](docs/images/history.png)

*Náhled detailu s testovacími daty.*

Kliknutí na hop, minigraf nebo tlačítko Detail otevře samostatný panel s grafem, statistikami a jednotlivými vzorky. Koncové cíle mají vlastní detail historie. Lze zvolit 30, 120, 600 vzorků nebo celou dostupnou historii, posunout konec zobrazení do minulosti, obnovit sledování nejnovějších hodnot, vybrat konkrétní bod a procházet bloky vzorků. Žluté značky upozorňují na neodpovědi; mezera v grafu není nulová odezva. Statistiky v detailu odpovídají vybranému rozsahu, zatímco hlavní tabulky mají odlišná agregační okna.

### Uchovávání dat

| Data | Limit ve verzi 2.1 |
| --- | --- |
| Vzorky koncových cílů | Posledních 10 000 kol sond |
| Hlavní graf koncových cílů | Posledních 180 vzorků |
| Detailní historie každé trasy | Posledních 240 dokončených kol plus aktuální kolo |
| Minigraf hopu | Posledních 30 kol |
| Diagnostické kontroly | Posledních 2 000 záznamů |
| Agregované statistiky hopů | Celá aktuální relace podle TTL |
| Statistiky koncových cílů | Nejvýše 10 000 posledních vzorků |

Monitoring v režimu do ručního zastavení nemá nastavený časový limit. Starší detailní vzorky se však po dosažení kapacity nahrazují novějšími. Historie není trvale ukládána do databáze; zůstává dostupná po zastavení testu do nové diagnostické relace nebo ukončení aplikace. U delších incidentů průběžně exportujte potřebné reporty.

## Integrovaný Ookla Speedtest

NetAnalystic obsahuje nezměněný Ookla Speedtest CLI 1.2.0 x64. Při měření jej rozbalí do dočasného adresáře, spustí skrytý proces, načte jeho výstup a provede úklid dočasných souborů. Není zapotřebí ručně instalovat nebo spouštět `speedtest.exe`. Měření neotevírá webový speedtest.

Ookla automaticky vybírá vhodný měřicí server. Aplikace zobrazuje lokalitu serveru, nikoli přesnou fyzickou adresu zákazníka. Ruční výběr serveru není ve verzi 2.1 implementován.

| Výstup | Jednotka / význam |
| --- | --- |
| Download | Mb/s |
| Upload | Mb/s |
| Ping | ms, odezva bez zátěže podle Ookla |
| Jitter | ms, kolísání odezvy podle Ookla |
| Packet loss | %, pokud ji CLI poskytne |
| Latence při downloadu a uploadu | ms, hodnota IQM (interquartile mean), pokud je dostupná |
| Server a lokalita | Název, město, země; ID v exportovaných datech |
| ISP | Poskytovatel identifikovaný službou Ookla |
| Čas a URL | Čas výsledku a odkaz na originální výsledek, pokud je dostupný |

Průběžný výstup je zpracován ve formátu JSON Lines. CLI je spouštěno s `--format=jsonl --progress=yes --progress-update-interval=500` a uživatelské rozhraní čte stav přibližně jednou za sekundu. Ukazatel procent vyjadřuje postup aktuální fáze, nikoli odhad celého testu. Platný závěrečný výsledek je oddělen od průběžných dat. Časový limit procesu je 150 sekund.

### Kdy se spouští speedtest

- **Samostatný speedtest:** spusťte v sekci Ookla speedtest, když neprobíhá jiný test.
- **Neomezený monitoring:** pokud je speedtest součástí nastavení, proběhne před zahájením průběžného monitoringu.
- **Časovaný monitoring:** pokud je speedtest zapnutý, proběhne po dokončení monitoringu, pokud nebyl test ručně přerušen.

Aplikace neumožňuje spouštět další samostatný speedtest současně s aktivní diagnostikou. Po dokončení relace lze samostatným speedtestem doplnit poslední výsledek k dostupné diagnostice. Aktivní relace neuchovává archiv všech předchozích speedtestů.

## Vyhodnocení výsledků

NetAnalystic používá pravidla porovnávající výsledky ICMP, TCP, DNS a HTTPS a latenci pod zátěží. Jde o orientační vyhodnocení příznaků, nikoli nezpochybnitelnou lokalizaci závady konkrétního zařízení.

| Pozorovaný příznak | Možná interpretace / další postup |
| --- | --- |
| Výpadky místní brány i veřejných cílů | Prověřit lokální připojení, Wi-Fi, Ethernet nebo router; samotný ICMP výpadek nestačí. |
| Brána odpovídá, obě veřejné reference současně bez ICMP i TCP odpovědi | Podezření na problém za bránou, WAN, filtrování nebo směrování. |
| ICMP neodpovídá, TCP 443 funguje | Možné omezení ICMP, nikoliv nutně výpadek internetu. |
| Systémový DNS překlad nefunguje | Prověřit konfiguraci resolveru a porovnat s přímými DNS dotazy a dosažitelností IP. |
| DNS funguje, ale HTTPS ne | Prověřit TLS, čas systému, firewall, proxy, captive portal či síťovou trasu. |
| Mezilehlý hop neodpovídá, ale další hopy i cíl odpovídají | Pravděpodobně omezené odpovídání na diagnostické sondy; není prokázána ztráta provozu na daném hopu. |
| Nárůst RTT přetrvává k dalším hopům a cíli | Možná problémová oblast trasy; je nutné ověřit opakovatelnost a další měření. |
| Odezva při zatížení stoupne o více než 40 ms oproti klidovému pingu | Aplikace upozorní na možné fronty nebo bufferbloat; konkrétní zařízení neurčuje. |
| IPv6 není dostupné | Zkontrolovat konfiguraci a dostupnost IPv6; služba nemusí být poskytována. |

Tabulka je interpretační pomůcka. Ne všechny uvedené kombinace tvoří samostatné automatické pravidlo. Aktuální automatické vyhodnocení například sleduje společnou nedostupnost obou veřejných cílů, neodpovědi brány, kolísání veřejných referencí, neúspěšné DNS/HTTPS kontroly a nárůst latence pod zátěží. Hodnoty ovlivňují také vytížení sítě, VPN, nastavení routeru, filtrování a způsob odpovídání vzdálených uzlů.

### Doporučený postup pro zákaznickou diagnostiku

Pro občasné problémy použijte režim do ručního zastavení, zapněte analýzu tras a měřte během výskytu potíží. Pokud je to možné, porovnejte samostatné měření přes Ethernet a Wi-Fi za podobných podmínek. Zaznamenejte čas, kdy se projevily výpadky, a přiložte PDF i ZIP. Pro přesnější vyhodnocení rychlosti omezte ostatní přenosy a uveďte sjednané parametry přípojky. Výsledek porovná technická podpora se stavem infrastruktury; samotná aplikace do monitoringu poskytovatele nepřistupuje.

## Export reportů

Výstupy se ukládají lokálně standardním dialogem Windows. Soubory mají názvy ve formátu `NetAnalystic-report-YYYYMMDD-HHMMSS.pdf` a `NetAnalystic-report-YYYYMMDD-HHMMSS.zip`. Report lze vytvořit i během měření; PDF takový výstup označuje jako průběžný snímek. Pro předání celého incidentu doporučujeme export po zastavení.

### PDF – přehled pro zákazníka a podporu

PDF se generuje přímo aplikací bez tiskového dialogu a bez externího PDF programu. Obsahuje čas a stav měření, souhrn, automatická zjištění, výsledky Ookla, statistiky koncových cílů, trasy s údaji o hopech a posledních dokončených kolech, konfiguraci a nejvýše 100 posledních diagnostických kontrol. Jedná se o souhrnný textový report s tabulkovými hodnotami, ne úplnou kopii všech živých grafů.

### ZIP – podrobná data pro techniky

| Soubor | Obsah |
| --- | --- |
| `summary.txt` | Čitelný souhrn, zjištění, výsledky a textové přehledy. |
| `report.json` | Strukturovaný stav relace, nastavení, konfigurace, statistiky a uchované vzorky. |
| `samples.csv` | Časové záznamy koncových sond, IP, ICMP stav, RTT, TCP 443 a chyby. |
| `dns-routes.csv` | Detail uchovaných sond jednotlivých tras, pokud byly měřeny. |
| `traceroute-<id>.txt` | Textové přehledy jednotlivých tras, pokud byly měřeny. |

ZIP je vhodný pro další analýzu a korelaci s logy poskytovatele. CSV koncových vzorků používá oddělovač středník a UTF-8 BOM; časy jsou zaznamenány ve formátu RFC 3339. ZIP nezahrnuje vzorky, které již byly z paměťové historie odstraněny.

## Ochrana dat a síťová komunikace

- Aplikace nemění konfiguraci síťových adaptérů, DNS ani routeru. Diagnostické dotazy a sondy jsou aktivní síťový provoz.
- NetAnalystic automaticky neodesílá PDF ani ZIP reporty poskytovateli nebo na vlastní vzdálený server. Sdílení reportu je ruční.
- Veřejné diagnostické služby a Ookla komunikují po internetu; mohou obdržet IP adresu a další údaje související s měřením. Pro Ooklu platí její vlastní podmínky a zásady ochrany osobních údajů.
- Reporty mohou obsahovat interní a veřejné IP adresy, údaje o Wi-Fi, názvy adaptérů, DNS, vlastní cíle, výsledky a údaje o připojení. Před sdílením zvažte jejich citlivost.
- Lokální HTTP rozhraní naslouchá pouze na `127.0.0.1`, na náhodném portu a s náhodnou neveřejnou cestou; kontroluje očekávaný Host a u POST také Origin. Nejde o vzdálenou webovou službu ani o formální bezpečnostní certifikaci.
- WebView2 používá lokální uživatelský profil typicky v `%LOCALAPPDATA%\NetAnalystic\WebView2`. Běžná diagnostická historie je držena v paměti, nikoli v tomto profilu jako databáze měření.

## Architektura a kompilace

Aplikace je napsána v Go. Uživatelské rozhraní využívá vložené HTML, CSS a JavaScript v samostatném Win32 okně s WebView2. Síťové měření a generování reportů zajišťuje Go backend. Windows ICMP sondy používají nativní systémové API; informace o konfiguraci jsou získávány také pomocí PowerShellu a `netsh`. Backend a UI komunikují pomocí lokálního HTTP API. Není vyžadován externí aplikační server ani běžný prohlížeč.

```mermaid
flowchart TD
    UI[Win32 okno a WebView2] --> API[Lokální API 127.0.0.1]
    API --> CORE[Diagnostické jádro Go]
    CORE --> NET[ICMP / TCP / DNS / HTTPS / MTU]
    CORE --> TRACE[Opakovaný traceroute a historie]
    CORE --> OOKLA[Zabudovaný Ookla CLI]
    CORE --> EXPORT[PDF / ZIP / JSON / CSV]
```

### Struktura projektu

```text
README.md                 Dokumentace projektu
build.cmd                 Sestavení Windows x64
main.go                   Řízení testu, konfigurace, statistiky a API
platform_windows.go       Windows síťová API a systémové dotazy
platform_linux.go         Pomocná platforma pro vývojové testy
routes.go                 Opakované trasy a agregace hopů
custom.go                 Validace a překlad vlastních cílů
history.go                Detailní historie
external.go               Spouštění a parsování Ookla CLI
progress.go               Průběžné JSONL události Ookla
speed.go                  Rozhraní speedtestu
pdf.go                    Generování PDF
webview_windows.go        Desktopový host WebView2
desktop_windows.go        Nativní dialog ukládání a pomocné funkce
desktop_model.go          Pomocné modely desktopového rozhraní
ui.html                   Kompletní uživatelské rozhraní
assets/
  speedtest.exe           Dodaný Ookla CLI 1.2.0 x64
  speedtest.md            Dokumentace a podmínky Ookla
tests/
  ui_smoke.py             Offline testy uživatelského rozhraní
*_test.go                 Jednotkové testy diagnostického jádra
```

### Sestavení ze zdrojového kódu

Vyžaduje Go 1.23 nebo novější. Projekt nepoužívá externí Go knihovny. Pro sestavení s Ooklou musí být v `assets/` přítomen odpovídající, oprávněně používaný soubor `speedtest.exe`.

**Windows (CMD):**

```bat
build.cmd
```

**Linux – cross-kompilace pro Windows x64:**

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags="-s -w -H=windowsgui" -o NetAnalystic-2.1-x64.exe .
```

Výsledkem je `NetAnalystic-2.1-x64.exe`. Pro doporučené produkční sestavení použijte důvěryhodný oficiální x64 `WebView2Loader.dll` ze SDK `Microsoft.Web.WebView2` vedle aplikace. Verze 2.1 jej neobsahuje; bez něj zkouší experimentální načtení nainstalovaného runtime prostřednictvím interního exportu. Tento způsob nemá garantovanou kompatibilitu Microsoftu.

### Testy

```bash
go test ./...
go test -race ./...  # na podporované vývojové platformě s CGO
```

Pro offline kontrolu rozhraní (volitelná vývojová závislost):

```bash
pip install playwright
playwright install chromium
python tests/ui_smoke.py
```

Proměnnou `CHROMIUM_PATH` lze nastavit na cestu k již nainstalovanému Chromium. UI test používá simulovaný stav měření, nikoliv živé síťové sondy.

## Testování a známá omezení

| Kontrola | Stav při vytvoření verze 2.1 |
| --- | --- |
| Cross-kompilace Windows x64 a kompilace Windows testů | Prošla |
| Jednotkové testy diagnostického jádra a výpočtů | Prošly v Linux prostředí |
| Parsování průběžných a konečných událostí Ookla | Ověřeno testovacími daty |
| Offline kontrola rozhraní v Chromium | Ověřena při šesti velikostech 420 × 550 až 1920 × 1080 CSS px |
| Historie, stránkování, detail a simulované stavy speedtestu | Ověřeno offline |
| Živý Ookla CLI JSONL výstup ve Windows | Vyžaduje praktické ověření |
| Skutečné Win32/WebView2 okno, Windows síťová API a dialogy | Vyžaduje praktické ověření na Windows 10 a 11 |
| Vysoké DPI, extrémně malé rozlišení a firemní politiky | Neověřeno v nativním prostředí |

Výsledky uvedených testů vycházejí z dokumentace sestavení 2.1. Aplikace není digitálně podepsána. Není zde trvalá databáze historie, integrace s dohledovým systémem ISP, automatické odesílání reportů ani certifikované měření pro účely reklamace. Výchozí veřejné cíle a měřicí server jsou služby třetích stran, jejichž dostupnost není garantována.

## Řešení problémů

| Problém | Doporučený postup |
| --- | --- |
| Aplikace nejde otevřít nebo hlásí WebView2 | Ověřte x64 WebView2 Evergreen Runtime; případně použijte oficiální loader podle pokynů výše. |
| SmartScreen zobrazí varování | Ověřte původ souboru u jeho distributora. Pro distribuci doporučujeme digitální podpis; neobcházejte bezpečnostní politiky zařízení. |
| Speedtest nejde spustit | Ověřte, že neprobíhá jiný test, že máte oprávnění používat Ookla CLI a že síť a ochranný software povolují potřebnou komunikaci a spuštění procesu. |
| Chybí průběžná metrika Ookla | CLI ji nemuselo poskytnout. Vyčkejte na závěrečný výsledek nebo zkontrolujte zobrazenou chybu. |
| Trasa zobrazuje hvězdičky | Některé uzly ICMP omezují. Posuzujte také následující hopy, koncový cíl a TCP/DNS. |
| Vlastní cíl nebyl přidán | Zadejte platnou IP nebo doménu bez URL, pro IPv6 zapněte příslušnou volbu a ověřte dostupnost překladu. |
| Starší historie již není dostupná | Byla překročena kapacita uchovávaných dat nebo byla zahájena nová relace. Exportujte data včas. |
| V PDF chybí kompletní detail sond | PDF je souhrn. Pro uchovanou podrobnou historii použijte ZIP. |

Při hlášení chyby uveďte verzi aplikace, verzi Windows, popis a čas problému, použité nastavení, druh připojení a podle možností přiložte relevantní report bez nepotřebných citlivých údajů.

## Licenční podmínky

Licence vlastního zdrojového kódu NetAnalystic není v distribuovaných podkladech určena. Toto README samo o sobě neuděluje licenci k použití, úpravám, zveřejnění nebo redistribuci zdrojového kódu.

Ookla Speedtest CLI je samostatná komponenta třetí strany. Přiložená dokumentace `assets/speedtest.md` uvádí omezení standardního použití na osobní nekomerční měření. Pro zabudování a zákaznickou distribuci v rámci činnosti poskytovatele internetu je nutné získat odpovídající oprávnění od Ookly. Nezveřejňujte integrovanou binárku ani distribuční balíček bez ověření těchto práv. Potvrzovací parametry CLI nenahrazují potřebné licenční oprávnění.

- [Ookla – licenční smlouva EULA](https://www.speedtest.net/about/eula)
- [Ookla – podmínky používání](https://www.speedtest.net/about/terms)
- [Ookla – zásady ochrany soukromí](https://www.speedtest.net/about/privacy)
- [Microsoft – distribuce WebView2](https://learn.microsoft.com/microsoft-edge/webview2/concepts/distribution)

NetAnalystic není oficiálním produktem Ookla ani Microsoftu a nepředstavuje oficiální certifikovaný měřicí nástroj ČTÚ.

## Plán dalšího vývoje

Níže jsou návrhy možných vylepšení, nikoli funkce již obsažené ve verzi 2.1 ani závazný harmonogram:

- Ověření a stabilizace produkčního sestavení na Windows 10/11 s oficiálním WebView2 loaderem a digitálním podpisem.
- Trvalá historie relací s možností porovnání a opětovného otevření reportů.
- Vlastní referenční měřicí cíle poskytovatele a korelace s jeho síťovým monitoringem.
- Lepší časová korelace změn trasy, neodpovědí a zvýšené latence mezi hopy.
- Rozšíření PDF o vizualizace časové historie.
- Volitelné profily zákaznických měření a anglická lokalizace.

---

**NetAnalystic 2.1.0** · Diagnostika internetového připojení, analýza tras a měření kvality sítě pro Windows.
