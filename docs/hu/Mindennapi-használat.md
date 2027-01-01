# Mindennapi használat

## Oldal szerkesztése

Nincs teendőd. Az ágens következő kérdése előtt a szerver észreveszi a módosult fájlt, és frissíti az indexet. Terminálból a `docgraph sync` ugyanezt elvégzi.

## Mi számolódik újra

| Változás | Következmény |
|---|---|
| egy bekezdés módosul | csak az adott szakasz vektora készül újra |
| egy címsor módosul | a szakasz és az alatta lévő alszakaszok |
| az oldal főcíme módosul | az oldal minden szakasza |
| a fájl átnevezése vagy áthelyezése | az oldal minden szakasza, mert az útvonal is része a beágyazott szövegnek |
| csak a fájl dátuma változik | semmi |

## Oldal törlése

A törölt fájl a következő szinkronnál kikerül az indexből, a vektoraival együtt. Az archívum mappába helyezett oldal kereshető marad, hacsak a mappát ki nem zárod.

## Ágváltás a gitben

Nagy ágváltás után sok fájl változik egyszerre, és az első kérdés megvárja a feldolgozást. Futtasd le előtte a `docgraph sync` parancsot.

## Az indexelt mappa áthelyezése

Az index a mappa teljes útvonalát jegyzi meg. Áthelyezés után újra kell építeni: `docgraph index --rebuild <új mappa>`. Ilyenkor a vektorok gyorsítótára is elvész, ezért ez olyan hosszú, mint az első alkalom.

## Az index állapotának ellenőrzése

A `docgraph stats` megmutatja, hány dokumentum van az indexben. A `docgraph stats --unindexed` a kimaradt fájlokat sorolja fel, mindegyiknél az okkal.
