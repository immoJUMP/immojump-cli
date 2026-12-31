# immojump — Befehlsreferenz

Erzeugt mit `make docs` (`immojump docs`) aus der Command-Registry.
Nicht von Hand bearbeiten — neue Endpoints entstehen als Spec-Zeile in
`internal/cli/registry.go`.

## Ressourcen

| Ressource | Beschreibung |
| --- | --- |
| `intelligence` | Theos Einschätzung und persönliche Objektentscheidungen |
| `auth` | Anmelden und die aufgelöste Konfiguration prüfen |
| `context` | Instanzen und Organisationen verwalten (wie kubectl) |
| `contacts` | Kontakte |
| `immobilien` | Immobilien |
| `units` | Einheiten einer Immobilie |
| `deals` | Deals: Ankaufs- und Verkaufsvorgänge über eine oder mehrere Immobilien |
| `activities` | Aktivitäten und Aufgaben |
| `pipelines` | Pipelines und ihre Phasen |
| `statuses` | Status (Phasen) einzeln bearbeiten |
| `templates` | Aktivitäts-Vorlagen |
| `documents` | Dokumente hochladen, analysieren, verwalten |
| `tags` | Tags und ihre Zuordnung zu Objekten |
| `fields` | Benutzerdefinierte Felder: Definitionen je Modell (Werte je Einheit: units fields-get/fields-set) |
| `shares` | Freigabe-Links für Immobilien, Dokumente und Bilder |
| `email` | Postfach: Nachrichten lesen, sortieren und versenden |
| `feed` | Organisations-Feed: Beiträge, Kommentare, Channels |
| `notifications` | Eigene Benachrichtigungen |
| `api` | Beliebigen /api/-Pfad aufrufen (Escape-Hatch) |
| `docs` | Markdown-Referenz ausgeben — komplett oder für eine Ressource/einen Befehl |
| `schema` | Befehls-Schema als JSON ausgeben — komplett oder als Ausschnitt |
| `version` | Version ausgeben |
| `update` | CLI auf die neueste Version aktualisieren |

## Globale Flags

| Flag | Beschreibung |
| --- | --- |
| `--context <wert>` | Context aus der Konfiguration wählen |
| `--org <wert>` | Organisation überschreiben |
| `--base-url <wert>` | Instanz überschreiben (muss auf der Allowlist stehen) |
| `-q <wert>` | Query-Parameter key=value (wiederholbar) |
| `--set <wert>` | Body-Feld pfad=wert (wiederholbar, Wert als JSON-Literal sonst String) |
| `--body <wert>` | Kompletter Body: JSON, @datei oder - für stdin |
| `--fields <wert>` | Ausgabe auf Felder projizieren, z. B. id,adresse.stadt |
| `--pretty` | Ausgabe einrücken (für Menschen) |
| `--table` | Ausgabe als Tabelle (für Menschen; Env: IMMOJUMP_OUTPUT=table) |
| `--readonly` | Nur lesende Befehle zulassen |
| `--allow <wert>` | Erlaubte Risk-Level, z. B. read,write (Env: IMMOJUMP_ALLOW) |
| `--idempotency-key <wert>` | Wird als Idempotency-Key-Header mitgeschickt; Befehle mit mehreren Requests hängen je Stapel -b<N> bzw. je Dokument -<id> an |
| `--timeout <wert>` | Timeout je Versuch in Sekunden (Default 60, documents upload 300 je Stapel); lesende Aufrufe dürfen nach einem Timeout wiederholen, Schreibaufrufe nie |
| `--retries <wert>` | Wiederholungen bei 429/502/503/504 und Netzwerkfehlern (Default 2, also höchstens 3 Versuche); gilt für lesende Aufrufe und idempotente Stapel (units import mit id/extern_id, units fields-set); documents analyze/analyze-all warten nur ein 429 ab; andere Schreibbefehle nie |
| `--verbose` | Methode und aufgerufene URL vor dem Request auf stderr zeigen |
| `--version` | Version ausgeben |
| `--help` | Hilfe zur jeweiligen Ebene ausgeben |

## Umgebungsvariablen

| Variable | Wirkung |
| --- | --- |
| `IMMOJUMP_TOKEN` | API-Token |
| `IMMOJUMP_ORGANISATION_ID` | Organisations-ID |
| `IMMOJUMP_BASE_URL` | Instanz (muss auf der Allowlist stehen) |
| `IMMOJUMP_CONTEXT` | Context aus der Konfiguration |
| `IMMOJUMP_CONFIG` | Pfad der Konfigurationsdatei |
| `IMMOJUMP_EXTRA_BASE_URLS` | zusätzlich erlaubte Instanzen (kommagetrennt) |
| `ALLOWED_BASE_URLS_EXTRA` | MCP-kompatibler Alias dazu |
| `IMMOJUMP_ALLOW` | erlaubte Risk-Level, wie `--allow` |

## Risk-Level und Policy

Jeder Befehl trägt ein Risk-Level:

| Level | Bedeutung |
| --- | --- |
| `read` | liest nur |
| `write` | ändert Daten in immoJUMP |
| `external` | macht etwas nach außen sichtbar (Freigabe-Link, E-Mail) |
| `destructive` | löscht Daten |

Begrenzen mit `--readonly` (nur `read`) oder `--allow read,write`;
dasselbe geht per `IMMOJUMP_ALLOW`. Ein blockierter Befehl endet mit
Exit 6 und `code: "POLICY_BLOCKED"` auf stderr.

Die Policy ist fail-closed: Eine gesetzte, aber leere Liste
(`--allow ""`, `IMMOJUMP_ALLOW=,`) und ein unbekanntes Level sind
Konfigurationsfehler (Exit 3), kein „dann eben alles". Ohne jede
Angabe bleibt alles erlaubt.

`api <METHOD> <pfad>` trägt kein festes Level: Risk kommt aus dem passenden Registry-Befehl (Methode + Pfad); ohne Treffer konservativ nach Methode: GET/HEAD = read, DELETE = destructive, alles andere = external.

Das ist Schutz gegen Versehen, keine Sicherheitsgrenze: Ein Agent mit
uneingeschränktem Token kann die API auch direkt aufrufen.

## Exit-Codes

| Exit | Bedeutung |
| ---: | --- |
| `0` | Erfolg |
| `1` | sonstiger API-Fehler (nicht unten gemappt) |
| `2` | Usage-Fehler (unbekannter Befehl, Flag, Args) |
| `3` | lokale Konfiguration/Auth unvollständig |
| `4` | 401 — Token fehlt oder ist ungültig |
| `5` | 404 — nicht gefunden |
| `6` | 403 — keine Berechtigung, oder lokal durch Policy blockiert |
| `7` | 429 — Rate Limit, später erneut versuchen |
| `8` | 5xx oder Netzwerkfehler — temporär, Retry möglich |
| `9` | 409 — Konflikt (z. B. widerrufener Share-Link) |
| `11` | 400/422 — Validierung fehlgeschlagen |

## Befehle

### intelligence

Theos Einschätzung und persönliche Objektentscheidungen

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `intelligence get` | read | `GET /api/immobilien/{id}/intelligence` |
| `intelligence analyze` | external | `POST /api/immobilien/{id}/intelligence/analyze` |
| `intelligence settings` | write | `PUT /api/immobilien/{id}/intelligence/settings` |
| `intelligence decisions` | read | `GET /api/immobilien/{id}/intelligence/decisions` |
| `intelligence decide` | write | `POST /api/immobilien/{id}/intelligence/decisions` |

#### intelligence get

Suchprofil, Unterlagen, Chancen, Risiken und nächste Schritte laden

- **Aufruf:** `immojump intelligence get <id>`
- **Endpoint:** `GET /api/immobilien/{id}/intelligence`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Immobilie
- **Beispiel:** `immojump intelligence get 5`

#### intelligence analyze

Unterlagen vertieft bewerten; verbraucht eine KI-Analyse

- **Aufruf:** `immojump intelligence analyze <id>`
- **Endpoint:** `POST /api/immobilien/{id}/intelligence/analyze`
- **Risk:** `external`
- **Argumente:**
  - `id` — ID der Immobilie
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump intelligence analyze 5`

#### intelligence settings

Persönliches Suchprofil, Prüfphase oder Unterlagenstatus ändern

- **Aufruf:** `immojump intelligence settings <id>`
- **Endpoint:** `PUT /api/immobilien/{id}/intelligence/settings`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Immobilie
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump intelligence settings 5 --set phase=purchase`

#### intelligence decisions

Eigene Objektentscheidungen laden

- **Aufruf:** `immojump intelligence decisions <id>`
- **Endpoint:** `GET /api/immobilien/{id}/intelligence/decisions`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Immobilie
- **Beispiel:** `immojump intelligence decisions 5`

#### intelligence decide

Explizite Objektentscheidung mit Grund und Anfrage-ID speichern

- **Aufruf:** `immojump intelligence decide <id>`
- **Endpoint:** `POST /api/immobilien/{id}/intelligence/decisions`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Immobilie
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump intelligence decide 5 --set outcome=reject --set reason=renovation --set request_id=00000000-0000-0000-0000-000000000002`

### auth

Anmelden und die aufgelöste Konfiguration prüfen

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `auth login` | read | `GET /api/user/me` |
| `auth status` | read | `GET /api/user/me` |

#### auth login

Context anlegen oder aktualisieren und gegen die Instanz prüfen

- **Aufruf:** `immojump auth login`
- **Endpoint:** `GET /api/user/me`
- **Risk:** `read`
- **Flags:**
  - `--token <wert>` — API-Token (Einstellungen → API-Zugang)
  - `--token-env <wert>` — Name der Env-Variablen mit dem Token (statt Klartext)
  - `--organisation <wert>` — Organisations-ID für diesen Context
  - `--no-browser` — Browser nicht öffnen, nur die Adresse der Token-Seite nennen
  - `--full` — Vollständige Antwort von /api/user/me ausgeben statt id/username plus Rolle
- **Beispiel:** `immojump auth login --context prod --base-url https://immojump.de --organisation <org-id> --token <token>`

#### auth status

Aufgelöste Konfiguration zeigen und gegen /api/user/me prüfen

- **Aufruf:** `immojump auth status`
- **Endpoint:** `GET /api/user/me`
- **Risk:** `read`
- **Flags:**
  - `--full` — Vollständige Antwort von /api/user/me ausgeben statt id/username plus Rolle
- **Beispiel:** `immojump auth status`

### context

Instanzen und Organisationen verwalten (wie kubectl)

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `context list` | read | `lokal` |
| `context current` | read | `lokal` |
| `context use` | read | `lokal` |
| `context delete` | write | `lokal` |

#### context list

Alle konfigurierten Contexts auflisten

- **Aufruf:** `immojump context list`
- **Endpoint:** `lokal`
- **Risk:** `read`
- **Beispiel:** `immojump context list`

#### context current

Aktiven Context zeigen

- **Aufruf:** `immojump context current`
- **Endpoint:** `lokal`
- **Risk:** `read`
- **Beispiel:** `immojump context current`

#### context use

Aktiven Context wechseln

- **Aufruf:** `immojump context use <name>`
- **Endpoint:** `lokal`
- **Risk:** `read`
- **Argumente:**
  - `name` — Name des Contexts
- **Beispiel:** `immojump context use beta`

#### context delete

Context aus der lokalen Konfiguration entfernen

- **Aufruf:** `immojump context delete <name>`
- **Endpoint:** `lokal`
- **Risk:** `write`
- **Argumente:**
  - `name` — Name des Contexts
- **Beispiel:** `immojump context delete beta`

### contacts

Kontakte

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `contacts list` | read | `GET /api/contacts` |
| `contacts get` | read | `GET /api/contacts/{id}` |
| `contacts create` | write | `POST /api/contacts` |
| `contacts update` | write | `PUT /api/contacts/{id}` |
| `contacts set-status` | write | `PUT /api/contacts/{id}/status` |
| `contacts delete` | destructive | `DELETE /api/contacts/{id}` |
| `contacts activities` | read | `GET /api/contacts/{id}/activities` |
| `contacts immobilien` | read | `GET /api/contacts/{id}/immobilien` |

#### contacts list

Kontakte auflisten

