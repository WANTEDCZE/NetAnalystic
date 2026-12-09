# Technické poznámky RC1

Základ je NetAnalystic 2.2.1. Sondy a výpočty Precision Engine jsou zachované. Nové lokální HTTP operace: POST demo, archive-save, archive-open a archive-delete; GET archives a private-summary. POST vyžaduje stejný Origin, všechny cesty jsou pod náhodným prefixem. Archiv je lokální JSON s omezením počtu a velikosti. Uložení je ruční po skončení relace. Události se odvozují z uchovaných vzorků a poslední změny odpovídající IP, nejvýše 200 událostí. Souhrn používá explicitní allowlist číselných polí. Pro další omezení a metodiku viz README a ROADMAP.
