# Adatvédelem

## Mi hagyja el a gépet

A DocGraph semmit nem küld el: az indexelés, a modell futtatása és a keresés is helyben történik. Hálózatot csak a telepítő és a `docgraph model pull` használ, letöltésre.

A találatokat viszont az a program kapja meg, amely kérdez. Ha az egy felhős nyelvi modellt használó ágens, akkor a visszaadott szakaszok eljutnak a szolgáltatóhoz. Ez ugyanígy van, ha az ágens közvetlenül olvassa a fájlokat.

## Mi van az adatbázisban

A `.docgraph/docgraph.db` titkosítás nélkül tartalmazza a dokumentumok teljes szövegét és a vektorokat. A `.docgraph/converted` mappában az irodai fájlok szöveges másolata van. Ugyanúgy védd őket, mint az eredeti fájlokat.

## Bizalmas oldalak kizárása

Vedd fel a mappát a `.docgraphignore` fájlba. A következő szinkron törli az indexből, és utána az eszközök sem adják vissza. Ez csak a DocGraph eszközeire vonatkozik: ha az ágensnek fájlolvasási joga van, a fájlt közvetlenül továbbra is megnyithatja.

## Módosíthat-e az ágens

Nem. Mind a négy eszköz csak olvas, és csak az indexelt fájlokat éri el. A dokumentációs mappába a program egyetlen fájlt ír, a kizárási szabályokat, azt is csak a menüből.