- **Aufruf:** `immojump contacts list`
- **Endpoint:** `GET /api/contacts`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `slim` — true = ohne die Aktivitäten jedes Kontakts (deutlich kleiner und schneller)
  - `q` — Freitext über Name, E-Mail, Telefon, Firma, Rolle, Adresse
  - `page` — Seite (ab 1); erst damit kommt ein Envelope statt aller Treffer
  - `per_page` — Treffer pro Seite (Default 50, max. 200)
  - `sort` — last_name, first_name, email, created_at, updated_at, last_activity_at …
  - `order` — asc (Default) oder desc
  - `status_id` — nur diese Phase; none = Kontakte ohne Status
  - `tag_ids` — Tag-IDs, kommagetrennt oder wiederholt
  - `tag_match` — all (Default, alle Tags) oder any (mindestens einer)
- **Beispiel:** `immojump contacts list -q slim=true -q per_page=25 --fields items.id,items.first_name,items.last_name`

#### contacts get

Einen Kontakt laden

- **Aufruf:** `immojump contacts get <id>`
- **Endpoint:** `GET /api/contacts/{id}`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID des Kontakts
- **Beispiel:** `immojump contacts get 42`

#### contacts create

Kontakt anlegen

- **Aufruf:** `immojump contacts create`
- **Endpoint:** `POST /api/contacts`
- **Risk:** `write`
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump contacts create --set first_name=Ada --set last_name=Lovelace`

#### contacts update

Kontakt ändern

- **Aufruf:** `immojump contacts update <id>`
- **Endpoint:** `PUT /api/contacts/{id}`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID des Kontakts
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump contacts update 42 --set email=ada@example.com`

#### contacts set-status

Kontakt in eine andere Phase schieben

- **Aufruf:** `immojump contacts set-status <id>`
- **Endpoint:** `PUT /api/contacts/{id}/status`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID des Kontakts
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump contacts set-status 42 --set status_id=7`

#### contacts delete

Kontakt löschen

- **Aufruf:** `immojump contacts delete <id>`
- **Endpoint:** `DELETE /api/contacts/{id}`
- **Risk:** `destructive`
- **Argumente:**
  - `id` — ID des Kontakts
- **Beispiel:** `immojump contacts delete 42`

#### contacts activities

Aktivitäten eines Kontakts

- **Aufruf:** `immojump contacts activities <id>`
- **Endpoint:** `GET /api/contacts/{id}/activities`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID des Kontakts
- **Beispiel:** `immojump contacts activities 42`

#### contacts immobilien

Immobilien eines Kontakts

- **Aufruf:** `immojump contacts immobilien <id>`
- **Endpoint:** `GET /api/contacts/{id}/immobilien`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID des Kontakts
- **Beispiel:** `immojump contacts immobilien 42`

### immobilien

Immobilien

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `immobilien list` | read | `GET /api/v2/immobilien` |
| `immobilien search` | read | `GET /api/v2/immobilien/search` |
| `immobilien get` | read | `GET /api/v2/immobilien/{id}` |
| `immobilien create` | write | `POST /api/v2/immobilien` |
| `immobilien set-status` | write | `PUT /api/v2/immobilien/{id}` |
| `immobilien patch` | write | `PATCH /api/v2/immobilien/{id}` |
| `immobilien delete` | destructive | `DELETE /api/v2/immobilien/{id}` |
| `immobilien contacts` | read | `GET /api/v2/immobilien/{id}/contacts` |
| `immobilien duplicate` | write | `POST /api/v2/immobilien/{id}/duplicate` |
| `immobilien stand` | read | `GET /api/immobilien/{id}/stand` |

#### immobilien list

Immobilien auflisten

- **Aufruf:** `immojump immobilien list`
- **Endpoint:** `GET /api/v2/immobilien`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `slim` — true = reduziertes Feldset; die stärkste Ersparnis überhaupt (wirkt nur ohne page)
  - `page` — Seite (ab 1); liefert einen Envelope {items, pagination} — dann ohne slim
  - `per_page` — Treffer pro Seite (Default 20)
  - `sort` — created_at (Default), name, kaufpreis, wohnflaeche oder preis_pro_qm
  - `order` — desc (Default) oder asc
- **Beispiel:** `immojump immobilien list -q slim=true --fields id,name`

#### immobilien search

Immobilien suchen

- **Aufruf:** `immojump immobilien search`
- **Endpoint:** `GET /api/v2/immobilien/search`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `search` — Suchbegriff über Name und Adresse (heißt hier search, nicht q)
  - `tag_ids` — Tag-IDs, wiederholt angeben (?tag_ids=a&tag_ids=b); ODER-verknüpft
  - `status_ids` — Phasen-IDs, wiederholt angeben; ODER-verknüpft
  - `page` — Seite (Default 1); die Antwort ist immer {items, pagination}
  - `per_page` — Treffer pro Seite (Default 20)
  - `sort` — created_at (Default), name, kaufpreis, wohnflaeche oder preis_pro_qm
  - `order` — desc (Default) oder asc
- **Beispiel:** `immojump immobilien search -q search=Köln --fields items.id,items.name`

#### immobilien get

Eine Immobilie laden

- **Aufruf:** `immojump immobilien get <id>`
- **Endpoint:** `GET /api/v2/immobilien/{id}`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Immobilie
- **Flags:**
  - `--exclude <wert>` — Teile weglassen, kommagetrennt: units, dokumente, owners, loans, tags (gemessen: 300 Einheiten ≈ 100 KB Antwort); ein anderer Wert ergibt 400 mit valid_values
- **Beispiel:** `immojump immobilien get 5 --exclude units,dokumente`

#### immobilien create

Immobilie anlegen

- **Aufruf:** `immojump immobilien create`
- **Endpoint:** `POST /api/v2/immobilien`
- **Risk:** `write`
- **Flags:**
  - `--type <wert>` — Objekttyp: ETW, EFH, MFH, WGH, GEW oder Sonstiges (ohne Angabe: ETW)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump immobilien create --set name='MFH Köln' --type MFH`

#### immobilien set-status

Immobilie in eine andere Phase schieben oder aus der Pipeline nehmen (Felder ändert patch)

- **Aufruf:** `immojump immobilien set-status <id>`
- **Endpoint:** `PUT /api/v2/immobilien/{id}`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Immobilie
- **Flags:**
  - `--status-id <wert>` — ID der Ziel-Phase (pipelines statuses <pipeline-id>)
  - `--remove-status` — Aus der Pipeline nehmen (schickt status_id: null)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump immobilien set-status 5 --status-id 7`

#### immobilien patch

Einzelne Felder einer Immobilie ändern (Phase ändert set-status)

- **Aufruf:** `immojump immobilien patch <id>`
- **Endpoint:** `PATCH /api/v2/immobilien/{id}`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Immobilie
- **Flags:**
  - `--type <wert>` — Objekttyp: ETW, EFH, MFH, WGH, GEW oder Sonstiges
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump immobilien patch 5 --set kaufpreis=239000`

#### immobilien delete

Immobilie löschen

- **Aufruf:** `immojump immobilien delete <id>`
- **Endpoint:** `DELETE /api/v2/immobilien/{id}`
- **Risk:** `destructive`
- **Argumente:**
  - `id` — ID der Immobilie
- **Beispiel:** `immojump immobilien delete 5`

#### immobilien contacts

Kontakte zu einer Immobilie

- **Aufruf:** `immojump immobilien contacts <id>`
- **Endpoint:** `GET /api/v2/immobilien/{id}/contacts`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Immobilie
- **Beispiel:** `immojump immobilien contacts 5`

#### immobilien duplicate

Immobilie duplizieren

