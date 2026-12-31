package cli

import (
	"net/http"
	"strings"
	"testing"
)

// standFixture ist ein vollständiger Stand mit erfundenen Daten.
// Zeitpunkte liegen mittags (UTC), damit das Datum in jeder Zeitzone gilt.
const standFixture = `{"aktiv":true,"can_edit":true,"stand":{"id":"s-1","erstellt_at":"2026-12-20T12:00:00+00:00",` +
	`"kernsatz":"Der Makler wartet auf unser Angebot.",` +
	`"punkte":[{"etikett":"Preis","text":"Der Verkäufer ist verhandlungsbereit.","quellen":[` +
	`{"art":"aktivitaet","id":"a-1","label":"Anruf","datum":"2026-12-18T12:00:00+00:00"},` +
	`{"art":"dokument","id":"d-1","label":"Exposé.pdf","datum":null}]}],` +
	`"ereignisse":[{"text":"Zweite Besichtigung mit Gutachter","datum":"2026-12-15","quellen":[` +
	`{"art":"aktivitaet","id":"a-2","label":"Notiz","datum":"2026-12-15T12:00:00Z"}]}],` +
	`"zusagen":[{"key":"k1","text":"Schickt die Mieterliste","wer":"Makler","bis":"2027-01-05","quellen":[` +
	`{"art":"aktivitaet","id":"a-1","label":"Anruf","datum":"2026-12-18T12:00:00+00:00"}]},` +
	`{"key":"k2","text":"Klärt die Heizung","wer":null,"bis":null,"quellen":[]}],"feedback":null},` +
	`"veraltet":true,"neue_eintraege":2,"in_arbeit":false,"kann_aktualisieren":true,"aktualisieren_hinweis":null`

const standNeuFixture = `,"variante":"ankauf","neu_seit_besuch":{"seit":"2026-12-01T12:00:00Z","anzahl":7,"eintraege":[` +
	`{"text":"Makler hat das Exposé geschickt","datum":"2026-12-20T12:05:00Z",` +
	`"quelle":{"art":"aktivitaet","id":"a-9","label":"E-Mail","datum":"2026-12-20T12:05:00Z"}}]}`

const standOhneText = `{"aktiv":true,"can_edit":true,"stand":null,"veraltet":true,"neue_eintraege":0,` +
	`"in_arbeit":true,"kann_aktualisieren":true,"aktualisieren_hinweis":null}`

// TestImmobilienStandRequest hält den genauen Request fest. Das Backend führt
// den Gegen-Test mit denselben Angaben — hier nichts ändern, ohne dort
// nachzuziehen.
func TestImmobilienStandRequest(t *testing.T) {
	h := newHarness(t)
	h.respond = standFixture + "}"
	code, _, stderr := h.run("--readonly", "immobilien", "stand", "5")
	if code != 0 {
		t.Fatalf("Exit 0 auch unter --readonly erwartet, got %d (%s)", code, stderr)
	}
	// Genau ein Request: Lesen darf den Besuch (POST …/stand/gesehen) nicht setzen.
	if len(h.requests) != 1 {
		t.Fatalf("genau ein Request erwartet, got %d", len(h.requests))
	}
	got := h.last
	if got.Method != http.MethodGet || got.Path != "/api/immobilien/5/stand" {
		t.Errorf("GET /api/immobilien/5/stand erwartet, got %s %s", got.Method, got.Path)
	}
	if len(got.Query) != 0 {
		t.Errorf("keine Query erwartet, got %v", got.Query)
	}
	if got.Body != "" || got.ContentLength != 0 || got.ContentType != "" {
		t.Errorf("kein Body erwartet, got %q (Länge %d, Typ %q)", got.Body, got.ContentLength, got.ContentType)
	}
	for name, want := range map[string]string{
		"Authorization":     "Bearer tok-test",
		"X-Organisation-Id": "org-test",
		"Accept":            "application/json",
	} {
		if value := got.Header.Get(name); value != want {
			t.Errorf("Header %s: %q erwartet, got %q", name, want, value)
		}
	}
	if got.Header.Get("Cookie") != "" {
		t.Error("die Anmeldung läuft über das Token, nicht über ein Cookie")
	}
}

// Es gibt nur den lesenden Befehl: keine Rückmeldung, kein „gesehen“, kein
// Einsprechen.
func TestStandHatNurEinenLesendenBefehl(t *testing.T) {
	found := 0
	for _, spec := range Registry {
		if strings.Contains(spec.Path, "/einsprechen") {
			t.Errorf("%q: Einsprechen gehört nicht in die CLI", spec.Name())
		}
		if !strings.Contains(spec.Path, "/stand") {
			continue
		}
		found++
		if spec.Method != http.MethodGet || spec.Risk != RiskRead {
			t.Errorf("%q: nur lesend erlaubt, got %s/%s", spec.Name(), spec.Method, spec.Risk)
		}
	}
	if found != 1 {
		t.Errorf("genau ein Stand-Befehl erwartet, got %d", found)
	}
}

