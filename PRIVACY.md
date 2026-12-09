# Ochrana soukromí

NetAnalystic nemá vlastní telemetrii ani centrální účty. Aktivní měření odesílá ICMP, DNS, TCP a HTTPS požadavky na nakonfigurované cíle a veřejné služby. Tyto služby mohou zaznamenávat IP a další síťové údaje. Volitelný Speedtest CLI zpracovává data podle [zásad Ookla](https://www.speedtest.net/about/privacy). Jeho binární soubor není distribuován s Community Edition.

Běžné reporty a uložené relace mohou obsahovat IP/MAC adresy, identifikátory a názvy adaptérů, Wi-Fi údaje, domény, výsledky a časy. Archiv je lokální, vzniká ručním uložením nebo po výslovném zapnutí automatického ukládání pro relaci (checkpointy každých 30 s a při ukončení) a není šifrovaný. Uživatel jej může smazat v aplikaci; samostatně vyexportované reporty je třeba odstranit zvlášť. Smazání není bezpečné přepsání disku. Nezveřejňujte neupravené reporty na GitHubu.

Souhrn bez identifikátorů obsahuje pouze verzi, příznak demo, počty a číselné metriky. Je sestaven pomocí allowlistu, nikoliv nahrazováním citlivých řetězců. Číselné statistiky mohou i přesto nepřímo identifikovat připojení. Před sdílením data zkontrolujte.

Demo používá výhradně syntetická data. V tomto vydání není automatická kontrola aktualizací.