- **Aufruf:** `immojump immobilien duplicate <id>`
- **Endpoint:** `POST /api/v2/immobilien/{id}/duplicate`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Immobilie
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump immobilien duplicate 5`

#### immobilien stand

Stand der Dinge zu einer Immobilie: Kernsatz, Punkte mit Quellen, offene Zusagen, Neues seit dem letzten Besuch

- **Aufruf:** `immojump immobilien stand <id>`
- **Endpoint:** `GET /api/immobilien/{id}/stand`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Immobilie
- **Details:**
  - Antwortet auf „Wie ist der Stand bei Objekt X?“. Ergänzend: `activities for-immobilie` (alle Aktivitäten), `intelligence get` (Chancen, Risiken, nächste Schritte).
  - `{"aktiv": false}`: für diese Organisation nicht freigeschaltet oder kein Zugriff. `stand: null` mit `in_arbeit: true`: wird gerade erstellt, später erneut abrufen. Beides ist Exit 0, der Grund steht als Warnzeile auf stderr.
  - `neu_seit_besuch` nennt höchstens fünf neue Einträge seit dem letzten Besuch in immoJUMP (`anzahl` zählt alle), `variante` ist ankauf oder bestand; ältere Server liefern beide Felder nicht. Der Abruf zählt nicht als Besuch. Hat ein Objekt genug Verlauf, aber noch keinen Stand, merkt der erste Abruf eine Zusammenfassung vor (begrenzt je Organisation und Tag); später erneut abrufen.
  - `--table` gibt statt JSON einen lesbaren Text aus.
- **Beispiel:** `immojump immobilien stand 5`

### units

Einheiten einer Immobilie

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `units list` | read | `GET /api/units/immobilie/{immobilie-id}/units` |
| `units list-org` | read | `GET /api/units/organisation/{org}/units` |
| `units import` | write | `POST /api/units/immobilie/{immobilie-id}/units/bulk` |
| `units fields-get` | read | `POST /api/custom-fields/values/batch/read` |
| `units fields-set` | write | `PUT /api/custom-fields/values/batch` |
| `units create` | write | `POST /api/units/unit/{immobilie-id}` |
| `units update` | write | `PUT /api/units/unit/{unit-id}` |
| `units delete` | destructive | `DELETE /api/units/unit/{unit-id}` |

#### units list

Einheiten einer Immobilie auflisten (neue Immobilien haben schon eine leere „Einheit 1“ — per units update befüllen)

- **Aufruf:** `immojump units list <immobilie-id>`
- **Endpoint:** `GET /api/units/immobilie/{immobilie-id}/units`
- **Risk:** `read`
- **Argumente:**
  - `immobilie-id` — ID der Immobilie
- **Flags:**
  - `--limit <wert>` — Einheiten je Seite (1–500); damit kommt der Umschlag {items, total, limit, offset} statt des Arrays
  - `--offset <wert>` — ab dieser Position (0-basiert); mit --all der Startpunkt
  - `--extern-id <wert>` — nur die Einheit mit dieser Nummer des Verkäufers
  - `--type <wert>` — Einheitentyp: wohnen, gewerbe, stellplatz, garage oder sonstiges
  - `--vacant` — nur Leerstand (Ist-Miete 0 oder leer); --vacant=false nur vermietete
  - `--all` — alle Seiten holen (je 500, --limit ändert die Seitengröße) und als ein Array ausgeben
- **Beispiel:** `immojump units list 5 --vacant --fields id,einheit,livingspace`

#### units list-org

Einheiten der ganzen Organisation auflisten, jede mit immobilie_name (immer als Umschlag {items, total, limit, offset})

- **Aufruf:** `immojump units list-org`
- **Endpoint:** `GET /api/units/organisation/{org}/units`
- **Risk:** `read`
- **Flags:**
  - `--limit <wert>` — Einheiten je Seite (Default 100, höchstens 500)
  - `--immobilie-id <wert>` — nur Einheiten dieser Immobilie
  - `--offset <wert>` — ab dieser Position (0-basiert); mit --all der Startpunkt
  - `--extern-id <wert>` — nur die Einheit mit dieser Nummer des Verkäufers
  - `--type <wert>` — Einheitentyp: wohnen, gewerbe, stellplatz, garage oder sonstiges
  - `--vacant` — nur Leerstand (Ist-Miete 0 oder leer); --vacant=false nur vermietete
  - `--all` — alle Seiten holen (je 500, --limit ändert die Seitengröße) und als ein Array ausgeben
- **Beispiel:** `immojump units list-org --vacant --all --fields immobilie_name,einheit,livingspace,soll_rent`

#### units import

Einheiten aus einer Mieterliste anlegen oder aktualisieren (in Stapeln, Abgleich über id bzw. extern_id)

- **Aufruf:** `immojump units import <immobilie-id>`
- **Endpoint:** `POST /api/units/immobilie/{immobilie-id}/units/bulk`
- **Weitere Aufrufe:**
  - `GET /api/units/immobilie/{immobilie-id}/units (alle Seiten: id und extern_id auf vorhandene Einheiten auflösen)`
- **Risk:** `write`
- **Argumente:**
  - `immobilie-id` — ID der Immobilie
- **Flags:**
  - `--file <wert>` — (Pflicht) Mieterliste: NDJSON (eine Einheit je Zeile), JSON-Array (oder {"units": [...]} ohne weitere Schlüssel) oder CSV; - liest stdin
  - `--format <wert>` — ndjson, json oder csv (ohne Angabe: aus der Endung, bei stdin aus dem ersten Zeichen)
  - `--batch-size <wert>` — Einheiten je Stapel (1–500, Default 500)
  - `--dry-run` — nur prüfen und zählen, nichts speichern
  - `--decimal-comma` — CSV: Zahlen mit Dezimalkomma (62,5 und 1.250,50)
  - `--delimiter <wert>` — CSV-Trennzeichen ; oder , (ohne Angabe: das häufigere in der Kopfzeile)
- **Body:** `{units: [...], dry_run}` in Stapeln zu höchstens 500, gebaut aus `--file` (NDJSON, JSON-Array oder CSV).
- **Details:**
  - Felder je Einheit wie im Backend: extern_id, einheit, type, livingspace, rooms, ist_rent, soll_rent, soll_rent2, note, order, lease_start_date, last_rent_increase_date, soll_rent_from, planned_sale_date, floor, bad_erneuert, boden_erneuert, id.
  - Erneut ausführen ist sicher: Einheiten mit id oder extern_id werden wiedergefunden und nur geändert, was mitkommt. Zeilen ohne beides legt jeder Lauf neu an.
  - Jeder Stapel ist für sich alles oder nichts. Scheitert Stapel k, sind die Stapel davor gespeichert: ihre Summe steht mit complete: false auf stdout, committed_batches in der Fehlerzeile; errors[].index zeigt in die Datei, line auf die Zeile. Nach der Korrektur einfach die ganze Datei erneut importieren.
  - Eine id oder extern_id, die in der Datei doppelt steht, bricht vor dem ersten Stapel ab (Exit 11, DUPLICATE_KEY) — ebenso zwei Einträge, die über id und extern_id dieselbe vorhandene Einheit treffen.
  - CSV: Kopfzeile aus den Feldnamen; leere Zelle = Feld weglassen; livingspace, rooms, ist_rent, soll_rent, soll_rent2 und order werden Zahlen, alles andere bleibt Text. Zahlen streng: ohne Schalter nur 62.5, mit --decimal-comma nur 62,5 oder 1.250,50; „1.250“ in einer ;-CSV ohne Schalter ist mehrdeutig; in einer ,-CSV ist der Punkt immer Dezimalpunkt — auch „1.250“ in Anführungszeichen ist dort 1,25. Jede Abweichung: Exit 11 mit Zeile und Spalte, bevor etwas gesendet wird.
  - --dry-run prüft jeden Stapel einzeln: Anlagen aus Stapel 1 sieht Stapel 2 dabei nicht.
  - Stapel werden bei 429/502/503/504 und Netzwerkfehlern wiederholt (--retries), aber nur, wenn jede Zeile id oder extern_id trägt; nach einem Timeout nie. Gelang ein Stapel erst nach einem Versuch, der angekommen sein kann (5xx, Netzwerk), steht ambiguous_retry: true (mit ambiguous_batches) in der Summe — created/unchanged dieses Stapels können dann abweichen.
- **Beispiel:** `immojump units import 5 --file mieter.ndjson --dry-run`

#### units fields-get

Eigene Feldwerte aller Einheiten einer Immobilie: ein Array [{id, extern_id, einheit, values: {<Feldname>: wert}}]

- **Aufruf:** `immojump units fields-get <immobilie-id>`
- **Endpoint:** `POST /api/custom-fields/values/batch/read`
- **Weitere Aufrufe:**
  - `GET /api/units/immobilie/{immobilie-id}/units (alle Seiten)`
  - `GET /api/custom-fields/definitions?model=unit (Feld-ID → Name)`
- **Risk:** `read`
- **Argumente:**
  - `immobilie-id` — ID der Immobilie
- **Body:** `{model: "unit", target_ids: [...]}` je 1000 Einheiten — ein POST, der nur liest (Risk read).
- **Beispiel:** `immojump units fields-get 5 --fields extern_id,values.Marktmiete`

#### units fields-set

Eigene Feldwerte vieler Einheiten setzen, je 500 ein PUT (extern_id → id über die Einheitenliste; null leert ein Feld)

- **Aufruf:** `immojump units fields-set <immobilie-id>`
- **Endpoint:** `PUT /api/custom-fields/values/batch`
- **Weitere Aufrufe:**
  - `GET /api/units/immobilie/{immobilie-id}/units (alle Seiten, extern_id → id)`
  - `GET /api/custom-fields/definitions?model=unit (Feldname ↔ Feld-ID; ohne Organisation oder bei Fehler wird nichts geschrieben)`
- **Risk:** `write`
- **Argumente:**
  - `immobilie-id` — ID der Immobilie, zu der die Einheiten gehören
- **Flags:**
  - `--file <wert>` — (Pflicht) NDJSON oder JSON-Array, je Datensatz {"extern_id"|"id": …, "values": {"<Feldname oder Feld-ID>": wert}}; - liest stdin
  - `--format <wert>` — ndjson oder json (ohne Angabe: aus der Endung, bei stdin aus dem ersten Zeichen)
- **Body:** `{model: "unit", items: [{target_id, values}]}` in Stapeln zu 500, gebaut aus `--file` (NDJSON oder JSON-Array, je Datensatz `extern_id` oder `id` plus `values`).
- **Details:**
  - Setzt die Eingabe dasselbe Feld derselben Einheit mehrfach (auch über extern_id/id, Feldname/Feld-ID oder Schreibweise — verglichen wie im Backend, „Straße“ = „STRASSE“), endet der Aufruf vor dem ersten PUT mit Exit 11 (DUPLICATE_FIELD) — über Stapel hinweg überschriebe der spätere Wert sonst still den früheren.
- **Beispiel:** `immojump units fields-set 5 --file marktmieten.ndjson`

#### units create

Weitere Einheit anlegen (die leere „Einheit 1“ einer neuen Immobilie zuerst per units update befüllen)

- **Aufruf:** `immojump units create <immobilie-id>`
- **Endpoint:** `POST /api/units/unit/{immobilie-id}`
- **Risk:** `write`
- **Argumente:**
  - `immobilie-id` — ID der Immobilie
- **Flags:**
  - `--einheit <wert>` — Bezeichnung, z. B. „WE 2“ oder „EG links“
  - `--floor <wert>` — Etage: UG, EG, 1. OG … 30. OG oder DG; das Backend versteht auch „Erdgeschoss“, „1.OG“, „OG 3“, „Souterrain“ (keine bloße Zahl)
  - `--bad-erneuert <wert>` — Bad zuletzt erneuert im Jahr, z. B. 2019 (ganze Zahl von 1800 bis zum laufenden Jahr)
  - `--boden-erneuert <wert>` — Böden zuletzt erneuert im Jahr, z. B. 2019 (ganze Zahl von 1800 bis zum laufenden Jahr)
  - `--type <wert>` — Einheitentyp: wohnen, gewerbe, stellplatz, garage oder sonstiges (ohne Angabe: wohnen)
  - `--livingspace <wert>` — Fläche in m²; bei Garage und Stellplatz 0
  - `--rooms <wert>` — Zimmerzahl, z. B. 2.5
  - `--ist-rent <wert>` — Ist-Kaltmiete in €/Monat (ohne Angabe: 0)
  - `--soll-rent <wert>` — Soll-Miete, erstes Szenario, in €/Monat (ohne Angabe: wie --ist-rent)
  - `--soll-rent2 <wert>` — Soll-Miete, zweites Szenario, in €/Monat (ohne Angabe: wie --soll-rent)
  - `--note <wert>` — Notiz, z. B. Mieter oder Leerstand
  - `--order <wert>` — Position in der Mieterliste (ohne Angabe: ans Ende, hinter „Einheit 1“ und alle vorhandenen)
  - `--lease-start-date <wert>` — Mietbeginn als YYYY-MM-DD oder DD.MM.YYYY
  - `--last-rent-increase-date <wert>` — Letzte Mieterhöhung als YYYY-MM-DD oder DD.MM.YYYY
  - `--soll-rent-from <wert>` — Prognose: ab diesem Tag gilt --soll-rent statt --ist-rent, z. B. Neuvermietung; YYYY-MM-DD oder DD.MM.YYYY (ohne Angabe: keine Änderung geplant)
  - `--planned-sale-date <wert>` — Prognose: geplanter Einzelverkauf zum Ende dieses Monats, Preis aus dem Aufteiler-Rechner; YYYY-MM-DD oder DD.MM.YYYY
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump units create 5 --einheit 'WE 2' --livingspace 62.5 --rooms 2 --ist-rent 540`

#### units update

Einheit ändern (nur gesetzte Felder ändern sich; die Soll-Mieten ziehen nicht mit)

- **Aufruf:** `immojump units update <unit-id>`
- **Endpoint:** `PUT /api/units/unit/{unit-id}`
- **Risk:** `write`
- **Argumente:**
  - `unit-id` — ID der Einheit
- **Flags:**
  - `--einheit <wert>` — Bezeichnung, z. B. „WE 1“
  - `--floor <wert>` — Etage: UG, EG, 1. OG … 30. OG oder DG; das Backend versteht auch „Erdgeschoss“, „1.OG“, „OG 3“, „Souterrain“ (keine bloße Zahl) (löschen: --set floor=null)
  - `--bad-erneuert <wert>` — Bad zuletzt erneuert im Jahr, z. B. 2019 (ganze Zahl von 1800 bis zum laufenden Jahr) (löschen: --set bad_erneuert=null)
  - `--boden-erneuert <wert>` — Böden zuletzt erneuert im Jahr, z. B. 2019 (ganze Zahl von 1800 bis zum laufenden Jahr) (löschen: --set boden_erneuert=null)
  - `--type <wert>` — Einheitentyp: wohnen, gewerbe, stellplatz, garage oder sonstiges
  - `--livingspace <wert>` — Fläche in m²; bei Garage und Stellplatz 0
  - `--rooms <wert>` — Zimmerzahl
  - `--ist-rent <wert>` — Ist-Kaltmiete in €/Monat
  - `--soll-rent <wert>` — Soll-Miete, erstes Szenario, in €/Monat („Einheit 1“ startet mit 0)
  - `--soll-rent2 <wert>` — Soll-Miete, zweites Szenario, in €/Monat („Einheit 1“ startet mit 0)
  - `--note <wert>` — Notiz, z. B. Mieter oder Leerstand
  - `--order <wert>` — Position in der Mieterliste
  - `--lease-start-date <wert>` — Mietbeginn als YYYY-MM-DD oder DD.MM.YYYY (löschen: --set lease_start_date=null)
  - `--last-rent-increase-date <wert>` — Letzte Mieterhöhung als YYYY-MM-DD oder DD.MM.YYYY (löschen: --set last_rent_increase_date=null)
  - `--soll-rent-from <wert>` — Prognose: ab diesem Tag gilt die Soll-Miete statt der Ist-Miete; YYYY-MM-DD oder DD.MM.YYYY (löschen: --set soll_rent_from=null)
  - `--planned-sale-date <wert>` — Prognose: geplanter Einzelverkauf zum Ende dieses Monats; YYYY-MM-DD oder DD.MM.YYYY (löschen: --set planned_sale_date=null)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump units update 9 --einheit 'WE 1' --livingspace 58 --ist-rent 480 --soll-rent 480 --soll-rent2 480`

#### units delete

Einheit löschen (die letzte Einheit einer Immobilie lehnt das Backend mit 400 ab)

- **Aufruf:** `immojump units delete <unit-id>`
- **Endpoint:** `DELETE /api/units/unit/{unit-id}`
- **Risk:** `destructive`
- **Argumente:**
  - `unit-id` — ID der Einheit
- **Beispiel:** `immojump units delete 9`

### deals

Deals: Ankaufs- und Verkaufsvorgänge über eine oder mehrere Immobilien

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `deals list` | read | `GET /api/deals` |
| `deals get` | read | `GET /api/deals/{id}` |
| `deals create` | write | `POST /api/deals` |
| `deals update` | write | `PATCH /api/deals/{id}` |
| `deals delete` | destructive | `DELETE /api/deals/{id}` |
| `deals deleted` | read | `GET /api/deals/deleted` |
| `deals restore` | write | `POST /api/deals/{id}/restore` |

#### deals list

Deals der Organisation auflisten, neueste zuerst (immer die ganze Liste als Array; page/per_page wertet die Route nicht aus)

- **Aufruf:** `immojump deals list`
- **Endpoint:** `GET /api/deals`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `status_ids` — Phasen-IDs, wiederholt angeben (?status_ids=7&status_ids=9); ODER-verknüpft, keine Zahl ergibt 400
  - `status_id` — eine Phasen-ID (Alias zu status_ids, kombinierbar)
  - `pipeline_id` — nur Deals in Phasen dieser Pipeline
  - `search` — Teilwort in Name oder Beschreibung, Groß-/Kleinschreibung egal
- **Beispiel:** `immojump deals list -q status_ids=7 --fields id,name,status_id,deal_amount`

#### deals get

Einen Deal laden

- **Aufruf:** `immojump deals get <id>`
- **Endpoint:** `GET /api/deals/{id}`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID (UUID) des Deals
- **Beispiel:** `immojump deals get 0b5e2c9a-1d3f-4e6b-9a7c-2f8d1e4b6a10`

#### deals create

Deal anlegen (name ist Pflicht; ohne ihn antwortet das Backend mit 400)

- **Aufruf:** `immojump deals create`
- **Endpoint:** `POST /api/deals`
- **Risk:** `write`
- **Flags:**
  - `--name <wert>` — Name des Deals
  - `--status-id <wert>` — ID der Phase (Deal-Pipeline: pipelines statuses <pipeline-id>)
  - `--deal-amount <wert>` — Volumen in Euro, z. B. 1250000 oder 249999.50
  - `--probability <wert>` — Abschlusswahrscheinlichkeit in Prozent (0–100)
  - `--immobilie-ids <wert>` — IDs der Immobilien, kommagetrennt oder wiederholt; ersetzt die Zuordnung, leer löst alle
  - `--contact-ids <wert>` — IDs (UUID) der Kontakte, kommagetrennt oder wiederholt; ersetzt die Zuordnung, leer löst alle
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump deals create --name 'MFH Köln' --status-id 7 --deal-amount 1250000 --immobilie-ids 5`

