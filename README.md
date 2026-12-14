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

## Stažení do počítače (ZIP)
Živá verze (`moje-penize-live.html`) má tlačítko **Stáhnout jako ZIP do PC**. ZIP obsahuje složku `Moje penize`:
- `Moje penize.html`: celá aplikace i se zápisy. Otevře se dvojklikem v prohlížeči, nic se neinstaluje a internet není potřeba.
- `pisma/`: písma pro stránku.
- `zalohy/penize-zaloha-RRRR-MM-DD.json`: záloha ze dne stažení.
- `Navod.txt`: postup.

Žádný program (.exe) v ZIPu není, takže ho antivir nemá proč blokovat.
Zápisy si pamatuje prohlížeč (stejný formát jako `index.html`). V Chrome nebo Edge jde navíc
tlačítkem **Vybrat složku** zvolit složku v počítači: zápisy se pak ukládají i do `data.json`
a každý den do `zalohy/`.

Sestavení stránky do ZIPu: `python3 offline/make_page.py moje-penize-live.html offline/dist/app.html`.
`offline/dist/app.html` a `offline/pisma/*` se zveřejňují spolu s živou stránkou (jako `app.html` a `pisma/…`).
