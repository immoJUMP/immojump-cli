package cli

import (
	"net/http"
	"strings"
)

// Risk beschreibt die Konsequenz eines Befehls — sichtbar in --help, docs und
// schema, damit Agenten (und Menschen) einschätzen können, was passiert.
type Risk string

const (
	RiskRead        Risk = "read"
	RiskWrite       Risk = "write"
	RiskExternal    Risk = "external"
	RiskDestructive Risk = "destructive"
)

// riskRank ordnet die Level für den Fall, dass mehrere Registry-Einträge auf
// denselben Pfad passen: Dann gewinnt das strengere — eine Policy ist ein
// Geländer, das lieber einmal zu viel greift.
var riskRank = map[Risk]int{RiskRead: 0, RiskWrite: 1, RiskExternal: 2, RiskDestructive: 3}

// FlagKind bestimmt, ob nach dem Flag ein Wert folgt, und wie er im Body
// landet (String, JSON-Zahl oder Boolean).
type FlagKind string

const (
	FlagString FlagKind = "string"
	FlagBool   FlagKind = "bool"
	FlagList   FlagKind = "list"   // wiederholbar
	FlagNumber FlagKind = "number" // landet als JSON-Zahl im Body
)

// Norm markiert Werte, die vor dem Senden normalisiert werden.
const (
	NormDateTime = "datetime"
	// NormJSON liest den Wert als JSON (Objekt, Array, Zahl …) statt als String.
	NormJSON = "json"
)

// Special markiert Befehle, die der Dispatcher gesondert behandelt.
const (
	SpecialAPI                 = "api"
	SpecialAuthLogin           = "auth-login"
	SpecialAuthStatus          = "auth-status"
	SpecialContextList         = "context-list"
	SpecialContextCurrent      = "context-current"
	SpecialContextUse          = "context-use"
	SpecialContextDelete       = "context-delete"
	SpecialDocs                = "docs"
	SpecialSchema              = "schema"
	SpecialVersion             = "version"
	SpecialUpdate              = "update"
	SpecialSharesCreate        = "shares-create"
	SpecialTagsSet             = "tags-set"
	SpecialDocumentsUpload     = "documents-upload"
	SpecialPipelineImport      = "pipelines-import"
	SpecialUnitsImport         = "units-import"
	SpecialDocumentsAnalyze    = "documents-analyze"
	SpecialDocumentsAnalyzeAll = "documents-analyze-all"
	SpecialUnitsFieldsGet      = "units-fields-get"
	SpecialUnitsFieldsSet      = "units-fields-set"
	SpecialImmobilienStand     = "immobilien-stand"
)

// APIRiskRule erklärt, wie der Escape-Hatch sein Risk-Level bekommt. Der Text
// steht in --help, in der Referenz und im Schema — damit sich niemand auf ein
// statisches Level verlässt, das es nicht gibt.
const APIRiskRule = "Risk kommt aus dem passenden Registry-Befehl (Methode + Pfad); " +
	"ohne Treffer konservativ nach Methode: GET/HEAD = read, DELETE = destructive, alles andere = external."

// Arg ist ein positionales Argument.
type Arg struct {
	Name     string
	Desc     string
	Optional bool
	// Variadic: das letzte Argument darf mehrfach stehen.
	Variadic bool
}

// Flag ist ein benanntes Argument.
type Flag struct {
	Name     string
	Kind     FlagKind
	Desc     string
	Required bool
	// Norm normalisiert den Wert vor dem Senden (siehe NormDateTime).
	Norm string
	// NonEmpty lehnt einen leeren Wert ab und nennt die gemeinte Alternative.
	NonEmpty string
}

// FlagBody bildet ein Flag auf einen Body-Pfad ab (dotted, z. B. settings.x).
// Null macht aus einem Schalter ein `"key": null` — so löscht das Backend das
// Feld, statt es unverändert zu lassen.
type FlagBody struct {
	Flag string
	Key  string
	Null bool
}

// FlagQuery bildet ein Flag auf einen Query-Parameter ab.
type FlagQuery struct {
	Flag string
	Key  string
}

// QueryHint nennt einen Query-Parameter, den die Route tatsächlich auswertet
// — nachgelesen in modules/routes/, nicht geraten.
//
// Das ist der Unterschied zwischen 125.598 und 3.002 Zeichen für dieselbe
// Immobilienliste: `slim=true` plus `--fields id,name`. Ein Parameter, der
// nur im Backend steht, existiert für einen Agenten nicht — deshalb steht er
// deklarativ in der Spec und erscheint in --help, docs und schema.
//
// Was die Route NICHT liest, gehört hier nicht hin: `-q limit=3` lieferte
// gegen die Produktion alle Objekte, weil die Route limit stillschweigend
// ignoriert.
type QueryHint struct {
	Name    string
	Summary string
}

// Spec ist ein Befehl — ein Datensatz, kein Code. Aus dieser Tabelle
// entstehen Dispatch, Hilfe, REFERENCE.md und das JSON-Schema.
type Spec struct {
	Resource string
	Verb     string
	Summary  string
	Method   string
	Path     string
	Args     []Arg
	Flags    []Flag
	Body     []FlagBody
	Query    []FlagQuery
	// QueryHints sind die Parameter, die diese Route auswertet — sichtbar in
	// Hilfe, Referenz und Schema, benutzbar über -q key=value.
	QueryHints []QueryHint
	Risk       Risk
	Example    string
	Special    string
	// Local: kein HTTP-Aufruf (reine Konfigurationsbefehle, docs/schema/version).
	Local bool
	// Raw: Die Antwort ist möglicherweise kein JSON (z. B. YAML-Export).
	Raw bool
	// Notes sind Hinweise, die über die Summary hinausgehen (Wiederholbarkeit,
	// Teilerfolge, Eingabeformat) — in Hilfe, Referenz und Schema.
	Notes []string
	// Calls nennt die weiteren Requests eines Befehls, der mehr als einen
	// Aufruf macht (Auflösen, Blättern, Nachschlagen) — für Hilfe, Referenz
	// und Schema. Method/Path bleiben der Haupt-Request; nur der zählt für
	// das Risk des Escape-Hatch.
	Calls []string
	// OrgQuery / OrgBody nennen den Query-Parameter bzw. Body-Schlüssel, in
	// den die aufgelöste Organisation gehört — für Routen, die den Header
	// X-Organisation-Id nicht lesen. Ohne Organisation: Exit 3 vor dem Request.
	OrgQuery string
	OrgBody  string
	// Paged: Die Route blättert über limit/offset mit dem Umschlag
	// {items, total, limit, offset}. Der Befehl führt dann --all: alle Seiten
	// holen und als EIN Array ausgeben.
	Paged bool
	// EmptyBodyHint: Ein leerer Body ergibt für diesen Befehl keinen Sinn.
	// Der Text sagt, was stattdessen zu setzen ist — statt eines 400 nach
	// einem unnötigen Roundtrip.
	EmptyBodyHint string
}

// Name ist "resource verb" bzw. nur "resource" bei Befehlen ohne Verb.
func (s Spec) Name() string {
	if s.Verb == "" {
		return s.Resource
	}
	return s.Resource + " " + s.Verb
}

// Usage ist die Aufrufzeile für Hilfe und Referenz.
func (s Spec) Usage() string {
	parts := []string{"immojump", s.Resource}
	if s.Verb != "" {
		parts = append(parts, s.Verb)
	}
	for _, arg := range s.Args {
		label := "<" + arg.Name + ">"
		if arg.Optional {
			label = "[" + arg.Name + "]"
		}
		if arg.Variadic {
			label += "..."
		}
		parts = append(parts, label)
	}
	return strings.Join(parts, " ")
}

// Endpoint ist die Kurzform "METHOD /pfad" für Hilfe und Referenz.
func (s Spec) Endpoint() string {
	switch {
	case s.Local:
		return "lokal"
	case s.Special == SpecialAPI:
		return "<METHOD> <pfad>"
	default:
		return s.Method + " " + s.Path
	}
}

// RiskLabel ist das Risk für Anzeige und Schema. Der Escape-Hatch trägt keins:
// sein Level entsteht erst aus Methode und Pfad (siehe APIRiskRule).
func (s Spec) RiskLabel() string {
	if s.Special == SpecialAPI {
		return "dynamic"
	}
	return string(s.Risk)
}

// RiskRule erklärt ein dynamisches Risk — leer bei allen festen Levels.
func (s Spec) RiskRule() string {
	if s.Special == SpecialAPI {
		return APIRiskRule
	}
	return ""
}

// defaultBodyHint gilt für alle Befehle, die den generischen Body-Bau nutzen.
const defaultBodyHint = "`--body '<json>'`, `--body @datei` oder `--body -` (stdin), dazu `--set pfad=wert` (wiederholbar)."

// specialBodyHints erklärt je Sonderfall, woraus der Body entsteht. Hilfe und
// Referenz lesen beide hier — nicht aus einem switch im Renderer.
var specialBodyHints = map[string]string{
	SpecialDocumentsUpload: "Multipart-Upload im Feld `files[]` (gestreamt, je Datei mit Content-Type aus der Endung), " +
		"dazu `organisation_id` aus der Konfiguration und `report=true`.",
	SpecialPipelineImport:      "YAML aus `--file` oder stdin (Content-Type `application/x-yaml`), Organisation als Query-Parameter.",
	SpecialTagsSet:             "rohes JSON-Array der Tag-IDs, gebaut aus `--tag-ids`.",
	SpecialDocumentsAnalyzeAll: "je Dokument `{}` — die Auswahl kommt aus den Filter-Flags, nicht aus `--set`/`--body`.",
	SpecialUnitsFieldsGet:      "`{model: \"unit\", target_ids: [...]}` je 1000 Einheiten — ein POST, der nur liest (Risk read).",
	SpecialUnitsImport:         "`{units: [...], dry_run}` in Stapeln zu höchstens 500, gebaut aus `--file` (NDJSON, JSON-Array oder CSV).",
	SpecialUnitsFieldsSet: "`{model: \"unit\", items: [{target_id, values}]}` in Stapeln zu 500, gebaut aus `--file` " +
		"(NDJSON oder JSON-Array, je Datensatz `extern_id` oder `id` plus `values`).",
}

// bodyHint erklärt, wie der Body gefüllt wird — ohne Präfix, damit Hilfe und
// Referenz ihn jeweils passend einbetten können.
func bodyHint(spec Spec) string {
	if spec.Local || spec.Special == SpecialAPI || !methodExpectsBody(spec.Method) {
		return ""
	}
	if hint, ok := specialBodyHints[spec.Special]; ok {
		return hint
	}
	return defaultBodyHint
}

// matchPathTemplate prüft einen konkreten Pfad gegen ein Registry-Template.
// Ein {platzhalter} deckt genau ein Segment ab — auch {org}.
func matchPathTemplate(template, path string) bool {
	want := strings.Split(strings.Trim(template, "/"), "/")
	got := strings.Split(strings.Trim(path, "/"), "/")
	if len(want) != len(got) {
		return false
	}
	for i, segment := range want {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			if got[i] == "" {
				return false
			}
			continue
		}
		if segment != got[i] {
			return false
		}
	}
	return true
}

// RiskForRequest liefert das Risk-Level, das die Registry für Methode und Pfad
// vorsieht. Genau das macht `api <METHOD> <pfad>` ehrlich: Wer einen
// kuratierten Endpoint über den Escape-Hatch aufruft, bekommt dessen Level und
// kann die Policy nicht umgehen.
func RiskForRequest(method, path string) (Risk, bool) {
	method = strings.ToUpper(strings.TrimSpace(method))
	var best Risk
	found := false
	for _, spec := range Registry {
		if spec.Local || spec.Special == SpecialAPI || spec.Method == "" {
			continue
		}
		if !strings.EqualFold(spec.Method, method) || !matchPathTemplate(spec.Path, path) {
			continue
		}
		if !found || riskRank[spec.Risk] > riskRank[best] {
			best, found = spec.Risk, true
		}
	}
	return best, found
}

// riskForAPI stuft einen Escape-Hatch-Aufruf ein: erst die Registry, sonst
// konservativ nach Methode (siehe APIRiskRule).
func riskForAPI(method, path string) Risk {
	if risk, ok := RiskForRequest(method, path); ok {
		return risk
	}
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodGet, http.MethodHead:
		return RiskRead
	case http.MethodDelete:
		return RiskDestructive
	default:
		// Unkuratiert lässt sich "external" nicht erkennen — also annehmen.
		return RiskExternal
	}
}

// ResourceInfo beschreibt eine Ressource in der Übersicht.
type ResourceInfo struct {
	Name    string
	Summary string
}

// Resources bestimmt die Reihenfolge in --help und REFERENCE.md.
var Resources = []ResourceInfo{
	{Name: "intelligence", Summary: "Theos Einschätzung und persönliche Objektentscheidungen"},
	{"auth", "Anmelden und die aufgelöste Konfiguration prüfen"},
	{"context", "Instanzen und Organisationen verwalten (wie kubectl)"},
	{"contacts", "Kontakte"},
	{"immobilien", "Immobilien"},
	{"units", "Einheiten einer Immobilie"},
	{"deals", "Deals: Ankaufs- und Verkaufsvorgänge über eine oder mehrere Immobilien"},
	{"activities", "Aktivitäten und Aufgaben"},
	{"pipelines", "Pipelines und ihre Phasen"},
	{"statuses", "Status (Phasen) einzeln bearbeiten"},
	{"templates", "Aktivitäts-Vorlagen"},
	{"documents", "Dokumente hochladen, analysieren, verwalten"},
	{"tags", "Tags und ihre Zuordnung zu Objekten"},
	{"fields", "Benutzerdefinierte Felder: Definitionen je Modell (Werte je Einheit: units fields-get/fields-set)"},
	{"shares", "Freigabe-Links für Immobilien, Dokumente und Bilder"},
	{"email", "Postfach: Nachrichten lesen, sortieren und versenden"},
	{"feed", "Organisations-Feed: Beiträge, Kommentare, Channels"},
	{"notifications", "Eigene Benachrichtigungen"},
	{"api", "Beliebigen /api/-Pfad aufrufen (Escape-Hatch)"},
	{"docs", "Markdown-Referenz ausgeben — komplett oder für eine Ressource/einen Befehl"},
	{"schema", "Befehls-Schema als JSON ausgeben — komplett oder als Ausschnitt"},
	{"version", "Version ausgeben"},
	{"update", "CLI auf die neueste Version aktualisieren"},
}

