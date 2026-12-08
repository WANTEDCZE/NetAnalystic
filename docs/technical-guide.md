> Historická dokumentace verze 2.1.1. Aktuální metodiku a vydání 2.2.0 popisuje [README](../README.md).

# NetAnalystic 2.1.1 — Desktop WebView2 (Windows x64)

Testovací sestavení pro Windows 10/11 x64. Vychází z diagnostického jádra 1.6 a tmavého HTML/CSS rozhraní 1.5. Uživatelské rozhraní běží v samostatném Win32 okně s Microsoft Edge WebView2; neotevírá se běžný prohlížeč. Lokální API naslouchá pouze na 127.0.0.1 s náhodným portem a tajnou cestou. Aplikace se neinstaluje, ale vyžaduje již nainstalovaný x64 WebView2 Evergreen Runtime. Během měření nepotřebuje webový server na internetu.

## Spuštění
1. Spusťte NetAnalystic-2.1.1-x64.exe.
2. Pokud runtime chybí, stáhněte jej z https://developer.microsoft.com/microsoft-edge/webview2/ (Evergreen standalone installer x64 je vhodný také pro offline instalaci). Aplikace jej neinstaluje automaticky ani nepřechází do prohlížeče.
3. Zvolte délku měření, interval, IPv6, analýzu tras a případně vlastní cíle. Výchozí režim je do ručního zastavení. Pro Ooklu použijte samostatné tlačítko nebo volbu v diagnostice; při spuštění platí uvedené podmínky Ookla.
4. Zastavte test a uložte PDF nebo ZIP pomocí standardního dialogu Windows.
5. Ukončete křížkem okna nebo tlačítkem Ukončit aplikaci. Při aktivním testu se zobrazí potvrzení; běžící měření se zruší a aplikace se pokusí vyčkat na dokončení úklidu (nejvýše 15 sekund).

## Novinky 2.1.1 – přehlednější GUI a PDF s grafy

Toto sestavení navazuje přímo na 2.1.0, nikoli na 2.2. Neobsahuje trvalý archiv relací, profily, korelaci ISP ani anglickou lokalizaci z 2.2. Diagnostické metody a výchozí nastavení zůstávají stejné.

- Na úvodní stránce je výrazné tlačítko Spustit diagnostiku a stručné shrnutí aktuálních voleb. Po úspěšném požadavku na spuštění se otevře Stav připojení. Podrobnější volby zůstávají v téže sekci; v malém okně se obsah stránkuje.
- Stav připojení zobrazuje srozumitelné upozornění podle existujících diagnostických zjištění, počet vzorků, min/prům/max ping, jitter a neodpovědi cíle 1.1.1.1. Zelené vyhodnocení neznamená záruku bezchybné sítě. Pomlčka znamená nedostupnou hodnotu.
- Levá navigace a záložka Ookla zůstávají; přibyla sekce Reporty se samostatným PDF a technickým ZIP. PDF lze uložit také z horní lišty. Historie hopů, vlastní cíle, IPv6 a ruční zastavení jsou zachovány.
- PDF zobrazuje grafy skutečných časových rozestupů pro dostupné cíle (max. 10 000 posledních vzorků celé relace), graf RTT cíle z dokončených traceroute kol (až 240) a barevnou mapu jednotlivých hopů za posledních 60 dokončených kol. Červená označuje neodpověď nebo nepotvrzený cíl dle legendy, šedá neměřený vzorek, fialová částečnou neodpověď v mapě. Chybějící RTT nejsou zakresleny jako nula. Barvy RTT v mapě jsou orientační, nikoli důkaz závady. Sloupce mapy jsou jednotlivá kola, nikoli rovnoměrné časové intervaly.
- PDF zůstává generované lokálně bez externího převodníku. Při probíhajícím testu jde o průběžný snímek. Pro úplnější uchovanou historii použijte ZIP. Historie se neukládá trvale automaticky.