#### deals update

Einzelne Felder eines Deals ändern (nur gesetzte Felder; Listen ersetzen die bisherige Zuordnung)

- **Aufruf:** `immojump deals update <id>`
- **Endpoint:** `PATCH /api/deals/{id}`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID (UUID) des Deals
- **Flags:**
  - `--name <wert>` — Name des Deals
  - `--status-id <wert>` — ID der Phase (Deal-Pipeline: pipelines statuses <pipeline-id>)
  - `--deal-amount <wert>` — Volumen in Euro, z. B. 1250000 oder 249999.50
  - `--probability <wert>` — Abschlusswahrscheinlichkeit in Prozent (0–100)
  - `--immobilie-ids <wert>` — IDs der Immobilien, kommagetrennt oder wiederholt; ersetzt die Zuordnung, leer löst alle
  - `--contact-ids <wert>` — IDs (UUID) der Kontakte, kommagetrennt oder wiederholt; ersetzt die Zuordnung, leer löst alle
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump deals update 0b5e2c9a-1d3f-4e6b-9a7c-2f8d1e4b6a10 --probability 80 --set next_step=Notartermin`

#### deals delete

Deal löschen (Papierkorb; deals restore holt ihn zurück)

- **Aufruf:** `immojump deals delete <id>`
- **Endpoint:** `DELETE /api/deals/{id}`
- **Risk:** `destructive`
- **Argumente:**
  - `id` — ID (UUID) des Deals
- **Beispiel:** `immojump deals delete 0b5e2c9a-1d3f-4e6b-9a7c-2f8d1e4b6a10`

#### deals deleted

Papierkorb: gelöschte Deals (nur Admins; Antwort {deals: [{id, name, immobilie_count, deleted_at, deleted_by_id}]})

- **Aufruf:** `immojump deals deleted`
- **Endpoint:** `GET /api/deals/deleted`
- **Risk:** `read`
- **Beispiel:** `immojump deals deleted --fields deals.id,deals.name,deals.deleted_at`

#### deals restore

Gelöschten Deal aus dem Papierkorb zurückholen

- **Aufruf:** `immojump deals restore <id>`
- **Endpoint:** `POST /api/deals/{id}/restore`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID (UUID) des Deals
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump deals restore 0b5e2c9a-1d3f-4e6b-9a7c-2f8d1e4b6a10`

### activities

Aktivitäten und Aufgaben

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `activities list` | read | `GET /api/activities/activities` |
| `activities get` | read | `GET /api/activities/activities/{id}` |
| `activities for-immobilie` | read | `GET /api/activities/activities/immobilie/{immobilie-id}` |
| `activities create` | write | `POST /api/activities/activities` |
| `activities update` | write | `PUT /api/activities/activities/{id}` |
| `activities delete` | destructive | `DELETE /api/activities/activities/{id}` |

#### activities list

Aktivitäten auflisten

- **Aufruf:** `immojump activities list`
- **Endpoint:** `GET /api/activities/activities`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `q` — Freitext über Titel, Beschreibung, Typ, Status, Priorität
  - `type` — ANRUF, BESICHTIGUNG, BRIEF, E-MAIL, MEETING, NOTIZ, SONSTIGES (mehrere kommagetrennt)
  - `status` — Geplant, In Bearbeitung, Abgeschlossen, Abgebrochen (mehrere kommagetrennt)
  - `priority` — Hoch, Mittel, Niedrig, NA (mehrere kommagetrennt)
  - `immobilie` — nur Aktivitäten dieser Immobilie (der Parameter heißt immobilie)
  - `overdue` — true = offene Aktivitäten, deren Fälligkeit vorbei ist
  - `due` — today oder week — Fälligkeitsfenster, nur offene Aktivitäten
  - `page` — Seite (ab 1); erst damit kommt ein Envelope statt aller Treffer
  - `per_page` — Treffer pro Seite (Default 25, max. 200)
- **Beispiel:** `immojump activities list -q overdue=true --fields id,title,scheduled_end`

#### activities get

Eine Aktivität laden

- **Aufruf:** `immojump activities get <id>`
- **Endpoint:** `GET /api/activities/activities/{id}`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Aktivität
- **Beispiel:** `immojump activities get 3`

#### activities for-immobilie

Aktivitäten zu einer Immobilie

- **Aufruf:** `immojump activities for-immobilie <immobilie-id>`
- **Endpoint:** `GET /api/activities/activities/immobilie/{immobilie-id}`
- **Risk:** `read`
- **Argumente:**
  - `immobilie-id` — ID der Immobilie
- **Beispiel:** `immojump activities for-immobilie 5`

#### activities create

Aktivität anlegen

- **Aufruf:** `immojump activities create`
- **Endpoint:** `POST /api/activities/activities`
- **Risk:** `write`
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump activities create --set title='Makler anrufen' --set type=ANRUF --set immobilien_id=5`

#### activities update

Aktivität ändern

- **Aufruf:** `immojump activities update <id>`
- **Endpoint:** `PUT /api/activities/activities/{id}`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Aktivität
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump activities update 3 --set status=Abgeschlossen`

#### activities delete

Aktivität löschen

- **Aufruf:** `immojump activities delete <id>`
- **Endpoint:** `DELETE /api/activities/activities/{id}`
- **Risk:** `destructive`
- **Argumente:**
  - `id` — ID der Aktivität
- **Beispiel:** `immojump activities delete 3`

### pipelines

Pipelines und ihre Phasen

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `pipelines list` | read | `GET /api/pipelines/{org}/pipelines` |
| `pipelines create` | write | `POST /api/pipelines/{org}/pipelines` |
| `pipelines get` | read | `GET /api/pipelines/pipelines/{id}` |
| `pipelines update` | write | `PUT /api/pipelines/pipelines/{id}` |
| `pipelines delete` | destructive | `DELETE /api/pipelines/pipelines/{id}` |
| `pipelines statuses` | read | `GET /api/pipelines/pipelines/{id}/statuses` |
| `pipelines add-status` | write | `POST /api/pipelines/pipelines/{id}/statuses` |
| `pipelines export` | read | `GET /api/pipelines/pipelines/{id}/export` |
| `pipelines import` | write | `POST /api/pipelines/pipelines/import` |

#### pipelines list

Pipelines der Organisation auflisten

- **Aufruf:** `immojump pipelines list`
- **Endpoint:** `GET /api/pipelines/{org}/pipelines`
- **Risk:** `read`
- **Beispiel:** `immojump pipelines list`

#### pipelines create

Pipeline anlegen (nur Admins der Organisation)

- **Aufruf:** `immojump pipelines create`
- **Endpoint:** `POST /api/pipelines/{org}/pipelines`
- **Risk:** `write`
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump pipelines create --set name=Ankauf --set entity_type=immobilie`

#### pipelines get

Eine Pipeline laden

- **Aufruf:** `immojump pipelines get <id>`
- **Endpoint:** `GET /api/pipelines/pipelines/{id}`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Pipeline
- **Beispiel:** `immojump pipelines get 2`

#### pipelines update

Pipeline ändern (entity_type nur als Admin und nur, wenn alle Phasen schon diesen Typ haben)

- **Aufruf:** `immojump pipelines update <id>`
- **Endpoint:** `PUT /api/pipelines/pipelines/{id}`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Pipeline
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump pipelines update 2 --set name='Ankauf 2026'`

#### pipelines delete

Pipeline löschen (nur Admins; Objekte verlieren ihre Phase, Phasen und Vorlagen werden gelöscht)

- **Aufruf:** `immojump pipelines delete <id>`
- **Endpoint:** `DELETE /api/pipelines/pipelines/{id}`
- **Risk:** `destructive`
- **Argumente:**
  - `id` — ID der Pipeline
- **Beispiel:** `immojump pipelines delete 2`

#### pipelines statuses

Phasen einer Pipeline

- **Aufruf:** `immojump pipelines statuses <id>`
- **Endpoint:** `GET /api/pipelines/pipelines/{id}/statuses`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Pipeline
- **Beispiel:** `immojump pipelines statuses 2`

#### pipelines add-status

Phase zu einer Pipeline hinzufügen

- **Aufruf:** `immojump pipelines add-status <id>`
- **Endpoint:** `POST /api/pipelines/pipelines/{id}/statuses`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Pipeline
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump pipelines add-status 2 --set name='Besichtigung'`

#### pipelines export

Pipeline als YAML exportieren

- **Aufruf:** `immojump pipelines export <id>`
- **Endpoint:** `GET /api/pipelines/pipelines/{id}/export`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Pipeline
- **Antwort:** möglicherweise kein JSON — wird roh nach stdout geschrieben.
- **Beispiel:** `immojump pipelines export 2 > ankauf.yaml`

#### pipelines import

Pipeline aus YAML importieren (nur Admins der Organisation)

- **Aufruf:** `immojump pipelines import`
- **Endpoint:** `POST /api/pipelines/pipelines/import`
- **Risk:** `write`
- **Flags:**
  - `--file <wert>` — YAML-Datei; ohne Angabe wird stdin gelesen
- **Body:** YAML aus `--file` oder stdin (Content-Type `application/x-yaml`), Organisation als Query-Parameter.
- **Beispiel:** `immojump pipelines import --file ankauf.yaml`

### statuses

Status (Phasen) einzeln bearbeiten

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `statuses list` | read | `GET /api/statuses/statuses` |
| `statuses update` | write | `PUT /api/statuses/statuses/{id}` |
| `statuses delete` | destructive | `DELETE /api/statuses/statuses/{id}` |
| `statuses swap` | write | `PUT /api/statuses/statuses/swap/{current-id}/{target-id}` |
| `statuses aliases` | read | `GET /api/statuses/statuses/{status-id}/inbound-aliases` |
| `statuses add-alias` | write | `POST /api/statuses/statuses/{status-id}/inbound-aliases` |

#### statuses list

Alle Phasen auflisten

- **Aufruf:** `immojump statuses list`
- **Endpoint:** `GET /api/statuses/statuses`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `lite` — true = ohne die Aktivitäts-Vorlagen jeder Phase (deutlich kleiner)
- **Beispiel:** `immojump statuses list -q lite=true --fields id,name`

#### statuses update

Phase ändern (pipeline_id nur innerhalb derselben Organisation und desselben Typs)

- **Aufruf:** `immojump statuses update <id>`
- **Endpoint:** `PUT /api/statuses/statuses/{id}`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Phase
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump statuses update 4 --set name='Geprüft'`

#### statuses delete

Phase löschen

- **Aufruf:** `immojump statuses delete <id>`
- **Endpoint:** `DELETE /api/statuses/statuses/{id}`
- **Risk:** `destructive`
- **Argumente:**
  - `id` — ID der Phase