// GlobalFlags gelten für jeden Befehl — vor oder nach dem Befehl notierbar.
var GlobalFlags = []Flag{
	{Name: "context", Kind: FlagString, Desc: "Context aus der Konfiguration wählen"},
	{Name: "org", Kind: FlagString, Desc: "Organisation überschreiben"},
	{Name: "base-url", Kind: FlagString, Desc: "Instanz überschreiben (muss auf der Allowlist stehen)"},
	{Name: "q", Kind: FlagList, Desc: "Query-Parameter key=value (wiederholbar)"},
	{Name: "set", Kind: FlagList, Desc: "Body-Feld pfad=wert (wiederholbar, Wert als JSON-Literal sonst String)"},
	{Name: "body", Kind: FlagString, Desc: "Kompletter Body: JSON, @datei oder - für stdin"},
	{Name: "fields", Kind: FlagString, Desc: "Ausgabe auf Felder projizieren, z. B. id,adresse.stadt"},
	{Name: "pretty", Kind: FlagBool, Desc: "Ausgabe einrücken (für Menschen)"},
	{Name: "table", Kind: FlagBool, Desc: "Ausgabe als Tabelle (für Menschen; Env: IMMOJUMP_OUTPUT=table)"},
	{Name: "readonly", Kind: FlagBool, Desc: "Nur lesende Befehle zulassen"},
	{Name: "allow", Kind: FlagString, Desc: "Erlaubte Risk-Level, z. B. read,write (Env: IMMOJUMP_ALLOW)"},
	{Name: "idempotency-key", Kind: FlagString, Desc: "Wird als Idempotency-Key-Header mitgeschickt; Befehle mit mehreren Requests hängen je Stapel -b<N> bzw. je Dokument -<id> an"},
	{Name: "timeout", Kind: FlagString, Desc: "Timeout je Versuch in Sekunden (Default 60, documents upload 300 je Stapel); lesende Aufrufe dürfen nach einem Timeout wiederholen, Schreibaufrufe nie"},
	{Name: "retries", Kind: FlagString, Desc: "Wiederholungen bei 429/502/503/504 und Netzwerkfehlern (Default 2, also höchstens 3 Versuche); " +
		"gilt für lesende Aufrufe und idempotente Stapel (units import mit id/extern_id, units fields-set); " +
		"documents analyze/analyze-all warten nur ein 429 ab; andere Schreibbefehle nie"},
	{Name: "verbose", Kind: FlagBool, Desc: "Methode und aufgerufene URL vor dem Request auf stderr zeigen"},
	{Name: "version", Kind: FlagBool, Desc: "Version ausgeben"},
	{Name: "help", Kind: FlagBool, Desc: "Hilfe zur jeweiligen Ebene ausgeben"},
	{Name: "h", Kind: FlagBool, Desc: "Kurzform von --help"},
}

// fullUserFlagDesc erklärt --full bei auth login und auth status. Beide
// Befehle antworten sonst kompakt: Das vollständige Nutzerobjekt ist als
// Anmeldebestätigung reine Kontextverschwendung.
const fullUserFlagDesc = "Vollständige Antwort von /api/user/me ausgeben statt id/username plus Rolle"

// einheitentypDesc nennt die Werte des Enums UnitType (immo-calc
// modules/unit.py). Einen anderen Wert („Wohnung“) lässt das Backend ohne
// chris2k20/immo-calc#1841 erst am Postgres-Enum scheitern: HTTP 500.
const einheitentypDesc = "Einheitentyp: wohnen, gewerbe, stellplatz, garage oder sonstiges"

// etageDesc nennt die kanonischen Werte von unit.floor (immo-calc #2324,
// normalize_floor in modules/schemas/unit_payload_schema.py). Eine bloße Zahl
// („2“) oder „2. Stock“ lehnt das Backend mit 400 ab.
const etageDesc = "Etage: UG, EG, 1. OG … 30. OG oder DG; das Backend versteht auch „Erdgeschoss“, „1.OG“, „OG 3“, „Souterrain“ (keine bloße Zahl)"

// erneuertDesc beschreibt bad_erneuert/boden_erneuert (immo-calc #2327,
// _Erneuerungsjahr in modules/schemas/unit_payload_schema.py): ganze Jahreszahl
// von 1800 bis zum laufenden Jahr, sonst 400.
const erneuertDesc = "erneuert im Jahr, z. B. 2019 (ganze Zahl von 1800 bis zum laufenden Jahr)"

// unitListFlags sind die Filter beider Einheitenlisten (unit_routes.py,
// _read_list_filters). --limit steht je Befehl davor, weil die Defaults
// verschieden sind.
var unitListFlags = []Flag{
	{Name: "offset", Kind: FlagNumber, Desc: "ab dieser Position (0-basiert); mit --all der Startpunkt"},
	{Name: "extern-id", Kind: FlagString, Desc: "nur die Einheit mit dieser Nummer des Verkäufers"},
	{Name: "type", Kind: FlagString, Desc: einheitentypDesc},
	{Name: "vacant", Kind: FlagBool, Desc: "nur Leerstand (Ist-Miete 0 oder leer); --vacant=false nur vermietete"},
	{Name: "all", Kind: FlagBool, Desc: allPagesDesc},
}

var unitListQuery = []FlagQuery{
	{Flag: "limit", Key: "limit"},
	{Flag: "offset", Key: "offset"},
	{Flag: "extern-id", Key: "extern_id"},
	{Flag: "type", Key: "type"},
	{Flag: "vacant", Key: "vacant"},
}

// allPagesDesc erklärt --all einheitlich für jeden blätterbaren Befehl.
const allPagesDesc = "alle Seiten holen (je 500, --limit ändert die Seitengröße) und als ein Array ausgeben"

// fieldModelDesc nennt die Modelle, an denen es eigene Felder gibt
// (ALLOWED_MODELS in custom_field_routes.py).
const fieldModelDesc = "Modell: unit, immobilie, contact, activity oder deal"

// documentCategoryDesc nennt die Dokumentarten (document_categories.py).
const documentCategoryDesc = "Dokumentart: expose, mieterliste, mietvertrag, energieausweis, grundbuch, grundriss, " +
	"wohnflaechenberechnung, betriebskosten, teilungserklaerung, wirtschaftsplan, hausgeldabrechnung, weg_protokoll, " +
	"baulasten, altlasten, bauunterlagen, versicherung, kaufvertrag, rechnung, finanzierung oder sonstiges"

// analysisStatusDesc nennt die Werte von dokument.analysis_status.
const analysisStatusDesc = "Analyse-Status: not_started, queued, processing, completed oder failed"

// dealFlags sind die Sugar-Flags von deals create und deals update — Feldnamen
// aus DealSchema (modules/schemas/deal_schema.py). Alle übrigen Felder
// (description, currency, expected_close_date, assignee_ids, tag_ids …) gehen
// über --set.
var dealFlags = []Flag{
	{Name: "name", Kind: FlagString, Desc: "Name des Deals"},
	{Name: "status-id", Kind: FlagNumber, Desc: "ID der Phase (Deal-Pipeline: pipelines statuses <pipeline-id>)"},
	{Name: "deal-amount", Kind: FlagNumber, Desc: "Volumen in Euro, z. B. 1250000 oder 249999.50"},
	{Name: "probability", Kind: FlagNumber, Desc: "Abschlusswahrscheinlichkeit in Prozent (0–100)"},
	{Name: "immobilie-ids", Kind: FlagList,
		Desc: "IDs der Immobilien, kommagetrennt oder wiederholt; ersetzt die Zuordnung, leer löst alle"},
	{Name: "contact-ids", Kind: FlagList,
		Desc: "IDs (UUID) der Kontakte, kommagetrennt oder wiederholt; ersetzt die Zuordnung, leer löst alle"},
}

var dealBody = []FlagBody{
	{Flag: "name", Key: "name"},
	{Flag: "status-id", Key: "status_id"},
	{Flag: "deal-amount", Key: "deal_amount"},
	{Flag: "probability", Key: "probability"},
	{Flag: "immobilie-ids", Key: "immobilie_ids"},
	{Flag: "contact-ids", Key: "contact_ids"},
}

// idArg ist die häufigste Argument-Definition.
func idArg(desc string) []Arg { return []Arg{{Name: "id", Desc: desc}} }

// objekttypDesc nennt die Codes, die das Backend für `type` annimmt
// (modules/property_types.py). Bezeichnungen wie „Mehrfamilienhaus“ bildet es
// selbst auf den Code ab; einen unbekannten Typ lehnt es mit 400 und
// valid_values ab, statt ihn wie früher erst beim INSERT scheitern zu lassen.
const objekttypDesc = "Objekttyp: ETW, EFH, MFH, WGH, GEW oder Sonstiges"

