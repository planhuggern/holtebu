# Go-læringsplan / omskrivingsplan

Formål: Espen lærer Go ved å gradvis omskrive deler av Django-backenden
(`server/`) til Go. Startet med poker-clock (`holtebu-server`), utvides nå
til også å omfatte oslo-conquest. Denne filen er logg + plan slik at vi kan
plukke opp der vi slapp mellom sesjoner. Oppdater den når vi fullfører et
steg eller endrer retning — ikke la den bli stale.

Prinsipp: vertikale skiver. Hvert steg skal ende med noe som kjører og kan
testes, ikke halvferdig kode (jf. `AGENTS.md`).

## Viktig: denne roadmapen bruker ikke feature-workflowen

Arbeid som følger denne filen skal **ikke** kjøres gjennom
`.ai/workflows/feature.workflow.md` som streng state machine. Roadmapen er
selv arbeidsflyten for Go-læringen.

Konsekvens:
- Ikke start "Steg 1 - Analytikeravklaring" fra feature-workflowen når vi sier
  at vi skal fortsette på denne roadmapen.
- Ikke stopp ved feature-workflowens godkjenningsporter med mindre Espen
  eksplisitt ber om det.
- Følg i stedet rekkefølgen og samarbeidsformen i denne filen: Espen skriver
  koden, assistenten forklarer, peker på relevante filer, reviewer og kjører
  verktøy/tester.
- Vanlige prosjektregler gjelder fortsatt: små steg, tester der det gir mening,
  ingen scope creep, og oppdater roadmapen når et steg fullføres eller endres.

## Samarbeidsform

**Espen skriver koden. du guider, forklarer og reviewer — skriver ikke
implementasjonen selv**, med mindre Espen eksplisitt ber om det (f.eks.
"vis meg et forslag" eller "skriv denne delen for meg"). Poenget er å lære
Go, ikke å få en Go-backend generert. Rollen din i denne planen:

- forklar konsepter (idiomer, stdlib-pakker, feilmønstre) før/underveis
- foreslå tilnærming/struktur i ord, ikke i ferdig kode
- pek på relevante deler av eksisterende kode å se på
- review kode Espen har skrevet — påpek bugs, uidiomatiske mønstre, forslag
  til forbedring — men la Espen gjøre selve endringen
- kjør `go build`/`go test`/`go vet` og rapporter resultat, det er verktøybruk,
  ikke koding

### Øktinstruksjoner for Copilot

For hver ny endring eller deloppgave skal assistenten bruke denne flyten:

1. Start med å lage en ferdig, kopierbar prompt for ChatGPT Web om akkurat
   konseptet som trengs nå. Copilot skal **ikke** undervise i konseptet selv;
   Espen limer prompten inn i ChatGPT Web og tar crashkurset der.
2. Del arbeidet opp i en liten vertikal skive. Ikke gi hele løsningen eller
   implementasjonen på forhånd.
3. Espen skriver all kode selv. Assistenten guider, forklarer, reviewer og
   hjelper med verktøy/tester.
4. Foretrekk TDD: Espen skriver eller justerer én liten test, kjører den og
   observerer den forventede feilen. Deretter implementeres bare det testen
   krever.
5. Ved spørsmål om et symbol, begrep eller kompileringsproblem: forklar hva
   det betyr, hvor problemet oppstår og hvorfor. Vis et lite eksempel, ikke
   en omskriving av hele prosjektet.
6. Ikke opprett nye abstraksjoner eller filer hvis eksisterende kode og
   mønster holder. Hold domenelogikken i `osloconquest` ren og uavhengig av
   transport.
7. Bruk DTO-er ved HTTP-grensen. Ikke legg JSON-tags direkte på
   domenemodellene bare for å få transportformatet riktig.
8. `RoomStore` håndterer lås og atomisk les/endre/lagre-flyt. Rene
   domenefunksjoner skal ikke vite om mutexer eller HTTP.
9. La Espen forsøke og forklare resultatet med egne ord før assistenten
   presenterer en mulig forbedring.
10. Ikke påstå at tester eller bygg passerer uten at kommandoen faktisk har
    blitt kjørt.
