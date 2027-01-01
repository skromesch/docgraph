# Keresési tanácsok

## Kérdezz egész mondattal

A jelentés szerinti keresés a teljes mondatból dolgozik. A „ki hagyhatja jóvá a selejtezést” többet ér, mint a „selejtezés”, mert az utóbbi minden olyan oldalra illik, ahol a szó előfordul.

## Pontos azonosítók

Táblanévhez, végponthoz vagy hibakódhoz a kulcsszavas mód való (`-m keyword`). A vegyes mód a jelentést is figyelembe veszi, ezért egy pontos egyezést lejjebb sorolhat.

## Ragozott alakok

A szavak szerinti keresés nem ismeri a magyar ragokat: a „leltárban” nem találja meg a „leltárt”. A jelentés szerinti keresés ezt többnyire áthidalja. Ha minden előfordulás kell, az ágens a `grep` eszközzel keressen a szótőre.

## Ékezetek

Ékezet nélkül is lehet keresni: a „keszlet” megtalálja a „készlet” szót. A kis- és nagybetű sem számít.

## Magyar kérdés, angol oldal

A modell többnyelvű, tehát egy magyar kérdés angol oldalt is megtalálhat. A kulcsszavas rész viszont ilyenkor nem segít, ezért gyenge találatnál érdemes a kérdést a másik nyelven is feltenni.

## Mit jelent a bizonyosság

Az ágens a válasz elején kap egy minősítést. A magas azt jelenti, hogy a két keresési mód ugyanazt tartja a legjobbnak. Az alacsony figyelmeztetés: a találatok valószínűleg más témáról szólnak, át kell fogalmazni a kérdést. Az alacsony minősítés nem bizonyítja, hogy a téma nincs leírva.

## Jól kereshető oldalak írása

- Adj beszédes címsorokat. A „Leltár lezárása” címre könnyebb rátalálni, mint a „2. lépés” címre.
- Egy szakasz egy témáról szóljon.
- Írd le a hétköznapi elnevezést is a hivatalos mellett.
- Ábra mellé írj néhány mondatot, mert a képen lévő szöveg nem kereshető.
