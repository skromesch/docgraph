# Első lépések

Ez az oldal egy meglévő dokumentációs mappától az első kérdésig vezet. A telepítést az [INSTALL.md](../guide/INSTALL.md) írja le.

## Projekt létrehozása

Lépj a projekt mappájába, és indítsd el a `docgraph` parancsot. A menü végigvezet a lépéseken:

1. létrehozza a `.docgraph` mappát;
2. megkérdezi, melyik mappában van a dokumentáció;
3. megmutatja, mely fájlok kerülnek be, és itt még kizárhatod a fölöslegeseket;
4. felajánlja a nyelvi modell letöltését, majd elkészíti az indexet.

A kizárásokat érdemes az első indexelés előtt beállítani, mert a legtöbb idő a szövegek vektorrá alakításával telik.

## Mennyi ideig tart

Az első futás egy néhány száz oldalas wikinél percekig tart, mert minden szakasz átmegy a modellen. Utána csak a megváltozott részek kerülnek sorra, ez általában pár másodperc.

## Próbakérdés

```bash
docgraph search "hogyan zárjuk le a leltárt"
```

Ha a várt oldal az első három között van, az index használható. Ha nincs, nézd meg a [keresési tanácsokat](Keresési-tanácsok.md).

## Összekötés a Claude Code-dal

A menü utolsó előtti pontja regisztrálja a szervert. Választhatsz, hogy csak ebben a projektben vagy minden projektedben elérhető legyen. Utána indítsd újra a Claude Code-ot. Innentől elég megkérdezni valamit a dokumentációról, az ágens magától keres benne.

## Kipróbálás modell nélkül

A letöltés kihagyható. Ilyenkor csak a szavak szerinti keresés működik: a pontos kifejezéseket megtalálja, a rokon értelműeket nem. A modell később is pótolható, a következő szinkron kiszámolja a hiányzó vektorokat.