11. Oppdater roadmapen kort når en vertikal skive er ferdig. Ikke kryss av
    et hovedsteg før alle delmål og tilhørende tester er verifisert.
12. Etter at Espen sier at crashkurset er tatt, fortsett med planlegging,
    testen eller reviewen. Avslutt økten med:
    - én konkret neste handling for Espen
    - kommandoen eller testen som skal kjøres
    - kriteriet som viser at skiven er ferdig

### Format for prompten Copilot skal lage

Når Espen sier «neste steg», skal Copilot først levere en blokk som er klar
til å kopiere direkte inn i ChatGPT Web. Prompten skal:

- navngi ett konkret konsept som trengs for neste skive
- forklare den minimale prosjektkonteksten
- be ChatGPT Web undervise i konseptet med norsk tekst og ett lite eksempel
- be om vanlige misforståelser og kontrollspørsmål
- være tydelig på at ChatGPT Web ikke skal gi ferdig prosjektkode eller
  implementere løsningen
- avslutte med «Vent på svarene mine før du går videre»
- Inkludere relevante eksisterende typer, metodesignaturer og kodeutdrag ordrett fra prosjektet dersom implementasjonsdetaljene har betydning for undervisningen.
- Skille mellom det du faktisk har observert i kodebasen, og dine egne antakelser om arkitekturen.
- Ikke avslør løsningen på problemet jeg jobber med.
- Hvis undervisningen avhenger av implementasjonsdetaljer som ikke er inkludert, be Espen hente relevante kodeutdrag fremfor å anta hvordan koden fungerer.

Be læreren stille ett kontrollspørsmål om gangen og vente på svaret mitt. Læreren skal utfordre resonnementet mitt dersom jeg har misforstått noe, ikke bare bekrefte det jeg sier.

Copilot skal stoppe etter promptblokken og vente på at Espen sier at
crashkurset er ferdig. Først da skal Copilot fortsette med neste test,
kodegjennomgang eller verktøybruk i prosjektet.

Kort gjenopptaksprompt til Copilot:

> Fortsett der vi slapp i `server/go/ROADMAP.md`. Gi meg kun en ferdig
> kopierbar prompt for neste konsept som jeg skal lære i ChatGPT Web. Stopp
> der. Jeg sier fra når crashkurset er ferdig.

Neste skive skal alltid velges fra statusen i roadmapen, ikke oppfinnes fra
nytt. For hvert nytt steg: lag først ChatGPT-prompten, vent på at crashkurset
er ferdig, bekreft hvilken eksisterende funksjon som kan gjenbrukes, og få
Espen til å formulere testen før koden skrives.

## Status i dag

`server/go/` inneholder:
- `cmd/holtebu-server/main.go` — HTTP-routing (`net/http`),
  `/pokerklokke`-prefix-stripping og wiring av packages
- `config/config.go` — leser `../config.json`
- `db/db.go` — SQLite-tilkobling (`modernc.org/sqlite`)
- `auth/auth.go` — JWT-parsing (`golang-jwt/jwt/v5`) + auth-middleware
  (**for øyeblikket ikke koblet inn noe sted for poker-clock, bevisst utsatt**)
- `pokerclock/tournaments.go` — `GET/POST /api/tournaments`,
  `GET /api/tournaments/{id}`

**Status 2026-12-21:** Domenelogikken og `RoomStore` for Oslo Conquest er
på plass, og den uferdige Go-WebSocket-kladden er fjernet. Go-rutingen har
ingen Oslo Conquest-transport igjen, og `github.com/coder/websocket` er
fjernet som avhengighet. `go test ./...` fra `server/go` passerer for
hele modulen. Neste steg er **10b**, siden domenelogikken nå står for seg
selv og REST-lobbyen kan porteres.

Tilsvarende Django-endepunkter (`server/clock/urls.py`) som **ikke** er
portet ennå:
- `clock/api/me/`, `clock/api/me/register/` (`MeView`, `RegisterView`)
- `clock/api/players/` (`PlayerListView`)
- `clock/api/tournaments/<pk>/finish/` (`TournamentFinishView`)
- Guest-auth/refresh (`players.urls`) — blir sannsynligvis værende i Django
  (OAuth-tung), men vurderes senere.

