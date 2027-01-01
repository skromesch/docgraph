# Használat csapatban és több projektben

## Mi kerüljön a verziókezelőbe

A `.docgraph/config.yaml` és a dokumentációs mappa `.docgraphignore` fájlja közös beállítás, érdemes beküldeni. Az adatbázis és a `converted` mappa gépenként készül, ezeket hagyd ki:

```gitignore
.docgraph/docgraph.db*
.docgraph/converted/
```

## Új kolléga gépe

A tároló letöltése után egy `docgraph index <mappa>` elég. A `docgraph init` nem kell, mert a beállítások már megvannak. Az adatbázist ne másold át más gépről: a mappa teljes útvonala benne van.

## Több projekt egy gépen

Minden projektnek saját indexe van, a modell viszont közös, ezért csak egyszer kell letölteni. Ha a szervert minden projekthez regisztrálod, ne adj meg rögzített projektmappát, különben mindenhol ugyanazt a dokumentációt látja az ágens.

## Több dokumentációs mappa

Egy projekt egy mappát indexel. Ha a leírások két helyen vannak, indexeld a közös szülőmappát, és zárd ki, ami nem dokumentáció. A másik megoldás két külön projekt, két különböző néven regisztrált szerverrel.

## Párhuzamos munkamenetek

Minden Claude Code ablak saját szervert indít, és mindegyik betölti a modellt. Ha kevés a memória, a `--keyword-only` kapcsolóval modell nélkül is futtatható.
