> Historická dokumentace verze 2.1.1. Aktuální metodiku a vydání 2.2.0 popisuje [README](../README.md).

## NetAnalystic 2.1.1 – Customer Edition

Testovací vydání pro Windows 10/11 x64, založené přímo na verzi 2.1.0.

### Novinky

- Přehlednější GUI se srozumitelným stavem připojení a jednodušším zahájením diagnostiky.
- Samostatná sekce Reporty a rozšířené PDF: grafy latence na skutečné časové ose, neodpovědi a barevná mapa hopů.
- Zachován živý integrovaný Ookla Speedtest, opakovaný traceroute, vlastní cíle, historie a responzivní levá navigace.
- Bez přesměrování na webové měření; jeden přenosný EXE s Ookla CLI 1.2.0 x64.

### Požadavky

Windows 10/11 x64 a Microsoft Edge WebView2 Evergreen Runtime.

### Stav testování

Go testy a kompilace Windows x64 ověřeny. GUI a PDF byly ověřovány s testovacími daty; skutečný Windows runtime, síťová API a živé měření vyžadují praktické ověření. EXE není digitálně podepsané. Při chybějícím oficiálním WebView2 loaderu se používá experimentální kompatibilní cesta.

Distribuce podle příslušných oprávnění provozovatele; Ookla zůstává samostatně licencovanou součástí.