- **Beispiel:** `immojump statuses delete 4`

#### statuses swap

Reihenfolge zweier Phasen tauschen

- **Aufruf:** `immojump statuses swap <current-id> <target-id>`
- **Endpoint:** `PUT /api/statuses/statuses/swap/{current-id}/{target-id}`
- **Risk:** `write`
- **Argumente:**
  - `current-id` — ID der Phase, die verschoben wird
  - `target-id` — ID der Phase, mit der getauscht wird
- **Flags:**
  - `--current-order <wert>` — (Pflicht) Neue Position der ersten Phase (Ganzzahl)
  - `--target-order <wert>` — (Pflicht) Neue Position der zweiten Phase (Ganzzahl)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump statuses swap 4 5 --current-order 1 --target-order 2`

#### statuses aliases

E-Mail-Aliase einer Phase

- **Aufruf:** `immojump statuses aliases <status-id>`
- **Endpoint:** `GET /api/statuses/statuses/{status-id}/inbound-aliases`
- **Risk:** `read`
- **Argumente:**
  - `status-id` — ID der Phase
- **Beispiel:** `immojump statuses aliases 4`

#### statuses add-alias

E-Mail-Alias zu einer Phase hinzufügen

- **Aufruf:** `immojump statuses add-alias <status-id>`
- **Endpoint:** `POST /api/statuses/statuses/{status-id}/inbound-aliases`
- **Risk:** `write`
- **Argumente:**
  - `status-id` — ID der Phase
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump statuses add-alias 4 --set alias=ankauf`

### templates

Aktivitäts-Vorlagen

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `templates list` | read | `GET /api/activity-templates/activity_templates` |
| `templates recurring` | read | `GET /api/activity-templates/activity_templates/recurring` |
| `templates by-status` | read | `GET /api/activity-templates/activity_templates/status/{status-id}` |
| `templates get` | read | `GET /api/activity-templates/activity_templates/{id}` |
| `templates create` | write | `POST /api/activity-templates/activity_templates` |
| `templates update` | write | `PUT /api/activity-templates/activity_templates/{id}` |
| `templates delete` | destructive | `DELETE /api/activity-templates/activity_templates/{id}` |
| `templates batch-move` | write | `POST /api/activity-templates/activity_templates/status/batch_move` |

#### templates list

Aktivitäts-Vorlagen auflisten

- **Aufruf:** `immojump templates list`
- **Endpoint:** `GET /api/activity-templates/activity_templates`
- **Risk:** `read`
- **Beispiel:** `immojump templates list`

#### templates recurring

Wiederkehrende Vorlagen auflisten

- **Aufruf:** `immojump templates recurring`
- **Endpoint:** `GET /api/activity-templates/activity_templates/recurring`
- **Risk:** `read`
- **Beispiel:** `immojump templates recurring`

#### templates by-status

Vorlagen einer Phase

- **Aufruf:** `immojump templates by-status <status-id>`
- **Endpoint:** `GET /api/activity-templates/activity_templates/status/{status-id}`
- **Risk:** `read`
- **Argumente:**
  - `status-id` — ID der Phase
- **Beispiel:** `immojump templates by-status 4`

#### templates get

Eine Vorlage laden

- **Aufruf:** `immojump templates get <id>`
- **Endpoint:** `GET /api/activity-templates/activity_templates/{id}`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Vorlage (UUID)
- **Beispiel:** `immojump templates get 3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83`

#### templates create

Vorlage anlegen

- **Aufruf:** `immojump templates create`
- **Endpoint:** `POST /api/activity-templates/activity_templates`
- **Risk:** `write`
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump templates create --set title='Exposé prüfen' --set type=SONSTIGES --set activity_status=Geplant --set priority=Mittel --set status_id=4`

#### templates update

Vorlage ändern

- **Aufruf:** `immojump templates update <id>`
- **Endpoint:** `PUT /api/activity-templates/activity_templates/{id}`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID der Vorlage (UUID)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump templates update 3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83 --set title='Exposé geprüft'`

#### templates delete

Vorlage löschen

- **Aufruf:** `immojump templates delete <id>`
- **Endpoint:** `DELETE /api/activity-templates/activity_templates/{id}`
- **Risk:** `destructive`
- **Argumente:**
  - `id` — ID der Vorlage (UUID)
- **Beispiel:** `immojump templates delete 3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83`

#### templates batch-move

Mehrere Vorlagen gesammelt in eine Phase verschieben

- **Aufruf:** `immojump templates batch-move`
- **Endpoint:** `POST /api/activity-templates/activity_templates/status/batch_move`
- **Risk:** `write`
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump templates batch-move --set target_status_id=5 --set 'template_ids=["3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83"]'`

### documents

Dokumente hochladen, analysieren, verwalten

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `documents list` | read | `GET /api/documents/documents` |
| `documents upload` | write | `POST /api/documents/documents/bulk-upload` |
| `documents rename` | write | `PUT /api/documents/documents/{id}/rename` |
| `documents set-unit` | write | `PUT /api/documents/documents/{id}/unit` |
| `documents delete` | destructive | `DELETE /api/documents/documents/{id}` |
| `documents publish` | external | `POST /api/documents/documents/{id}/publish` |
| `documents unpublish` | external | `POST /api/documents/documents/{id}/unpublish` |
| `documents analyze` | write | `POST /api/documents/documents/{id}/analyze` |
| `documents analyze-all` | write | `POST /api/documents/documents/{id}/analyze` |
| `documents analyze-details` | write | `POST /api/documents/documents/{id}/analyze/details` |
| `documents mark-reviewed` | write | `POST /api/documents/documents/{id}/mark-reviewed` |
| `documents analysis-results` | read | `GET /api/documents/analysis-results` |

#### documents list

Dokumente einer Immobilie auflisten (ohne extrahierter_text; den liefert nur das Einzeldokument)

- **Aufruf:** `immojump documents list`
- **Endpoint:** `GET /api/documents/documents`
- **Risk:** `read`
- **Flags:**
  - `--immobilie-id <wert>` — Pflicht für die Route: Dokumente dieser Immobilie (oder -q immobilien_id=…)
  - `--unit-id <wert>` — nur Dokumente, die dieser Einheit zugeordnet sind
  - `--category <wert>` — Dokumentart: expose, mieterliste, mietvertrag, energieausweis, grundbuch, grundriss, wohnflaechenberechnung, betriebskosten, teilungserklaerung, wirtschaftsplan, hausgeldabrechnung, weg_protokoll, baulasten, altlasten, bauunterlagen, versicherung, kaufvertrag, rechnung, finanzierung oder sonstiges
  - `--analysis-status <wert>` — Analyse-Status: not_started, queued, processing, completed oder failed
  - `--search <wert>` — Suche in Dateiname und Titel (Query-Parameter q)
  - `--limit <wert>` — Dokumente je Seite (1–500); damit kommt der Umschlag {items, total, limit, offset}
  - `--offset <wert>` — ab dieser Position (0-basiert); mit --all der Startpunkt
  - `--all` — alle Seiten holen (je 500, --limit ändert die Seitengröße) und als ein Array ausgeben
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `immobilien_id` — Pflicht — die Route listet immer die Dokumente genau einer Immobilie (Kurzform: --immobilie-id)
- **Beispiel:** `immojump documents list --immobilie-id 5 --analysis-status processing --limit 1 --fields total`

#### documents upload

Dateien oder ganze Ordner hochladen, in Stapeln, mit Bericht je Datei (eine einzelne Datei: Array wie bisher)

- **Aufruf:** `immojump documents upload <datei>...`
- **Endpoint:** `POST /api/documents/documents/bulk-upload`
- **Risk:** `write`
- **Argumente:**
  - `datei` (mehrfach) — Datei oder Ordner, beliebig viele
- **Flags:**
  - `--immobilie-id <wert>` — Dokumente dieser Immobilie zuordnen
  - `--unit-id <wert>` — Dokumente dieser Einheit zuordnen (braucht --immobilie-id, Einheit derselben Immobilie); tragen die Dokumente danach eine andere unit_id, endet der Aufruf mit Exit 1 (UNIT_ID_IGNORED); ein Duplikat bekommt keine Einheit (Exit 1, UNIT_ID_NOT_APPLIED mit dem passenden set-unit-Befehl)
  - `--category <wert>` — Dokumentart: expose, mieterliste, mietvertrag, energieausweis, grundbuch, grundriss, wohnflaechenberechnung, betriebskosten, teilungserklaerung, wirtschaftsplan, hausgeldabrechnung, weg_protokoll, baulasten, altlasten, bauunterlagen, versicherung, kaufvertrag, rechnung, finanzierung oder sonstiges (ohne Angabe erkennt die Analyse die Art; gilt nicht für ZIP-Archive)
  - `--allow-duplicate` — Upload auch bei erkanntem Duplikat erlauben
  - `--recursive` — Ordner samt Unterordnern hochladen (ohne: nur die Dateien direkt im Ordner)
  - `--report` — auch für eine einzelne Datei den Bericht ausgeben statt des Arrays des Backends
  - `--batch-files <wert>` — höchstens so viele Dateien je Request (Default 10)
  - `--batch-mb <wert>` — höchstens so viele MB je Request (Default 25; eine größere Datei geht allein)
  - `--max-file-mb <wert>` — Dateien über dieser Größe gar nicht senden, sondern unter failed (Default 250)
- **Body:** Multipart-Upload im Feld `files[]` (gestreamt, je Datei mit Content-Type aus der Endung), dazu `organisation_id` aus der Konfiguration und `report=true`.
- **Details:**
  - Eine einzelne Datei ohne --report: ein Request, Ausgabe wie bisher das Array des Backends (--fields id, .[0].id), Fehler mit ihrem Exit-Code. Scheitern Teile (etwa Mitglieder eines ZIP) oder sind leer, steht das als JSON auf stderr und der Aufruf endet mit Exit 1. Eine leere Datei geht gar nicht erst raus (Exit 1, UPLOAD_INCOMPLETE); ob ein Archiv leer ist, entscheidet das Backend.
  - Ordner, mehrere Dateien oder --report: Ausgabe {uploaded: [{id, dateiname, file}], duplicates: [...], failed: [{file, message}], empty: [...]} — file ist der lokale Pfad.
  - Exit 0 nur, wenn nichts fehlgeschlagen und nichts leer ist; sonst Exit 1, der Bericht steht trotzdem auf stdout. Duplikate sind kein Fehler.
  - Versteckte Dateien und Ordner (Punkt vorne), .DS_Store, Thumbs.db und desktop.ini bleiben weg — außer, sie sind ausdrücklich genannt.
  - Symbolische Links werden nie hochgeladen (im Ordner übersprungen, ausdrücklich genannt Exit 2). Beim Senden wird jede Datei innerhalb ihres Ordner-Arguments geöffnet (os.Root — kein Symlink und kein .. führt hinaus, auch kein nachträglich getauschter Unterordner) und geprüft (Lstat, Fstat, gleiche Datei); scheitert das, steht sie unter failed und der Rest des Stapels geht raus.
  - Dateien werden von der Platte gestreamt; Timeout je Stapel 300 s (OCR), --timeout ändert das.
  - file im Bericht kommt aus sourceFile (der gesendete Name; bei Archiven das Archiv — alle Mitglieder zeigen auf die ZIP-Datei, auch leere unter empty; jedes Archiv geht deshalb in einem eigenen Stapel). Gleichnamige Dateien landen deshalb nie im selben Stapel. Ohne sourceFile (ältere Instanz) ordnet ein Namensvergleich zu, mit einer Warnung auf stderr.
  - Scheitert ein Stapel nach dem Senden (5xx, Netzwerk, Timeout, unlesbare 2xx-Antwort), tragen seine Dateien unter failed may_exist: true — der Server kann sie gespeichert haben. Erneut ausführen ohne --allow-duplicate ist sicher: Gespeichertes kommt dann unter duplicates.
  - Uploads werden nie automatisch wiederholt. Erneut ausführen ist dank Duplikat-Erkennung sicher: Schon Hochgeladenes landet unter duplicates (nicht mit --allow-duplicate).
  - Nach 5xx oder Netzwerkfehler geht es mit dem nächsten Stapel weiter; jeder andere Fehler (z. B. 400 für eine fremde unit_id, 401, 403, 429) stoppt — mit dessen Exit-Code, der Bericht bleibt auf stdout.
- **Beispiel:** `immojump documents upload datenraum/RH-01 --recursive --immobilie-id 5`

#### documents rename

Dokument umbenennen

- **Aufruf:** `immojump documents rename <id>`
- **Endpoint:** `PUT /api/documents/documents/{id}/rename`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID des Dokuments
- **Flags:**
  - `--name <wert>` — (Pflicht) Neuer Dateiname
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump documents rename 11 --name 'Exposé Köln.pdf'`

