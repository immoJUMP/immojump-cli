package cli

// „Stand der Dinge“ zu einer Immobilie. Das JSON geht wie bei jedem Befehl
// unverändert durch. Eigen sind nur zwei Dinge: der Hinweis, warum es gerade
// keinen Stand gibt, und mit --table eine lesbare Textform — als Tabelle wäre
// die verschachtelte Antwort unlesbar.

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"

	"github.com/immoJUMP/immojump-cli/internal/output"
)

const (
	standNichtAktiv = "Kein Stand der Dinge: für diese Organisation nicht freigeschaltet oder kein Zugriff " +
		"(nötig ist Leserecht auf Aktivitäten, Dokumente und Kontakte)."
	standInArbeit = "Der Stand der Dinge wird gerade erstellt — später erneut abrufen."
	standFehlt    = "Es gibt noch keine Zusammenfassung zu dieser Immobilie."
)

// Die Typen lesen nur, was die Textform zeigt (immo-calc
// immobilien-ka/src/types/ObjektStand.ts).
type standAntwort struct {
	Aktiv         *bool        `json:"aktiv"`
	Stand         *standInhalt `json:"stand"`
	Veraltet      bool         `json:"veraltet"`
	NeueEintraege int          `json:"neue_eintraege"`
	InArbeit      bool         `json:"in_arbeit"`
	Hinweis       string       `json:"aktualisieren_hinweis"`
	// Variante und Neu fehlen bei älteren Servern.
	Variante string    `json:"variante"`
	Neu      *standNeu `json:"neu_seit_besuch"`
}

type standInhalt struct {
	ErstelltAt string `json:"erstellt_at"`
	Kernsatz   string `json:"kernsatz"`
	Punkte     []struct {
		Etikett string        `json:"etikett"`
		Text    string        `json:"text"`
		Quellen []standQuelle `json:"quellen"`
	} `json:"punkte"`
	Ereignisse []struct {
		Text    string        `json:"text"`
		Datum   string        `json:"datum"`
		Quellen []standQuelle `json:"quellen"`
	} `json:"ereignisse"`
	Zusagen []struct {
		Text    string        `json:"text"`
		Wer     string        `json:"wer"`
		Bis     string        `json:"bis"`
		Quellen []standQuelle `json:"quellen"`
	} `json:"zusagen"`
}

type standQuelle struct {
	Label string `json:"label"`
	Datum string `json:"datum"`
}

type standNeu struct {
	Seit      string `json:"seit"`
	Anzahl    int    `json:"anzahl"`
	Eintraege []struct {
		Text   string      `json:"text"`
		Datum  string      `json:"datum"`
		Quelle standQuelle `json:"quelle"`
	} `json:"eintraege"`
}

// auskunft erklärt, warum es keinen Stand gibt — leer, wenn einer da ist.
func (a standAntwort) auskunft() string {
	switch {
	case !*a.Aktiv:
		return standNichtAktiv
	case a.Stand != nil:
		return ""
	case a.InArbeit:
		return standInArbeit
	case a.Hinweis != "":
		// Die Begründung des Backends unverändert anhängen.
		return standFehlt + " " + a.Hinweis
	default:
		return standFehlt
	}
}

// renderStand gibt die Antwort aus. Der Exit-Code bleibt auch ohne Stand 0:
// Das Backend hat mit 200 geantwortet, Exit 5 ist für 404 reserviert.
func (r *runner) renderStand(body []byte, contentType string, flags *flagValues) error {
	var antwort standAntwort
	if err := json.Unmarshal(body, &antwort); err != nil || antwort.Aktiv == nil {
		// Unbekannte Form: lieber roh zeigen als falsch deuten.
		return r.render(body, contentType, flags)
	}
	opts := r.outputOptions(flags)
	if opts.Table && len(opts.Fields) == 0 {
		_, err := io.WriteString(r.stdout, standText(antwort))
		return err
	}
	if err := r.render(body, contentType, flags); err != nil {
		return err
	}
	if text := antwort.auskunft(); text != "" {
		return output.WriteWarning(r.stderr, text, nil)
	}
	return nil
}

