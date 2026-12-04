# Moje peníze

Jednoduchá aplikace na zapisování příjmů a výdajů v Kč. Je to jeden soubor `index.html`, nepotřebuje internet, instalaci ani registraci.

## Jak spustit
1. Stáhněte soubor `index.html` (třeba na plochu).
2. Otevřete ho dvojklikem. Spustí se v prohlížeči (Chrome, Edge, Firefox).
3. Doporučení: přidejte si stránku do záložek nebo nechte na ploše zástupce.

## Důležité o ukládání
- Data se ukládají automaticky do prohlížeče **v tomto počítači**, a to pro **tento konkrétní soubor na tomto místě**.
  Když soubor přesunete jinam nebo otevřete v jiném prohlížeči, data tam nebudou. Přeneste je pomocí **Stáhnout zálohu → Nahrát zálohu**.
- Nepoužívejte anonymní (soukromé) okno, tam se data po zavření smažou.
- Vymazání historie prohlížeče („soubory cookie a data webů“) data smaže. Proto občas stáhněte zálohu. Aplikace sama připomene, když je záloha starší než 30 dní.

## Jak se počítá zůstatek
- **Na začátku měsíce** = „Peníze na začátku“ (z Nastavení) + všechny příjmy − všechny výdaje před tímto měsícem.
- **Na konci měsíce** = na začátku + příjmy v měsíci − výdaje v měsíci.

## Soubory
- Záloha: `penize-zaloha-RRRR-MM-DD.json` (dá se nahrát zpět).
- Tabulka pro Excel: `penize-tabulka-RRRR-MM-DD.csv` (jen pro prohlížení, zpět se nenahrává).

## Program pro Windows (Moje penize.exe)
Živá verze (`moje-penize-live.html`) má tlačítko **Stáhnout jako ZIP do PC**. ZIP obsahuje:
- `Moje penize.exe`: spustí se dvojklikem a otevře aplikaci v prohlížeči. Běží jen na tomto počítači a internet nepotřebuje.
- `data.json`: zápisy. Program je sem ukládá při každé změně.
- `zalohy/`: kopie dat. Každý den, kdy se něco změní, přibude jedna; drží se posledních 120. Při „Smazat všechno“ se data odloží sem.
- `Navod.txt`: postup pro spuštění.

Program je bez digitálního podpisu, takže Windows při prvním spuštění zobrazí varování („Další informace“ → „Přesto spustit“).

Zdrojové kódy jsou ve složce `windows/`. Sestavení (potřebuje Go a Python s Pillow):
`windows/build.sh` → `windows/dist/program.json`, který se zveřejňuje spolu se stránkou.