#### documents set-unit

Dokument einer Einheit derselben Immobilie zuordnen (z. B. den Mietvertrag) oder die Zuordnung lösen

- **Aufruf:** `immojump documents set-unit <id>`
- **Endpoint:** `PUT /api/documents/documents/{id}/unit`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID des Dokuments
- **Flags:**
  - `--unit-id <wert>` — ID der Einheit (units list <immobilie-id>)
  - `--clear` — Zuordnung lösen (schickt unit_id: null)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump documents set-unit 11 --unit-id 3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83`

#### documents delete

Dokument löschen

- **Aufruf:** `immojump documents delete <id>`
- **Endpoint:** `DELETE /api/documents/documents/{id}`
- **Risk:** `destructive`
- **Argumente:**
  - `id` — ID des Dokuments
- **Beispiel:** `immojump documents delete 11`

#### documents publish

HTML-Dokument als oeffentliche Seite veroeffentlichen (dauerhaft ohne Anmeldung erreichbar)

- **Aufruf:** `immojump documents publish <id>`
- **Endpoint:** `POST /api/documents/documents/{id}/publish`
- **Risk:** `external`
- **Argumente:**
  - `id` — ID des HTML-Dokuments
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump documents publish 11`

#### documents unpublish

Veroeffentlichung eines HTML-Dokuments aufheben

- **Aufruf:** `immojump documents unpublish <id>`
- **Endpoint:** `POST /api/documents/documents/{id}/unpublish`
- **Risk:** `external`
- **Argumente:**
  - `id` — ID des HTML-Dokuments
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump documents unpublish 11`

#### documents analyze

KI-Analyse eines oder mehrerer Dokumente anstoßen (asynchron; Fortschritt über documents list --analysis-status)

- **Aufruf:** `immojump documents analyze <id>...`
- **Endpoint:** `POST /api/documents/documents/{id}/analyze`
- **Risk:** `write`
- **Argumente:**
  - `id` (mehrfach) — ID des Dokuments, mehrere möglich
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Details:**
  - Mit einer ID: die Antwort des Backends unverändert, Fehler mit ihrem Exit-Code.
  - Mit mehreren IDs: nacheinander, Ausgabe {queued: [ids], skipped: [{id, reason}], failed: [{id, status, message}]} wie bei analyze-all.
- **Beispiel:** `immojump documents analyze 11 12 13`

#### documents analyze-all

KI-Analyse für alle passenden Dokumente einer Immobilie anstoßen (Default: noch nicht analysierte)

- **Aufruf:** `immojump documents analyze-all`
- **Endpoint:** `POST /api/documents/documents/{id}/analyze`
- **Weitere Aufrufe:**
  - `GET /api/documents/documents?immobilien_id=…&analysis_status=… (alle Seiten)`
- **Risk:** `write`
- **Flags:**
  - `--immobilie-id <wert>` — (Pflicht) Dokumente dieser Immobilie
  - `--analysis-status <wert>` — Analyse-Status: not_started, queued, processing, completed oder failed (Default not_started)
  - `--category <wert>` — nur diese Dokumentart, z. B. mietvertrag
  - `--unit-id <wert>` — nur Dokumente dieser Einheit
- **Body:** je Dokument `{}` — die Auswahl kommt aus den Filter-Flags, nicht aus `--set`/`--body`.
- **Details:**
  - Ausgabe {listed, queued: [ids], skipped: [{id, reason}], failed: [{id, status, message}]}; Exit 0 nur ohne failed.
  - 409 (schon vorgemerkt) zählt als skipped. Bei 429 wartet der Befehl (Retry-After, höchstens 30 s je Pause, --retries); bleibt das Limit, endet er mit Exit 7, die übrigen Dokumente stehen mit reason rate_limited unter skipped.
  - Nach 5xx oder Netzwerkfehler wird NICHT wiederholt — die Analyse kann angekommen sein; das Dokument steht unter failed, sein Stand steht in documents list.
  - 401 und 402 (KI-Kontingent erschöpft) beenden den Lauf; andere Fehler betreffen nur das eine Dokument.
  - Erneut starten ist sicher: Default ist analysis_status=not_started, Vorgemerktes fällt heraus. Fortschritt: documents list --immobilie-id <id> --analysis-status processing --limit 1 --fields total (ebenso queued).
  - Kosten begrenzt das KI-Kontingent des Plans — jede Analyse zählt.
- **Beispiel:** `immojump documents analyze-all --immobilie-id 5 --category mietvertrag`

#### documents analyze-details

Detail-Analyse eines Dokuments starten

- **Aufruf:** `immojump documents analyze-details <id>`
- **Endpoint:** `POST /api/documents/documents/{id}/analyze/details`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID des Dokuments
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump documents analyze-details 11`

#### documents mark-reviewed

Analyse als geprüft markieren

- **Aufruf:** `immojump documents mark-reviewed <id>`
- **Endpoint:** `POST /api/documents/documents/{id}/mark-reviewed`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID des Dokuments
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump documents mark-reviewed 11`

#### documents analysis-results

Analyse-Ergebnisse abrufen

- **Aufruf:** `immojump documents analysis-results`
- **Endpoint:** `GET /api/documents/analysis-results`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `immobilien_id` — nur Ergebnisse zu dieser Immobilie
  - `document_id` — nur Ergebnisse zu diesem Dokument
  - `limit` — Anzahl der Ergebnisse (Default 50)
- **Beispiel:** `immojump documents analysis-results -q immobilien_id=5 -q limit=5`

### tags

Tags und ihre Zuordnung zu Objekten

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `tags list` | read | `GET /api/{org}/tags` |
| `tags create` | write | `POST /api/{org}/tags` |
| `tags update` | write | `PUT /api/{org}/tags/{tag-id}` |
| `tags delete` | destructive | `DELETE /api/tags/{tag-id}` |
| `tags of` | read | `GET /api/tags/{entity-type}/{entity-id}` |
| `tags set` | write | `PUT /api/tags/{entity-type}/{entity-id}` |

#### tags list

Tags der Organisation auflisten

- **Aufruf:** `immojump tags list`
- **Endpoint:** `GET /api/{org}/tags`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `for` — nur Tags dieser Objektart, z. B. contact oder immobilie
- **Beispiel:** `immojump tags list -q for=contact`

#### tags create

Tag anlegen

- **Aufruf:** `immojump tags create`
- **Endpoint:** `POST /api/{org}/tags`
- **Risk:** `write`
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump tags create --set name=Wichtig --set color='#ff0000'`

#### tags update

Tag ändern

- **Aufruf:** `immojump tags update <tag-id>`
- **Endpoint:** `PUT /api/{org}/tags/{tag-id}`
- **Risk:** `write`
- **Argumente:**
  - `tag-id` — ID des Tags
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump tags update 3 --set name='Sehr wichtig'`

#### tags delete

Tag löschen

- **Aufruf:** `immojump tags delete <tag-id>`
- **Endpoint:** `DELETE /api/tags/{tag-id}`
- **Risk:** `destructive`
- **Argumente:**
  - `tag-id` — ID des Tags
- **Beispiel:** `immojump tags delete 3`

#### tags of

Tags eines Objekts

- **Aufruf:** `immojump tags of <entity-type> <entity-id>`
- **Endpoint:** `GET /api/tags/{entity-type}/{entity-id}`
- **Risk:** `read`
- **Argumente:**
  - `entity-type` — Objektart, z. B. contact oder immobilie
  - `entity-id` — ID des Objekts
- **Beispiel:** `immojump tags of contact 42`

#### tags set

Tags eines Objekts ersetzen (Body ist ein JSON-Array von IDs)

- **Aufruf:** `immojump tags set <entity-type> <entity-id>`
- **Endpoint:** `PUT /api/tags/{entity-type}/{entity-id}`
- **Risk:** `write`
- **Argumente:**
  - `entity-type` — Objektart, z. B. contact oder immobilie
  - `entity-id` — ID des Objekts
- **Flags:**
  - `--tag-ids <wert>` — (Pflicht) Tag-IDs, kommagetrennt; leer entfernt alle Tags
- **Body:** rohes JSON-Array der Tag-IDs, gebaut aus `--tag-ids`.
- **Beispiel:** `immojump tags set contact 42 --tag-ids 3,7`

### fields

Benutzerdefinierte Felder: Definitionen je Modell (Werte je Einheit: units fields-get/fields-set)

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `fields list` | read | `GET /api/custom-fields/definitions` |
| `fields create` | write | `POST /api/custom-fields/definitions` |

#### fields list

Feld-Definitionen eines Modells auflisten (Antwort {definitions: [{id, name, type, config, hint, usage_count}]})

- **Aufruf:** `immojump fields list`
- **Endpoint:** `GET /api/custom-fields/definitions`
- **Risk:** `read`
- **Flags:**
  - `--model <wert>` — (Pflicht) Modell: unit, immobilie, contact, activity oder deal
- **Beispiel:** `immojump fields list --model unit --fields definitions.id,definitions.name,definitions.type`

#### fields create

Feld-Definition anlegen (nur Admins der Organisation; gleicher Name im Modell ergibt 409)

- **Aufruf:** `immojump fields create`
- **Endpoint:** `POST /api/custom-fields/definitions`
- **Risk:** `write`
- **Flags:**
  - `--model <wert>` — (Pflicht) Modell: unit, immobilie, contact, activity oder deal
  - `--name <wert>` — (Pflicht) Feldname, z. B. „Marktmiete“ — unter diesem Namen schreibt units fields-set
  - `--type <wert>` — (Pflicht) Feldtyp: text, richtext, number, boolean, date, time, dropdown oder relation
  - `--config <wert>` — Typ-Konfiguration als JSON, z. B. Optionen eines dropdown
  - `--hint <wert>` — Erklärung, die neben dem Feld steht
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump fields create --model unit --name Marktmiete --type number --hint '€/Monat laut Gutachten'`

### shares

Freigabe-Links für Immobilien, Dokumente und Bilder

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `shares list` | read | `GET /api/share-links` |
| `shares create` | external | `POST /api/share-links` |
| `shares update` | external | `PATCH /api/share-links/{id}` |
| `shares revoke` | write | `DELETE /api/share-links/{id}` |

#### shares list

Freigabe-Links auflisten

- **Aufruf:** `immojump shares list`
- **Endpoint:** `GET /api/share-links`
- **Risk:** `read`
- **Flags:**
  - `--entity-type <wert>` — Nach Objektart filtern: immobilie, dokument oder bild
  - `--entity-id <wert>` — Nach Objekt-ID filtern
- **Beispiel:** `immojump shares list --entity-type immobilie --entity-id 5`

#### shares create

Freigabe-Link erzeugen (Inhalte werden nach außen sichtbar)

- **Aufruf:** `immojump shares create`
- **Endpoint:** `POST /api/share-links`
- **Risk:** `external`
- **Flags:**
  - `--immobilie <wert>` — Immobilie freigeben (wiederholbar)
  - `--dokument <wert>` — Dokument freigeben (wiederholbar)
  - `--bild <wert>` — Bild freigeben (wiederholbar)
  - `--title <wert>` — Titel der Freigabe
  - `--note <wert>` — Nachricht an den Empfänger
  - `--expires-at <wert>` — Ablauf als YYYY-MM-DD (= Tagesende) oder vollständiger ISO-Zeitstempel
  - `--password <wert>` — Passwortschutz setzen (mindestens 4 Zeichen)
  - `--recipient-email <wert>` — E-Mail-Adresse des Empfängers
  - `--send-email` — Link direkt per E-Mail verschicken
  - `--include-password-in-email` — Passwort mit in die E-Mail schreiben (nur auf Wunsch)
  - `--show-key-facts` — Eckdaten der Immobilie mit anzeigen
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump shares create --immobilie 5 --dokument 11 --title 'Finanzierung' --password bank2026 --expires-at 2026-09-30`

#### shares update

Freigabe-Link ändern (nur gesetzte Flags werden geschickt)

- **Aufruf:** `immojump shares update <id>`
- **Endpoint:** `PATCH /api/share-links/{id}`
- **Risk:** `external`
- **Argumente:**
  - `id` — ID des Freigabe-Links
- **Flags:**
  - `--title <wert>` — Titel ändern
  - `--note <wert>` — Nachricht ändern (leerer String löscht sie)
  - `--expires-at <wert>` — Ablauf als YYYY-MM-DD (= Tagesende) oder vollständiger ISO-Zeitstempel
  - `--password <wert>` — Neues Passwort setzen (mindestens 4 Zeichen)
  - `--remove-password` — Passwortschutz entfernen (schickt password: null)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump shares update 7 --expires-at 2026-12-31`