## Novinky 2.1 – živý Ookla speedtest
- V sekci Ookla speedtest je vedle spuštění samostatný přehled stavu, aktuální fáze, downloadu, uploadu, pingu, jitteru, ztrátovosti a odezvy pod zátěží. Zobrazuje také server, ISP, čas a URL výsledku. Konečný výsledek zůstává i v Přehledu a v exportu. Žádné přesměrování během měření.
- CLI používá JSON Lines (`--format=jsonl --progress=yes --progress-update-interval=500`); NetAnalystic zpracovává průběžné události a UI čte stav jednou za sekundu. Procenta odpovídají aktuální fázi, nikoliv odhadu celého testu. Pokud CLI průběžnou hodnotu neposkytne, zůstává neurčitý indikátor nebo pomlčka. Teprve platný závěrečný výsledek je uložen do reportu jako výsledek měření. Při chybě nebo přerušení se nezobrazují průběžné hodnoty jako dokončený výsledek.
- Ověřeno jednotkovými testy parsování událostí a Chromium testem se simulovaným downloadem, uploadem, dokončením a přerušením. Responzivita při šesti velikostech okna zachována; na malé ploše se obsah stránkuje. Živý JSONL výstup zabudované Ookla 1.2.0 a Windows WebView2 stále vyžadují praktické ověření.

## Novinky 2.0 – levý navigační panel
- Hlavní obrazovka je rozdělena na sekce Přehled, Nastavení a spuštění, Ookla speedtest, Graf odezvy, Statistiky cílů, Trasy a hopy a Kontroly a konfigurace. Sekce jsou dostupné jako tlačítka v levém panelu s ikonami, zvýrazněním aktivní stránky a stavem měření. Při šířce do 900 CSS px se panel zúží na ikony s názvy v nápovědě po najetí. Zastavení testu a PDF zůstávají v horní liště.
- Dlouhé tabulky, trasy, zjištění a konfigurace jsou rozděleny na stránky podle skutečné dostupné výšky okna. Tlačítka Předchozí / Další pod obsahem zobrazují další položky; přehled počtu položek je mezi nimi. Šířka tabulek se přizpůsobí oknu, při menší šířce se řádky změní na popsané bloky. Není zapotřebí boční posuvník stránky ani detailu.
- Historie má vlastní levý panel se třemi sekcemi: Graf a rozsah, Statistiky a Jednotlivé vzorky. Bloky po 30 vzorcích lze přepínat tlačítky Starší / Novější blok, jednotlivé stránky bloku dole. Časový posuvník v grafu je záměrný ovládací prvek, nikoli posuvník okna.
- Minimální velikost nativního okna je přibližně 580 × 540 logických px (zohledňuje DPI a velikost obrazovky). Extrémně malé rozlišení nebo vysoké systémové měřítko nebylo ověřeno na Windows.
- Offline test v Chromium ověřuje, že se obsah všech sekcí i detailů vejde do dostupné šířky a výšky při rozměrech 420 × 550, 560 × 500, 640 × 600, 820 × 600, 1280 × 720, 1920 × 1080 CSS px, včetně 30 hopů a delší konfigurace. Diagnostické jádro zůstalo beze změn.

## Novinky 1.8
- NetAnalystic je nový název v okně, hlavičce, PDF, ZIP reportech, názvu EXE a profilu WebView2.
- Kliknutím na řádek hopu, jeho minigraf nebo tlačítko Detail otevřete živou historii. Koncové cíle mají vlastní tlačítko Otevřít graf, případně klikněte na název v legendě.
- Rozsah 30 / 120 / 600 vzorků nebo celá dostupná historie. Posuvník Konec zobrazení přejde na starší vzorky; volba Sledovat nejnovější opět sleduje živá data. Kliknutí na graf ukáže konkrétní čas, IP, jednotlivé sondy a odezvy. Žluté značky označují částečnou či úplnou neodpověď, mezery nejsou nulové RTT. Tabulka je stránkovaná po 30 vzorcích.
- Statistiky detailu (min/prům/max/jitter/neodpovědi/odpovědi) platí pro zobrazený rozsah. Historie hopu je podle TTL, i při změnách IP; dříve měřené hopy zůstávají dostupné i po zkrácení trasy. Historie má limit 240 dokončených kol na trasu plus právě měřené kolo, 10 000 vzorků pro koncové cíle. Zůstává dostupná po zastavení testu, do spuštění další relace nebo ukončení aplikace; pro trvalé uložení použijte ZIP/PDF. ZIP obsahuje detailní uchované sondy, PDF souhrn.
- Široké okno využívá celou plochu. Při šířce nejvýše 1260 CSS px se tabulky převádějí na popsané bloky, ovládací prvky a metriky se přeskupují. Od verze 1.9 se obsah stránkuje podle skutečné výšky okna; verze 2.0 přidává boční navigaci.