func TestImmobilienStandGibtJSONUnveraendertAus(t *testing.T) {
	for name, body := range map[string]string{
		"mit neuen Feldern": standFixture + standNeuFixture + "}",
		"älterer Server":    standFixture + "}",
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			h.respond = body
			code, stdout, stderr := h.run("immobilien", "stand", "5")
			if code != 0 || stderr != "" {
				t.Fatalf("Exit 0 ohne Hinweis erwartet, got %d (%s)", code, stderr)
			}
			if !sameJSON(t, stdout, body) {
				t.Errorf("Antwort soll unverändert durchgehen, got %s", stdout)
			}
		})
	}
}

func TestImmobilienStandAlsText(t *testing.T) {
	h := newHarness(t)
	h.respond = standFixture + standNeuFixture + "}"
	code, stdout, stderr := h.run("immobilien", "stand", "5", "--table")
	if code != 0 || stderr != "" {
		t.Fatalf("Exit 0 ohne Hinweis erwartet, got %d (%s)", code, stderr)
	}
	want := `Stand der Dinge (Ankauf)
Zusammengefasst am 20.12.2026 · seitdem 2 neue Einträge

Der Makler wartet auf unser Angebot.

Preis: Der Verkäufer ist verhandlungsbereit.
  Quelle: Anruf (18.12.2026), Exposé.pdf

Ereignisse
- 15.12.2026: Zweite Besichtigung mit Gutachter
  Quelle: Notiz (15.12.2026)

Offene Zusagen
- Schickt die Mieterliste (Makler, bis 05.01.2027)
  Quelle: Anruf (18.12.2026)
- Klärt die Heizung

Neu seit deinem letzten Besuch (01.12.2026): 7 Einträge
- 20.12.2026: Makler hat das Exposé geschickt
  Quelle: E-Mail (20.12.2026)
- … und 6 weitere
`
	if stdout != want {
		t.Errorf("Textform weicht ab.\n--- got\n%s\n--- want\n%s", stdout, want)
	}
}

// Ein älterer Server kennt variante und neu_seit_besuch nicht; ein neuer
// schickt null, wenn nichts Neues da ist.
func TestImmobilienStandTextOhneNeueFelder(t *testing.T) {
	for name, body := range map[string]string{
		"fehlen": standFixture + "}",
		"null":   standFixture + `,"variante":"bestand","neu_seit_besuch":null}`,
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			h.respond = body
			code, stdout, stderr := h.run("immobilien", "stand", "5", "--table")
			if code != 0 || !strings.Contains(stdout, "Der Makler wartet auf unser Angebot.") {
				t.Fatalf("Kernsatz erwartet, got %d %q (%s)", code, stdout, stderr)
			}
			if strings.Contains(stdout, "Neu seit") {
				t.Errorf("ohne neue Einträge kein Abschnitt dazu:\n%s", stdout)
			}
			if got := strings.Contains(stdout, "(Bestand)"); got != (name == "null") {
				t.Errorf("Variante falsch dargestellt:\n%s", stdout)
			}
		})
	}
}

// Texte stammen aus Mails und Dokumenten Dritter: Steuerzeichen dürfen das
// Terminal nicht umfärben, Umbrüche die Gliederung nicht zerlegen.
func TestImmobilienStandTextOhneSteuerzeichen(t *testing.T) {
	h := newHarness(t)
	h.respond = `{"aktiv":true,"stand":{"erstellt_at":"2026-12-20T12:00:00Z","kernsatz":"Eins\u001b[31m\nZwei"}}`
	_, stdout, _ := h.run("immobilien", "stand", "5", "--table")
	if strings.Contains(stdout, "\x1b") || !strings.Contains(stdout, "Eins [31m Zwei") {
		t.Errorf("Steuerzeichen sollen Leerzeichen werden, got %q", stdout)
	}
}

