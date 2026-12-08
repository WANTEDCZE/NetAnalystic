# Changelog

## 2.2.1 – Precision Engine (oprava GUI)

- Oprava samovolného zavírání výběru délky monitoringu a intervalu sond při automatické aktualizaci.
- Odložení aktualizace detailu historie při výběru časového rozsahu.
- Regresní test výběru nastavení přes několik cyklů obnovování.
- Měřicí jádro a formát reportů beze změny (pouze nové číslo verze).

## 2.2.0 – Precision Engine (testovací větev z 2.1.1)

- Přesnější časové značky ICMP a TCP sond; percentily, směrodatná odchylka a série neodpovědí.
- Rozlišení lokálních chyb, neúplných vzorků a TCP odmítnutí.
- Korelace dokončených kol traceroute a seskupení RTT podle IP.
- Referenční cíle ISP, kontrola síťového provozu před Ooklou a nezávislé ICMP při zátěži.
- PDF vizualizace včetně histogramu a fází speedtestu.
- Zachované rozhraní Customer Edition, bez archivu relací.


## [2.1.1] – 2026-12-07

- Přehlednější stav připojení, jednodušší spuštění diagnostiky a upravená navigace.
- Nová samostatná sekce Reporty.
- PDF s časovými grafy odezvy, značkami neodpovědí a barevnou mapou hopů.
- Zachován živý Ookla Speedtest, historie, vlastní cíle, volitelné IPv6 a adaptivní rozložení bez bočních posuvníků.
- Vychází z 2.1.0, bez funkcí přidaných v 2.2.

### GitHub balení 2.1.1

- Kompletní zdrojový strom včetně originálního Ookla CLI 1.2.0 x64; výchozí kompilace vytváří EXE s integrovaným speedtestem.
- Dokumentace, snímky obrazovky, ukázka PDF, Git ignore a CI kontrola testů a sestavení.

## [2.1.0] – Live Speedtest

- Živé zobrazení průběhu Ookla, rychlostí, fází a konečných výsledků v samostatné záložce.

## [2.0.0] – Sidebar Edition

- Levá navigace s ikonami a adaptivním rozložením bez bočních posuvníků.