## Plan (i rekkefølge)

Hvert steg = én sesjon/økt. Vi krysser av og skriver kort notat når et steg
er ferdig, i stedet for å slette det.

- [x] **1. Tester for det som finnes** — ferdig 2026-07-24. `TestGetTournamentByID`
      skrevet om til table-driven av Espen selv (brukte `strconv.FormatInt`,
      lot db/handler være felles utenfor løkka siden alle cases bare leser).
      `TestListTournaments`, `TestCreateTournament`, `TestMethodDispatch` er
      fortsatt Claudes opprinnelige (feilaktig selvskrevne) utkast — Espen
      valgte bevisst å beholde dem som de er, ikke skrive dem om. Alt
      kompilerer og passerer (`go test ./...`).
- [x] **2. Restrukturer til package + `cmd/`-mønster** — ferdig 2026-07-24.
      Go-koden er delt i packages (`auth`, `config`, `db`, `pokerclock`) og
      kjørbar server ligger i `cmd/holtebu-server`. Build-kommandoer i
      `bootstrap.sh` og GitHub Actions peker på `./cmd/holtebu-server`.
      Verifisert av Espen med `go test ./...` og
      `go build -o holtebu-server ./cmd/holtebu-server`.

### Poker-clock-steg — PÅ VENT (lavere prioritet enn oslo-conquest)

Espen har omprioritert til å jobbe på oslo-conquest-rewriten først. Disse
stegene er ikke droppet, bare satt på pause — plukk dem opp igjen når
oslo-conquest er kommet videre.

- [ ] `GET /api/players` — port av `PlayerListView`. Lærer: enda et
      handler-mønster, gjenbruk av `db.Query`-mønsteret fra `listTournaments`.
- [ ] `PATCH /api/tournaments/{id}/finish` — port av `TournamentFinishView`.
      Lærer: håndtere en ny HTTP-metode i `methodDispatch`, partial updates
      mot SQLite.
- [ ] Strukturert feilhåndtering — rydd opp i repeterende `http.Error(...)`-
      mønstre på tvers av handlers (vurder en liten hjelpefunksjon/felles
      feil-type). Gjør dette *etter* at nok handlers finnes til at mønsteret
      er tydelig, ikke før.
- [ ] (Stretch) WebSocket i Go for poker-clock — vurder om deler av
      `clock/consumers.py` (tick-broadcast, per-tournament channel groups)
      kan porteres. Stort tema: goroutines, channels, concurrency-safe
      state. Erfaring med samtidige abonnenter fra Oslo Conquest sin
      SSE-strøm kan gjenbrukes selv om transporten er en annen.
- [ ] Reintroduser auth (idiomatisk) — bevisst utsatt til sist (se notat
      2026-07-22: "droppe auth helt til slutt"). Koble `requireAuth`
      tilbake inn, nå som `createTournament` håndterer `claims == nil`
      gracefully. Vurder middleware-kjeding (logging + recover + auth).
      Lærer: HOF-middleware-mønsteret i Go, `context.Context` for
      request-scoped data.
- [ ] `GET /api/me` — port av `MeView`. Krever auth-steget over (trenger
      claims fra token for å vite hvem "me" er) — derfor sist.

## Struktur-beslutning: package + cmd/, ikke eget modul (2026-07-23)

Spørsmål som kom opp: bør oslo-conquest-Go-koden være et helt eget Go-modul
(egen `go.mod`, koblet sammen med `go.work`), eller en ny **package** i det
eksisterende `holtebu-server`-modulet?

**Kort fasit — package/module i Go:**
- *Package* = en mappe `.go`-filer som deler `package X`-linje, kompileres
  som én enhet, er det du `import`-erer. `server/go/` er i dag én eneste
  package (`main`) — alle filene (`main.go`, `auth.go`, `tournaments.go`,
  `db.go`, `config.go`) starter med `package main`.