// Kein Stand ist kein Fehler: Das Backend antwortet mit 200, der Exit-Code
// bleibt 0 (Exit 5 heißt 404). Der Hinweis sagt, warum nichts da ist.
func TestImmobilienStandOhneInhalt(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"nicht aktiv", `{"aktiv":false}`, "nicht freigeschaltet"},
		{"in Arbeit", standOhneText, "wird gerade erstellt"},
		{"zu wenig Stoff", `{"aktiv":true,"stand":null,"in_arbeit":false,"aktualisieren_hinweis":"Noch zu wenig Einträge."}`,
			"Noch zu wenig Einträge."},
		{"ohne Begründung", `{"aktiv":true,"stand":null,"in_arbeit":false}`, "noch keine Zusammenfassung"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			h.respond = tc.body
			code, stdout, stderr := h.run("immobilien", "stand", "5")
			if code != 0 {
				t.Fatalf("Exit 0 erwartet, got %d (%s)", code, stderr)
			}
			if !sameJSON(t, stdout, tc.body) {
				t.Errorf("stdout bleibt die Antwort des Backends, got %s", stdout)
			}
			lines := stderrLines(t, stderr)
			if len(lines) != 1 || lines[0]["warning"] != true {
				t.Fatalf("genau eine Hinweiszeile erwartet, got %q", stderr)
			}
			if msg, _ := lines[0]["message"].(string); !strings.Contains(msg, tc.want) {
				t.Errorf("Hinweis soll %q enthalten, got %q", tc.want, msg)
			}

			// Als Text steht die Auskunft auf stdout — einmal, nicht doppelt.
			code, stdout, stderr = h.run("immobilien", "stand", "5", "--table")
			if code != 0 || stderr != "" || !strings.Contains(stdout, tc.want) {
				t.Errorf("Auskunft auf stdout erwartet, got %d %q (%s)", code, stdout, stderr)
			}
		})
	}
}

// „Neu seit …“ hängt nicht am Text: Auch ohne fertige Zusammenfassung zählt,
// was seit dem letzten Besuch passiert ist.
func TestImmobilienStandInArbeitZeigtNeues(t *testing.T) {
	h := newHarness(t)
	h.respond = strings.TrimSuffix(standOhneText, "}") + standNeuFixture + "}"
	_, stdout, _ := h.run("immobilien", "stand", "5", "--table")
	for _, want := range []string{"wird gerade erstellt", "Makler hat das Exposé geschickt"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("%q erwartet:\n%s", want, stdout)
		}
	}
}

func TestImmobilienStandMitFields(t *testing.T) {
	h := newHarness(t)
	h.respond = standFixture + "}"
	code, stdout, stderr := h.run("immobilien", "stand", "5", "--fields", "stand.kernsatz")
	if code != 0 || stderr != "" || !sameJSON(t, stdout, `{"stand":{"kernsatz":"Der Makler wartet auf unser Angebot."}}`) {
		t.Errorf("Projektion erwartet, got %d %q (%s)", code, stdout, stderr)
	}
	// Mit --table gewinnt die Projektion: Wer Felder nennt, bekommt genau diese.
	_, stdout, _ = h.run("immobilien", "stand", "5", "--fields", "neue_eintraege", "--table")
	if strings.TrimSpace(stdout) != "neue_eintraege  2" {
		t.Errorf("nur das eine Feld erwartet, got %q", stdout)
	}
}

func TestImmobilienStandFehler(t *testing.T) {
	cases := []struct {
		status, exit int
		message      string
	}{
		{500, 8, "Interner Fehler"},
		{404, 5, "Immobilie nicht gefunden"},
		{403, 6, "Der Stand der Dinge steht nur dem Team der Organisation zur Verfügung."},
	}
	for _, tc := range cases {
		h := newHarness(t)
		h.status = tc.status
		h.respond = `{"message":"` + tc.message + `"}`
		code, stdout, stderr := h.run("immobilien", "stand", "5", "--retries", "0")
		if code != tc.exit || stdout != "" {
			t.Errorf("HTTP %d: Exit %d ohne stdout erwartet, got %d %q", tc.status, tc.exit, code, stdout)
		}
		if msg := errorLine(t, stderr)["message"]; msg != tc.message {
			t.Errorf("HTTP %d: Meldung unverändert erwartet, got %v", tc.status, msg)
		}
	}
}

// Die Frage „Wie ist der Stand?“ muss über die Hilfe zum Befehl führen.
func TestImmobilienStandIstAuffindbar(t *testing.T) {
	h := newHarness(t)
	_, help, _ := h.run("immobilien", "--help")
	if !strings.Contains(help, "Stand der Dinge") {
		t.Errorf("Ressourcen-Hilfe soll den Stand nennen:\n%s", help)
	}
	_, detail, _ := h.run("immobilien", "stand", "--help")
	for _, want := range []string{"Wie ist der Stand", "neu_seit_besuch", `{"aktiv": false}`, "in_arbeit", "--table"} {
		if !strings.Contains(detail, want) {
			t.Errorf("Hilfe soll %q nennen:\n%s", want, detail)
		}
	}
}

// Die Route liest weder Query noch Body — ein Wert ginge still verloren.
func TestImmobilienStandLehntQueryUndBodyAb(t *testing.T) {
	for _, extra := range [][]string{{"-q", "a=b"}, {"--set", "a=b"}, {"--body", "{}"}} {
		h := newHarness(t)
		code, _, stderr := h.run(append([]string{"immobilien", "stand", "5"}, extra...)...)
		if code != 2 || h.last != nil {
			t.Errorf("%v: Exit 2 ohne Request erwartet, got %d (%s)", extra, code, stderr)
		}
	}
}