func standText(a standAntwort) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	quellen := func(list ...standQuelle) {
		var parts []string
		for _, q := range list {
			parts = append(parts, mitZusatz(q.Label, standDatum(q.Datum)))
		}
		if len(parts) > 0 {
			line("  Quelle: %s", strings.Join(parts, ", "))
		}
	}

	if !*a.Aktiv {
		return a.auskunft() + "\n"
	}

	variante := map[string]string{"ankauf": "Ankauf", "bestand": "Bestand"}[a.Variante]
	line("%s", mitZusatz("Stand der Dinge", variante))
	if a.Stand == nil {
		line("\n%s", einzeilig(a.auskunft()))
	} else {
		kopf := "Zusammengefasst am " + standDatum(a.Stand.ErstelltAt)
		switch {
		case a.NeueEintraege > 0:
			kopf += " · seitdem " + anzahl(a.NeueEintraege, "neuer Eintrag", "neue Einträge")
		case a.Veraltet:
			kopf += " · wird demnächst aktualisiert"
		}
		line("%s\n\n%s", kopf, einzeilig(a.Stand.Kernsatz))

		if len(a.Stand.Punkte) > 0 {
			line("")
		}
		for _, p := range a.Stand.Punkte {
			line("%s: %s", einzeilig(p.Etikett), einzeilig(p.Text))
			quellen(p.Quellen...)
		}
		if len(a.Stand.Ereignisse) > 0 {
			line("\nEreignisse")
		}
		for _, e := range a.Stand.Ereignisse {
			line("- %s", mitDatum(e.Datum, e.Text))
			quellen(e.Quellen...)
		}
		if len(a.Stand.Zusagen) > 0 {
			line("\nOffene Zusagen")
		}
		for _, z := range a.Stand.Zusagen {
			bis := standDatum(z.Bis)
			if bis != "" {
				bis = "bis " + bis
			}
			line("- %s", mitZusatz(z.Text, z.Wer, bis))
			quellen(z.Quellen...)
		}
	}

	if a.Neu != nil && a.Neu.Anzahl > 0 {
		line("\n%s: %s", mitZusatz("Neu seit deinem letzten Besuch", standDatum(a.Neu.Seit)),
			anzahl(a.Neu.Anzahl, "Eintrag", "Einträge"))
		for _, e := range a.Neu.Eintraege {
			line("- %s", mitDatum(e.Datum, e.Text))
			if e.Quelle.Label != "" {
				quellen(e.Quelle)
			}
		}
		if rest := a.Neu.Anzahl - len(a.Neu.Eintraege); rest > 0 {
			line("- … und %s", anzahl(rest, "weiterer", "weitere"))
		}
	}
	return b.String()
}

func anzahl(n int, einzahl, mehrzahl string) string {
	if n == 1 {
		return "1 " + einzahl
	}
	return fmt.Sprintf("%d %s", n, mehrzahl)
}

// mitZusatz hängt die nicht leeren Zusätze in Klammern an.
func mitZusatz(text string, zusaetze ...string) string {
	var parts []string
	for _, zusatz := range zusaetze {
		if zusatz = einzeilig(zusatz); zusatz != "" {
			parts = append(parts, zusatz)
		}
	}
	if len(parts) == 0 {
		return einzeilig(text)
	}
	return einzeilig(text) + " (" + strings.Join(parts, ", ") + ")"
}

func mitDatum(datum, text string) string {
	if tag := standDatum(datum); tag != "" {
		return tag + ": " + einzeilig(text)
	}
	return einzeilig(text)
}

// einzeilig macht aus Umbrüchen und Steuerzeichen Leerzeichen: Die Texte
// stammen aus Mails und Dokumenten Dritter und sollen weder die Gliederung
// zerlegen noch das Terminal steuern.
func einzeilig(text string) string {
	return strings.Join(strings.FieldsFunc(text, func(c rune) bool {
		return unicode.IsSpace(c) || unicode.IsControl(c)
	}), " ")
}

// standDatum zeigt Zeitpunkte als Tag in der Zeitzone des Rechners. Reine
// Tagesangaben bleiben, wie sie sind; Unbekanntes geht unverändert durch.
func standDatum(raw string) string {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.Local().Format("02.01.2006")
	}
	if t, err := time.Parse(time.DateOnly, raw); err == nil {
		return t.Format("02.01.2006")
	}
	return einzeilig(raw)
}