- *Module* = én eller flere packages som deler samme `go.mod`/`go.sum`
  (samme avhengighetsversjoner). `server/go/go.mod` (`module holtebu-server`)
  er modulgrensen i dag.

**Valg: samme modul, ny package + `cmd/`-mønster.** Begrunnelse: begge
appene er små personlige prosjekter i samme repo, og packages er en mer
grunnleggende Go-ferdighet å øve på enn multi-modul-oppsett. Går til eget
modul + `go.work` senere hvis det oppstår en reell grunn (uavhengig
release-takt, kolliderende avhengigheter).

**Målstruktur** (bygges gradvis, ikke i ett steg):
```
server/go/
  go.mod                       (module holtebu-server, uendret)
  cmd/
    holtebu-server/main.go     (dagens main.go, trimmet til oppstart/wiring)
    oslo-conquest/main.go      (nytt, når det arbeidet starter)
  <navngitte packages>/        (f.eks. config, db, auth, tournaments —
                                 eksakt inndeling avklares når vi gjør det)
```

**Driftskonsekvens å huske på:** `bootstrap.sh` bygger i dag med
`go build -C server/go -o holtebu-server .` (bygger fra rotmappen, "."-
package). Når `main.go` flyttes til `cmd/holtebu-server/`, må denne
kommandoen oppdateres til å peke på `./cmd/holtebu-server` — ellers
feiler deploy. Ta dette eksplisitt når restruktureringen faktisk gjøres,
ikke bare i farten.

## Oslo Conquest → Go

Kilde å porte fra: `server/oslo_conquest/` (Django-app, WS-consumer via
Channels — se `oslo_conquest/consumers.py`, `oslo_conquest/routing.py`,
mounted på `/ws/oslo-conquest/`). Ingen DB-persistens i dag (`_rooms` i
minnet), jf. `memory/oslo-conquest-spec.md`.

Viktig retning 2026-07-25: Vi skal ikke lage "en ny MVP" og vi skal ikke
videreføre `mvp` som fil-/package-navn i Go-koden. Python-kilden heter
`server/oslo_conquest/mvp.py` av historiske grunner, men Go-porten skal
modelleres som selve Oslo Conquest-spillet.

Mål for første Go-versjon: portere dagens server-autoritære spillkontrakt uten
DB-persistens. Det betyr rom/lobby i minnet, to spillere per rom, bot-rom,
startcheckpoint/setup, terning, flytting, angrep, forfeit, rejoin og room-list.
Full økonomi, oppdragskort og DB-persistens er fortsatt utenfor første slice.

**Ny transportretning 2026-12-21:** Oslo Conquest i Go bruker REST for
oppslag og handlinger og Server-Sent Events (SSE) for oppdateringer fra
serveren til klienten. Spillet er turbasert: handlingen får et vanlig
HTTP-svar, mens andre spillere får oppdatert tilstand uten polling av
spillet. Domenelogikken og den delte `RoomStore` beholdes. WebSocket-flyten
i Django og den gamle klienttransporten beholdes til erstatningen er
verifisert; poker-clock sin WebSocket er utenfor denne endringen.

Navngivingsregel for ny Go-kode:
- Bruk `osloconquest` som package.
- Bruk filer som `board.go`, `types.go`, `game.go`, `rooms.go`, `turns.go`,
  `combat.go`, `bot.go`, `store.go`, `http.go` og `events.go` når de trengs.
- Ikke opprett `mvp.go`, `mvp_test.go`, `mvp/` eller andre nye `mvp`-navn.
- "Første slice" betyr bare liten leveranse, ikke at spillet skal bygges som en
  separat MVP ved siden av det ekte spillet.

Identitetsregel 2026-07-25:
- `side` skal utryddes i ny Go-kode. Ikke definer `Side`, `Red`, `Blue` eller
  `PlayerSide`.
- Spillere identifiseres med `PlayerID`.
- `activePlayer`, `winner` og territory `owner` skal være `PlayerID`/`null`,
  ikke `"red"`/`"blue"`.
- Farge/navn kan fortsatt være presentasjonsfelter på spiller (`color`,
  `colorName`), men de skal ikke brukes som spillidentitet.