// Registry ist die vollständige Befehlstabelle.
var Registry = []Spec{
	// --- auth -------------------------------------------------------------
	{
		Resource: "auth", Verb: "login", Risk: RiskRead,
		Summary: "Context anlegen oder aktualisieren und gegen die Instanz prüfen",
		Method:  "GET", Path: "/api/user/me", Special: SpecialAuthLogin,
		Flags: []Flag{
			{Name: "token", Kind: FlagString, Desc: "API-Token (Einstellungen → API-Zugang)"},
			{Name: "token-env", Kind: FlagString, Desc: "Name der Env-Variablen mit dem Token (statt Klartext)"},
			{Name: "organisation", Kind: FlagString, Desc: "Organisations-ID für diesen Context"},
			{Name: "no-browser", Kind: FlagBool,
				Desc: "Browser nicht öffnen, nur die Adresse der Token-Seite nennen"},
			{Name: "full", Kind: FlagBool, Desc: fullUserFlagDesc},
		},
		Example: "immojump auth login --context prod --base-url https://immojump.de --organisation <org-id> --token <token>",
	},
	{
		Resource: "auth", Verb: "status", Risk: RiskRead,
		Summary: "Aufgelöste Konfiguration zeigen und gegen /api/user/me prüfen",
		Method:  "GET", Path: "/api/user/me", Special: SpecialAuthStatus,
		Flags: []Flag{
			{Name: "full", Kind: FlagBool, Desc: fullUserFlagDesc},
		},
		Example: "immojump auth status",
	},

	// --- context (rein lokal) ---------------------------------------------
	{
		Resource: "context", Verb: "list", Risk: RiskRead, Local: true, Special: SpecialContextList,
		Summary: "Alle konfigurierten Contexts auflisten",
		Example: "immojump context list",
	},
	{
		Resource: "context", Verb: "current", Risk: RiskRead, Local: true, Special: SpecialContextCurrent,
		Summary: "Aktiven Context zeigen",
		Example: "immojump context current",
	},
	{
		Resource: "context", Verb: "use", Risk: RiskRead, Local: true, Special: SpecialContextUse,
		Summary: "Aktiven Context wechseln",
		Args:    []Arg{{Name: "name", Desc: "Name des Contexts"}},
		Example: "immojump context use beta",
	},
	{
		Resource: "context", Verb: "delete", Risk: RiskWrite, Local: true, Special: SpecialContextDelete,
		Summary: "Context aus der lokalen Konfiguration entfernen",
		Args:    []Arg{{Name: "name", Desc: "Name des Contexts"}},
		Example: "immojump context delete beta",
	},

	// --- contacts ---------------------------------------------------------
	{
		Resource: "contacts", Verb: "list", Risk: RiskRead,
		Summary: "Kontakte auflisten", Method: "GET", Path: "/api/contacts",
		QueryHints: []QueryHint{
			{"slim", "true = ohne die Aktivitäten jedes Kontakts (deutlich kleiner und schneller)"},
			{"q", "Freitext über Name, E-Mail, Telefon, Firma, Rolle, Adresse"},
			{"page", "Seite (ab 1); erst damit kommt ein Envelope statt aller Treffer"},
			{"per_page", "Treffer pro Seite (Default 50, max. 200)"},
			{"sort", "last_name, first_name, email, created_at, updated_at, last_activity_at …"},
			{"order", "asc (Default) oder desc"},
			{"status_id", "nur diese Phase; none = Kontakte ohne Status"},
			{"tag_ids", "Tag-IDs, kommagetrennt oder wiederholt"},
			{"tag_match", "all (Default, alle Tags) oder any (mindestens einer)"},
		},
		Example: "immojump contacts list -q slim=true -q per_page=25 --fields items.id,items.first_name,items.last_name",
	},
	{
		Resource: "contacts", Verb: "get", Risk: RiskRead,
		Summary: "Einen Kontakt laden", Method: "GET", Path: "/api/contacts/{id}",
		Args:    idArg("ID des Kontakts"),
		Example: "immojump contacts get 42",
	},
	{
		Resource: "contacts", Verb: "create", Risk: RiskWrite,
		Summary: "Kontakt anlegen", Method: "POST", Path: "/api/contacts",
		Example: "immojump contacts create --set first_name=Ada --set last_name=Lovelace",
	},
	{
		Resource: "contacts", Verb: "update", Risk: RiskWrite,
		Summary: "Kontakt ändern", Method: "PUT", Path: "/api/contacts/{id}",
		Args:    idArg("ID des Kontakts"),
		Example: "immojump contacts update 42 --set email=ada@example.com",
	},
	{
		Resource: "contacts", Verb: "set-status", Risk: RiskWrite,
		Summary: "Kontakt in eine andere Phase schieben", Method: "PUT", Path: "/api/contacts/{id}/status",
		Args:    idArg("ID des Kontakts"),
		Example: "immojump contacts set-status 42 --set status_id=7",
	},
	{
		Resource: "contacts", Verb: "delete", Risk: RiskDestructive,
		Summary: "Kontakt löschen", Method: "DELETE", Path: "/api/contacts/{id}",
		Args:    idArg("ID des Kontakts"),
		Example: "immojump contacts delete 42",
	},
	{
		Resource: "contacts", Verb: "activities", Risk: RiskRead,
		Summary: "Aktivitäten eines Kontakts", Method: "GET", Path: "/api/contacts/{id}/activities",
		Args:    idArg("ID des Kontakts"),
		Example: "immojump contacts activities 42",
	},
	{
		Resource: "contacts", Verb: "immobilien", Risk: RiskRead,
		Summary: "Immobilien eines Kontakts", Method: "GET", Path: "/api/contacts/{id}/immobilien",
		Args:    idArg("ID des Kontakts"),
		Example: "immojump contacts immobilien 42",
	},

	// --- immobilien -------------------------------------------------------
	{
		Resource: "immobilien", Verb: "list", Risk: RiskRead,
		Summary: "Immobilien auflisten", Method: "GET", Path: "/api/v2/immobilien",
		QueryHints: []QueryHint{
			{"slim", "true = reduziertes Feldset; die stärkste Ersparnis überhaupt (wirkt nur ohne page)"},
			{"page", "Seite (ab 1); liefert einen Envelope {items, pagination} — dann ohne slim"},
			{"per_page", "Treffer pro Seite (Default 20)"},
			{"sort", "created_at (Default), name, kaufpreis, wohnflaeche oder preis_pro_qm"},
			{"order", "desc (Default) oder asc"},
		},
		Example: "immojump immobilien list -q slim=true --fields id,name",
	},
	{
		Resource: "immobilien", Verb: "search", Risk: RiskRead,
		Summary: "Immobilien suchen", Method: "GET", Path: "/api/v2/immobilien/search",
		QueryHints: []QueryHint{
			{"search", "Suchbegriff über Name und Adresse (heißt hier search, nicht q)"},
			{"tag_ids", "Tag-IDs, wiederholt angeben (?tag_ids=a&tag_ids=b); ODER-verknüpft"},
			{"status_ids", "Phasen-IDs, wiederholt angeben; ODER-verknüpft"},
			{"page", "Seite (Default 1); die Antwort ist immer {items, pagination}"},
			{"per_page", "Treffer pro Seite (Default 20)"},
			{"sort", "created_at (Default), name, kaufpreis, wohnflaeche oder preis_pro_qm"},
			{"order", "desc (Default) oder asc"},
		},
		Example: "immojump immobilien search -q search=Köln --fields items.id,items.name",
	},
	{
		Resource: "immobilien", Verb: "get", Risk: RiskRead,
		Summary: "Eine Immobilie laden", Method: "GET", Path: "/api/v2/immobilien/{id}",
		Args: idArg("ID der Immobilie"),
		Flags: []Flag{
			{Name: "exclude", Kind: FlagString,
				Desc: "Teile weglassen, kommagetrennt: units, dokumente, owners, loans, tags (gemessen: 300 Einheiten ≈ 100 KB Antwort); ein anderer Wert ergibt 400 mit valid_values"},
		},
		Query:   []FlagQuery{{Flag: "exclude", Key: "exclude"}},
		Example: "immojump immobilien get 5 --exclude units,dokumente",
	},
	{
		Resource: "immobilien", Verb: "create", Risk: RiskWrite,
		Summary: "Immobilie anlegen", Method: "POST", Path: "/api/v2/immobilien",
		Flags: []Flag{
			{Name: "type", Kind: FlagString, Desc: objekttypDesc + " (ohne Angabe: ETW)"},
		},
		Body:    []FlagBody{{Flag: "type", Key: "type"}},
		Example: `immojump immobilien create --set name='MFH Köln' --type MFH`,
	},
	{
		// PUT auf die Immobilie liest im Backend nur status_id — der frühere
		// Befehl `update` versprach ein Vollupdate und verlor jede Feldänderung.
		Resource: "immobilien", Verb: "set-status", Risk: RiskWrite,
		Summary: "Immobilie in eine andere Phase schieben oder aus der Pipeline nehmen (Felder ändert patch)",
		Method:  "PUT", Path: "/api/v2/immobilien/{id}",
		Args: idArg("ID der Immobilie"),
		Flags: []Flag{
			{Name: "status-id", Kind: FlagNumber, Desc: "ID der Ziel-Phase (pipelines statuses <pipeline-id>)"},
			{Name: "remove-status", Kind: FlagBool, Desc: "Aus der Pipeline nehmen (schickt status_id: null)"},
		},
		Body: []FlagBody{
			{Flag: "status-id", Key: "status_id"},
			{Flag: "remove-status", Key: "status_id", Null: true},
		},
		EmptyBodyHint: "Ziel fehlt: --status-id <id> oder --remove-status",
		Example:       "immojump immobilien set-status 5 --status-id 7",
	},
	{
		Resource: "immobilien", Verb: "patch", Risk: RiskWrite,
		Summary: "Einzelne Felder einer Immobilie ändern (Phase ändert set-status)", Method: "PATCH", Path: "/api/v2/immobilien/{id}",
		Args: idArg("ID der Immobilie"),
		Flags: []Flag{
			{Name: "type", Kind: FlagString, Desc: objekttypDesc},
		},
		Body:    []FlagBody{{Flag: "type", Key: "type"}},
		Example: "immojump immobilien patch 5 --set kaufpreis=239000",
	},
	{
		Resource: "immobilien", Verb: "delete", Risk: RiskDestructive,
		Summary: "Immobilie löschen", Method: "DELETE", Path: "/api/v2/immobilien/{id}",
		Args:    idArg("ID der Immobilie"),
		Example: "immojump immobilien delete 5",
	},
	{
		Resource: "immobilien", Verb: "contacts", Risk: RiskRead,
		Summary: "Kontakte zu einer Immobilie", Method: "GET", Path: "/api/v2/immobilien/{id}/contacts",
		Args:    idArg("ID der Immobilie"),
		Example: "immojump immobilien contacts 5",
	},
	{
		Resource: "immobilien", Verb: "duplicate", Risk: RiskWrite,
		Summary: "Immobilie duplizieren", Method: "POST", Path: "/api/v2/immobilien/{id}/duplicate",
		Args:    idArg("ID der Immobilie"),
		Example: "immojump immobilien duplicate 5",
	},
	{
		// Bewusst der einzige Stand-Befehl: POST …/stand/gesehen setzte den
		// Besuch des Nutzers zurück, „Einsprechen“ braucht seine Kontrolle.
		Resource: "immobilien", Verb: "stand", Risk: RiskRead, Special: SpecialImmobilienStand,
		Summary: "Stand der Dinge zu einer Immobilie: Kernsatz, Punkte mit Quellen, offene Zusagen, Neues seit dem letzten Besuch",
		Method:  "GET", Path: "/api/immobilien/{id}/stand",
		Args: idArg("ID der Immobilie"),
		Notes: []string{
			"Antwortet auf „Wie ist der Stand bei Objekt X?“. Ergänzend: `activities for-immobilie` (alle Aktivitäten), `intelligence get` (Chancen, Risiken, nächste Schritte).",
			"`{\"aktiv\": false}`: für diese Organisation nicht freigeschaltet oder kein Zugriff. `stand: null` mit `in_arbeit: true`: wird gerade erstellt, später erneut abrufen. Beides ist Exit 0, der Grund steht als Warnzeile auf stderr.",
			"`neu_seit_besuch` nennt höchstens fünf neue Einträge seit dem letzten Besuch in immoJUMP (`anzahl` zählt alle), `variante` ist ankauf oder bestand; ältere Server liefern beide Felder nicht. Der Abruf zählt nicht als Besuch. Hat ein Objekt genug Verlauf, aber noch keinen Stand, merkt der erste Abruf eine Zusammenfassung vor (begrenzt je Organisation und Tag); später erneut abrufen.",
			"`--table` gibt statt JSON einen lesbaren Text aus.",
		},
		Example: "immojump immobilien stand 5",
	},

	{Resource: "intelligence", Verb: "get", Method: "GET", Path: "/api/immobilien/{id}/intelligence", Args: idArg("ID der Immobilie"), Risk: RiskRead, Summary: "Suchprofil, Unterlagen, Chancen, Risiken und nächste Schritte laden", Example: "immojump intelligence get 5"},
	{Resource: "intelligence", Verb: "analyze", Method: "POST", Path: "/api/immobilien/{id}/intelligence/analyze", Args: idArg("ID der Immobilie"), Risk: RiskExternal, Summary: "Unterlagen vertieft bewerten; verbraucht eine KI-Analyse", Example: "immojump intelligence analyze 5"},
	{Resource: "intelligence", Verb: "settings", Method: "PUT", Path: "/api/immobilien/{id}/intelligence/settings", Args: idArg("ID der Immobilie"), Risk: RiskWrite, Summary: "Persönliches Suchprofil, Prüfphase oder Unterlagenstatus ändern", Example: "immojump intelligence settings 5 --set phase=purchase"},
	{Resource: "intelligence", Verb: "decisions", Method: "GET", Path: "/api/immobilien/{id}/intelligence/decisions", Args: idArg("ID der Immobilie"), Risk: RiskRead, Summary: "Eigene Objektentscheidungen laden", Example: "immojump intelligence decisions 5"},
	{Resource: "intelligence", Verb: "decide", Method: "POST", Path: "/api/immobilien/{id}/intelligence/decisions", Args: idArg("ID der Immobilie"), Risk: RiskWrite, Summary: "Explizite Objektentscheidung mit Grund und Anfrage-ID speichern", Example: "immojump intelligence decide 5 --set outcome=reject --set reason=renovation --set request_id=00000000-0000-0000-0000-000000000002"},
	// --- units ------------------------------------------------------------
	// Jede neu angelegte Immobilie bringt eine leere Standard-Einheit „Einheit 1“
	// mit (0 m², Miete 0). Die erste echte Einheit gehört dort hinein — eine
	// zweite daneben ließe sie leer in der Mieterliste stehen.
	{
		Resource: "units", Verb: "list", Risk: RiskRead, Paged: true,
		Summary: "Einheiten einer Immobilie auflisten (neue Immobilien haben schon eine leere „Einheit 1“ — per units update befüllen)",
		Method:  "GET", Path: "/api/units/immobilie/{immobilie-id}/units",
		Args: []Arg{{Name: "immobilie-id", Desc: "ID der Immobilie"}},
		Flags: append([]Flag{
			{Name: "limit", Kind: FlagNumber, Desc: "Einheiten je Seite (1–500); damit kommt der Umschlag {items, total, limit, offset} statt des Arrays"},
		}, unitListFlags...),
		Query:   unitListQuery,
		Example: "immojump units list 5 --vacant --fields id,einheit,livingspace",
	},
	{
		Resource: "units", Verb: "list-org", Risk: RiskRead, Paged: true,
		Summary: "Einheiten der ganzen Organisation auflisten, jede mit immobilie_name (immer als Umschlag {items, total, limit, offset})",
		Method:  "GET", Path: "/api/units/organisation/{org}/units",
		Flags: append([]Flag{
			{Name: "limit", Kind: FlagNumber, Desc: "Einheiten je Seite (Default 100, höchstens 500)"},
			{Name: "immobilie-id", Kind: FlagString, Desc: "nur Einheiten dieser Immobilie"},
		}, unitListFlags...),
		Query:   append([]FlagQuery{{Flag: "immobilie-id", Key: "immobilie_id"}}, unitListQuery...),
		Example: "immojump units list-org --vacant --all --fields immobilie_name,einheit,livingspace,soll_rent",
	},
	{
		Resource: "units", Verb: "import", Risk: RiskWrite, Special: SpecialUnitsImport,
		Summary: "Einheiten aus einer Mieterliste anlegen oder aktualisieren (in Stapeln, Abgleich über id bzw. extern_id)",
		Method:  "POST", Path: "/api/units/immobilie/{immobilie-id}/units/bulk",
		Calls: []string{
			"GET /api/units/immobilie/{immobilie-id}/units (alle Seiten: id und extern_id auf vorhandene Einheiten auflösen)",
		},
		Args: []Arg{{Name: "immobilie-id", Desc: "ID der Immobilie"}},
		Flags: []Flag{
			{Name: "file", Kind: FlagString, Required: true,
				Desc: "Mieterliste: NDJSON (eine Einheit je Zeile), JSON-Array (oder {\"units\": [...]} ohne weitere Schlüssel) oder CSV; - liest stdin"},
			{Name: "format", Kind: FlagString, Desc: "ndjson, json oder csv (ohne Angabe: aus der Endung, bei stdin aus dem ersten Zeichen)"},
			{Name: "batch-size", Kind: FlagNumber, Desc: "Einheiten je Stapel (1–500, Default 500)"},
			{Name: "dry-run", Kind: FlagBool, Desc: "nur prüfen und zählen, nichts speichern"},
			{Name: "decimal-comma", Kind: FlagBool, Desc: "CSV: Zahlen mit Dezimalkomma (62,5 und 1.250,50)"},
			{Name: "delimiter", Kind: FlagString, Desc: "CSV-Trennzeichen ; oder , (ohne Angabe: das häufigere in der Kopfzeile)"},
		},
		Notes: []string{
			"Felder je Einheit wie im Backend: extern_id, einheit, type, livingspace, rooms, ist_rent, soll_rent, soll_rent2, note, order, lease_start_date, last_rent_increase_date, soll_rent_from, planned_sale_date, floor, bad_erneuert, boden_erneuert, id.",
			"Erneut ausführen ist sicher: Einheiten mit id oder extern_id werden wiedergefunden und nur geändert, was mitkommt. Zeilen ohne beides legt jeder Lauf neu an.",
			"Jeder Stapel ist für sich alles oder nichts. Scheitert Stapel k, sind die Stapel davor gespeichert: ihre Summe steht mit complete: false auf stdout, committed_batches in der Fehlerzeile; errors[].index zeigt in die Datei, line auf die Zeile. Nach der Korrektur einfach die ganze Datei erneut importieren.",
			"Eine id oder extern_id, die in der Datei doppelt steht, bricht vor dem ersten Stapel ab (Exit 11, DUPLICATE_KEY) — ebenso zwei Einträge, die über id und extern_id dieselbe vorhandene Einheit treffen.",
			"CSV: Kopfzeile aus den Feldnamen; leere Zelle = Feld weglassen; livingspace, rooms, ist_rent, soll_rent, soll_rent2 und order werden Zahlen, alles andere bleibt Text. Zahlen streng: ohne Schalter nur 62.5, mit --decimal-comma nur 62,5 oder 1.250,50; „1.250“ in einer ;-CSV ohne Schalter ist mehrdeutig; in einer ,-CSV ist der Punkt immer Dezimalpunkt — auch „1.250“ in Anführungszeichen ist dort 1,25. Jede Abweichung: Exit 11 mit Zeile und Spalte, bevor etwas gesendet wird.",
			"--dry-run prüft jeden Stapel einzeln: Anlagen aus Stapel 1 sieht Stapel 2 dabei nicht.",
			"Stapel werden bei 429/502/503/504 und Netzwerkfehlern wiederholt (--retries), aber nur, wenn jede Zeile id oder extern_id trägt; nach einem Timeout nie. Gelang ein Stapel erst nach einem Versuch, der angekommen sein kann (5xx, Netzwerk), steht ambiguous_retry: true (mit ambiguous_batches) in der Summe — created/unchanged dieses Stapels können dann abweichen.",
		},
		Example: "immojump units import 5 --file mieter.ndjson --dry-run",
	},
	{
		Resource: "units", Verb: "fields-get", Risk: RiskRead, Special: SpecialUnitsFieldsGet,
		Summary: "Eigene Feldwerte aller Einheiten einer Immobilie: ein Array [{id, extern_id, einheit, values: {<Feldname>: wert}}]",
		Method:  "POST", Path: "/api/custom-fields/values/batch/read",
		Calls: []string{
			"GET /api/units/immobilie/{immobilie-id}/units (alle Seiten)",
			"GET /api/custom-fields/definitions?model=unit (Feld-ID → Name)",
		},
		Args:    []Arg{{Name: "immobilie-id", Desc: "ID der Immobilie"}},
		Example: "immojump units fields-get 5 --fields extern_id,values.Marktmiete",
	},
	{
		Resource: "units", Verb: "fields-set", Risk: RiskWrite, Special: SpecialUnitsFieldsSet,
		Summary: "Eigene Feldwerte vieler Einheiten setzen, je 500 ein PUT (extern_id → id über die Einheitenliste; null leert ein Feld)",
		Method:  "PUT", Path: "/api/custom-fields/values/batch",
		Calls: []string{
			"GET /api/units/immobilie/{immobilie-id}/units (alle Seiten, extern_id → id)",
			"GET /api/custom-fields/definitions?model=unit (Feldname ↔ Feld-ID; ohne Organisation oder bei Fehler wird nichts geschrieben)",
		},
		Notes: []string{
			"Setzt die Eingabe dasselbe Feld derselben Einheit mehrfach (auch über extern_id/id, Feldname/Feld-ID oder Schreibweise — verglichen wie im Backend, „Straße“ = „STRASSE“), endet der Aufruf vor dem ersten PUT mit Exit 11 (DUPLICATE_FIELD) — über Stapel hinweg überschriebe der spätere Wert sonst still den früheren.",
		},
		Args: []Arg{{Name: "immobilie-id", Desc: "ID der Immobilie, zu der die Einheiten gehören"}},
		Flags: []Flag{
			{Name: "file", Kind: FlagString, Required: true,
				Desc: "NDJSON oder JSON-Array, je Datensatz {\"extern_id\"|\"id\": …, \"values\": {\"<Feldname oder Feld-ID>\": wert}}; - liest stdin"},
			{Name: "format", Kind: FlagString, Desc: "ndjson oder json (ohne Angabe: aus der Endung, bei stdin aus dem ersten Zeichen)"},
		},
		Example: "immojump units fields-set 5 --file marktmieten.ndjson",
	},
	{
		// Die Flags sind genau die Felder, die die Route liest
		// (modules/routes/unit_routes.py) — mit den Defaults des Backends.
		Resource: "units", Verb: "create", Risk: RiskWrite,
		Summary: "Weitere Einheit anlegen (die leere „Einheit 1“ einer neuen Immobilie zuerst per units update befüllen)",
		Method:  "POST", Path: "/api/units/unit/{immobilie-id}",
		Args: []Arg{{Name: "immobilie-id", Desc: "ID der Immobilie"}},
		Flags: []Flag{
			{Name: "einheit", Kind: FlagString, Desc: "Bezeichnung, z. B. „WE 2“ oder „EG links“"},
			{Name: "floor", Kind: FlagString, Desc: etageDesc},
			{Name: "bad-erneuert", Kind: FlagNumber, Desc: "Bad zuletzt " + erneuertDesc},
			{Name: "boden-erneuert", Kind: FlagNumber, Desc: "Böden zuletzt " + erneuertDesc},
			{Name: "type", Kind: FlagString, Desc: einheitentypDesc + " (ohne Angabe: wohnen)"},
			{Name: "livingspace", Kind: FlagNumber, Desc: "Fläche in m²; bei Garage und Stellplatz 0"},
			{Name: "rooms", Kind: FlagNumber, Desc: "Zimmerzahl, z. B. 2.5"},
			{Name: "ist-rent", Kind: FlagNumber, Desc: "Ist-Kaltmiete in €/Monat (ohne Angabe: 0)"},
			{Name: "soll-rent", Kind: FlagNumber, Desc: "Soll-Miete, erstes Szenario, in €/Monat (ohne Angabe: wie --ist-rent)"},
			{Name: "soll-rent2", Kind: FlagNumber, Desc: "Soll-Miete, zweites Szenario, in €/Monat (ohne Angabe: wie --soll-rent)"},
			{Name: "note", Kind: FlagString, Desc: "Notiz, z. B. Mieter oder Leerstand"},
			{Name: "order", Kind: FlagNumber, Desc: "Position in der Mieterliste (ohne Angabe: ans Ende, hinter „Einheit 1“ und alle vorhandenen)"},
			{Name: "lease-start-date", Kind: FlagString, Desc: "Mietbeginn als YYYY-MM-DD oder DD.MM.YYYY"},
			{Name: "last-rent-increase-date", Kind: FlagString, Desc: "Letzte Mieterhöhung als YYYY-MM-DD oder DD.MM.YYYY"},
			{Name: "soll-rent-from", Kind: FlagString,
				Desc: "Prognose: ab diesem Tag gilt --soll-rent statt --ist-rent, z. B. Neuvermietung; YYYY-MM-DD oder DD.MM.YYYY (ohne Angabe: keine Änderung geplant)"},
			{Name: "planned-sale-date", Kind: FlagString,
				Desc: "Prognose: geplanter Einzelverkauf zum Ende dieses Monats, Preis aus dem Aufteiler-Rechner; YYYY-MM-DD oder DD.MM.YYYY"},
		},
		Body: []FlagBody{
			{Flag: "einheit", Key: "einheit"},
			{Flag: "floor", Key: "floor"},
			{Flag: "bad-erneuert", Key: "bad_erneuert"},
			{Flag: "boden-erneuert", Key: "boden_erneuert"},
			{Flag: "type", Key: "type"},
			{Flag: "livingspace", Key: "livingspace"},
			{Flag: "rooms", Key: "rooms"},
			{Flag: "ist-rent", Key: "ist_rent"},
			{Flag: "soll-rent", Key: "soll_rent"},
			{Flag: "soll-rent2", Key: "soll_rent2"},
			{Flag: "note", Key: "note"},
			{Flag: "order", Key: "order"},
			{Flag: "lease-start-date", Key: "lease_start_date"},
			{Flag: "last-rent-increase-date", Key: "last_rent_increase_date"},
			{Flag: "soll-rent-from", Key: "soll_rent_from"},
			{Flag: "planned-sale-date", Key: "planned_sale_date"},
		},
		Example: "immojump units create 5 --einheit 'WE 2' --livingspace 62.5 --rooms 2 --ist-rent 540",
	},
	{
		// Anders als create setzt update keine Defaults: Wer „Einheit 1“ nur mit
		// --ist-rent befüllt, behält dort beide Soll-Mieten auf 0 (gemessen).
		Resource: "units", Verb: "update", Risk: RiskWrite,
		Summary: "Einheit ändern (nur gesetzte Felder ändern sich; die Soll-Mieten ziehen nicht mit)",
		Method:  "PUT", Path: "/api/units/unit/{unit-id}",
		Args: []Arg{{Name: "unit-id", Desc: "ID der Einheit"}},
		Flags: []Flag{
			{Name: "einheit", Kind: FlagString, Desc: "Bezeichnung, z. B. „WE 1“"},
			{Name: "floor", Kind: FlagString, Desc: etageDesc + " (löschen: --set floor=null)"},
			{Name: "bad-erneuert", Kind: FlagNumber, Desc: "Bad zuletzt " + erneuertDesc + " (löschen: --set bad_erneuert=null)"},
			{Name: "boden-erneuert", Kind: FlagNumber, Desc: "Böden zuletzt " + erneuertDesc + " (löschen: --set boden_erneuert=null)"},
			{Name: "type", Kind: FlagString, Desc: einheitentypDesc},
			{Name: "livingspace", Kind: FlagNumber, Desc: "Fläche in m²; bei Garage und Stellplatz 0"},
			{Name: "rooms", Kind: FlagNumber, Desc: "Zimmerzahl"},
			{Name: "ist-rent", Kind: FlagNumber, Desc: "Ist-Kaltmiete in €/Monat"},
			{Name: "soll-rent", Kind: FlagNumber, Desc: "Soll-Miete, erstes Szenario, in €/Monat („Einheit 1“ startet mit 0)"},
			{Name: "soll-rent2", Kind: FlagNumber, Desc: "Soll-Miete, zweites Szenario, in €/Monat („Einheit 1“ startet mit 0)"},
			{Name: "note", Kind: FlagString, Desc: "Notiz, z. B. Mieter oder Leerstand"},
			{Name: "order", Kind: FlagNumber, Desc: "Position in der Mieterliste"},
			{Name: "lease-start-date", Kind: FlagString,
				Desc: "Mietbeginn als YYYY-MM-DD oder DD.MM.YYYY (löschen: --set lease_start_date=null)"},
			{Name: "last-rent-increase-date", Kind: FlagString,
				Desc: "Letzte Mieterhöhung als YYYY-MM-DD oder DD.MM.YYYY (löschen: --set last_rent_increase_date=null)"},
			{Name: "soll-rent-from", Kind: FlagString,
				Desc: "Prognose: ab diesem Tag gilt die Soll-Miete statt der Ist-Miete; YYYY-MM-DD oder DD.MM.YYYY (löschen: --set soll_rent_from=null)"},
			{Name: "planned-sale-date", Kind: FlagString,
				Desc: "Prognose: geplanter Einzelverkauf zum Ende dieses Monats; YYYY-MM-DD oder DD.MM.YYYY (löschen: --set planned_sale_date=null)"},
		},
		Body: []FlagBody{
			{Flag: "einheit", Key: "einheit"},
			{Flag: "floor", Key: "floor"},
			{Flag: "bad-erneuert", Key: "bad_erneuert"},
			{Flag: "boden-erneuert", Key: "boden_erneuert"},
			{Flag: "type", Key: "type"},
			{Flag: "livingspace", Key: "livingspace"},
			{Flag: "rooms", Key: "rooms"},
			{Flag: "ist-rent", Key: "ist_rent"},
			{Flag: "soll-rent", Key: "soll_rent"},
			{Flag: "soll-rent2", Key: "soll_rent2"},
			{Flag: "note", Key: "note"},
			{Flag: "order", Key: "order"},
			{Flag: "lease-start-date", Key: "lease_start_date"},
			{Flag: "last-rent-increase-date", Key: "last_rent_increase_date"},
			{Flag: "soll-rent-from", Key: "soll_rent_from"},
			{Flag: "planned-sale-date", Key: "planned_sale_date"},
		},
		EmptyBodyHint: "Nichts zu ändern. Setze mindestens ein Feld, z. B. --ist-rent 780 (alle: immojump units update --help)",
		Example:       "immojump units update 9 --einheit 'WE 1' --livingspace 58 --ist-rent 480 --soll-rent 480 --soll-rent2 480",
	},
	{
		Resource: "units", Verb: "delete", Risk: RiskDestructive,
		Summary: "Einheit löschen (die letzte Einheit einer Immobilie lehnt das Backend mit 400 ab)",
		Method:  "DELETE", Path: "/api/units/unit/{unit-id}",
		Args:    []Arg{{Name: "unit-id", Desc: "ID der Einheit"}},
		Example: "immojump units delete 9",
	},

	// --- activities -------------------------------------------------------
	{
		Resource: "activities", Verb: "list", Risk: RiskRead,
		Summary: "Aktivitäten auflisten", Method: "GET", Path: "/api/activities/activities",
		QueryHints: []QueryHint{
			{"q", "Freitext über Titel, Beschreibung, Typ, Status, Priorität"},
			{"type", "ANRUF, BESICHTIGUNG, BRIEF, E-MAIL, MEETING, NOTIZ, SONSTIGES (mehrere kommagetrennt)"},
			{"status", "Geplant, In Bearbeitung, Abgeschlossen, Abgebrochen (mehrere kommagetrennt)"},
			{"priority", "Hoch, Mittel, Niedrig, NA (mehrere kommagetrennt)"},
			{"immobilie", "nur Aktivitäten dieser Immobilie (der Parameter heißt immobilie)"},
			{"overdue", "true = offene Aktivitäten, deren Fälligkeit vorbei ist"},
			{"due", "today oder week — Fälligkeitsfenster, nur offene Aktivitäten"},
			{"page", "Seite (ab 1); erst damit kommt ein Envelope statt aller Treffer"},
			{"per_page", "Treffer pro Seite (Default 25, max. 200)"},
		},
		Example: "immojump activities list -q overdue=true --fields id,title,scheduled_end",
	},
	{
		Resource: "activities", Verb: "get", Risk: RiskRead,
		Summary: "Eine Aktivität laden", Method: "GET", Path: "/api/activities/activities/{id}",
		Args:    idArg("ID der Aktivität"),
		Example: "immojump activities get 3",
	},
	{
		Resource: "activities", Verb: "for-immobilie", Risk: RiskRead,
		Summary: "Aktivitäten zu einer Immobilie",
		Method:  "GET", Path: "/api/activities/activities/immobilie/{immobilie-id}",
		Args:    []Arg{{Name: "immobilie-id", Desc: "ID der Immobilie"}},
		Example: "immojump activities for-immobilie 5",
	},
	{
		Resource: "activities", Verb: "create", Risk: RiskWrite,
		Summary: "Aktivität anlegen", Method: "POST", Path: "/api/activities/activities",
		Example: "immojump activities create --set title='Makler anrufen' --set type=ANRUF --set immobilien_id=5",
	},
	{
		Resource: "activities", Verb: "update", Risk: RiskWrite,
		Summary: "Aktivität ändern", Method: "PUT", Path: "/api/activities/activities/{id}",
		Args:    idArg("ID der Aktivität"),
		Example: "immojump activities update 3 --set status=Abgeschlossen",
	},
	{
		Resource: "activities", Verb: "delete", Risk: RiskDestructive,
		Summary: "Aktivität löschen", Method: "DELETE", Path: "/api/activities/activities/{id}",
		Args:    idArg("ID der Aktivität"),
		Example: "immojump activities delete 3",
	},

	// --- pipelines --------------------------------------------------------
	{
		Resource: "pipelines", Verb: "list", Risk: RiskRead,
		Summary: "Pipelines der Organisation auflisten",
		Method:  "GET", Path: "/api/pipelines/{org}/pipelines",
		Example: "immojump pipelines list",
	},
	{
		Resource: "pipelines", Verb: "create", Risk: RiskWrite,
		Summary: "Pipeline anlegen (nur Admins der Organisation)", Method: "POST", Path: "/api/pipelines/{org}/pipelines",
		Example: "immojump pipelines create --set name=Ankauf --set entity_type=immobilie",
	},
	{
		Resource: "pipelines", Verb: "get", Risk: RiskRead,
		Summary: "Eine Pipeline laden", Method: "GET", Path: "/api/pipelines/pipelines/{id}",
		Args:    idArg("ID der Pipeline"),
		Example: "immojump pipelines get 2",
	},
	{
		Resource: "pipelines", Verb: "update", Risk: RiskWrite,
		Summary: "Pipeline ändern (entity_type nur als Admin und nur, wenn alle Phasen schon diesen Typ haben)",
		Method:  "PUT", Path: "/api/pipelines/pipelines/{id}",
		Args:    idArg("ID der Pipeline"),
		Example: "immojump pipelines update 2 --set name='Ankauf 2026'",
	},
	{
		Resource: "pipelines", Verb: "delete", Risk: RiskDestructive,
		Summary: "Pipeline löschen (nur Admins; Objekte verlieren ihre Phase, Phasen und Vorlagen werden gelöscht)",
		Method:  "DELETE", Path: "/api/pipelines/pipelines/{id}",
		Args:    idArg("ID der Pipeline"),
		Example: "immojump pipelines delete 2",
	},
	{
		Resource: "pipelines", Verb: "statuses", Risk: RiskRead,
		Summary: "Phasen einer Pipeline", Method: "GET", Path: "/api/pipelines/pipelines/{id}/statuses",
		Args:    idArg("ID der Pipeline"),
		Example: "immojump pipelines statuses 2",
	},
	{
		Resource: "pipelines", Verb: "add-status", Risk: RiskWrite,
		Summary: "Phase zu einer Pipeline hinzufügen",
		Method:  "POST", Path: "/api/pipelines/pipelines/{id}/statuses",
		Args:    idArg("ID der Pipeline"),
		Example: "immojump pipelines add-status 2 --set name='Besichtigung'",
	},
	{
		Resource: "pipelines", Verb: "export", Risk: RiskRead, Raw: true,
		Summary: "Pipeline als YAML exportieren", Method: "GET", Path: "/api/pipelines/pipelines/{id}/export",
		Args:    idArg("ID der Pipeline"),
		Example: "immojump pipelines export 2 > ankauf.yaml",
	},
	{
		Resource: "pipelines", Verb: "import", Risk: RiskWrite, Special: SpecialPipelineImport,
		Summary: "Pipeline aus YAML importieren (nur Admins der Organisation)", Method: "POST", Path: "/api/pipelines/pipelines/import",
		Flags: []Flag{
			{Name: "file", Kind: FlagString, Desc: "YAML-Datei; ohne Angabe wird stdin gelesen"},
		},
		Example: "immojump pipelines import --file ankauf.yaml",
	},

	// --- statuses ---------------------------------------------------------
	{
		Resource: "statuses", Verb: "list", Risk: RiskRead,
		Summary: "Alle Phasen auflisten", Method: "GET", Path: "/api/statuses/statuses",
		QueryHints: []QueryHint{
			{"lite", "true = ohne die Aktivitäts-Vorlagen jeder Phase (deutlich kleiner)"},
		},
		Example: "immojump statuses list -q lite=true --fields id,name",
	},
	{
		Resource: "statuses", Verb: "update", Risk: RiskWrite,
		Summary: "Phase ändern (pipeline_id nur innerhalb derselben Organisation und desselben Typs)",
		Method:  "PUT", Path: "/api/statuses/statuses/{id}",
		Args:    idArg("ID der Phase"),
		Example: "immojump statuses update 4 --set name='Geprüft'",
	},
	{
		Resource: "statuses", Verb: "delete", Risk: RiskDestructive,
		Summary: "Phase löschen", Method: "DELETE", Path: "/api/statuses/statuses/{id}",
		Args:    idArg("ID der Phase"),
		Example: "immojump statuses delete 4",
	},
	{
		// Die Route tauscht nicht selbst: Sie schreibt die beiden übergebenen
		// order-Werte zu. Ohne sie antwortet das Backend mit 400.
		Resource: "statuses", Verb: "swap", Risk: RiskWrite,
		Summary: "Reihenfolge zweier Phasen tauschen",
		Method:  "PUT", Path: "/api/statuses/statuses/swap/{current-id}/{target-id}",
		Args: []Arg{
			{Name: "current-id", Desc: "ID der Phase, die verschoben wird"},
			{Name: "target-id", Desc: "ID der Phase, mit der getauscht wird"},
		},
		Flags: []Flag{
			{Name: "current-order", Kind: FlagNumber, Required: true,
				Desc: "Neue Position der ersten Phase (Ganzzahl)"},
			{Name: "target-order", Kind: FlagNumber, Required: true,
				Desc: "Neue Position der zweiten Phase (Ganzzahl)"},
		},
		Body: []FlagBody{
			{Flag: "current-order", Key: "current_status_order"},
			{Flag: "target-order", Key: "target_status_order"},
		},
		Example: "immojump statuses swap 4 5 --current-order 1 --target-order 2",
	},
	{
		Resource: "statuses", Verb: "aliases", Risk: RiskRead,
		Summary: "E-Mail-Aliase einer Phase",
		Method:  "GET", Path: "/api/statuses/statuses/{status-id}/inbound-aliases",
		Args:    []Arg{{Name: "status-id", Desc: "ID der Phase"}},
		Example: "immojump statuses aliases 4",
	},
	{
		Resource: "statuses", Verb: "add-alias", Risk: RiskWrite,
		Summary: "E-Mail-Alias zu einer Phase hinzufügen",
		Method:  "POST", Path: "/api/statuses/statuses/{status-id}/inbound-aliases",
		Args:    []Arg{{Name: "status-id", Desc: "ID der Phase"}},
		Example: "immojump statuses add-alias 4 --set alias=ankauf",
	},

	// --- templates --------------------------------------------------------
	{
		Resource: "templates", Verb: "list", Risk: RiskRead,
		Summary: "Aktivitäts-Vorlagen auflisten",
		Method:  "GET", Path: "/api/activity-templates/activity_templates",
		Example: "immojump templates list",
	},
	{
		Resource: "templates", Verb: "recurring", Risk: RiskRead,
		Summary: "Wiederkehrende Vorlagen auflisten",
		Method:  "GET", Path: "/api/activity-templates/activity_templates/recurring",
		Example: "immojump templates recurring",
	},
	{
		Resource: "templates", Verb: "by-status", Risk: RiskRead,
		Summary: "Vorlagen einer Phase",
		Method:  "GET", Path: "/api/activity-templates/activity_templates/status/{status-id}",
		Args:    []Arg{{Name: "status-id", Desc: "ID der Phase"}},
		Example: "immojump templates by-status 4",
	},
	{
		Resource: "templates", Verb: "get", Risk: RiskRead,
		Summary: "Eine Vorlage laden",
		Method:  "GET", Path: "/api/activity-templates/activity_templates/{id}",
		Args:    idArg("ID der Vorlage (UUID)"),
		Example: "immojump templates get 3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83",
	},
	{
		Resource: "templates", Verb: "create", Risk: RiskWrite,
		Summary: "Vorlage anlegen",
		Method:  "POST", Path: "/api/activity-templates/activity_templates",
		Example: "immojump templates create --set title='Exposé prüfen' --set type=SONSTIGES --set activity_status=Geplant --set priority=Mittel --set status_id=4",
	},
	{
		Resource: "templates", Verb: "update", Risk: RiskWrite,
		Summary: "Vorlage ändern",
		Method:  "PUT", Path: "/api/activity-templates/activity_templates/{id}",
		Args:    idArg("ID der Vorlage (UUID)"),
		Example: "immojump templates update 3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83 --set title='Exposé geprüft'",
	},
	{
		Resource: "templates", Verb: "delete", Risk: RiskDestructive,
		Summary: "Vorlage löschen",
		Method:  "DELETE", Path: "/api/activity-templates/activity_templates/{id}",
		Args:    idArg("ID der Vorlage (UUID)"),
		Example: "immojump templates delete 3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83",
	},
	{
		Resource: "templates", Verb: "batch-move", Risk: RiskWrite,
		Summary: "Mehrere Vorlagen gesammelt in eine Phase verschieben",
		Method:  "POST", Path: "/api/activity-templates/activity_templates/status/batch_move",
		Example: `immojump templates batch-move --set target_status_id=5 --set 'template_ids=["3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83"]'`,
	},

	// --- documents --------------------------------------------------------
	{
		Resource: "documents", Verb: "list", Risk: RiskRead, Paged: true,
		Summary: "Dokumente einer Immobilie auflisten (ohne extrahierter_text; den liefert nur das Einzeldokument)",
		Method:  "GET", Path: "/api/documents/documents",
		Flags: []Flag{
			{Name: "immobilie-id", Kind: FlagString, Desc: "Pflicht für die Route: Dokumente dieser Immobilie (oder -q immobilien_id=…)"},
			{Name: "unit-id", Kind: FlagString, Desc: "nur Dokumente, die dieser Einheit zugeordnet sind"},
			{Name: "category", Kind: FlagString, Desc: documentCategoryDesc},
			{Name: "analysis-status", Kind: FlagString, Desc: analysisStatusDesc},
			{Name: "search", Kind: FlagString, Desc: "Suche in Dateiname und Titel (Query-Parameter q)"},
			{Name: "limit", Kind: FlagNumber, Desc: "Dokumente je Seite (1–500); damit kommt der Umschlag {items, total, limit, offset}"},
			{Name: "offset", Kind: FlagNumber, Desc: "ab dieser Position (0-basiert); mit --all der Startpunkt"},
			{Name: "all", Kind: FlagBool, Desc: allPagesDesc},
		},
		Query: []FlagQuery{
			{Flag: "immobilie-id", Key: "immobilien_id"},
			{Flag: "unit-id", Key: "unit_id"},
			{Flag: "category", Key: "category"},
			{Flag: "analysis-status", Key: "analysis_status"},
			{Flag: "search", Key: "q"},
			{Flag: "limit", Key: "limit"},
			{Flag: "offset", Key: "offset"},
		},
		QueryHints: []QueryHint{
			{"immobilien_id", "Pflicht — die Route listet immer die Dokumente genau einer Immobilie (Kurzform: --immobilie-id)"},
		},
		Example: "immojump documents list --immobilie-id 5 --analysis-status processing --limit 1 --fields total",
	},
	{
		Resource: "documents", Verb: "upload", Risk: RiskWrite, Special: SpecialDocumentsUpload,
		Summary: "Dateien oder ganze Ordner hochladen, in Stapeln, mit Bericht je Datei (eine einzelne Datei: Array wie bisher)",
		Method:  "POST", Path: "/api/documents/documents/bulk-upload",
		Args: []Arg{{Name: "datei", Desc: "Datei oder Ordner, beliebig viele", Variadic: true}},
		Flags: []Flag{
			{Name: "immobilie-id", Kind: FlagString, Desc: "Dokumente dieser Immobilie zuordnen"},
			{Name: "unit-id", Kind: FlagString, Desc: "Dokumente dieser Einheit zuordnen (braucht --immobilie-id, Einheit derselben Immobilie); tragen die Dokumente danach eine andere unit_id, endet der Aufruf mit Exit 1 (UNIT_ID_IGNORED); ein Duplikat bekommt keine Einheit (Exit 1, UNIT_ID_NOT_APPLIED mit dem passenden set-unit-Befehl)"},
			{Name: "category", Kind: FlagString, Desc: documentCategoryDesc + " (ohne Angabe erkennt die Analyse die Art; gilt nicht für ZIP-Archive)"},
			{Name: "allow-duplicate", Kind: FlagBool, Desc: "Upload auch bei erkanntem Duplikat erlauben"},
			{Name: "recursive", Kind: FlagBool, Desc: "Ordner samt Unterordnern hochladen (ohne: nur die Dateien direkt im Ordner)"},
			{Name: "report", Kind: FlagBool, Desc: "auch für eine einzelne Datei den Bericht ausgeben statt des Arrays des Backends"},
			{Name: "batch-files", Kind: FlagNumber, Desc: "höchstens so viele Dateien je Request (Default 10)"},
			{Name: "batch-mb", Kind: FlagNumber, Desc: "höchstens so viele MB je Request (Default 25; eine größere Datei geht allein)"},
			{Name: "max-file-mb", Kind: FlagNumber, Desc: "Dateien über dieser Größe gar nicht senden, sondern unter failed (Default 250)"},
		},
		Notes: []string{
			"Eine einzelne Datei ohne --report: ein Request, Ausgabe wie bisher das Array des Backends (--fields id, .[0].id), Fehler mit ihrem Exit-Code. Scheitern Teile (etwa Mitglieder eines ZIP) oder sind leer, steht das als JSON auf stderr und der Aufruf endet mit Exit 1. Eine leere Datei geht gar nicht erst raus (Exit 1, UPLOAD_INCOMPLETE); ob ein Archiv leer ist, entscheidet das Backend.",
			"Ordner, mehrere Dateien oder --report: Ausgabe {uploaded: [{id, dateiname, file}], duplicates: [...], failed: [{file, message}], empty: [...]} — file ist der lokale Pfad.",
			"Exit 0 nur, wenn nichts fehlgeschlagen und nichts leer ist; sonst Exit 1, der Bericht steht trotzdem auf stdout. Duplikate sind kein Fehler.",
			"Versteckte Dateien und Ordner (Punkt vorne), .DS_Store, Thumbs.db und desktop.ini bleiben weg — außer, sie sind ausdrücklich genannt.",
			"Symbolische Links werden nie hochgeladen (im Ordner übersprungen, ausdrücklich genannt Exit 2). Beim Senden wird jede Datei innerhalb ihres Ordner-Arguments geöffnet (os.Root — kein Symlink und kein .. führt hinaus, auch kein nachträglich getauschter Unterordner) und geprüft (Lstat, Fstat, gleiche Datei); scheitert das, steht sie unter failed und der Rest des Stapels geht raus.",
			"Dateien werden von der Platte gestreamt; Timeout je Stapel 300 s (OCR), --timeout ändert das.",
			"file im Bericht kommt aus sourceFile (der gesendete Name; bei Archiven das Archiv — alle Mitglieder zeigen auf die ZIP-Datei, auch leere unter empty; jedes Archiv geht deshalb in einem eigenen Stapel). Gleichnamige Dateien landen deshalb nie im selben Stapel. Ohne sourceFile (ältere Instanz) ordnet ein Namensvergleich zu, mit einer Warnung auf stderr.",
			"Scheitert ein Stapel nach dem Senden (5xx, Netzwerk, Timeout, unlesbare 2xx-Antwort), tragen seine Dateien unter failed may_exist: true — der Server kann sie gespeichert haben. Erneut ausführen ohne --allow-duplicate ist sicher: Gespeichertes kommt dann unter duplicates.",
			"Uploads werden nie automatisch wiederholt. Erneut ausführen ist dank Duplikat-Erkennung sicher: Schon Hochgeladenes landet unter duplicates (nicht mit --allow-duplicate).",
			"Nach 5xx oder Netzwerkfehler geht es mit dem nächsten Stapel weiter; jeder andere Fehler (z. B. 400 für eine fremde unit_id, 401, 403, 429) stoppt — mit dessen Exit-Code, der Bericht bleibt auf stdout.",
		},
		Example: "immojump documents upload datenraum/RH-01 --recursive --immobilie-id 5",
	},
	{
		Resource: "documents", Verb: "rename", Risk: RiskWrite,
		Summary: "Dokument umbenennen", Method: "PUT", Path: "/api/documents/documents/{id}/rename",
		Args: idArg("ID des Dokuments"),
		Flags: []Flag{
			{Name: "name", Kind: FlagString, Required: true, Desc: "Neuer Dateiname"},
		},
		// Das Backend liest new_filename (document_routes.py), nicht name.
		Body:    []FlagBody{{Flag: "name", Key: "new_filename"}},
		Example: "immojump documents rename 11 --name 'Exposé Köln.pdf'",
	},
	{
		Resource: "documents", Verb: "set-unit", Risk: RiskWrite,
		Summary: "Dokument einer Einheit derselben Immobilie zuordnen (z. B. den Mietvertrag) oder die Zuordnung lösen",
		Method:  "PUT", Path: "/api/documents/documents/{id}/unit",
		Args: idArg("ID des Dokuments"),
		Flags: []Flag{
			{Name: "unit-id", Kind: FlagString, Desc: "ID der Einheit (units list <immobilie-id>)"},
			{Name: "clear", Kind: FlagBool, Desc: "Zuordnung lösen (schickt unit_id: null)"},
		},
		Body: []FlagBody{
			{Flag: "unit-id", Key: "unit_id"},
			{Flag: "clear", Key: "unit_id", Null: true},
		},
		EmptyBodyHint: "Ziel fehlt: --unit-id <id> oder --clear",
		Example:       "immojump documents set-unit 11 --unit-id 3f6c2a9e-8b1d-4c7e-9a52-1d0e7b4f6a83",
	},
	{
		Resource: "documents", Verb: "delete", Risk: RiskDestructive,
		Summary: "Dokument löschen", Method: "DELETE", Path: "/api/documents/documents/{id}",
		Args:    idArg("ID des Dokuments"),
		Example: "immojump documents delete 11",
	},
	{
		// external, nicht write: Veroeffentlichen legt die Datei unbefristet
		// und ohne Anmeldung offen ins Netz (ACL public-read, feste URL). Das
		// ist die haertere Aktion als ein Freigabe-Link — der laeuft ab, kann
		// ein Passwort tragen und ist widerrufbar.
		Resource: "documents", Verb: "publish", Risk: RiskExternal,
		Summary: "HTML-Dokument als oeffentliche Seite veroeffentlichen (dauerhaft ohne Anmeldung erreichbar)",
		Method:  "POST", Path: "/api/documents/documents/{id}/publish",
		Args:    idArg("ID des HTML-Dokuments"),
		Example: "immojump documents publish 11",
	},
	{
		Resource: "documents", Verb: "unpublish", Risk: RiskExternal,
		Summary: "Veroeffentlichung eines HTML-Dokuments aufheben",
		Method:  "POST", Path: "/api/documents/documents/{id}/unpublish",
		Args:    idArg("ID des HTML-Dokuments"),
		Example: "immojump documents unpublish 11",
	},
	{
		Resource: "documents", Verb: "analyze", Risk: RiskWrite, Special: SpecialDocumentsAnalyze,
		Summary: "KI-Analyse eines oder mehrerer Dokumente anstoßen (asynchron; Fortschritt über documents list --analysis-status)",
		Method:  "POST", Path: "/api/documents/documents/{id}/analyze",
		Args: []Arg{{Name: "id", Desc: "ID des Dokuments, mehrere möglich", Variadic: true}},
		Notes: []string{
			"Mit einer ID: die Antwort des Backends unverändert, Fehler mit ihrem Exit-Code.",
			"Mit mehreren IDs: nacheinander, Ausgabe {queued: [ids], skipped: [{id, reason}], failed: [{id, status, message}]} wie bei analyze-all.",
		},
		Example: "immojump documents analyze 11 12 13",
	},
	{
		Resource: "documents", Verb: "analyze-all", Risk: RiskWrite, Special: SpecialDocumentsAnalyzeAll,
		Summary: "KI-Analyse für alle passenden Dokumente einer Immobilie anstoßen (Default: noch nicht analysierte)",
		Method:  "POST", Path: "/api/documents/documents/{id}/analyze",
		Calls: []string{
			"GET /api/documents/documents?immobilien_id=…&analysis_status=… (alle Seiten)",
		},
		Flags: []Flag{
			{Name: "immobilie-id", Kind: FlagString, Required: true, Desc: "Dokumente dieser Immobilie"},
			{Name: "analysis-status", Kind: FlagString, Desc: analysisStatusDesc + " (Default not_started)"},
			{Name: "category", Kind: FlagString, Desc: "nur diese Dokumentart, z. B. mietvertrag"},
			{Name: "unit-id", Kind: FlagString, Desc: "nur Dokumente dieser Einheit"},
		},
		Notes: []string{
			"Ausgabe {listed, queued: [ids], skipped: [{id, reason}], failed: [{id, status, message}]}; Exit 0 nur ohne failed.",
			"409 (schon vorgemerkt) zählt als skipped. Bei 429 wartet der Befehl (Retry-After, höchstens 30 s je Pause, --retries); bleibt das Limit, endet er mit Exit 7, die übrigen Dokumente stehen mit reason rate_limited unter skipped.",
			"Nach 5xx oder Netzwerkfehler wird NICHT wiederholt — die Analyse kann angekommen sein; das Dokument steht unter failed, sein Stand steht in documents list.",
			"401 und 402 (KI-Kontingent erschöpft) beenden den Lauf; andere Fehler betreffen nur das eine Dokument.",
			"Erneut starten ist sicher: Default ist analysis_status=not_started, Vorgemerktes fällt heraus. Fortschritt: documents list --immobilie-id <id> --analysis-status processing --limit 1 --fields total (ebenso queued).",
			"Kosten begrenzt das KI-Kontingent des Plans — jede Analyse zählt.",
		},
		Example: "immojump documents analyze-all --immobilie-id 5 --category mietvertrag",
	},
	{
		Resource: "documents", Verb: "analyze-details", Risk: RiskWrite,
		Summary: "Detail-Analyse eines Dokuments starten",
		Method:  "POST", Path: "/api/documents/documents/{id}/analyze/details",
		Args:    idArg("ID des Dokuments"),
		Example: "immojump documents analyze-details 11",
	},
	{
		Resource: "documents", Verb: "mark-reviewed", Risk: RiskWrite,
		Summary: "Analyse als geprüft markieren",
		Method:  "POST", Path: "/api/documents/documents/{id}/mark-reviewed",
		Args:    idArg("ID des Dokuments"),
		Example: "immojump documents mark-reviewed 11",
	},
	{
		Resource: "documents", Verb: "analysis-results", Risk: RiskRead,
		Summary: "Analyse-Ergebnisse abrufen", Method: "GET", Path: "/api/documents/analysis-results",
		QueryHints: []QueryHint{
			{"immobilien_id", "nur Ergebnisse zu dieser Immobilie"},
			{"document_id", "nur Ergebnisse zu diesem Dokument"},
			{"limit", "Anzahl der Ergebnisse (Default 50)"},
		},
		Example: "immojump documents analysis-results -q immobilien_id=5 -q limit=5",
	},

	// --- tags -------------------------------------------------------------
	{
		Resource: "tags", Verb: "list", Risk: RiskRead,
		Summary: "Tags der Organisation auflisten", Method: "GET", Path: "/api/{org}/tags",
		QueryHints: []QueryHint{
			{"for", "nur Tags dieser Objektart, z. B. contact oder immobilie"},
		},
		Example: "immojump tags list -q for=contact",
	},
	{
		Resource: "tags", Verb: "create", Risk: RiskWrite,
		Summary: "Tag anlegen", Method: "POST", Path: "/api/{org}/tags",
		Example: "immojump tags create --set name=Wichtig --set color='#ff0000'",
	},
	{
		Resource: "tags", Verb: "update", Risk: RiskWrite,
		Summary: "Tag ändern", Method: "PUT", Path: "/api/{org}/tags/{tag-id}",
		Args:    []Arg{{Name: "tag-id", Desc: "ID des Tags"}},
		Example: "immojump tags update 3 --set name='Sehr wichtig'",
	},
	{
		Resource: "tags", Verb: "delete", Risk: RiskDestructive,
		Summary: "Tag löschen", Method: "DELETE", Path: "/api/tags/{tag-id}",
		Args:    []Arg{{Name: "tag-id", Desc: "ID des Tags"}},
		Example: "immojump tags delete 3",
	},
	{
		Resource: "tags", Verb: "of", Risk: RiskRead,
		Summary: "Tags eines Objekts", Method: "GET", Path: "/api/tags/{entity-type}/{entity-id}",
		Args: []Arg{
			{Name: "entity-type", Desc: "Objektart, z. B. contact oder immobilie"},
			{Name: "entity-id", Desc: "ID des Objekts"},
		},
		Example: "immojump tags of contact 42",
	},
	{
		Resource: "tags", Verb: "set", Risk: RiskWrite, Special: SpecialTagsSet,
		Summary: "Tags eines Objekts ersetzen (Body ist ein JSON-Array von IDs)",
		Method:  "PUT", Path: "/api/tags/{entity-type}/{entity-id}",
		Args: []Arg{
			{Name: "entity-type", Desc: "Objektart, z. B. contact oder immobilie"},
			{Name: "entity-id", Desc: "ID des Objekts"},
		},
		Flags: []Flag{
			{Name: "tag-ids", Kind: FlagList, Required: true, Desc: "Tag-IDs, kommagetrennt; leer entfernt alle Tags"},
		},
		Example: "immojump tags set contact 42 --tag-ids 3,7",
	},

	// --- deals ------------------------------------------------------------
	// deal_routes.py liest die Organisation aus Query (Listen) bzw. Body
	// (Anlegen), nie aus dem Header X-Organisation-Id — ohne sie antwortet die
	// Route mit 400 „organisation_id is required". Gelöscht wird weich
	// (Papierkorb, deals deleted/restore).
	{
		Resource: "deals", Verb: "list", Risk: RiskRead,
		Summary: "Deals der Organisation auflisten, neueste zuerst (immer die ganze Liste als Array; page/per_page wertet die Route nicht aus)",
		Method:  "GET", Path: "/api/deals", OrgQuery: "organisation_id",
		QueryHints: []QueryHint{
			{"status_ids", "Phasen-IDs, wiederholt angeben (?status_ids=7&status_ids=9); ODER-verknüpft, keine Zahl ergibt 400"},
			{"status_id", "eine Phasen-ID (Alias zu status_ids, kombinierbar)"},
			{"pipeline_id", "nur Deals in Phasen dieser Pipeline"},
			{"search", "Teilwort in Name oder Beschreibung, Groß-/Kleinschreibung egal"},
		},
		Example: "immojump deals list -q status_ids=7 --fields id,name,status_id,deal_amount",
	},
	{
		Resource: "deals", Verb: "get", Risk: RiskRead,
		Summary: "Einen Deal laden", Method: "GET", Path: "/api/deals/{id}",
		Args:    idArg("ID (UUID) des Deals"),
		Example: "immojump deals get 0b5e2c9a-1d3f-4e6b-9a7c-2f8d1e4b6a10",
	},
	{
		Resource: "deals", Verb: "create", Risk: RiskWrite,
		Summary: "Deal anlegen (name ist Pflicht; ohne ihn antwortet das Backend mit 400)",
		Method:  "POST", Path: "/api/deals", OrgBody: "organisation_id",
		Flags:   dealFlags,
		Body:    dealBody,
		Example: "immojump deals create --name 'MFH Köln' --status-id 7 --deal-amount 1250000 --immobilie-ids 5",
	},
	{
		Resource: "deals", Verb: "update", Risk: RiskWrite,
		Summary: "Einzelne Felder eines Deals ändern (nur gesetzte Felder; Listen ersetzen die bisherige Zuordnung)",
		Method:  "PATCH", Path: "/api/deals/{id}",
		Args:          idArg("ID (UUID) des Deals"),
		Flags:         dealFlags,
		Body:          dealBody,
		EmptyBodyHint: "Nichts zu ändern. Setze mindestens ein Feld, z. B. --probability 80 (alle: immojump deals update --help)",
		Example:       "immojump deals update 0b5e2c9a-1d3f-4e6b-9a7c-2f8d1e4b6a10 --probability 80 --set next_step=Notartermin",
	},
	{
		Resource: "deals", Verb: "delete", Risk: RiskDestructive,
		Summary: "Deal löschen (Papierkorb; deals restore holt ihn zurück)",
		Method:  "DELETE", Path: "/api/deals/{id}",
		Args:    idArg("ID (UUID) des Deals"),
		Example: "immojump deals delete 0b5e2c9a-1d3f-4e6b-9a7c-2f8d1e4b6a10",
	},
	{
		Resource: "deals", Verb: "deleted", Risk: RiskRead,
		Summary: "Papierkorb: gelöschte Deals (nur Admins; Antwort {deals: [{id, name, immobilie_count, deleted_at, deleted_by_id}]})",
		Method:  "GET", Path: "/api/deals/deleted", OrgQuery: "organisation_id",
		Example: "immojump deals deleted --fields deals.id,deals.name,deals.deleted_at",
	},
	{
		Resource: "deals", Verb: "restore", Risk: RiskWrite,
		Summary: "Gelöschten Deal aus dem Papierkorb zurückholen",
		Method:  "POST", Path: "/api/deals/{id}/restore",
		Args:    idArg("ID (UUID) des Deals"),
		Example: "immojump deals restore 0b5e2c9a-1d3f-4e6b-9a7c-2f8d1e4b6a10",
	},

	// --- fields (benutzerdefinierte Felder) ---------------------------------
	// custom_field_routes.py liest organisation_id aus Query bzw. Body; ohne
	// fällt es auf die Org des Web-Logins zurück — nicht die des Contexts.
	{
		Resource: "fields", Verb: "list", Risk: RiskRead,
		Summary: "Feld-Definitionen eines Modells auflisten (Antwort {definitions: [{id, name, type, config, hint, usage_count}]})",
		Method:  "GET", Path: "/api/custom-fields/definitions", OrgQuery: "organisation_id",
		Flags: []Flag{
			{Name: "model", Kind: FlagString, Required: true, Desc: fieldModelDesc},
		},
		Query:   []FlagQuery{{Flag: "model", Key: "model"}},
		Example: "immojump fields list --model unit --fields definitions.id,definitions.name,definitions.type",
	},
	{
		Resource: "fields", Verb: "create", Risk: RiskWrite,
		Summary: "Feld-Definition anlegen (nur Admins der Organisation; gleicher Name im Modell ergibt 409)",
		Method:  "POST", Path: "/api/custom-fields/definitions", OrgBody: "organisation_id",
		Flags: []Flag{
			{Name: "model", Kind: FlagString, Required: true, Desc: fieldModelDesc},
			{Name: "name", Kind: FlagString, Required: true, Desc: "Feldname, z. B. „Marktmiete“ — unter diesem Namen schreibt units fields-set"},
			{Name: "type", Kind: FlagString, Required: true, Desc: "Feldtyp: text, richtext, number, boolean, date, time, dropdown oder relation"},
			{Name: "config", Kind: FlagString, Norm: NormJSON, Desc: "Typ-Konfiguration als JSON, z. B. Optionen eines dropdown"},
			{Name: "hint", Kind: FlagString, Desc: "Erklärung, die neben dem Feld steht"},
		},
		Body: []FlagBody{
			{Flag: "model", Key: "model"},
			{Flag: "name", Key: "name"},
			{Flag: "type", Key: "type"},
			{Flag: "hint", Key: "hint"},
			{Flag: "config", Key: "config"},
		},
		Example: "immojump fields create --model unit --name Marktmiete --type number --hint '€/Monat laut Gutachten'",
	},

	// --- shares (Freigabe-Links) ------------------------------------------
	{
		Resource: "shares", Verb: "list", Risk: RiskRead,
		Summary: "Freigabe-Links auflisten", Method: "GET", Path: "/api/share-links",
		Flags: []Flag{
			{Name: "entity-type", Kind: FlagString, Desc: "Nach Objektart filtern: immobilie, dokument oder bild"},
			{Name: "entity-id", Kind: FlagString, Desc: "Nach Objekt-ID filtern"},
		},
		Query:   []FlagQuery{{Flag: "entity-type", Key: "entity_type"}, {Flag: "entity-id", Key: "entity_id"}},
		Example: "immojump shares list --entity-type immobilie --entity-id 5",
	},
	{
		Resource: "shares", Verb: "create", Risk: RiskExternal, Special: SpecialSharesCreate,
		EmptyBodyHint: "Mindestens ein Objekt freigeben: --immobilie <id>, --dokument <id> oder --bild <id>",
		Summary:       "Freigabe-Link erzeugen (Inhalte werden nach außen sichtbar)",
		Method:        "POST", Path: "/api/share-links",
		Flags: []Flag{
			{Name: "immobilie", Kind: FlagList, Desc: "Immobilie freigeben (wiederholbar)"},
			{Name: "dokument", Kind: FlagList, Desc: "Dokument freigeben (wiederholbar)"},
			{Name: "bild", Kind: FlagList, Desc: "Bild freigeben (wiederholbar)"},
			{Name: "title", Kind: FlagString, Desc: "Titel der Freigabe"},
			{Name: "note", Kind: FlagString, Desc: "Nachricht an den Empfänger"},
			{Name: "expires-at", Kind: FlagString, Norm: NormDateTime,
				Desc: "Ablauf als YYYY-MM-DD (= Tagesende) oder vollständiger ISO-Zeitstempel"},
			{Name: "password", Kind: FlagString, NonEmpty: "ohne Passwort das Flag weglassen",
				Desc: "Passwortschutz setzen (mindestens 4 Zeichen)"},
			{Name: "recipient-email", Kind: FlagString, Desc: "E-Mail-Adresse des Empfängers"},
			{Name: "send-email", Kind: FlagBool, Desc: "Link direkt per E-Mail verschicken"},
			{Name: "include-password-in-email", Kind: FlagBool, Desc: "Passwort mit in die E-Mail schreiben (nur auf Wunsch)"},
			{Name: "show-key-facts", Kind: FlagBool, Desc: "Eckdaten der Immobilie mit anzeigen"},
		},
		Body: []FlagBody{
			{Flag: "title", Key: "title"},
			{Flag: "note", Key: "note"},
			{Flag: "expires-at", Key: "expires_at"},
			{Flag: "password", Key: "password"},
			{Flag: "recipient-email", Key: "recipient_email"},
			{Flag: "send-email", Key: "send_email"},
			{Flag: "include-password-in-email", Key: "include_password_in_email"},
			{Flag: "show-key-facts", Key: "settings.show_key_facts"},
		},
		Example: "immojump shares create --immobilie 5 --dokument 11 --title 'Finanzierung' --password bank2026 --expires-at 2026-09-30",
	},
	{
		// external, nicht write: Ein Update kann einen abgelaufenen Link wieder
		// aufmachen (neues expires_at) und per --remove-password den
		// Passwortschutz entfernen. Beides erlaubt der Backend-Service bewusst
		// — beides macht Inhalte erneut nach außen sichtbar, genau wie create.
		Resource: "shares", Verb: "update", Risk: RiskExternal,
		Summary: "Freigabe-Link ändern (nur gesetzte Flags werden geschickt)",
		Method:  "PATCH", Path: "/api/share-links/{id}",
		Args: idArg("ID des Freigabe-Links"),
		Flags: []Flag{
			{Name: "title", Kind: FlagString, Desc: "Titel ändern"},
			{Name: "note", Kind: FlagString, Desc: "Nachricht ändern (leerer String löscht sie)"},
			{Name: "expires-at", Kind: FlagString, Norm: NormDateTime,
				Desc: "Ablauf als YYYY-MM-DD (= Tagesende) oder vollständiger ISO-Zeitstempel"},
			{Name: "password", Kind: FlagString, NonEmpty: "Passwortschutz entfernen: --remove-password",
				Desc: "Neues Passwort setzen (mindestens 4 Zeichen)"},
			{Name: "remove-password", Kind: FlagBool, Desc: "Passwortschutz entfernen (schickt password: null)"},
		},
		Body: []FlagBody{
			{Flag: "title", Key: "title"},
			{Flag: "note", Key: "note"},
			{Flag: "expires-at", Key: "expires_at"},
			{Flag: "password", Key: "password"},
			{Flag: "remove-password", Key: "password", Null: true},
		},
		EmptyBodyHint: "Nichts zu ändern. Setze mindestens eines von --title, --note, --expires-at, --password oder --remove-password",
		Example:       "immojump shares update 7 --expires-at 2026-12-31",
	},
	{
		Resource: "shares", Verb: "revoke", Risk: RiskWrite,
		Summary: "Freigabe-Link widerrufen (der sichere Ausweg, deshalb nur write)",
		Method:  "DELETE", Path: "/api/share-links/{id}",
		Args:    idArg("ID des Freigabe-Links"),
		Example: "immojump shares revoke 7",
	},

	// --- Escape-Hatch und Meta -------------------------------------------
	// --- email ------------------------------------------------------------
	// Die Organisation reist hier ausschliesslich im Header X-Organisation-Id
	// (email_message_routes._resolve_org_id) — deshalb steht in keinem dieser
	// Pfade ein {org}, anders als bei pipelines und tags.
	//
	// Konten anlegen/aendern/loeschen fehlt bewusst: Das setzt SMTP- und
	// IMAP-Passwoerter, und als Flag landen die in der Shell-History und im
	// Transkript jedes Agenten. Dafuer bleiben das Frontend und der
	// Escape-Hatch zustaendig.
	{
		Resource: "email", Verb: "list", Risk: RiskRead,
		Summary: "Nachrichten im Postfach auflisten", Method: "GET", Path: "/api/email-messages",
		QueryHints: []QueryHint{
			{"account_id", "nur dieses Postfach (IDs liefert `email accounts`)"},
			{"folder", "Ordner, Default INBOX; virtuell auch SENT, STARRED, ARCHIVE, TRASH, DRAFTS"},
			{"is_read", "true = nur gelesene, false = nur ungelesene"},
			{"is_starred", "true = nur markierte"},
			{"q", "Freitext über Betreff, Absender und Text"},
			{"page", "Seite (ab 1)"},
			{"per_page", "Treffer pro Seite (Default 50, max. 200)"},
		},
		Example: "immojump email list -q is_read=false --fields items.id,items.subject,items.from_email",
	},
	{
		Resource: "email", Verb: "get", Risk: RiskRead,
		// Seit immo-calc PR #1947 laesst die Route den Gelesen-Status in Ruhe
		// (vorher setzte jedes Durchsehen das \Seen-Flag im Postfach des
		// Kunden). Wer als gelesen markieren will, tut das ausdruecklich.
		Summary: "Eine Nachricht mit vollem Text laden — ändert den Gelesen-Status nicht (dafür `email mark-read`)",
		Method:  "GET", Path: "/api/email-messages/{id}",
		Args:    idArg("ID der Nachricht"),
		Example: "immojump email get 3f2a…",
	},
	{
		Resource: "email", Verb: "thread", Risk: RiskRead,
		Summary: "Einen Thread mit allen Nachrichten laden",
		Method:  "GET", Path: "/api/email-messages/threads/{thread-id}",
		Args:    []Arg{{Name: "thread-id", Desc: "ID des Threads"}},
		Example: "immojump email thread 9c11…",
	},
	{
		Resource: "email", Verb: "search", Risk: RiskRead,
		Summary: "Nachrichten über alle Ordner durchsuchen",
		Method:  "GET", Path: "/api/email-messages/search",
		QueryHints: []QueryHint{
			{"q", "Suchbegriff; ohne ihn antwortet die Route mit einer leeren Liste"},
			{"page", "Seite (ab 1)"},
			{"per_page", "Treffer pro Seite (Default 50, max. 200)"},
		},
		Example: "immojump email search -q q=Notartermin --fields items.id,items.subject",
	},
	{
		Resource: "email", Verb: "folders", Risk: RiskRead,
		Summary: "Ordner des Postfachs auflisten",
		Method:  "GET", Path: "/api/email-messages/folders",
		QueryHints: []QueryHint{
			{"account_id", "nur die Ordner dieses Postfachs"},
		},
		Example: "immojump email folders",
	},
	{
		Resource: "email", Verb: "for-immobilie", Risk: RiskRead,
		Summary: "Nachrichten aller Kontakte, die an einer Immobilie hängen",
		Method:  "GET", Path: "/api/email-messages/immobilie/{immobilie-id}",
		Args: []Arg{{Name: "immobilie-id", Desc: "ID der Immobilie"}},
		QueryHints: []QueryHint{
			{"page", "Seite (ab 1)"},
			{"per_page", "Treffer pro Seite (Default 50, max. 200)"},
		},
		Example: "immojump email for-immobilie 5",
	},
	{
		Resource: "email", Verb: "for-contact", Risk: RiskRead,
		Summary: "Nachrichten eines Kontakts",
		Method:  "GET", Path: "/api/email-messages/contact/{contact-id}",
		Args: []Arg{{Name: "contact-id", Desc: "ID des Kontakts"}},
		QueryHints: []QueryHint{
			{"page", "Seite (ab 1)"},
			{"per_page", "Treffer pro Seite (Default 20, max. 100)"},
		},
		Example: "immojump email for-contact 42",
	},
	{
		Resource: "email", Verb: "outbox", Risk: RiskRead,
		Summary: "Warteschlange der noch nicht zum IMAP-Server gespiegelten Änderungen",
		Method:  "GET", Path: "/api/email-messages/outbox",
		QueryHints: []QueryHint{
			{"status", "PENDING, IN_PROGRESS, COMPLETED oder FAILED (exakt so geschrieben)"},
			{"limit", "Anzahl Einträge (Default 50, max. 500)"},
		},
		Example: "immojump email outbox -q status=FAILED",
	},
	{
		Resource: "email", Verb: "outbox-stats", Risk: RiskRead,
		Summary: "Zählstand der Warteschlange (offen, fehlgeschlagen, erledigt)",
		Method:  "GET", Path: "/api/email-messages/outbox/stats",
		Example: "immojump email outbox-stats",
	},
	{
		Resource: "email", Verb: "accounts", Risk: RiskRead,
		Summary: "Postfächer der Organisation auflisten — liefert die account-id für `email send`",
		Method:  "GET", Path: "/api/org/email-accounts",
		Example: "immojump email accounts --fields items.id,items.email",
	},
	{
		Resource: "email", Verb: "signatures", Risk: RiskRead,
		Summary: "Signaturen der Organisation — liefert die ID für `email send --signature-id`",
		Method:  "GET", Path: "/api/org/email-signatures",
		Example: "immojump email signatures --fields id,name",
	},
	{
		Resource: "email", Verb: "mark-read", Risk: RiskWrite,
		Summary: "Nachrichten als gelesen markieren (--is-read=false setzt sie zurück)",
		Method:  "POST", Path: "/api/email-messages/mark-read",
		Flags: []Flag{
			{Name: "message-ids", Kind: FlagList, Required: true,
				Desc: "IDs der Nachrichten, kommagetrennt oder wiederholt"},
			{Name: "is-read", Kind: FlagBool, Desc: "`--is-read=false` setzt wieder auf ungelesen (Default true)"},
		},
		Body: []FlagBody{
			{Flag: "message-ids", Key: "message_ids"},
			{Flag: "is-read", Key: "is_read"},
		},
		Example: "immojump email mark-read --message-ids 3f2a…,9c11…",
	},
	{
		Resource: "email", Verb: "mark-starred", Risk: RiskWrite,
		Summary: "Nachrichten markieren (--is-starred=false nimmt die Markierung weg)",
		Method:  "POST", Path: "/api/email-messages/mark-starred",
		Flags: []Flag{
			{Name: "message-ids", Kind: FlagList, Required: true,
				Desc: "IDs der Nachrichten, kommagetrennt oder wiederholt"},
			{Name: "is-starred", Kind: FlagBool, Desc: "`--is-starred=false` entfernt die Markierung (Default true)"},
		},
		Body: []FlagBody{
			{Flag: "message-ids", Key: "message_ids"},
			{Flag: "is-starred", Key: "is_starred"},
		},
		Example: "immojump email mark-starred --message-ids 3f2a…",
	},
	{
		Resource: "email", Verb: "archive", Risk: RiskWrite,
		Summary: "Nachrichten archivieren",
		Method:  "POST", Path: "/api/email-messages/archive",
		Flags: []Flag{
			{Name: "message-ids", Kind: FlagList, Required: true,
				Desc: "IDs der Nachrichten, kommagetrennt oder wiederholt"},
		},
		Body:    []FlagBody{{Flag: "message-ids", Key: "message_ids"}},
		Example: "immojump email archive --message-ids 3f2a…",
	},
	{
		// Bewusst write, nicht destructive: Die Route setzt nur is_deleted
		// (email_message_service.trash_messages). Zurueck geht es mit
		// `email move --folder INBOX`. Festgehalten in TestEmailTrashIsReversible.
		Resource: "email", Verb: "trash", Risk: RiskWrite,
		Summary: "Nachrichten in den Papierkorb legen (umkehrbar über `email move`)",
		Method:  "POST", Path: "/api/email-messages/trash",
		Flags: []Flag{
			{Name: "message-ids", Kind: FlagList, Required: true,
				Desc: "IDs der Nachrichten, kommagetrennt oder wiederholt"},
		},
		Body:    []FlagBody{{Flag: "message-ids", Key: "message_ids"}},
		Example: "immojump email trash --message-ids 3f2a…",
	},
	{
		Resource: "email", Verb: "move", Risk: RiskWrite,
		Summary: "Nachrichten in einen anderen Ordner verschieben",
		Method:  "POST", Path: "/api/email-messages/move",
		Flags: []Flag{
			{Name: "message-ids", Kind: FlagList, Required: true,
				Desc: "IDs der Nachrichten, kommagetrennt oder wiederholt"},
			{Name: "folder", Kind: FlagString, Required: true,
				Desc: "Zielordner, Default INBOX; SENT/STARRED/ARCHIVE/TRASH/DRAFTS sind virtuell und bleiben lokal"},
		},
		Body: []FlagBody{
			{Flag: "message-ids", Key: "message_ids"},
			{Flag: "folder", Key: "folder"},
		},
		Example: "immojump email move --message-ids 3f2a… --folder Notar",
	},
	{
		Resource: "email", Verb: "sync", Risk: RiskWrite,
		Summary: "IMAP-Abgleich anstoßen (Backend-Limit: 10 Aufrufe pro Stunde)",
		Method:  "POST", Path: "/api/email-messages/sync",
		Flags: []Flag{
			{Name: "account-id", Kind: FlagString, Desc: "nur dieses Postfach; ohne Angabe alle der Organisation"},
		},
		Body:    []FlagBody{{Flag: "account-id", Key: "account_id"}},
		Example: "immojump email sync",
	},
	{
		Resource: "email", Verb: "outbox-retry", Risk: RiskWrite,
		Summary: "Fehlgeschlagene Einträge der Warteschlange erneut versuchen",
		Method:  "POST", Path: "/api/email-messages/outbox/retry",
		Flags: []Flag{
			{Name: "entry-ids", Kind: FlagList,
				Desc: "IDs aus `email outbox`; ohne Angabe alle fehlgeschlagenen"},
		},
		Body:    []FlagBody{{Flag: "entry-ids", Key: "entry_ids"}},
		Example: "immojump email outbox-retry",
	},
	{
		Resource: "email", Verb: "folder-create", Risk: RiskWrite,
		Summary: "Ordner anlegen",
		Method:  "POST", Path: "/api/email-messages/folders",
		Flags: []Flag{
			{Name: "name", Kind: FlagString, Required: true,
				NonEmpty: "einen Ordnernamen angeben",
				Desc:     "Name des Ordners; ohne / \\ < > \" und nicht mit Punkt beginnend oder endend"},
		},
		Body:    []FlagBody{{Flag: "name", Key: "name"}},
		Example: "immojump email folder-create --name Notar",
	},
	{
		Resource: "email", Verb: "folder-rename", Risk: RiskWrite,
		Summary: "Ordner umbenennen",
		Method:  "POST", Path: "/api/email-messages/folders/rename",
		Flags: []Flag{
			{Name: "old-name", Kind: FlagString, Required: true,
				NonEmpty: "den bisherigen Ordnernamen angeben", Desc: "bisheriger Name"},
			{Name: "new-name", Kind: FlagString, Required: true,
				NonEmpty: "den neuen Ordnernamen angeben", Desc: "neuer Name"},
		},
		Body: []FlagBody{
			{Flag: "old-name", Key: "old_name"},
			{Flag: "new-name", Key: "new_name"},
		},
		Example: "immojump email folder-rename --old-name Notar --new-name Notartermine",
	},
	{
		Resource: "email", Verb: "folder-delete", Risk: RiskDestructive,
		Summary: "Ordner löschen",
		Method:  "POST", Path: "/api/email-messages/folders/delete",
		Flags: []Flag{
			{Name: "name", Kind: FlagString, Required: true,
				NonEmpty: "einen Ordnernamen angeben", Desc: "Name des Ordners"},
		},
		Body:    []FlagBody{{Flag: "name", Key: "name"}},
		Example: "immojump email folder-delete --name Notar",
	},
	{
		// external, nicht write: Eine verschickte Mail holt niemand zurueck.
		// Das Backend zieht dieselbe Grenze (rbac.can(org, 'create', 'email')
		// zusaetzlich zu is_scoped, seit a463f22ac).
		Resource: "email", Verb: "send", Risk: RiskExternal,
		Summary: "E-Mail über ein Postfach der Organisation versenden",
		Method:  "POST", Path: "/api/org/email-accounts/{account-id}/send",
		Args: []Arg{{Name: "account-id", Desc: "ID des Postfachs (aus `email accounts`)"}},
		Flags: []Flag{
			{Name: "to", Kind: FlagList, Required: true,
				NonEmpty: "mindestens eine Empfängeradresse angeben",
				Desc:     "Empfänger, kommagetrennt oder wiederholt"},
			{Name: "cc", Kind: FlagList, Desc: "Kopie, kommagetrennt oder wiederholt"},
			{Name: "bcc", Kind: FlagList, Desc: "Blindkopie, kommagetrennt oder wiederholt"},
			{Name: "subject", Kind: FlagString, Desc: "Betreff"},
			{Name: "html", Kind: FlagString, Desc: "Inhalt als HTML"},
			{Name: "signature-id", Kind: FlagString, Desc: "Signatur anhängen (IDs aus `email signatures`)"},
		},
		Body: []FlagBody{
			{Flag: "to", Key: "to"},
			{Flag: "cc", Key: "cc"},
			{Flag: "bcc", Key: "bcc"},
			{Flag: "subject", Key: "subject"},
			{Flag: "html", Key: "html"},
			{Flag: "signature-id", Key: "signature_id"},
		},
		Example: "immojump email send 7b1c… --to kunde@example.com --subject \"Exposé\" --html \"<p>Anbei.</p>\"",
	},

	// --- feed -------------------------------------------------------------
	// Der Organisations-Feed (modules/org_feed/): Beitraege, Kommentare,
	// Reaktionen, Channels. Die Organisation kommt aus X-Organisation-Id
	// (_require_org) — deshalb kein {org} im Pfad.
	//
	// Der SSE-Stream (GET /stream) fehlt bewusst: Eine langlaufende Verbindung
	// passt nicht zum Ein-Request-Modell dieses CLI. Wer mitlesen will,
	// pollt `feed list` bzw. `feed mentions` mit Cursor.
	{
		Resource: "feed", Verb: "list", Risk: RiskRead,
		Summary: "Beiträge im Organisations-Feed lesen",
		Method:  "GET", Path: "/api/organisation-feed",
		QueryHints: []QueryHint{
			{"channel_id", "nur dieser Channel (IDs liefert `feed channels`)"},
			{"limit", "Beiträge pro Seite (Default 20)"},
			{"cursor", "nextCursor der vorherigen Antwort — für die nächste Seite"},
		},
		Example: "immojump feed list -q limit=10 --fields items.id,items.title,items.message",
	},
	{
		Resource: "feed", Verb: "by-context", Risk: RiskRead,
		Summary: "Beiträge zu einem Objekt (Immobilie, Kontakt …)",
		Method:  "GET", Path: "/api/organisation-feed/by-context",
		QueryHints: []QueryHint{
			{"type", "Objektart, z. B. immobilie oder contact (Pflicht)"},
			{"id", "ID des Objekts als UUID (Pflicht); etwas anderes gibt 400"},
			{"limit", "Beiträge pro Seite (Default 20)"},
			{"cursor", "nextCursor der vorherigen Antwort"},
		},
		Example: "immojump feed by-context -q type=immobilie -q id=<uuid>",
	},
	{
		Resource: "feed", Verb: "comments", Risk: RiskRead,
		Summary: "Kommentare eines Beitrags lesen",
		Method:  "GET", Path: "/api/organisation-feed/{event-id}/comments",
		Args:    []Arg{{Name: "event-id", Desc: "ID des Beitrags"}},
		Example: "immojump feed comments <uuid>",
	},
	{
		Resource: "feed", Verb: "channels", Risk: RiskRead,
		Summary: "Channels der Organisation samt ungelesener Anzahl",
		Method:  "GET", Path: "/api/organisation-feed/channels",
		Example: "immojump feed channels --fields id,name,unread_count",
	},
	{
		Resource: "feed", Verb: "attachments", Risk: RiskRead,
		Summary: "Anhänge eines Beitrags oder Kommentars",
		Method:  "GET", Path: "/api/organisation-feed/attachments",
		QueryHints: []QueryHint{
			{"event_id", "Anhänge dieses Beitrags"},
			{"comment_id", "Anhänge dieses Kommentars; zusammen mit event_id gibt es 400"},
		},
		Example: "immojump feed attachments -q event_id=<uuid>",
	},
	{
		// Nur mit Bot-Token: Menschen bekommen 403. Das gehoert in die
		// Summary, sonst sucht jemand den Fehler bei sich.
		Resource: "feed", Verb: "mentions", Risk: RiskRead,
		Summary: "Erwähnungen des eigenen Bots abholen (nur mit Bot-Token; Menschen erhalten 403)",
		Method:  "GET", Path: "/api/bots/me/mentions",
		QueryHints: []QueryHint{
			{"since", "ISO-8601-Zeitstempel, exklusiv: created_at der zuletzt verarbeiteten Erwähnung. Ohne ihn kommt die älteste Seite"},
			{"limit", "Erwähnungen pro Abruf"},
		},
		Example: "immojump feed mentions -q since=2026-09-01T10:00:00Z",
	},
	{
		// external, nicht write: @nickname erzeugt Benachrichtigung UND E-Mail
		// (mention_service.create_mention_notifications, send_email=True).
		// Ein Beitrag an Kollegen ist so wenig zurueckholbar wie eine Mail.
		Resource: "feed", Verb: "post", Risk: RiskExternal,
		Summary: "Beitrag in den Feed schreiben — ein @nickname darin benachrichtigt die Person per Mitteilung und E-Mail",
		Method:  "POST", Path: "/api/organisation-feed/post",
		Flags: []Flag{
			{Name: "message", Kind: FlagString, Required: true,
				NonEmpty: "einen Text angeben", Desc: "Inhalt (HTML erlaubt); @nickname erwähnt eine Person"},
			{Name: "title", Kind: FlagString, Desc: "Überschrift"},
			{Name: "channel-id", Kind: FlagString, Desc: "Channel, in den der Beitrag gehört (aus `feed channels`)"},
			{Name: "context-type", Kind: FlagString, Desc: "Objektart, an der der Beitrag hängt, z. B. immobilie"},
			{Name: "context-id", Kind: FlagString, Desc: "ID des Objekts"},
		},
		Body: []FlagBody{
			{Flag: "message", Key: "message"},
			{Flag: "title", Key: "title"},
			{Flag: "channel-id", Key: "channel_id"},
			{Flag: "context-type", Key: "context_type"},
			{Flag: "context-id", Key: "context_id"},
		},
		Example: "immojump feed post --channel-id <uuid> --message \"@chris Kaufpreise sind nachgetragen.\"",
	},
	{
		Resource: "feed", Verb: "comment", Risk: RiskExternal,
		Summary: "Auf einen Beitrag antworten — ein @nickname darin benachrichtigt die Person",
		Method:  "POST", Path: "/api/organisation-feed/{event-id}/comments",
		Args: []Arg{{Name: "event-id", Desc: "ID des Beitrags (für Bots: feed_event_id aus `feed mentions`)"}},
		Flags: []Flag{
			{Name: "message", Kind: FlagString, Required: true,
				NonEmpty: "einen Text angeben", Desc: "Inhalt der Antwort (HTML erlaubt)"},
		},
		Body:    []FlagBody{{Flag: "message", Key: "message"}},
		Example: "immojump feed comment <uuid> --message \"Erledigt.\"",
	},
	{
		Resource: "feed", Verb: "comment-object", Risk: RiskExternal,
		Summary: "Beitrag direkt an ein Objekt hängen — ein @nickname darin benachrichtigt die Person",
		Method:  "POST", Path: "/api/organisation-feed/comment-object",
		Flags: []Flag{
			{Name: "context-type", Kind: FlagString, Required: true,
				NonEmpty: "eine Objektart angeben", Desc: "Objektart, z. B. immobilie oder contact"},
			{Name: "context-id", Kind: FlagString, Required: true,
				NonEmpty: "eine Objekt-ID angeben", Desc: "ID des Objekts"},
			{Name: "message", Kind: FlagString, Required: true,
				NonEmpty: "einen Text angeben", Desc: "Inhalt (HTML erlaubt)"},
			{Name: "title", Kind: FlagString, Desc: "Überschrift"},
		},
		Body: []FlagBody{
			{Flag: "context-type", Key: "context_type"},
			{Flag: "context-id", Key: "context_id"},
			{Flag: "message", Key: "message"},
			{Flag: "title", Key: "title"},
		},
		Example: "immojump feed comment-object --context-type immobilie --context-id <uuid> --message \"Notiz\"",
	},
	{
		Resource: "feed", Verb: "react", Risk: RiskWrite,
		Summary: "Reaktion auf einen Beitrag setzen oder wegnehmen (schaltet um)",
		Method:  "POST", Path: "/api/organisation-feed/{event-id}/reactions",
		Args: []Arg{{Name: "event-id", Desc: "ID des Beitrags"}},
		Flags: []Flag{
			{Name: "emoji", Kind: FlagString, Required: true,
				NonEmpty: "ein Emoji angeben", Desc: "Emoji, z. B. 👍"},
		},
		Body:    []FlagBody{{Flag: "emoji", Key: "emoji"}},
		Example: "immojump feed react <uuid> --emoji 👍",
	},
	{
		Resource: "feed", Verb: "seen", Risk: RiskWrite,
		Summary: "Beitrag als gelesen markieren",
		Method:  "POST", Path: "/api/organisation-feed/{event-id}/seen",
		Args:    []Arg{{Name: "event-id", Desc: "ID des Beitrags"}},
		Example: "immojump feed seen <uuid>",
	},
	{
		Resource: "feed", Verb: "edit", Risk: RiskWrite,
		Summary: "Eigenen Beitrag ändern",
		Method:  "PATCH", Path: "/api/organisation-feed/{event-id}",
		Args: []Arg{{Name: "event-id", Desc: "ID des Beitrags"}},
		Flags: []Flag{
			{Name: "message", Kind: FlagString, Desc: "neuer Inhalt"},
			{Name: "title", Kind: FlagString, Desc: "neue Überschrift"},
		},
		Body: []FlagBody{
			{Flag: "message", Key: "message"},
			{Flag: "title", Key: "title"},
		},
		EmptyBodyHint: "`feed edit` braucht --message oder --title.",
		Example:       "immojump feed edit <uuid> --message \"korrigiert\"",
	},
	{
		Resource: "feed", Verb: "comment-edit", Risk: RiskWrite,
		Summary: "Eigenen Kommentar ändern",
		Method:  "PATCH", Path: "/api/organisation-feed/comments/{comment-id}",
		Args: []Arg{{Name: "comment-id", Desc: "ID des Kommentars"}},
		Flags: []Flag{
			{Name: "message", Kind: FlagString, Required: true,
				NonEmpty: "einen Text angeben", Desc: "neuer Inhalt"},
		},
		Body:    []FlagBody{{Flag: "message", Key: "message"}},
		Example: "immojump feed comment-edit <uuid> --message \"Tippfehler behoben\"",
	},
	{
		Resource: "feed", Verb: "comment-delete", Risk: RiskDestructive,
		Summary: "Eigenen Kommentar löschen",
		Method:  "DELETE", Path: "/api/organisation-feed/comments/{comment-id}",
		Args:    []Arg{{Name: "comment-id", Desc: "ID des Kommentars"}},
		Example: "immojump feed comment-delete <uuid>",
	},
	{
		Resource: "feed", Verb: "channel-create", Risk: RiskWrite,
		Summary: "Channel anlegen",
		Method:  "POST", Path: "/api/organisation-feed/channels",
		Flags: []Flag{
			{Name: "name", Kind: FlagString, Required: true,
				NonEmpty: "einen Channel-Namen angeben", Desc: "Name des Channels"},
		},
		Body:    []FlagBody{{Flag: "name", Key: "name"}},
		Example: "immojump feed channel-create --name Ankauf",
	},
	{
		Resource: "feed", Verb: "channel-rename", Risk: RiskWrite,
		Summary: "Channel umbenennen",
		Method:  "PATCH", Path: "/api/organisation-feed/channels/{channel-id}",
		Args: []Arg{{Name: "channel-id", Desc: "ID des Channels"}},
		Flags: []Flag{
			{Name: "name", Kind: FlagString, Required: true,
				NonEmpty: "einen Channel-Namen angeben", Desc: "neuer Name"},
		},
		Body:    []FlagBody{{Flag: "name", Key: "name"}},
		Example: "immojump feed channel-rename <uuid> --name \"Ankauf 2026\"",
	},
	{
		Resource: "feed", Verb: "channel-delete", Risk: RiskDestructive,
		Summary: "Channel löschen",
		Method:  "DELETE", Path: "/api/organisation-feed/channels/{channel-id}",
		Args:    []Arg{{Name: "channel-id", Desc: "ID des Channels"}},
		Example: "immojump feed channel-delete <uuid>",
	},

	// --- notifications ----------------------------------------------------
	// Achtung: Diese Routen lesen current_user.current_organisation_id und
	// ignorieren X-Organisation-Id — --org wirkt hier NICHT.
	{
		Resource: "notifications", Verb: "list", Risk: RiskRead,
		Summary: "Eigene Benachrichtigungen (Erwähnungen, Einladungen) — immer aus der im Profil gesetzten Organisation, --org greift hier nicht",
		Method:  "GET", Path: "/api/notifications",
		Example: "immojump notifications list --fields notifications.headline,notifications.url",
	},
	{
		Resource: "notifications", Verb: "read-all", Risk: RiskWrite,
		Summary: "Alle eigenen Benachrichtigungen als gelesen markieren",
		Method:  "POST", Path: "/api/notifications/read-all",
		Example: "immojump notifications read-all",
	},

	{
		// Kein statisches Risk: Es entsteht pro Aufruf aus Methode und Pfad
		// (siehe APIRiskRule und RiskForRequest).
		Resource: "api", Special: SpecialAPI,
		Summary: "Beliebigen /api/-Pfad aufrufen (Escape-Hatch); das Risk-Level entsteht pro Aufruf",
		Args: []Arg{
			{Name: "method", Desc: "HTTP-Methode, z. B. GET oder POST"},
			{Name: "pfad", Desc: "Pfad ab /api/, z. B. /api/deals"},
		},
		// Bewusst eine Route, der der Header nicht genügt: deal_routes.py liest
		// die Organisation nur aus dem Query, und der Escape-Hatch ergänzt sie
		// nicht. Ohne -q organisation_id endete genau dieses Beispiel mit 400
		// „organisation_id is required" (TestAPIExampleSendsTheOrgParameter).
		Example: "immojump api GET /api/deals -q organisation_id=<org-id> -q status_ids=7",
	},
	{
		Resource: "docs", Risk: RiskRead, Local: true, Special: SpecialDocs,
		Summary: "Markdown-Referenz nach stdout schreiben — komplett oder als Ausschnitt",
		Args: []Arg{
			{Name: "resource", Desc: "Nur diese Ressource ausgeben", Optional: true},
			{Name: "verb", Desc: "Nur diesen Befehl ausgeben", Optional: true},
		},
		Example: "immojump docs shares create",
	},
	{
		Resource: "schema", Risk: RiskRead, Local: true, Special: SpecialSchema,
		Summary: "Befehls-Schema als JSON (Risk, Args, Flags, Exit-Codes)",
		Args: []Arg{
			{Name: "resource", Desc: "Nur diese Ressource ausgeben", Optional: true},
			{Name: "verb", Desc: "Nur diesen Befehl ausgeben", Optional: true},
		},
		Example: "immojump schema shares create",
	},
	{
		Resource: "version", Risk: RiskRead, Local: true, Special: SpecialVersion,
		Summary: "Version des CLI ausgeben",
		Example: "immojump version",
	},
	{
		// write, nicht read: update tauscht das Binary auf dieser Maschine
		// aus. Ein Agent unter --readonly soll das nicht können. --check
		// ändert nichts und zählt als read (siehe dispatch).
		Resource: "update", Risk: RiskWrite, Local: true, Special: SpecialUpdate,
		Summary: "CLI auf die neueste Version aktualisieren (Prüfsumme wird geprüft); --check sieht nur nach",
		Flags: []Flag{
			{Name: "check", Kind: FlagBool, Desc: "Nur nachsehen, ob es eine neuere Version gibt — nichts installieren (Risk read)"},
		},
		Example: "immojump update --check",
	},
}

// Lookup findet einen Befehl. Befehle ohne Verb (api, docs, schema, version)
// werden mit leerem verb gesucht.
func Lookup(resource, verb string) (Spec, bool) {
	for _, spec := range Registry {
		if spec.Resource == resource && spec.Verb == verb {
			return spec, true
		}
	}
	return Spec{}, false
}

// specsForResource liefert alle Befehle einer Ressource in Registry-Reihenfolge.
func specsForResource(resource string) []Spec {
	var out []Spec
	for _, spec := range Registry {
		if spec.Resource == resource {
			out = append(out, spec)
		}
	}
	return out
}

// pathPlaceholders liest alle {…} aus einem Pfad.
func pathPlaceholders(path string) []string {
	var out []string
	rest := path
	for {
		start := strings.Index(rest, "{")
		if start < 0 {
			return out
		}
		end := strings.Index(rest[start:], "}")
		if end < 0 {
			return out
		}
		out = append(out, rest[start+1:start+end])
		rest = rest[start+end+1:]
	}
}