#### shares revoke

Freigabe-Link widerrufen (der sichere Ausweg, deshalb nur write)

- **Aufruf:** `immojump shares revoke <id>`
- **Endpoint:** `DELETE /api/share-links/{id}`
- **Risk:** `write`
- **Argumente:**
  - `id` — ID des Freigabe-Links
- **Beispiel:** `immojump shares revoke 7`

### email

Postfach: Nachrichten lesen, sortieren und versenden

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `email list` | read | `GET /api/email-messages` |
| `email get` | read | `GET /api/email-messages/{id}` |
| `email thread` | read | `GET /api/email-messages/threads/{thread-id}` |
| `email search` | read | `GET /api/email-messages/search` |
| `email folders` | read | `GET /api/email-messages/folders` |
| `email for-immobilie` | read | `GET /api/email-messages/immobilie/{immobilie-id}` |
| `email for-contact` | read | `GET /api/email-messages/contact/{contact-id}` |
| `email outbox` | read | `GET /api/email-messages/outbox` |
| `email outbox-stats` | read | `GET /api/email-messages/outbox/stats` |
| `email accounts` | read | `GET /api/org/email-accounts` |
| `email signatures` | read | `GET /api/org/email-signatures` |
| `email mark-read` | write | `POST /api/email-messages/mark-read` |
| `email mark-starred` | write | `POST /api/email-messages/mark-starred` |
| `email archive` | write | `POST /api/email-messages/archive` |
| `email trash` | write | `POST /api/email-messages/trash` |
| `email move` | write | `POST /api/email-messages/move` |
| `email sync` | write | `POST /api/email-messages/sync` |
| `email outbox-retry` | write | `POST /api/email-messages/outbox/retry` |
| `email folder-create` | write | `POST /api/email-messages/folders` |
| `email folder-rename` | write | `POST /api/email-messages/folders/rename` |
| `email folder-delete` | destructive | `POST /api/email-messages/folders/delete` |
| `email send` | external | `POST /api/org/email-accounts/{account-id}/send` |

#### email list

Nachrichten im Postfach auflisten

- **Aufruf:** `immojump email list`
- **Endpoint:** `GET /api/email-messages`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `account_id` — nur dieses Postfach (IDs liefert `email accounts`)
  - `folder` — Ordner, Default INBOX; virtuell auch SENT, STARRED, ARCHIVE, TRASH, DRAFTS
  - `is_read` — true = nur gelesene, false = nur ungelesene
  - `is_starred` — true = nur markierte
  - `q` — Freitext über Betreff, Absender und Text
  - `page` — Seite (ab 1)
  - `per_page` — Treffer pro Seite (Default 50, max. 200)
- **Beispiel:** `immojump email list -q is_read=false --fields items.id,items.subject,items.from_email`

#### email get

Eine Nachricht mit vollem Text laden — ändert den Gelesen-Status nicht (dafür `email mark-read`)

- **Aufruf:** `immojump email get <id>`
- **Endpoint:** `GET /api/email-messages/{id}`
- **Risk:** `read`
- **Argumente:**
  - `id` — ID der Nachricht
- **Beispiel:** `immojump email get 3f2a…`

#### email thread

Einen Thread mit allen Nachrichten laden

- **Aufruf:** `immojump email thread <thread-id>`
- **Endpoint:** `GET /api/email-messages/threads/{thread-id}`
- **Risk:** `read`
- **Argumente:**
  - `thread-id` — ID des Threads
- **Beispiel:** `immojump email thread 9c11…`

#### email search

Nachrichten über alle Ordner durchsuchen

- **Aufruf:** `immojump email search`
- **Endpoint:** `GET /api/email-messages/search`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `q` — Suchbegriff; ohne ihn antwortet die Route mit einer leeren Liste
  - `page` — Seite (ab 1)
  - `per_page` — Treffer pro Seite (Default 50, max. 200)
- **Beispiel:** `immojump email search -q q=Notartermin --fields items.id,items.subject`

#### email folders

Ordner des Postfachs auflisten

- **Aufruf:** `immojump email folders`
- **Endpoint:** `GET /api/email-messages/folders`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `account_id` — nur die Ordner dieses Postfachs
- **Beispiel:** `immojump email folders`

#### email for-immobilie

Nachrichten aller Kontakte, die an einer Immobilie hängen

- **Aufruf:** `immojump email for-immobilie <immobilie-id>`
- **Endpoint:** `GET /api/email-messages/immobilie/{immobilie-id}`
- **Risk:** `read`
- **Argumente:**
  - `immobilie-id` — ID der Immobilie
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `page` — Seite (ab 1)
  - `per_page` — Treffer pro Seite (Default 50, max. 200)
- **Beispiel:** `immojump email for-immobilie 5`

#### email for-contact

Nachrichten eines Kontakts

- **Aufruf:** `immojump email for-contact <contact-id>`
- **Endpoint:** `GET /api/email-messages/contact/{contact-id}`
- **Risk:** `read`
- **Argumente:**
  - `contact-id` — ID des Kontakts
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `page` — Seite (ab 1)
  - `per_page` — Treffer pro Seite (Default 20, max. 100)
- **Beispiel:** `immojump email for-contact 42`

#### email outbox

Warteschlange der noch nicht zum IMAP-Server gespiegelten Änderungen

- **Aufruf:** `immojump email outbox`
- **Endpoint:** `GET /api/email-messages/outbox`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `status` — PENDING, IN_PROGRESS, COMPLETED oder FAILED (exakt so geschrieben)
  - `limit` — Anzahl Einträge (Default 50, max. 500)
- **Beispiel:** `immojump email outbox -q status=FAILED`

#### email outbox-stats

Zählstand der Warteschlange (offen, fehlgeschlagen, erledigt)

- **Aufruf:** `immojump email outbox-stats`
- **Endpoint:** `GET /api/email-messages/outbox/stats`
- **Risk:** `read`
- **Beispiel:** `immojump email outbox-stats`

#### email accounts

Postfächer der Organisation auflisten — liefert die account-id für `email send`

- **Aufruf:** `immojump email accounts`
- **Endpoint:** `GET /api/org/email-accounts`
- **Risk:** `read`
- **Beispiel:** `immojump email accounts --fields items.id,items.email`

#### email signatures

Signaturen der Organisation — liefert die ID für `email send --signature-id`

- **Aufruf:** `immojump email signatures`
- **Endpoint:** `GET /api/org/email-signatures`
- **Risk:** `read`
- **Beispiel:** `immojump email signatures --fields id,name`

#### email mark-read

Nachrichten als gelesen markieren (--is-read=false setzt sie zurück)

- **Aufruf:** `immojump email mark-read`
- **Endpoint:** `POST /api/email-messages/mark-read`
- **Risk:** `write`
- **Flags:**
  - `--message-ids <wert>` — (Pflicht) IDs der Nachrichten, kommagetrennt oder wiederholt
  - `--is-read` — `--is-read=false` setzt wieder auf ungelesen (Default true)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email mark-read --message-ids 3f2a…,9c11…`

#### email mark-starred

Nachrichten markieren (--is-starred=false nimmt die Markierung weg)

- **Aufruf:** `immojump email mark-starred`
- **Endpoint:** `POST /api/email-messages/mark-starred`
- **Risk:** `write`
- **Flags:**
  - `--message-ids <wert>` — (Pflicht) IDs der Nachrichten, kommagetrennt oder wiederholt
  - `--is-starred` — `--is-starred=false` entfernt die Markierung (Default true)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email mark-starred --message-ids 3f2a…`

#### email archive

Nachrichten archivieren

- **Aufruf:** `immojump email archive`
- **Endpoint:** `POST /api/email-messages/archive`
- **Risk:** `write`
- **Flags:**
  - `--message-ids <wert>` — (Pflicht) IDs der Nachrichten, kommagetrennt oder wiederholt
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email archive --message-ids 3f2a…`

#### email trash

Nachrichten in den Papierkorb legen (umkehrbar über `email move`)

- **Aufruf:** `immojump email trash`
- **Endpoint:** `POST /api/email-messages/trash`
- **Risk:** `write`
- **Flags:**
  - `--message-ids <wert>` — (Pflicht) IDs der Nachrichten, kommagetrennt oder wiederholt
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email trash --message-ids 3f2a…`

#### email move

Nachrichten in einen anderen Ordner verschieben

- **Aufruf:** `immojump email move`
- **Endpoint:** `POST /api/email-messages/move`
- **Risk:** `write`
- **Flags:**
  - `--message-ids <wert>` — (Pflicht) IDs der Nachrichten, kommagetrennt oder wiederholt
  - `--folder <wert>` — (Pflicht) Zielordner, Default INBOX; SENT/STARRED/ARCHIVE/TRASH/DRAFTS sind virtuell und bleiben lokal
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email move --message-ids 3f2a… --folder Notar`

#### email sync

IMAP-Abgleich anstoßen (Backend-Limit: 10 Aufrufe pro Stunde)

- **Aufruf:** `immojump email sync`
- **Endpoint:** `POST /api/email-messages/sync`
- **Risk:** `write`
- **Flags:**
  - `--account-id <wert>` — nur dieses Postfach; ohne Angabe alle der Organisation
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email sync`

#### email outbox-retry

Fehlgeschlagene Einträge der Warteschlange erneut versuchen

- **Aufruf:** `immojump email outbox-retry`
- **Endpoint:** `POST /api/email-messages/outbox/retry`
- **Risk:** `write`
- **Flags:**
  - `--entry-ids <wert>` — IDs aus `email outbox`; ohne Angabe alle fehlgeschlagenen
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email outbox-retry`

#### email folder-create

Ordner anlegen

- **Aufruf:** `immojump email folder-create`
- **Endpoint:** `POST /api/email-messages/folders`
- **Risk:** `write`
- **Flags:**
  - `--name <wert>` — (Pflicht) Name des Ordners; ohne / \ < > " und nicht mit Punkt beginnend oder endend
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email folder-create --name Notar`

#### email folder-rename

Ordner umbenennen

- **Aufruf:** `immojump email folder-rename`
- **Endpoint:** `POST /api/email-messages/folders/rename`
- **Risk:** `write`
- **Flags:**
  - `--old-name <wert>` — (Pflicht) bisheriger Name
  - `--new-name <wert>` — (Pflicht) neuer Name
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email folder-rename --old-name Notar --new-name Notartermine`

#### email folder-delete

Ordner löschen

- **Aufruf:** `immojump email folder-delete`
- **Endpoint:** `POST /api/email-messages/folders/delete`
- **Risk:** `destructive`
- **Flags:**
  - `--name <wert>` — (Pflicht) Name des Ordners
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email folder-delete --name Notar`

#### email send

E-Mail über ein Postfach der Organisation versenden

- **Aufruf:** `immojump email send <account-id>`
- **Endpoint:** `POST /api/org/email-accounts/{account-id}/send`
- **Risk:** `external`
- **Argumente:**
  - `account-id` — ID des Postfachs (aus `email accounts`)