- Dette er en bevisst kontraktsendring fra dagens Django-server. React-klienten
  må justeres når Go-serveren kobles inn.

### Oslo Conquest-steg

- [x] **3. Les og lås protokoll + state-kontrakt før koding** — ferdig
      2026-07-24, justert 2026-07-25. Spillflyt og identitetskontrakt
      (`PlayerID` erstatter `side`) beholdes; transportkontrakten er
      erstattet av REST + SSE nedenfor.
- [x] **4. Opprett `osloconquest` package med rene domenetyper** —
      board-konstanter (`MapNodeIDs`, `CheckpointIDSequence`, `Adjacency`) og
      typed `Room`, `Player`, `Territory`, `PlayerID` og `Phase` finnes uten
      `Side`. Tester dekker initielt rom og board-invarianter. Lærer:
      Go-structs, maps/slices, typed constants og table-driven tests.
- [x] **5. Port romopprettelse og spillerflyt** — ferdig 2026-07-29.
      Rene funksjoner for waiting- og bot-rom, spillerinnmelding, room-oppslag
      og room-liste. Tester dekker happy path, fullt rom, blank ID, duplikat
      romnavn og spiller i annet rom. `go test ./...` grønt.
- [x] **6. Port setup og turregler uten WebSocket** —
      `ChooseStartCheckpoint`, `RollDice`, `Move`, `EndTurn` og `Forfeit`
      finnes som testbare domenefunksjoner. `RollDice` bruker
      injiserbar terningfunksjon. Rekkeviddeberegningen for `ValidMoves` er
      ferdig: `reachableMapNodes` i `moves.go` bruker BFS (kø + `distances`-
      map) og sorterer med `slices.Sort`, så hver node kun besøkes via
      korteste avstand og rekkefølgen er deterministisk. `Move` følger
      Django-kontrakten: ett hopp til en node innenfor rekkevidde, så
      `MovesRemaining = 0` og `ValidMoves` tømmes. Checkpoint-bonus er
      implementert med konstantene `CheckpointBonusMoney`/`CheckpointBonusUnits`
      i `rules.go` (500/3 etter Django, lette å justere senere).
      `go test ./osloconquest`, `go vet ./osloconquest` og `gofmt` er grønne.
      Regelen «spilleren kan velge å ikke flytte» ligger i `EndTurn` i
      playing-fasen, ikke i `ValidMoves`. Lærer: dependency injection i Go
      uten framework.
- [x] **7. Port kampreglene som egen vertikal skive** — angrep starter fra
      spillerens nåværende posisjon og bruker terningkastets gyldige mål som
      rekkevidde. Motspillere og nøytrale territorier kan angripes. Bare
      vinnende angrep er lov: angriperen må ha flere bataljoner enn målet,
      én bataljon blir igjen, og resten overtar målet. Ved 60 %
      territoriekontroll avsluttes spillet med angriperen som vinner. Testet
      eier-, posisjons- og rekkeviddevalidering, styrke, units-endringer og
      vinnerterskel. Lærer: komplekse state-overganger med små tester.
- [x] **8. Velg WebSocket-bibliotek og lag minimal server** — ferdig
      2026-08-29 som læringsøvelse. `github.com/coder/websocket` og
      `/ws/oslo-conquest/` ga en fungerende HTTP-oppgradering. Dette sporet
      er nå avsluttet; Go-oppsettet fjernes i steg 10a.
- [x] **9. Implementer concurrency-sikker room store** — ferdig
      2026-08-29. `RoomStore` eier rommene i et `map[string]Room` bak
      `sync.RWMutex`. Opprettelse og oppdatering bruker write-lås; oppslag og
      room-liste bruker read-lås. Oppslag gir kopi av rommet, så state ikke kan
      endres utenfor store-en. Tester dekker parallelle opprettelser og
      oppdateringer, og `go test -race ./...` er grønn. Lærer: race-sikker
      delt tilstand.
