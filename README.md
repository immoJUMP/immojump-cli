# immojump-cli

Ein Kommandozeilen-Client für die [immoJUMP](https://immojump.de)-API — eine
statische Go-Binary ohne Laufzeit-Abhängigkeiten, gebaut für Agenten (OpenClaw,
Claude Code, Codex) und für Menschen, die schnell etwas nachsehen wollen.

Das CLI ist bewusst **thin**: Alle Business-Regeln liegen im immoJUMP-Backend.
Dieses Repo kapselt nur den HTTP-Zugriff auf bestehende Endpoints, hält keine
eigenen Daten und dupliziert keine Logik.

## Warum ein CLI, wenn es den MCP-Server schon gibt?

`mcp-immojump` lädt beim Verbinden 87 Tool-Schemas in den Kontext des Agenten —
bevor überhaupt eine Frage gestellt wurde. Ein CLI kostet **null Kontext bis zum
ersten Aufruf**: Der Agent entdeckt Befehle progressiv und bezahlt nur das, was
er wirklich braucht.

```bash
immojump --help                 # 19 Ressourcen, eine Bildschirmseite
immojump shares --help          # die vier Befehle dieser Ressource
immojump shares create --help   # Argumente, Flags, Risk-Level, Beispiel
immojump schema shares create   # dasselbe als JSON für Tooling
immojump docs shares create     # dasselbe als Markdown-Ausschnitt
```

`schema` und `docs` nehmen beide `[ressource [befehl]]`. Ohne Angabe kommt der
komplette Dump (51 KB bzw. 63 KB), mit Angabe der Ausschnitt (~2 KB) — deshalb
weisen beide auf stderr auf die gezielte Form hin.

Beide Wege bleiben gültig: Der MCP-Server ist die richtige Wahl, wenn ein Agent
dauerhaft mit immoJUMP arbeitet und Tool-Calls braucht. Das CLI ist die richtige
Wahl in Shell-Umgebungen, Skripten, CI und überall dort, wo Kontext teuer ist.

## Installation

Ein Befehl, kein Go nötig:

```bash
curl -fsSL https://raw.githubusercontent.com/immoJUMP/immojump-cli/main/install.sh | sh
```

Das Skript erkennt System und Architektur, lädt das passende Binary vom
GitHub-Release, **prüft die Checksumme** und legt es nach `/usr/local/bin`
(bzw. `~/.local/bin`, wenn dort kein Schreibrecht besteht). Derselbe Befehl
aktualisiert eine vorhandene Installation.

Zwei Schalter, damit es sich in Dockerfiles und Agent-Container einbauen lässt:

```bash
# Feste Version statt "latest" — für reproduzierbare Builds
curl -fsSL .../install.sh | IMMOJUMP_VERSION=v0.3.0 sh

# Eigenes Zielverzeichnis, ohne sudo
curl -fsSL .../install.sh | IMMOJUMP_INSTALL_DIR=$HOME/bin sh
```

### Ohne Skript: direkter Download

Die Release-URLs sind stabil und brauchen keine Anmeldung — praktisch für
`Dockerfile`, `Makefile` oder ein Ansible-Playbook:

```
https://github.com/immoJUMP/immojump-cli/releases/latest/download/immojump-linux-amd64
https://github.com/immoJUMP/immojump-cli/releases/latest/download/immojump-linux-arm64
https://github.com/immoJUMP/immojump-cli/releases/latest/download/immojump-darwin-arm64
https://github.com/immoJUMP/immojump-cli/releases/latest/download/immojump-darwin-amd64
https://github.com/immoJUMP/immojump-cli/releases/latest/download/immojump-windows-amd64.exe
https://github.com/immoJUMP/immojump-cli/releases/latest/download/immojump-windows-arm64.exe
```

Für eine feste Version `latest/download` durch `download/v0.3.0` ersetzen. Die
Checksummen liegen als `SHA256SUMS.txt` am selben Release.

```dockerfile
ARG IMMOJUMP_VERSION=v0.3.0
RUN curl -fsSL -o /usr/local/bin/immojump \
      "https://github.com/immoJUMP/immojump-cli/releases/download/${IMMOJUMP_VERSION}/immojump-linux-amd64" \
 && chmod +x /usr/local/bin/immojump
```

### Windows

`install.sh` ist für Linux und macOS. Unter Windows in PowerShell:

```powershell
$ziel = "$env:LOCALAPPDATA\Programs\immojump"
New-Item -ItemType Directory -Force $ziel | Out-Null
Invoke-WebRequest -OutFile "$ziel\immojump.exe" `
  https://github.com/immoJUMP/immojump-cli/releases/latest/download/immojump-windows-amd64.exe

# Einmalig auf den PATH (danach ein neues Terminal öffnen)
$pfad = [Environment]::GetEnvironmentVariable("Path", "User")
if ($pfad -notlike "*$ziel*") { [Environment]::SetEnvironmentVariable("Path", "$pfad;$ziel", "User") }
```

Auf ARM-Geräten (z. B. Surface Pro X) `immojump-windows-arm64.exe` laden.
Derselbe Download aktualisiert eine vorhandene Installation. Die Prüfsumme
steht in `SHA256SUMS.txt` am Release; vergleichen mit
`Get-FileHash "$ziel\immojump.exe"`.

Die Konfiguration liegt unter `%USERPROFILE%\.config\immojump\config.json` —
PowerShell, cmd und Git Bash teilen sich dieselbe Datei.

### Aktualisieren

```bash
immojump update          # neueste Version laden, Prüfsumme prüfen, Binary ersetzen
immojump update --check  # nur nachsehen
```

`update` fragt nicht nach und ersetzt das laufende Binary atomar; ohne
passende Prüfsumme im Release wird nichts installiert. Liegt das Binary in
`/usr/local/bin`, braucht es `sudo immojump update`. Unter `--readonly` ist
`update` gesperrt, `--check` nicht.

Woran man merkt, dass es Zeit ist:

- **Am Terminal** steht höchstens einmal am Tag ein Hinweis auf stderr, wenn
  es eine neuere Version gibt. Agenten, Skripte und CI (stderr kein Terminal
  oder `CI` gesetzt) sehen ihn nicht; abschalten mit
  `IMMOJUMP_NO_UPDATE_CHECK=1`.
- **Überall**, auch im Agenten: Meldet der Server eine Mindestversion über der
  installierten, trägt jeder Aufruf eine Warnzeile mit `installed`, `minimum`
  und `update_command`. Dann ist das Update fällig, weil sich der API-Vertrag
  geändert hat.

### Aus dem Quellcode

```bash
go install github.com/immoJUMP/immojump-cli/cmd/immojump@latest
```

Oder im Klon `make install` (nach `$GOBIN` bzw. `$GOPATH/bin`).
`make release-build` baut alle sechs Binaries (Linux, macOS, Windows) nach `dist/`.

## Schnellstart

Der kürzeste Weg — `auth login` ohne Argumente öffnet die Token-Seite im
Browser und wartet auf den eingefügten Token:

```bash
immojump auth login
# Browser wird geöffnet: https://immojump.de/settings/api-access
# Token einfügen und Enter drücken: ▏
```

Ein mitkopiertes `Bearer ` und Leerraum werden abgeschnitten. Auf einem Server
ohne Browser: `immojump auth login --no-browser`, oder den Token hineinpipen —
`echo "$TOKEN" | immojump auth login`.

Contexts funktionieren wie bei `kubectl`: eine Instanz plus eine Organisation
plus ein Token, gespeichert in `~/.config/immojump/config.json` (Modus 0600).
Für Skripte und CI geht weiterhin alles explizit:

```bash
immojump auth login \
  --context prod \
  --base-url https://immojump.de \
  --organisation <organisations-id> \
  --token <api-token>

immojump auth status            # aufgelöste Konfiguration, Token maskiert
immojump auth status --full     # dazu die komplette Antwort von /api/user/me
immojump context list           # alle Contexts
immojump context use beta       # Instanz/Organisation wechseln
```

`auth login` und `auth status` antworten kompakt: Context, Instanz,
Organisation, maskiertes Token, Herkunft des Tokens, `user` mit `id` und
`username` sowie die eigene Rolle in der aktiven Organisation. Das vollständige
Nutzerobjekt (Abo-Daten, Login-Zähler, alle Organisationen) gibt es auf Wunsch
mit `--full`.

`auth login` prüft die Angaben gegen `GET /api/user/me` und speichert erst nach
erfolgreicher Prüfung. Wer das Token nicht im Klartext ablegen will, verweist
stattdessen auf eine Umgebungsvariable:

```bash
immojump auth login --context beta --base-url https://beta.immojump.de \
  --organisation <org-id> --token-env IMMOJUMP_BETA_TOKEN
```

Ohne Context geht es auch rein über die Umgebung — identisch zum MCP-Server:

```bash
export IMMOJUMP_TOKEN=…
export IMMOJUMP_ORGANISATION_ID=…
export IMMOJUMP_BASE_URL=https://immojump.de   # optional
```

Auflösungsreihenfolge je Feld: **Flag > Umgebungsvariable > Context-Datei.**

## Bedienung

Jeder Befehl folgt demselben Muster: `immojump <ressource> <befehl> [args] [flags]`.
Globale Flags dürfen vor oder nach dem Befehl stehen.

```bash
# Lesen, auf wenige Felder projiziert — spart Kontext im Agenten
immojump immobilien list -q slim=true --fields id,name
immojump contacts get 42 --pretty

# Query-Parameter — welche eine Route auswertet, steht in ihrer Hilfe
immojump immobilien search -q search=Köln -q per_page=10

# Schreiben: einzelne Felder …
immojump contacts create --set first_name=Ada --set last_name=Lovelace

# … oder ein kompletter Body (JSON, @datei oder - für stdin)
immojump immobilien create --body @neubau.json
echo '{"name":"MFH Köln"}' | immojump immobilien create --body -

# Escape-Hatch für alles ohne kuratierten Befehl — die Organisation steht
# im Header; Routen, die sie im Query erwarten, brauchen sie zusätzlich
immojump api GET /api/deals -q organisation_id=<org-id> -q status_ids=7
```

`--set` interpretiert den Wert als JSON-Literal, sonst als String:
`--set aktiv=true` wird ein Boolean, `--set kaufpreis=225000` eine Zahl,
`--set name=MFH` ein String. Wer eine Zahl als String braucht, schreibt
`--set plz='"50667"'`. Zahlen bleiben dabei exakt — auch 20-stellige IDs und
`225000.00`.

Feldnamen kommen vom Backend (Marshmallow lehnt Unbekanntes ab). Welche es
gibt, zeigt am schnellsten ein `immojump <ressource> get <id> --pretty`; die
Beispiele in `--help` und in [`REFERENCE.md`](REFERENCE.md) sind gegen die
Backend-Schemas geprüft.

Nutzdaten gehen nach **stdout**, Fehler als eine JSON-Zeile nach **stderr**.
Antworten, die kein JSON sind (z. B. `pipelines export`), werden roh
durchgereicht.

## Am Terminal: `--table`

Der Default ist NDJSON — eine Zeile, maschinenlesbar. Wer selbst davorsitzt,
schaltet mit `--table` auf eine Tabelle um:

```console
$ immojump email folders --table
display_name  name     total_count  type     unread_count
────────────  ───────  ───────────  ───────  ────────────
Posteingang   INBOX    12           virtual  3
Gesendet      SENT     41           virtual  0
```

Paginierte Antworten werden dabei ausgepackt: `{items: […], total, page}` zeigt
die Einträge als Zeilen und den Rest als Fusszeile. Ein einzelnes Objekt
(`auth status`) erscheint als Feld/Wert-Liste. `--table` und `--fields` greifen
zusammen — erst wird eingegrenzt, dann tabelliert.

Für eine ganze Session: `export IMMOJUMP_OUTPUT=table`. Ein anderer Wert als
`json` oder `table` ist ein Konfigurationsfehler (Exit 3), kein stiller
Rückfall.

**Bewusst keine TTY-Erkennung.** Agenten-Runtimes wie Claude Code, Codex oder
n8n starten Prozesse häufig in einem PTY. Ein Auto-Switch würde ihnen
unangekündigt Tabellen statt JSON liefern — ein Fehler, der sich lokal in der
Shell nie reproduzieren lässt. Der Default bleibt deshalb immer JSON.

## Kontext sparen

Zwei Schalter entscheiden darüber, ob eine Antwort ein Absatz oder ein halber
Kontext ist. Gemessen an 24 echten Immobilien in der Produktion:

| Aufruf                                                  | Zeichen |
| ------------------------------------------------------- | ------: |
| `immojump immobilien list`                              | 125.598 |
| `immojump immobilien list -q slim=true`                 |  19.604 |
| `immojump immobilien list -q slim=true --fields id,name` |   3.002 |

Faktor 42 — für dieselbe Frage.

- **`-q slim=true`** lässt das Backend ein reduziertes Feldset dumpen. Es gibt
  ihn bei `immobilien list` und `contacts list`; `statuses list` heißt das
  Gegenstück `-q lite=true`.
- **`--fields id,name`** projiziert danach auf die Felder, die wirklich
  gebraucht werden — auch verschachtelt (`--fields id,adresse.stadt`).

Welche Query-Parameter eine Route **tatsächlich** auswertet, steht unter
„Bekannte Query-Parameter" in `immojump <ressource> <befehl> --help`, in
[`REFERENCE.md`](REFERENCE.md) und im Schema (`query_hints`). Das ist keine
Kosmetik: `-q limit=3` etwa wird von `immobilien list` stillschweigend ignoriert
— begrenzt wird dort mit `-q page=1 -q per_page=3`.

Zwei Fallstricke, die das Backend nicht meldet:

- `slim` wirkt bei `immobilien list` **nur ohne** `page`. Sobald paginiert wird,
  kommt wieder das volle Feldset.
- Der Suchparameter heißt nicht überall gleich: `immobilien search` liest
  `search`, `contacts list` und `activities list` lesen `q`.

Zeigt `--fields` ins Leere, sagt das CLI das auf stderr — mit den
Top-Level-Schlüsseln, die es stattdessen gibt. Verpackte Antworten
(`{"contact":{…},"success":true}`) brauchen `--fields contact.id`:

```console
$ immojump contacts create --set first_name=Ada --fields id,first_name
{}
{"warning":true,"message":"--fields hat nichts getroffen: … Vorhandene Top-Level-Schlüssel: contact, success. …","fields_missing":["id","first_name"],"top_level_keys":["contact","success"]}
```

Der Exit-Code bleibt dabei `0` — es ist ein Hinweis, kein Fehler.

## Für Agenten

Der übliche Ablauf ist Entdecken → Prüfen → Ausführen:

```bash
immojump --help                       # welche Ressourcen gibt es?
immojump documents --help             # welche Befehle hat documents?
immojump documents upload --help      # welche Argumente, welches Risk?
immojump documents upload expose.pdf --immobilie-id 5
```

`immojump schema` liefert dieselbe Information maschinenlesbar — inklusive
Risk-Level, Argumenten, Flags und der Exit-Code-Tabelle.

### „Wie ist der Stand bei …?“

`immobilien stand` liefert die Zusammenfassung einer Immobilie: Kernsatz, Punkte
mit Quellen, offene Zusagen und was seit deinem letzten Besuch neu ist.

```bash
ID=$(immojump immobilien search -q search="Musterweg 1" --fields items.id | jq -r '.items[0].id')
immojump immobilien stand "$ID"           # JSON
immojump immobilien stand "$ID" --table   # lesbarer Text
```

Der Befehl liest nur; der Abruf zählt nicht als Besuch. Hat ein Objekt genug
Verlauf, aber noch keinen Stand, merkt der erste Abruf eine Zusammenfassung vor;
später erneut abrufen. Gibt es keinen Stand,
bleibt der Exit-Code `0`, und ein Hinweis auf stderr sagt, warum:

| Antwort                             | Bedeutung                                                      |
| ----------------------------------- | -------------------------------------------------------------- |
| `{"aktiv":false}`                   | für diese Organisation nicht freigeschaltet oder kein Zugriff  |
| `"stand":null,"in_arbeit":true`     | wird gerade erstellt, später erneut abrufen                    |
| `"stand":null,"in_arbeit":false`    | noch keine Zusammenfassung, z. B. zu wenig Einträge            |

### Vollständiges Beispiel: Unterlagen für die Bank freigeben

Eine Immobilie plus zwei Dokumente in einem passwortgeschützten Link
zusammenfassen, der Ende September abläuft, und ihn direkt verschicken:

```bash
# 1. Die Immobilie und ihre Dokumente finden
# search antwortet als Envelope {items, pagination} — die Treffer stehen
# unter items, nicht auf oberster Ebene.
IMMO=$(immojump immobilien search -q search="Hauptstraße 12" \
       | python3 -c 'import json,sys; print(json.load(sys.stdin)["items"][0]["id"])')

immojump documents list -q immobilien_id=$IMMO --fields id,dateiname

# 2. Freigabe-Link erzeugen
immojump shares create \
  --immobilie "$IMMO" \
  --dokument 118 \
  --dokument 119 \
  --title "Finanzierungsunterlagen Hauptstraße 12" \
  --note "Anbei die Unterlagen zur Finanzierungsanfrage." \
  --password bank2026 \
  --expires-at 2026-09-30 \
  --show-key-facts \
  --recipient-email finanzierung@beispielbank.de \
  --send-email \
  --fields id,url,status,expires_at

# 3. Später prüfen, wer den Link geöffnet hat
immojump shares list --entity-type immobilie --entity-id "$IMMO" \
  --fields id,title,access_count,last_accessed_at,status

# 4. Ablauf verlängern (nur gesetzte Flags werden geschickt)
immojump shares update 7 --expires-at 2026-12-31

# 5. Passwortschutz entfernen oder Link widerrufen
immojump shares update 7 --remove-password
immojump shares revoke 7
```

`--expires-at 2026-09-30` wird zu `2026-09-30T23:59:59` normalisiert —
„gültig bis einschließlich", dieselbe Semantik wie in der Web-App.
Vollständige ISO-Zeitstempel gehen unverändert durch.

`shares update` folgt der Sent-Keys-Semantik des Backends: Nur die Flags, die
tatsächlich gesetzt wurden, landen im PATCH-Body. `--note ""` schickt einen
leeren String (löscht die Nachricht), `--remove-password` schickt
`"password": null`.

### Vollständiges Beispiel: Postfach abarbeiten

Ungelesene Nachrichten sichten, eine beantworten, den Rest wegräumen:

```bash
# 1. Was liegt ungelesen im Posteingang?
immojump email list -q is_read=false -q per_page=20 \
  --fields items.id,items.subject,items.from_email

# 2. Eine Nachricht im Volltext lesen
#    Das Lesen ändert nichts am Postfach: Die Nachricht bleibt ungelesen,
#    bis du sie in Schritt 5 ausdrücklich mit `email mark-read` markierst.
immojump email get 3f2a…

# 3. Alles zu einem Kontakt oder einer Immobilie im Zusammenhang
immojump email for-contact <uuid> --fields items.id,items.subject,items.direction
immojump email for-immobilie <uuid> --fields items.id,items.subject

# 4. Antworten — über welches Postfach?
immojump email accounts --fields items.id,items.email
immojump email send 7b1c… \
  --to kunde@example.com \
  --cc kollege@example.com \
  --subject "Re: Finanzierungsanfrage Hauptstraße 12" \
  --html "<p>Guten Tag,</p><p>anbei die Unterlagen.</p>" \
  --signature-id sig-1

# 5. Aufräumen: mehrere IDs kommagetrennt oder wiederholt
immojump email mark-read --message-ids 3f2a…,9c11…
immojump email move --message-ids 3f2a… --folder Notar
immojump email trash --message-ids 9c11…
```

`email list`, `email search`, `email for-contact` und `email for-immobilie`
antworten als Envelope `{items, total, page, per_page}` — `--fields` spricht
die Elemente deshalb als `items.<feld>` an.

`--to`, `--cc`, `--bcc`, `--message-ids` und `--entry-ids` sind Listen: beide
Schreibweisen zählen, `--to a@x.de --to b@x.de` und `--to a@x.de,b@x.de`.

`email send` braucht mindestens einen Empfänger — `--to ""` endet mit Exit 2,
statt eine Mail an niemanden als Erfolg zu melden.

Verschieben und Löschen werden im Hintergrund zum IMAP-Server gespiegelt.
Hakt das, zeigt `email outbox -q status=FAILED`, was liegen geblieben ist;
`email outbox-retry` stößt es erneut an.

Konten anlegen oder ändern kann das CLI bewusst **nicht**: Das setzt SMTP- und
IMAP-Passwörter, und die hätten in der Shell-History und im Transkript jedes
Agenten nichts verloren. Dafür bleiben die Web-App und im Notfall der
Escape-Hatch zuständig.

### Vollständiges Beispiel: im Feed mit dem Team reden

Der Organisations-Feed ist der Ort, an dem ein Agent nicht nur Daten schiebt,
sondern sich meldet:

```bash
# 1. Wo wird geredet?
immojump feed channels --table --fields id,name,unread_count

# 2. Was ist passiert?
immojump feed list -q limit=10 --table --fields items.id,items.title,items.event_type

# 3. Etwas in den Channel schreiben — @nickname benachrichtigt die Person
immojump feed post \
  --channel-id <uuid> \
  --message "@chris Kaufpreise für Hauptstraße 12 sind nachgetragen."

# 4. Auf einen Beitrag antworten
immojump feed comments <event-uuid>
immojump feed comment <event-uuid> --message "Erledigt, danke."

# 5. Etwas direkt an eine Immobilie hängen
immojump feed comment-object \
  --context-type immobilie --context-id <uuid> \
  --message "Notartermin steht."
```

**`feed post`, `feed comment` und `feed comment-object` sind `external`.** Ein
`@nickname` im Text erzeugt eine Mitteilung **und eine E-Mail** an einen echten
Kollegen — genauso wenig zurückholbar wie eine versendete Mail. Ein Agent mit
`--allow read,write` kommt nicht daran.

Reaktionen, `seen`, Bearbeiten und Channels anlegen sind dagegen `write`:
Sie benachrichtigen niemanden. Channel und Kommentar löschen sind `destructive`.

**Für Bots** ist `feed mentions` der Rückkanal: Cursor-Polling im Stil von
Telegrams `getUpdates`. Ohne `since` starten, die Liste abarbeiten, dann das
`created_at` der zuletzt verarbeiteten Erwähnung als nächstes `since` senden.
Der Endpunkt verlangt ein Bot-Token — Menschen bekommen 403. Geantwortet wird
mit `feed comment <feed_event_id>`.

`notifications list` liest die Benachrichtigungen der **im Profil gesetzten**
Organisation; `--org` wirkt dort nicht, weil die Route
`current_user.current_organisation_id` auswertet statt des Headers.

Nicht enthalten: der SSE-Stream (`GET /stream`) — eine langlaufende Verbindung
passt nicht zum Ein-Request-Modell dieses CLI. Und `POST /uploads`, weil
Anhänge im Feed einen eigenen Multipart-Weg brauchen.

### Deals

Ein Deal bündelt einen Ankauf oder Verkauf über eine oder mehrere Immobilien
und läuft durch eine Deal-Pipeline.

```bash
# Alle Deals einer Phase (status_ids wiederholbar, dazu pipeline_id, search)
immojump deals list -q status_ids=7 --fields id,name,status_id,deal_amount

# Anlegen und später fortschreiben — Listen ersetzen die bisherige Zuordnung
immojump deals create --name 'MFH Köln' --status-id 7 --deal-amount 1250000 --immobilie-ids 5
immojump deals update <deal-id> --probability 80 --set next_step=Notartermin

# Löschen landet im Papierkorb (nur Admins sehen ihn)
immojump deals delete <deal-id>
immojump deals deleted --fields deals.id,deals.name
immojump deals restore <deal-id>
```

Die Deals-Routen lesen die Organisation nicht aus dem Header, sondern aus
`?organisation_id=` bzw. dem Body. Die `deals`-Befehle ergänzen sie aus dem
Context; über `api …` muss sie selbst mitkommen.

## Großbestand / Portfolio-Import

Ein Portfolio-Ankauf mit 14 Häusern, 912 Einheiten aus einer Mieterliste und
einem Datenraum mit ~1000 PDFs — von einem Agenten in immoJUMP geladen und
ausgewertet. Jeder Schritt ist **wiederholbar**: Ein zweiter Lauf findet über
`extern_id` (Einheiten) bzw. die Duplikat-Erkennung (Dokumente) wieder, was
schon da ist, statt es zu verdoppeln.

**Das Modell:** je Haus **eine** Immobilie (`MFH`/`WGH`) mit ihren
Einheiten — nicht 912 ETWs. Der Plan `profi` erlaubt 200 aktive Immobilien;
wer jede Einheit als eigenes Objekt anlegt, läuft hinein. Für mehr Häuser
braucht es `enterprise`. `extern_id` trägt die Nummer des Verkäufers
(z. B. `RH-01-WE-001`) und ist je Immobilie eindeutig.

```bash
# Leere IDs (unbelegte Variable in --immobilie-id "$ID") lehnt jeder Befehl mit Exit 2 ab.
# 0. Nur lesen/schreiben, nie löschen oder nach außen freigeben
export IMMOJUMP_ALLOW=read,write

# 1. Ein Haus anlegen (14-mal, je Haus eine Immobilie) — id merken
ID=$(immojump immobilien create --type MFH \
      --set name='Rheinhöfe Haus 1' --set daten.adresse='Rheinstr. 1, 50667 Köln' \
      --fields id | jq -r .id)

# 2. Mieterliste importieren: NDJSON, eine Einheit je Zeile, Feldnamen wie im Backend
#    {"extern_id":"RH-01-WE-001","einheit":"WE 001 EG links","type":"wohnen",
#     "livingspace":62.5,"rooms":2,"ist_rent":540,"soll_rent":610,"lease_start_date":"2019-04-01"}
immojump units import "$ID" --file mieter-haus-01.ndjson --dry-run   # prüfen, nichts speichern
immojump units import "$ID" --file mieter-haus-01.ndjson             # Stapel zu 500, eine Summe
#    CSV geht auch: Kopfzeile = Feldnamen, deutsche Zahlen mit --decimal-comma.
#    Achtung: In einer ,-CSV ohne --decimal-comma ist "1.250" (auch gequotet) 1,25.
immojump units import "$ID" --file mieter-haus-01.csv --decimal-comma

# 3. Eigene Analysewerte je Einheit: Feld einmal anlegen (Admin), dann in Stapeln setzen
immojump fields create --model unit --name Marktmiete --type number
#    marktmieten.ndjson: {"extern_id":"RH-01-WE-001","values":{"Marktmiete":13.5}}
immojump units fields-set "$ID" --file marktmieten.ndjson
immojump units fields-get "$ID" --fields extern_id,values.Marktmiete

# 4. Datenraum hochladen: ein Ordner je Haus, Unterordner mit --recursive
immojump documents upload datenraum/haus-01 --recursive --immobilie-id "$ID" > upload-haus-01.json
#    Danach die Mietverträge ihrer Einheit zuordnen. Die Zuordnung hängt am
#    Dokument: Ein zweiter Upload derselben Datei wäre ein Duplikat und ordnete
#    nichts zu (Exit 1, UNIT_ID_NOT_APPLIED mit dem passenden set-unit-Befehl).
UNIT=$(immojump units list "$ID" --extern-id RH-01-WE-001 --limit 1 --fields items.id | jq -r '.items[0].id')
DOC=$(jq -r '.uploaded[] | select(.file | endswith("/WE-001.pdf")) | .id' upload-haus-01.json)
immojump documents set-unit "$DOC" --unit-id "$UNIT" --fields id,unit_id
#    Nur für eine neue Datei geht es gleich beim Upload (eine Datei: Array wie bisher):
#    immojump documents upload neu/WE-002.pdf --immobilie-id "$ID" --unit-id "$UNIT2" --category mietvertrag

# 5. Alle noch nicht analysierten Dokumente analysieren lassen (taktet bei 429)
immojump documents analyze-all --immobilie-id "$ID"

# 6. Fortschritt abfragen: nur die Zahl, nicht die Liste
immojump documents list --immobilie-id "$ID" --analysis-status queued --limit 1 --fields total
immojump documents list --immobilie-id "$ID" --analysis-status processing --limit 1 --fields total

# 7. Auswerten über alle 14 Häuser: Leerstand mit Fläche und Soll-Miete
immojump units list-org --vacant --all --fields immobilie_name,extern_id,einheit,livingspace,soll_rent
#    Die Immobilie selbst ohne die schweren Teile
immojump immobilien get "$ID" --exclude units,dokumente
```

Was dabei zu wissen ist:

- **`units import`** gibt eine Summe aus (`created`, `updated`, `unchanged`,
  `placeholder_removed`, `batches`, `items`). Die leere Start-„Einheit 1“ einer
  neuen Immobilie entfernt das Backend, sobald der Import Einheiten anlegt.
  Jeder Stapel ist für sich alles oder nichts; scheitert Stapel *k* (Exit 11),
  sind die Stapel davor gespeichert — ihre Summe steht mit `complete: false`
  auf stdout, `committed_batches` in der Fehlerzeile —, und
  `errors[].index`/`line` zeigen in die Datei. Korrigieren, die ganze Datei
  erneut importieren. Eine `id` oder `extern_id`, die in der Datei doppelt
  steht, bricht vor dem ersten Stapel ab. `ambiguous_retry: true` heißt: Ein
  Stapel gelang erst nach einem Versuch, der angekommen sein kann (5xx,
  Netzwerk) — seine `created`/`unchanged` können vom tatsächlichen ersten
  Lauf abweichen.
- **`documents upload`** mit Ordner, mehreren Dateien oder `--report` berichtet
  je Datei:
  `{uploaded: [{id, dateiname, file}], duplicates, failed: [{file, message, may_exist}], empty}`.
  `file` kommt aus dem `sourceFile` des Backends; bei einem ZIP zeigen alle
  Mitglieder auf das Archiv. Symlinks werden nie hochgeladen, und nichts
  außerhalb des genannten Ordners. Dateien über 250 MB (`--max-file-mb`)
  gehen nicht raus und stehen unter `failed`.
- **Exit-Code des Uploads:** 0 nur ohne `failed` und `empty`. Scheitern
  einzelne Dateien oder Stapel (5xx, Netzwerk) und der Lauf geht weiter,
  endet er mit Exit 1 (`UPLOAD_INCOMPLETE`). Stoppt ein Fehler den Lauf
  (z. B. 401, 403, 429 oder 400 für eine fremde `unit_id`), gilt **dessen**
  Exit-Code (4, 6, 7, 11 …). Wurde `--unit-id` nicht übernommen, endet der
  Aufruf mit Exit 1 (`UNIT_ID_IGNORED`); war eine Datei schon vorhanden
  (Duplikat), ebenfalls Exit 1 (`UNIT_ID_NOT_APPLIED`) mit dem vorhandenen
  Dokument und dem Befehl `documents set-unit <id> --unit-id …`. In jedem Fall steht der Bericht auf
  stdout.
- **`may_exist: true`** an einer fehlgeschlagenen Datei heißt: Ihr Stapel
  scheiterte nach dem Senden (5xx, Netzwerk, Timeout), der Server kann sie
  gespeichert haben. Uploads werden nie automatisch wiederholt — erneut
  ausführen **ohne** `--allow-duplicate` ist sicher, Schon-Hochgeladenes
  landet unter `duplicates`.
- **Eine einzelne Datei ohne `--report`** bleibt beim bisherigen Vertrag: ein
  Request, Ausgabe das Array des Backends (Skripte mit `--fields id` bzw.
  `.[0].id` laufen weiter), Fehler mit ihrem Exit-Code. Scheitern dabei
  Mitglieder eines ZIP oder sind leer, steht das auf stderr und der Aufruf
  endet mit Exit 1. Eine leere Datei (oder ein ZIP nur mit leeren Dateien)
  geht gar nicht erst raus: Exit 1, `UPLOAD_INCOMPLETE`.
- **`documents analyze-all`** gibt `{listed, queued, skipped, failed}` aus.
  Bleibt das Rate Limit, endet es mit Exit 7, die übrigen Dokumente stehen mit
  `reason: rate_limited` unter `skipped` — später einfach erneut starten. Jede
  Analyse zählt aufs KI-Kontingent des Plans.
- **`--all`** holt alle Seiten (je 500) und gibt ein Array aus; `--fields`
  wirkt auf dessen Elemente. Lesende Aufrufe wiederholen sich bei 429/5xx
  selbst (siehe Exit-Codes).

## Sicherheit

**Base-URL-Allowlist.** Tokens gehen nur an bekannte immoJUMP-Instanzen —
`https://immojump.de`, `https://beta.immojump.de`, `http://localhost:8081`. Das
schützt gegen Tippfehler und Look-alike-Hosts, die ein Agent sich ausdenkt.
Eigene Instanzen (White-Label) ergänzt man per
`IMMOJUMP_EXTRA_BASE_URLS=https://kunde.de` (der MCP-kompatible Alias
`ALLOWED_BASE_URLS_EXTRA` wird ebenfalls akzeptiert).

**Risk-Level.** Jeder Befehl trägt eines von vier Levels, sichtbar in `--help`,
`docs` und `schema`:

| Level         | Beispiel                                            |
| ------------- | --------------------------------------------------- |
| `read`        | `immobilien list`, `shares list`, `email list`                    |
| `write`       | `contacts create`, `shares revoke`, `email trash`                 |
| `external`    | `shares create`, `shares update`, `email send` — wirkt nach außen |
| `destructive` | `immobilien delete`, `documents delete`                           |

Begrenzen lässt sich das pro Aufruf oder pro Umgebung:

```bash
immojump --readonly immobilien list             # nur read
immojump --allow read,write contacts create …   # Liste erlaubter Level
export IMMOJUMP_ALLOW=read,write                # dasselbe für die ganze Session
```

Ein blockierter Befehl endet mit Exit 6 und `code: "POLICY_BLOCKED"` auf stderr —
und setzt keinen Request ab.

**Fail-closed:** Eine gesetzte, aber leere Liste (`--allow ""`, `--allow ","`)
und ein unbekanntes Level sind Konfigurationsfehler (Exit 3), kein „dann eben
alles". Ohne jede Angabe bleibt alles erlaubt. Sonst würde ein leerer
Shell-Ausdruck wie `--allow "$LEVELS"` die Policy lautlos abschalten.

`shares revoke` ist bewusst `write` und nicht `destructive`: Der Widerruf ist
der sichere Ausweg und muss auch für vorsichtig konfigurierte Agenten
erreichbar bleiben.

`shares update` ist dagegen `external` und nicht `write`: Es kann einen
abgelaufenen Link durch ein neues `expires_at` wieder aufmachen und per
`--remove-password` den Passwortschutz entfernen — beides macht Inhalte
genauso nach außen sichtbar wie das Erzeugen.

`email send` ist `external`: Eine verschickte Mail holt niemand zurück. Ein
Agent, der mit `--allow read,write` läuft, kommt also nicht ans Versenden —
dieselbe Grenze zieht das Backend serverseitig über
`rbac.can(org, 'create', 'email')`.

`email trash` ist dagegen `write`: Die Route setzt nur ein Flag, die Nachricht
kommt mit `email move --folder INBOX` zurück. `email folder-delete` ist
`destructive`, weil ein gelöschter Ordner weg ist.

Auch der Escape-Hatch hält sich daran. `api <METHOD> <pfad>` trägt kein festes
Level: Methode und Pfad werden gegen die Registry gematcht, ein Treffer bringt
dessen Risk mit. Ohne Treffer gilt konservativ GET/HEAD = `read`,
DELETE = `destructive`, alles andere = `external`. So kommt
`--allow read,write api POST /api/share-links …` nicht an der Sperre für
`shares create` vorbei.

**Ehrlicher Rahmen:** Diese Policy ist Schutz gegen Versehen, keine
Sicherheitsgrenze. Ein Agent mit uneingeschränktem Token kann die API auch
direkt aufrufen. Die echte Grenze sind serverseitige Token-Scopes — das ist
Backend-Roadmap, nicht Aufgabe dieses CLI.

## Exit-Codes

Agenten sollen auf Exit-Codes branchen statt Meldungen zu parsen.

| Exit | Bedeutung                                        |
| ---: | ------------------------------------------------ |
|  `0` | Erfolg                                           |
|  `1` | sonstiger API-Fehler, plus lokale Fehler         |
|  `2` | Usage-Fehler (unbekannter Befehl, Flag, Args)    |
|  `3` | lokale Konfiguration/Auth unvollständig          |
|  `4` | 401 — Token fehlt oder ist ungültig              |
|  `5` | 404 — nicht gefunden                             |
|  `6` | 403 — keine Berechtigung, oder Policy-Block      |
|  `7` | 429 — Rate Limit, später erneut versuchen        |
|  `8` | 5xx oder Netzwerkfehler — temporär, Retry möglich |
|  `9` | 409 — Konflikt (z. B. widerrufener Share-Link)   |
| `11` | 400/422 — Validierung fehlgeschlagen             |

Exit 8 ist eine Zusage: 5xx, Netzwerkabbruch, Timeout — ein Retry kann helfen.
Lokale Fehler (kaputtes stdout, volle Platte) enden mit Exit 1, weil ein Retry
daran nichts ändert.

Lesende Aufrufe wiederholt das CLI selbst: bei 429, 502, 503, 504 und
Netzwerkfehlern bis zu zweimal (also drei Versuche), mit Pausen von 1 s, 2 s …
bzw. dem `Retry-After` des Servers, höchstens 30 s. `--retries N` ändert die
Zahl, `--retries 0` schaltet das ab. `--timeout` gilt **je Versuch**: Ein
lesender Aufruf darf nach einem Timeout erneut versuchen und braucht dann
bis zu (`--retries`+1) × `--timeout` plus Pausen; ein Schreibaufruf wird nach
einem Timeout nie wiederholt (ob er angekommen ist, weiß niemand). Schreibende Befehle laufen genau einmal —
eine Wiederholung könnte doppelt anlegen. Jede Wiederholung steht als
`{"warning":true,…}`-Zeile auf stderr.

Die Fehlerzeile auf stderr beginnt immer gleich; `message` kommt unverändert
vom Backend:

```json
{"error":true,"status":403,"message":"Kein Zugriff auf diese Organisation","code":"ORG_FORBIDDEN"}
```

**Danach folgt jedes weitere Feld, das die Antwort mitbringt** — und genau darin
steht meistens die Lösung. Ein falscher Enum-Wert kostet so keinen zweiten
Rateversuch:

```console
$ immojump activities create --set title=Test --set type=task
{"error":true,"status":400,"message":"Validierungsfehler.","errors":{"type":["Invalid enum value task"]},"valid_values":{"type":["ANRUF","BESICHTIGUNG","BRIEF","E-MAIL","MEETING","NOTIZ","SONSTIGES"]}}
```

Dasselbe gilt für `errors: {"contact_id": ["Unknown field."]}` bei einem
falschen Feldnamen und für den Kontingentstand einer 402-Antwort. Die vier
CLI-eigenen Schlüssel (`error`, `status`, `message`, `code`) behalten ihre
Bedeutung; kollidiert ein Backend-Feld mit `error` oder `status`, steht es
daneben als `backend_error` bzw. `backend_status` — verloren geht nichts.

Antworten, die kein JSON sind, werden nicht mehr als HTML-Wüste durchgereicht:

```json
{"error":true,"status":404,"message":"HTTP 404 Not Found — die Route existiert auf dieser Instanz nicht oder erlaubt diese Methode nicht (Antwort war kein JSON)","raw":"404 Not Found Not Found The requested URL was not found on the server."}
```

Ob das CLI den falschen Pfad gebaut hat oder die Route auf der Instanz fehlt,
klärt `--verbose`. Es schreibt Methode und vollständige URL vor dem Request
nach stderr — ohne Token, der steht im Header:

```console
$ immojump immobilien list -q slim=true --verbose
{"trace":true,"method":"GET","url":"https://immojump.de/api/v2/immobilien?slim=true"}
```

## Weiterlesen

- [`REFERENCE.md`](REFERENCE.md) — vollständige Befehlsreferenz, erzeugt mit
  `make docs`.
- [`doc/DESIGN.md`](doc/DESIGN.md) — warum das CLI so gebaut ist, wie es gebaut
  ist: Architektur, Abgrenzung zum MCP-Server, Teststrategie.

## Entwicklung

Go 1.24+, **ausschließlich Standardbibliothek** — keine externen Dependencies,
`go.sum` bleibt leer. Kein cobra: Der deklarative Befehlsbaum in
`internal/cli/registry.go` erzeugt Dispatch, Hilfe, Referenz und Schema selbst.

```bash
make ci        # das komplette Gate: lint + test + docs-check (wie in der CI)
make build     # Binary nach bin/immojump
make test      # go test ./...
make lint      # gofmt-Prüfung + go vet
make docs      # REFERENCE.md neu erzeugen
```

Releases laufen über einen Workflow (`.github/workflows/ci.yml`):
`test` → `release-please` (nur auf `main`) → `release-assets`. Der letzte Job
baut die Cross-Binaries, schreibt `SHA256SUMS.txt` und hängt beides ans
GitHub-Release.

Gearbeitet wird test-getrieben: Erst der Testfall, dann die Implementierung.
Ein neuer Endpoint ist eine Spec-Zeile in der Registry plus eine Zeile in der
Tabelle in `internal/cli/request_table_test.go`. Ein generischer Durchlauf über
die komplette Registry stellt sicher, dass jeder Pfad-Platzhalter durch
Argumente oder `{org}` gedeckt ist, dass Zusammenfassungen und Risk-Level
gesetzt sind und dass Flag-Namen konsistent bleiben.

## Lizenz

Siehe [`LICENSE`](LICENSE).