- **Flags:**
  - `--to <wert>` — (Pflicht) Empfänger, kommagetrennt oder wiederholt
  - `--cc <wert>` — Kopie, kommagetrennt oder wiederholt
  - `--bcc <wert>` — Blindkopie, kommagetrennt oder wiederholt
  - `--subject <wert>` — Betreff
  - `--html <wert>` — Inhalt als HTML
  - `--signature-id <wert>` — Signatur anhängen (IDs aus `email signatures`)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump email send 7b1c… --to kunde@example.com --subject "Exposé" --html "<p>Anbei.</p>"`

### feed

Organisations-Feed: Beiträge, Kommentare, Channels

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `feed list` | read | `GET /api/organisation-feed` |
| `feed by-context` | read | `GET /api/organisation-feed/by-context` |
| `feed comments` | read | `GET /api/organisation-feed/{event-id}/comments` |
| `feed channels` | read | `GET /api/organisation-feed/channels` |
| `feed attachments` | read | `GET /api/organisation-feed/attachments` |
| `feed mentions` | read | `GET /api/bots/me/mentions` |
| `feed post` | external | `POST /api/organisation-feed/post` |
| `feed comment` | external | `POST /api/organisation-feed/{event-id}/comments` |
| `feed comment-object` | external | `POST /api/organisation-feed/comment-object` |
| `feed react` | write | `POST /api/organisation-feed/{event-id}/reactions` |
| `feed seen` | write | `POST /api/organisation-feed/{event-id}/seen` |
| `feed edit` | write | `PATCH /api/organisation-feed/{event-id}` |
| `feed comment-edit` | write | `PATCH /api/organisation-feed/comments/{comment-id}` |
| `feed comment-delete` | destructive | `DELETE /api/organisation-feed/comments/{comment-id}` |
| `feed channel-create` | write | `POST /api/organisation-feed/channels` |
| `feed channel-rename` | write | `PATCH /api/organisation-feed/channels/{channel-id}` |
| `feed channel-delete` | destructive | `DELETE /api/organisation-feed/channels/{channel-id}` |

#### feed list

Beiträge im Organisations-Feed lesen

- **Aufruf:** `immojump feed list`
- **Endpoint:** `GET /api/organisation-feed`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `channel_id` — nur dieser Channel (IDs liefert `feed channels`)
  - `limit` — Beiträge pro Seite (Default 20)
  - `cursor` — nextCursor der vorherigen Antwort — für die nächste Seite
- **Beispiel:** `immojump feed list -q limit=10 --fields items.id,items.title,items.message`

#### feed by-context

Beiträge zu einem Objekt (Immobilie, Kontakt …)

- **Aufruf:** `immojump feed by-context`
- **Endpoint:** `GET /api/organisation-feed/by-context`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `type` — Objektart, z. B. immobilie oder contact (Pflicht)
  - `id` — ID des Objekts als UUID (Pflicht); etwas anderes gibt 400
  - `limit` — Beiträge pro Seite (Default 20)
  - `cursor` — nextCursor der vorherigen Antwort
- **Beispiel:** `immojump feed by-context -q type=immobilie -q id=<uuid>`

#### feed comments

Kommentare eines Beitrags lesen

- **Aufruf:** `immojump feed comments <event-id>`
- **Endpoint:** `GET /api/organisation-feed/{event-id}/comments`
- **Risk:** `read`
- **Argumente:**
  - `event-id` — ID des Beitrags
- **Beispiel:** `immojump feed comments <uuid>`

#### feed channels

Channels der Organisation samt ungelesener Anzahl

- **Aufruf:** `immojump feed channels`
- **Endpoint:** `GET /api/organisation-feed/channels`
- **Risk:** `read`
- **Beispiel:** `immojump feed channels --fields id,name,unread_count`

#### feed attachments

Anhänge eines Beitrags oder Kommentars

- **Aufruf:** `immojump feed attachments`
- **Endpoint:** `GET /api/organisation-feed/attachments`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `event_id` — Anhänge dieses Beitrags
  - `comment_id` — Anhänge dieses Kommentars; zusammen mit event_id gibt es 400
- **Beispiel:** `immojump feed attachments -q event_id=<uuid>`

#### feed mentions

Erwähnungen des eigenen Bots abholen (nur mit Bot-Token; Menschen erhalten 403)

- **Aufruf:** `immojump feed mentions`
- **Endpoint:** `GET /api/bots/me/mentions`
- **Risk:** `read`
- **Bekannte Query-Parameter** (per `-q key=value`):
  - `since` — ISO-8601-Zeitstempel, exklusiv: created_at der zuletzt verarbeiteten Erwähnung. Ohne ihn kommt die älteste Seite
  - `limit` — Erwähnungen pro Abruf
- **Beispiel:** `immojump feed mentions -q since=2026-09-01T10:00:00Z`

#### feed post

Beitrag in den Feed schreiben — ein @nickname darin benachrichtigt die Person per Mitteilung und E-Mail

- **Aufruf:** `immojump feed post`
- **Endpoint:** `POST /api/organisation-feed/post`
- **Risk:** `external`
- **Flags:**
  - `--message <wert>` — (Pflicht) Inhalt (HTML erlaubt); @nickname erwähnt eine Person
  - `--title <wert>` — Überschrift
  - `--channel-id <wert>` — Channel, in den der Beitrag gehört (aus `feed channels`)
  - `--context-type <wert>` — Objektart, an der der Beitrag hängt, z. B. immobilie
  - `--context-id <wert>` — ID des Objekts
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump feed post --channel-id <uuid> --message "@chris Kaufpreise sind nachgetragen."`

#### feed comment

Auf einen Beitrag antworten — ein @nickname darin benachrichtigt die Person

- **Aufruf:** `immojump feed comment <event-id>`
- **Endpoint:** `POST /api/organisation-feed/{event-id}/comments`
- **Risk:** `external`
- **Argumente:**
  - `event-id` — ID des Beitrags (für Bots: feed_event_id aus `feed mentions`)
- **Flags:**
  - `--message <wert>` — (Pflicht) Inhalt der Antwort (HTML erlaubt)
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump feed comment <uuid> --message "Erledigt."`

#### feed comment-object

Beitrag direkt an ein Objekt hängen — ein @nickname darin benachrichtigt die Person

- **Aufruf:** `immojump feed comment-object`
- **Endpoint:** `POST /api/organisation-feed/comment-object`
- **Risk:** `external`
- **Flags:**
  - `--context-type <wert>` — (Pflicht) Objektart, z. B. immobilie oder contact
  - `--context-id <wert>` — (Pflicht) ID des Objekts
  - `--message <wert>` — (Pflicht) Inhalt (HTML erlaubt)
  - `--title <wert>` — Überschrift
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump feed comment-object --context-type immobilie --context-id <uuid> --message "Notiz"`

#### feed react

Reaktion auf einen Beitrag setzen oder wegnehmen (schaltet um)

- **Aufruf:** `immojump feed react <event-id>`
- **Endpoint:** `POST /api/organisation-feed/{event-id}/reactions`
- **Risk:** `write`
- **Argumente:**
  - `event-id` — ID des Beitrags
- **Flags:**
  - `--emoji <wert>` — (Pflicht) Emoji, z. B. 👍
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump feed react <uuid> --emoji 👍`

#### feed seen

Beitrag als gelesen markieren

- **Aufruf:** `immojump feed seen <event-id>`
- **Endpoint:** `POST /api/organisation-feed/{event-id}/seen`
- **Risk:** `write`
- **Argumente:**
  - `event-id` — ID des Beitrags
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump feed seen <uuid>`

#### feed edit

Eigenen Beitrag ändern

- **Aufruf:** `immojump feed edit <event-id>`
- **Endpoint:** `PATCH /api/organisation-feed/{event-id}`
- **Risk:** `write`
- **Argumente:**
  - `event-id` — ID des Beitrags
- **Flags:**
  - `--message <wert>` — neuer Inhalt
  - `--title <wert>` — neue Überschrift
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump feed edit <uuid> --message "korrigiert"`

#### feed comment-edit

Eigenen Kommentar ändern

- **Aufruf:** `immojump feed comment-edit <comment-id>`
- **Endpoint:** `PATCH /api/organisation-feed/comments/{comment-id}`
- **Risk:** `write`
- **Argumente:**
  - `comment-id` — ID des Kommentars
- **Flags:**
  - `--message <wert>` — (Pflicht) neuer Inhalt
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump feed comment-edit <uuid> --message "Tippfehler behoben"`

#### feed comment-delete

Eigenen Kommentar löschen

- **Aufruf:** `immojump feed comment-delete <comment-id>`
- **Endpoint:** `DELETE /api/organisation-feed/comments/{comment-id}`
- **Risk:** `destructive`
- **Argumente:**
  - `comment-id` — ID des Kommentars
- **Beispiel:** `immojump feed comment-delete <uuid>`

#### feed channel-create

Channel anlegen

- **Aufruf:** `immojump feed channel-create`
- **Endpoint:** `POST /api/organisation-feed/channels`
- **Risk:** `write`
- **Flags:**
  - `--name <wert>` — (Pflicht) Name des Channels
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump feed channel-create --name Ankauf`

#### feed channel-rename

Channel umbenennen

- **Aufruf:** `immojump feed channel-rename <channel-id>`
- **Endpoint:** `PATCH /api/organisation-feed/channels/{channel-id}`
- **Risk:** `write`
- **Argumente:**
  - `channel-id` — ID des Channels
- **Flags:**
  - `--name <wert>` — (Pflicht) neuer Name
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump feed channel-rename <uuid> --name "Ankauf 2026"`

#### feed channel-delete

Channel löschen

- **Aufruf:** `immojump feed channel-delete <channel-id>`
- **Endpoint:** `DELETE /api/organisation-feed/channels/{channel-id}`
- **Risk:** `destructive`
- **Argumente:**
  - `channel-id` — ID des Channels
- **Beispiel:** `immojump feed channel-delete <uuid>`

### notifications

Eigene Benachrichtigungen

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `notifications list` | read | `GET /api/notifications` |
| `notifications read-all` | write | `POST /api/notifications/read-all` |

#### notifications list

Eigene Benachrichtigungen (Erwähnungen, Einladungen) — immer aus der im Profil gesetzten Organisation, --org greift hier nicht

- **Aufruf:** `immojump notifications list`
- **Endpoint:** `GET /api/notifications`
- **Risk:** `read`
- **Beispiel:** `immojump notifications list --fields notifications.headline,notifications.url`

#### notifications read-all

Alle eigenen Benachrichtigungen als gelesen markieren

- **Aufruf:** `immojump notifications read-all`
- **Endpoint:** `POST /api/notifications/read-all`
- **Risk:** `write`
- **Body:** `--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar).
- **Beispiel:** `immojump notifications read-all`

### api

Beliebigen /api/-Pfad aufrufen (Escape-Hatch)

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `api` | dynamic | `<METHOD> <pfad>` |

#### api

Beliebigen /api/-Pfad aufrufen (Escape-Hatch); das Risk-Level entsteht pro Aufruf

- **Aufruf:** `immojump api <method> <pfad>`
- **Endpoint:** `<METHOD> <pfad>`
- **Risk:** `dynamic`
  - Risk kommt aus dem passenden Registry-Befehl (Methode + Pfad); ohne Treffer konservativ nach Methode: GET/HEAD = read, DELETE = destructive, alles andere = external.
- **Argumente:**
  - `method` — HTTP-Methode, z. B. GET oder POST
  - `pfad` — Pfad ab /api/, z. B. /api/deals
- **Beispiel:** `immojump api GET /api/deals -q organisation_id=<org-id> -q status_ids=7`

### docs

Markdown-Referenz ausgeben — komplett oder für eine Ressource/einen Befehl

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `docs` | read | `lokal` |

#### docs

Markdown-Referenz nach stdout schreiben — komplett oder als Ausschnitt

- **Aufruf:** `immojump docs [resource] [verb]`
- **Endpoint:** `lokal`
- **Risk:** `read`
- **Argumente:**
  - `resource` (optional) — Nur diese Ressource ausgeben
  - `verb` (optional) — Nur diesen Befehl ausgeben
- **Beispiel:** `immojump docs shares create`

### schema

Befehls-Schema als JSON ausgeben — komplett oder als Ausschnitt

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `schema` | read | `lokal` |

#### schema

Befehls-Schema als JSON (Risk, Args, Flags, Exit-Codes)

- **Aufruf:** `immojump schema [resource] [verb]`
- **Endpoint:** `lokal`
- **Risk:** `read`
- **Argumente:**
  - `resource` (optional) — Nur diese Ressource ausgeben
  - `verb` (optional) — Nur diesen Befehl ausgeben
- **Beispiel:** `immojump schema shares create`

### version

Version ausgeben

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `version` | read | `lokal` |

#### version

Version des CLI ausgeben

- **Aufruf:** `immojump version`
- **Endpoint:** `lokal`
- **Risk:** `read`
- **Beispiel:** `immojump version`

### update

CLI auf die neueste Version aktualisieren

| Befehl | Risk | Endpoint |
| --- | --- | --- |
| `update` | write | `lokal` |

#### update

CLI auf die neueste Version aktualisieren (Prüfsumme wird geprüft); --check sieht nur nach

- **Aufruf:** `immojump update`
- **Endpoint:** `lokal`
- **Risk:** `write`
- **Flags:**
  - `--check` — Nur nachsehen, ob es eine neuere Version gibt — nichts installieren (Risk read)
- **Beispiel:** `immojump update --check`