- [x] **10a. Fjern WebSocket-oppsettet for Oslo Conquest i Go** — ferdig
      2026-12-21. Fjernet
      kladden i `websocket.go`, de WebSocket-spesifikke testene (inkludert
      rutetesten), ruten i `oslo_conquest_routes.go` og tilhørende wiring i
      `main.go`, sammen med `github.com/coder/websocket` fra Go-avhengighetene.
      Domenetestene og hele `go test ./...`-suiten passerer. Lærer:
      forskjellen på transport og domenelogikk. Øvelsesresultat: ingen
      referanser til den gamle Go-transporten gjenstår i kode, test eller
      avhengigheter; `RoomStore`-testene trengte ingen endring.
- [ ] **10b. REST for lobby og rom** — påbegynt 2026-12-22. Vertikale skiver
      er grønne for `POST /rooms`, `GET /rooms/{roomId}` og
      `GET /rooms` fra samme `RoomStore`. Neste økt fortsetter med join og
      bot-rom. Avklar hvordan
      serveren gjenkjenner spilleren på tvers av HTTP-kall, også ved rejoin.
      Lærer: routing i `net/http`, JSON, statuskoder, inputvalidering og
      `httptest`. Øvelse: test opprettelse og listing, deretter at fullt rom
      gir konflikt uten å endre tilstanden.
- [ ] **10c. REST for spillhandlinger** — start med setup og ett turbytte,
      legg deretter til terningkast, flytting, angrep og forfeit. La
      handleren bruke `RoomStore` og eksisterende domeneregler. Lærer:
      grensen mellom HTTP-validering og domeneregler, atomiske oppdateringer
      og hvorfor et `POST` ikke skal gjentas blindt ved nettverksfeil.
      Øvelse: vis med en test at et forsøk utenfor egen tur blir avvist
      uten å endre rommet.
- [ ] **10d. SSE for spilltilstand** — strøm full tilstand per rom, først ved
      tilkobling og deretter etter vellykkede endringer. Lærer:
      `text/event-stream`, flushing, `context`-kansellering, kanaler,
      samtidighet, reconnect og trege abonnenter. Øvelse: se første
      snapshot og neste oppdatering med `curl -N`, koble fra, og bekreft at
      reconnect gir gjeldende tilstand. Verifiser også at en treg klient
      ikke blokkerer en spillhandling, og kjør `go test -race ./...`.
- [ ] **11. Bot som vanlig regelbruker** — port `bot.py` minimalt: bot velger
      checkpoint i setup og avslutter tur i playing, via samme action-path som
      en menneskelig spiller, og publiser tilstanden på samme måte. Lærer:
      separere beslutning fra mutasjon. Øvelse: test at et bottrekk gir
      samme tilstandsendring som den tilsvarende spillerhandlingen.
- [ ] **12. Lokal integrasjon mot klienten** — koble REST-kall og
      `EventSource` til Go lokalt. Hold lobbylisten oppdatert med REST;
      SSE er per rom. Spill gjennom lobby, join/rejoin, bot-rom, setup,
      terningkast, flytting, angrep, turslutt og forfeit i to nettleserfaner.
      Test også nettbrudd og gjenoppkobling. Lærer: `fetch`, `EventSource`,
      opprydding ved rombytte og hvordan klienten unngår å vise et eldre
      snapshot når REST-svar og SSE-hendelser kommer i ulik rekkefølge.
- [ ] **13. Drift/utrulling etter eksplisitt beslutning** — bestem om
      Oslo Conquest skal kjøres som egen binary/service eller samme
      `holtebu-server`-binary. Oppdater Traefik/systemd/bootstrap/GitHub
      Actions først når lokal flyt er verifisert. Lærer: proxy-buffering,
      tidsavbrudd og eventuelle SSE-heartbeats. Øvelse: verifiser at
      oppdateringer kommer fortløpende gjennom Traefik, ikke i en buffer.
- [ ] **14. Rydding og Django-paritetssjekk** — sammenlign Go mot Django én
      gang til. Avklar hva Django fortsatt må eie. Fjern Oslo Conquest sin
      gamle WebSocket-klient og Django-rute, consumer og tilhørende tester
      først når Go-flyten er verifisert og overgangen er godkjent. Behold
      WebSocket-funksjonalitet for andre apper. Lærer: skille spillparitet
      fra transportbytte og verifisere at resten av portalen fungerer.