## Statistiky
- Koncové cíle: min/průměr/max/jitter, ztrátovost a počet odpovědí, TCP dostupnost a živý graf posledních 180 vzorků. Statistiky koncových cílů vycházejí z okna nejvýše 10 000 posledních vzorků.
- Hopy: samostatné sloupce min/prům/max/jitter, poslední průměr RTT, počty sond, procento neodpovědí, minigraf 30 posledních kol, detailní historie až 240 dokončených kol a změny IP. Agregace za celou relaci dle TTL. Jitter hopu je průměr absolutních rozdílů mezi sousedními úspěšnými koly se stejnou sadou IP. Nedostupné hodnoty jsou pomlčky, nikoliv nuly.
- Průběžné měření do zastavení, nejvýše 30 hopů na průchod, 3 sondy na hop. Pauza mezi dokončenými průchody odpovídá vybranému intervalu; samotný průchod může trvat déle. Až 5 vlastních cílů; IPv6 volitelné. Mezilehlý neodpovídající uzel není sám o sobě závadou.
- Ookla 1.2.0 x64 je zabudována beze změny. Cloudflare a ČTÚ speedtesty nejsou obsaženy. Cloudflare DNS zůstává diagnostickým cílem. PDF a ZIP zůstávají lokální a mohou obsahovat IP a Wi-Fi údaje.

## Technické poznámky a omezení
- Profil WebView2 je v %LOCALAPPDATA%/NetAnalystic/WebView2 (konkrétní základ závisí na Windows UserCacheDir). Lokální API se při zavření ukončí. Explicitní odkazy na podmínky Ookla mohou otevřít externí dokument; vlastní diagnostika i speedtest probíhají v okně aplikace.
- Pokud je vedle aplikace přítomen důvěryhodný oficiální x64 WebView2Loader.dll ze SDK Microsoft.Web.WebView2, použije se jeho veřejné API. Jinak se aplikace pokusí vyhledat nainstalovaný Evergreen Runtime a použít jeho interní export CreateWebViewEnvironmentWithOptionsInternal (experimentální kompatibilní cesta). Interní export není veřejně garantované API Microsoftu. SDK DLL nebyla dostupná v prostředí sestavení, proto ji balíček neobsahuje. Pro produkci doporučeno zabalit oficiální loader a ověřit na čistém Windows 10 a 11.
- Aplikace není digitálně podepsána. Ookla CLI má standardně omezené nekomerční použití; pro zákaznickou distribuci je nutné získat příslušná oprávnění. Přiložená původní dokumentace: assets/speedtest.md.
- Ověřeno: kompilace Windows x64, jednotkové testy s race detektorem na Linuxu, kompilace Windows testů, JavaScript syntaxe, offline Chromium test s ukázkovými daty (šířky a výšky 420 × 550 až 1920 × 1080 CSS px, všechny sekce, stránkování bez přetékání, historie, rozsah, časový posuvník a zavření). Neověřeno: skutečný COM/WebView2 runtime, okno, Windows síťové API, dialog uložení a živá Ookla. Jde o testovací build, nikoli garantované produkční vydání.

## Kompilace
Go 1.23+, `build.cmd` ve Windows nebo `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o NetAnalystic-2.1.1-x64.exe .` na Linuxu. Bez externích Go knihoven. Zdroj WebView2 hostu je `webview_windows.go`, nativní dialog `desktop_windows.go`, vzhled `ui.html`.

Odkazy k WebView2: https://learn.microsoft.com/microsoft-edge/webview2/concepts/distribution ; https://github.com/webview/webview/blob/master/core/include/webview/detail/platform/windows/webview2/loader.hh (referenční popis interního exportu).

Volitelný reprodukovatelný offline test rozhraní: `pip install playwright`, `playwright install chromium` a `python tests/ui_smoke.py`. Lze nastavit `CHROMIUM_PATH` na cestu k existujícímu Chromium. Test používá simulovaná data, ne síťové měření.