### Oslo Conquest API-kontrakt for første Go-port

Kilder lest 2026-07-24:
- `client-react/oslo-conquest/src/transport/websocket/websocket.ts`
- `client-react/oslo-conquest/src/App.tsx`
- `client-react/oslo-conquest/src/domains/game/types.ts`
- `server/oslo_conquest/consumers.py`
- `server/oslo_conquest/mvp.py` (historisk navn; skal ikke kopieres til Go)
- `server/tests/test_oslo_conquest_consumer.py`
- `memory/oslo-conquest-spec.md`

Første Go-port skal bevare dagens spillflyt, men ikke videreføre dagens
`side`-baserte identitet. `memory/oslo-conquest-spec.md` er retning for videre
spillutvikling, men er ikke kontrakten for første port når den avviker fra
Django/React.

**REST** (stier relativt til `/api/oslo-conquest`):

| Metode og sti | Ansvar |
| --- | --- |
| `GET /rooms` | Returner `{rooms: [...]}` med `RoomInfo`. |
| `POST /rooms` | Opprett vanlig rom eller bot-rom. |
| `GET /rooms/{roomId}` | Hent gjeldende `GameState`, også ved rejoin. |
| `POST /rooms/{roomId}/join` | Legg til andre spiller. |
| `POST /rooms/{roomId}/actions/choose-checkpoint` | Velg `checkpointTerritoryId`. |
| `POST /rooms/{roomId}/actions/roll-dice` | Kast terning. |
| `POST /rooms/{roomId}/actions/move` | Flytt til `toTerritoryId`. |
| `POST /rooms/{roomId}/actions/attack` | Angrip fra `fromTerritoryId` til `toTerritoryId`. |
| `POST /rooms/{roomId}/actions/end-turn` | Avslutt tur. |
| `POST /rooms/{roomId}/actions/forfeit` | Gi opp. |

Opprettelse returnerer `201`; oppslag, join og vellykkede handlinger gir
`200` med relevant JSON. Bruk f.eks. `400` for ugyldig input, `403` for
manglende tilgang, `404` for ukjent rom og `409` for konflikt med gjeldende
spilltilstand. Handlingsfeil går i HTTP-svaret til avsenderen, ikke til
rommets SSE-abonnenter. Serveren må verifisere spilleridentitet og
medlemskap, ikke stole på en klientoppgitt `PlayerID`. Avklar hvordan REST
og nettleserens `EventSource` bruker samme identitet; `EventSource` kan
ikke sende en egendefinert `Authorization`-header.

**SSE**: `GET /api/oslo-conquest/rooms/{roomId}/events` sender
`event: game_state` med full `GameState` som JSON. Hver tilkobling får et
ferskt snapshot, også ved reconnect; første port trenger ingen
hendelseslogg eller replay. Oppstart av abonnement og første snapshot må
ikke miste en endring som skjer samtidig. Gi hvert snapshot en stigende
revisjon per rom, også i REST-svar, slik at klienten kan forkaste eldre
tilstand. Nettverksskriving skal ikke skje under romlåsen; en treg abonnent
skal ikke blokkere romoppdateringer.

**RoomInfo**
- `room`
- `playerCount`
- `maxPlayers`
- `started`
- `phase`
- `status` (`"waiting"` eller `"started"`)
- `ownerId`
- `playerIds`
- `players` (spillernavn)

Room-list skal ikke inkludere full `territories`-state.

**GameState minimum**
- `room`
- `revision`: stigende heltall per rom
- `phase`: `"waiting"`, `"setup"`, `"playing"` eller `"finished"`
- `started`
- `activePlayer`: `PlayerID` eller `null`
- `winner`: `PlayerID` eller fraværende/null
- `players`: liste av spillere
- `territories`: map fra territory/checkpoint-id til territory-state
- `log`: liste av `{msg,type,time}`

**Player minimum**
- `id`
- `name`
- `color`
- `colorName`
- `isBot`
- `position`
- `diceRoll`
- `movesRemaining`
- `validMoves`
- `setupConfirmed`
- `money`
- `units`
- `nextCheckpoint`

**Territory state**
- For vanlige territorier: `{id, owner, units}` der owner er `PlayerID`
  eller `null`.
- For checkpoints: `{id, owner:null, units:0}`.

**Første Go-port følger dagens Django-regler**
- 2 spillere per rom.
- Vanlig romopprettelse gir et waiting-room med første spiller.
- Join legger til andre spiller og starter setup når rommet er fullt.
- Bot-rom opprettes med menneskelig spiller + bot og starter setup.
- Setup: hver spiller må velge checkpoint og avslutte tur før `playing`.
- `roll_dice` setter `diceRoll`, `movesRemaining` og `validMoves`.
- `move` krever terningkast og gyldig destination; checkpoint-bonus beholdes.
- `attack` er dagens enkle Django-angrep fra `fromTerritoryId` til
  `toTerritoryId`. Full mass-attack fra specen er videre spillutvikling, ikke
  del av første Go-slice.
- `end_turn` bytter aktiv spiller og nullstiller dice/moves.
- `forfeit` setter `winner` og `phase:"finished"`.
- Ved rejoin henter klienten eksisterende romtilstand og åpner SSE-strømmen
  på nytt uten å legge til spilleren en gang til. Om rommet er borte,
  oppdaterer klienten lobbylisten via REST.
- Ugyldige handlinger skal ikke mutere state eller publisere hendelser.

**Bevisst utsatt fra første port**
- `pickup_units`
- `drop_units`
- `buy_territory`
- full mobil hær-modell fra specen
- mass attack med support-map
- oppdragskort
- full økonomi/leie/bydelsbonus
- DB-persistens

## Ikke-mål (foreløpig)

- Google OAuth-flyten — blir i Django inntil videre.
- Persistens-endringer nå med det første — Go-serveren leser samme
  SQLite-fil som Django. **Fremtidig retning:** Espen ønsker å gå over til
  Postgres etterhvert (ikke tidfestet, ikke et steg i planen ennå). Når det
  skjer påvirker det testene: SQLite er embedded og billig å opprette per
  test (`t.TempDir()` + fil), mens Postgres krever en kjørende
  server-instans (f.eks. testcontainer eller delt test-DB) — vurder
  teststrategi på nytt når migreringen faktisk planlegges.

## Notater fra tidligere økter

- 2026-08-16: Lagt inn `.vscode/settings.json` med `formatOnSave` for Go
  (Go-utvidelsen `golang.go` + `gofmt`). gofmt kjøres automatisk ved save,
  så vi slipper manuell `gofmt -w` og CRLF/LF-støyen som fulgte med.
- 2026-07-22: Fjernet `requireAuth`-wrapping fra `main.go` midlertidig
  («vi venter med auth»). `createTournament` gjort tolerant for manglende
  claims (`host_id` er nullable, `null=True` i `clock/models.py`).
- 2026-07-22: Espen ønsker å droppe auth helt til sist i planen — flyttet
  "reintroduser auth" og `/api/me` (som avhenger av auth) til steg 6–7.
- 2026-07-22: Claude skrev `main_test.go`/`tournaments_test.go` selv på
  steg 1 — feil, se "Samarbeidsform" over. Filene ligger igjen som
  ureviderte utkast; Espen skriver testene selv (kan kikke på utkastene
  eller ignorere dem).
- 2026-07-22: Espen ønsker å gå over til Postgres etterhvert — se
  "Ikke-mål" over. Ingen konkret plan/tidspunkt ennå.
- 2026-07-23: Espen omprioriterer til å jobbe på oslo-conquest-Go-rewriten
  først. Poker-clock-stegene (players, finish, feilhåndtering, websocket,
  auth, me) satt på vent, ikke droppet. Avklarte package-vs-module — valgte
  å holde oslo-conquest i samme modul som poker-clock (`holtebu-server`),
  organisert med `cmd/`-mønster for flere kjørbare programmer, i stedet for
  et eget modul + `go.work`. Se "Struktur-beslutning" over.
