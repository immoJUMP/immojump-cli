// Package cli enthält die deklarative Command-Registry und den Dispatcher.
// Aus derselben Tabelle entstehen Hilfe, REFERENCE.md und das JSON-Schema.
package cli

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/immoJUMP/immojump-cli/internal/api"
	"github.com/immoJUMP/immojump-cli/internal/config"
	"github.com/immoJUMP/immojump-cli/internal/output"
)

// defaultVersion gilt, solange weder -ldflags noch die Build-Infos etwas
// Brauchbares hergeben — etwa bei `go run ./cmd/immojump`.
const defaultVersion = "dev"

// Version wird beim Build per -ldflags gesetzt (siehe Makefile).
var Version = defaultVersion

// resolveVersion bestimmt die auszugebende Version.
//
// Nötig, weil `go install …@v0.1.0` — der im README dokumentierte Weg — keine
// ldflags anwendet: Ohne diesen Fallback meldete jede so installierte Binary
// "dev", und weder ein Fehlerbericht noch ein Agent konnte feststellen, welcher
// Stand läuft. Go hinterlegt die Modulversion in den Build-Infos; nur der
// Arbeitsbaum-Fall "(devel)" ist dort unbrauchbar.
func resolveVersion(ldflagsVersion string, info *debug.BuildInfo, ok bool) string {
	if ldflagsVersion != defaultVersion && ldflagsVersion != "" {
		return ldflagsVersion
	}
	if ok && info != nil {
		if v := info.Main.Version; v != "" && v != "(devel)" {
			return v
		}
	}
	return defaultVersion
}

// Options injiziert die komplette Umgebung — damit laufen Tests parallel und
// ohne echte Env-Variablen oder Konfigurationsdateien.
type Options struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	Getenv func(string) string
	HTTP   *http.Client
	// Sleep wartet zwischen zwei Versuchen (Default time.Sleep). Tests
	// injizieren hier eine Aufzeichnung statt echter Pausen.
	Sleep func(time.Duration)
	// Version überschreibt die eingebaute Version (Tests).
	Version string
	// ReleaseURL ist das GitHub-Repo, aus dem `update` lädt (Default
	// DefaultReleaseURL).
	ReleaseURL string
	// Executable liefert den Pfad des laufenden Binarys (Default
	// os.Executable mit aufgelösten Symlinks).
	Executable func() (string, error)
	// Interactive: stderr ist ein Terminal, ein Mensch liest mit. Nur dann
	// gibt es den täglichen Hinweis auf eine neue Version.
	Interactive bool
	// Now liefert die aktuelle Zeit (Default time.Now).
	Now func() time.Time
}

type runner struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
	getenv func(string) string
	http   *http.Client
	sleep  func(time.Duration)

	version     string
	releaseURL  string
	executable  func() (string, error)
	interactive bool
	now         func() time.Time

	// minVersionWarned: Der Hinweis auf die Mindestversion kommt höchstens
	// einmal je Aufruf, auch bei Wiederholungen, Blättern und Stapeln.
	minVersionWarned bool
}

// Run führt einen CLI-Aufruf aus und liefert den Exit-Code.
func Run(args []string, opts Options) int {
	r := &runner{
		stdin:  opts.Stdin,
		stdout: opts.Stdout,
		stderr: opts.Stderr,
		getenv: opts.Getenv,
		http:   opts.HTTP,
		sleep:  opts.Sleep,

		version:     opts.Version,
		releaseURL:  opts.ReleaseURL,
		executable:  opts.Executable,
		interactive: opts.Interactive,
		now:         opts.Now,
	}
	if r.stdin == nil {
		r.stdin = strings.NewReader("")
	}
	if r.stdout == nil {
		r.stdout = io.Discard
	}
	if r.stderr == nil {
		r.stderr = io.Discard
	}
	if r.getenv == nil {
		r.getenv = os.Getenv
	}
	if r.sleep == nil {
		r.sleep = time.Sleep
	}
	if r.version == "" {
		info, ok := debug.ReadBuildInfo()
		r.version = resolveVersion(Version, info, ok)
	}
	if r.releaseURL == "" {
		r.releaseURL = DefaultReleaseURL
	}
	if r.executable == nil {
		r.executable = currentExecutable
	}
	if r.now == nil {
		r.now = time.Now
	}
	finishHint := r.startUpdateHint(args)
	code := r.dispatch(args)
	finishHint(code)
	return code
}

// usageErr ist ein Bedienfehler (Exit 2).
func usageErr(format string, a ...any) error {
	return &api.Error{Message: fmt.Sprintf(format, a...), Code: "USAGE", Exit: 2}
}

// configErr ist eine unvollständige lokale Konfiguration (Exit 3).
func configErr(format string, a ...any) error {
	return &api.Error{Message: fmt.Sprintf(format, a...), Code: "CONFIG", Exit: 3}
}

// fail schreibt die Fehlerzeile nach stderr und liefert den Exit-Code.
//
// Fehler ohne eigenen Exit-Code sind lokal (kaputtes stdout, nicht
// serialisierbare Ausgabe) und bekommen Exit 1. Exit 8 wäre eine falsche
// Zusage: Er verspricht "temporär, Retry möglich".
func (r *runner) fail(err error) int {
	var apiErr *api.Error
	if !errors.As(err, &apiErr) {
		apiErr = &api.Error{Message: err.Error(), Exit: 1}
	}
	_ = output.WriteError(r.stderr, apiErr.Status, apiErr.Message, apiErr.Code, apiErr.Details)
	return apiErr.ExitCode()
}

// warnMissingFields meldet auf stderr, wenn --fields ins Leere zeigt. Kein
// Fehler (Exit bleibt 0) und nichts auf stdout — aber ohne den Hinweis hält
// ein Agent das `{}` einer verpackten Antwort für einen gescheiterten Aufruf
// und legt im Zweifel doppelt an.
func (r *runner) warnMissingFields(report output.Report) {
	if len(report.Missing) == 0 {
		return
	}
	keys := joinOrNone(report.Keys)
	if report.KeysTruncated {
		keys += ", …"
	}
	var message string
	if len(report.Missing) == len(report.Requested) {
		message = fmt.Sprintf(
			"--fields hat nichts getroffen: keines der angeforderten Felder kommt in der Antwort vor. "+
				"Vorhandene Top-Level-Schlüssel: %s. Verschachtelte Felder mit Punkt ansprechen, "+
				"z. B. --fields <schlüssel>.<feld>.", keys)
	} else {
		message = fmt.Sprintf("--fields: %d von %d Feldern kommen in der Antwort nicht vor. "+
			"Vorhandene Top-Level-Schlüssel: %s.", len(report.Missing), len(report.Requested), keys)
	}
	details := map[string]any{
		"fields_missing": report.Missing,
		"top_level_keys": report.Keys,
	}
	if report.KeysTruncated {
		details["top_level_keys_truncated"] = true
	}
	_ = output.WriteWarning(r.stderr, message, details)
}

// render schreibt die Nutzdaten und hängt den --fields-Hinweis an.
func (r *runner) render(body []byte, contentType string, flags *flagValues) error {
	report, err := output.Render(r.stdout, body, contentType, r.outputOptions(flags))
	if err != nil {
		return err
	}
	r.warnMissingFields(report)
	return nil
}

func (r *runner) dispatch(args []string) int {
	positionals, flags, err := parseArgs(args)
	if err != nil {
		return r.fail(err)
	}

	if flags.bool("version") {
		return r.printVersion()
	}

	if err := r.checkOutputEnv(); err != nil {
		return r.fail(err)
	}

	wantHelp := flags.bool("help") || flags.bool("h")
	if len(positionals) > 0 && positionals[0] == "help" {
		wantHelp = true
		positionals = positionals[1:]
	}
	if len(positionals) == 0 {
		r.printRootHelp()
		return 0
	}

	resource := positionals[0]
	specs := specsForResource(resource)
	if len(specs) == 0 {
		return r.fail(usageErr("Unbekannte Ressource %q.%s Übersicht: immojump --help",
			resource, suggestion(resource, resourceNames())))
	}

	var spec Spec
	var rest []string
	if len(specs) == 1 && specs[0].Verb == "" {
		spec = specs[0]
		rest = positionals[1:]
	} else {
		if len(positionals) < 2 {
			if wantHelp {
				r.printResourceHelp(resource, specs)
				return 0
			}
			return r.fail(usageErr("%q braucht einen Befehl. Verfügbar: %s",
				resource, strings.Join(verbNames(specs), ", ")))
		}
		verb := positionals[1]
		found, ok := Lookup(resource, verb)
		if !ok {
			return r.fail(usageErr("Unbekannter Befehl %q für %q.%s Übersicht: immojump %s --help",
				verb, resource, suggestion(verb, verbNames(specs)), resource))
		}
		spec = found
		rest = positionals[2:]
	}

	if wantHelp {
		r.printCommandHelp(spec)
		return 0
	}

	if err := validateFlags(spec, flags); err != nil {
		return r.fail(err)
	}
	if err := validateArgs(spec, rest); err != nil {
		return r.fail(err)
	}
	if err := rejectEmptyValues(spec, rest, flags); err != nil {
		return r.fail(err)
	}
	if err := checkGlobalFlagSupport(spec, flags); err != nil {
		return r.fail(err)
	}

	risk := spec.Risk
	if spec.Special == SpecialAPI {
		risk = riskForAPI(rest[0], matchablePath(rest[1]))
	}
	if spec.Special == SpecialUpdate && flags.bool("check") {
		risk = RiskRead
	}
	allowed, err := resolveAllowedRisks(flags, r.getenv)
	if err != nil {
		return r.fail(err)
	}
	if !allowed[risk] {
		return r.fail(&api.Error{
			Message: fmt.Sprintf("%q ist %s und durch die lokale Policy gesperrt. Erlaubt: %s.",
				spec.Name(), risk, joinRisks(allowed)),
			Code: "POLICY_BLOCKED",
			Exit: 6,
		})
	}

	if spec.Local {
		return r.runLocal(spec, rest, flags)
	}
	return r.runHTTP(spec, rest, flags)
}

// --- Argument-Parser ------------------------------------------------------

// flagKinds kennt jedes Flag des Programms. Der Parser braucht das, um zu
// entscheiden, ob nach einem Flag ein Wert folgt — noch bevor feststeht,
// welcher Befehl gemeint ist.
var flagKinds = buildFlagKinds()

func buildFlagKinds() map[string]FlagKind {
	kinds := map[string]FlagKind{}
	for _, flag := range GlobalFlags {
		kinds[flag.Name] = flag.Kind
	}
	for _, spec := range Registry {
		for _, flag := range spec.Flags {
			kinds[flag.Name] = flag.Kind
		}
	}
	return kinds
}

type flagValues struct {
	order []string
	vals  map[string][]string
}

func newFlagValues() *flagValues {
	return &flagValues{vals: map[string][]string{}}
}

func (f *flagValues) add(name, value string) {
	if _, ok := f.vals[name]; !ok {
		f.order = append(f.order, name)
	}
	f.vals[name] = append(f.vals[name], value)
}

func (f *flagValues) has(name string) bool {
	_, ok := f.vals[name]
	return ok
}

// get liefert den zuletzt gesetzten Wert.
func (f *flagValues) get(name string) string {
	values := f.vals[name]
	if len(values) == 0 {
		return ""
	}
	return values[len(values)-1]
}

func (f *flagValues) all(name string) []string { return f.vals[name] }

func (f *flagValues) bool(name string) bool {
	if !f.has(name) {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(f.get(name))) {
	case "", "true", "1":
		return true
	default:
		return false
	}
}

// validBool: Schalterwerte, die parseArgs annimmt. Alles andere ist ein
// Bedienfehler, kein stilles false.
func validBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "false", "1", "0":
		return true
	}
	return false
}

// parseArgs trennt positionale Argumente von Flags. Globale Flags dürfen
// vor oder nach dem Befehl stehen.
func parseArgs(args []string) ([]string, *flagValues, error) {
	positionals := []string{}
	flags := newFlagValues()

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if len(arg) < 2 || !strings.HasPrefix(arg, "-") {
			positionals = append(positionals, arg)
			continue
		}

		name := strings.TrimLeft(arg, "-")
		value := ""
		hasValue := false
		if idx := strings.Index(name, "="); idx >= 0 {
			value, name, hasValue = name[idx+1:], name[:idx], true
		}
		if name == "" {
			return nil, nil, usageErr("Ungültiges Flag %q", arg)
		}
		kind, known := flagKinds[name]
		if !known {
			return nil, nil, usageErr("Unbekanntes Flag %q.%s",
				arg, suggestion(name, knownFlagNames()))
		}
		if kind == FlagBool && hasValue && !validBool(value) {
			// `--dry-run=tru` war still false — und der Trockenlauf schrieb
			// echt.
			return nil, nil, usageErr("--%s=%s ist kein Wahrheitswert — erlaubt sind true/false oder 1/0 (oder --%s ohne Wert)",
				name, value, name)
		}
		if kind != FlagBool && !hasValue {
			if i+1 >= len(args) {
				return nil, nil, usageErr("Flag --%s erwartet einen Wert", name)
			}
			value = args[i+1]
			i++
		}
		flags.add(name, value)
	}
	return positionals, flags, nil
}

func validateFlags(spec Spec, flags *flagValues) error {
	allowed := map[string]bool{}
	for _, flag := range GlobalFlags {
		allowed[flag.Name] = true
	}
	for _, flag := range spec.Flags {
		allowed[flag.Name] = true
	}
	for _, name := range flags.order {
		if !allowed[name] {
			return usageErr("Flag --%s gilt nicht für %q. Hilfe: immojump %s --help",
				name, spec.Name(), spec.Name())
		}
	}
	for _, flag := range spec.Flags {
		if flag.Required && !flags.has(flag.Name) {
			return usageErr("%q braucht --%s. Aufruf: %s", spec.Name(), flag.Name, spec.Usage())
		}
	}
	return nil
}

func validateArgs(spec Spec, args []string) error {
	required := 0
	for _, arg := range spec.Args {
		if !arg.Optional {
			required++
		}
	}
	if len(args) < required {
		return usageErr("%q erwartet %d Argument(e). Aufruf: %s", spec.Name(), required, spec.Usage())
	}
	variadic := len(spec.Args) > 0 && spec.Args[len(spec.Args)-1].Variadic
	if len(args) > len(spec.Args) && !variadic {
		return usageErr("%q erwartet höchstens %d Argument(e), bekommen: %d. Aufruf: %s",
			spec.Name(), len(spec.Args), len(args), spec.Usage())
	}
	return nil
}

// idGlobals sind globale Flags, die eine Kennung tragen.
var idGlobals = map[string]bool{"org": true, "context": true}

// isIDFlag: Ein Befehls-Flag mit einer einzelnen Kennung (--…-id,
// --organisation). Listen (--tag-ids) dürfen leer sein — `tags set --tag-ids ""`
// entfernt bewusst alle Tags.
func isIDFlag(flag Flag) bool {
	if flag.Kind == FlagList || flag.Kind == FlagBool {
		return false
	}
	return strings.HasSuffix(flag.Name, "-id") || flag.Name == "organisation"
}

// rejectEmptyValues lehnt leere oder nur aus Leerzeichen bestehende Werte für
// positionale Argumente und ID-Flags ab — bevor irgendetwas passiert.
// `--immobilie-id "$ID"` mit leerer Variable lud sonst den ganzen Datenraum
// ohne Immobilie in die Organisation.
func rejectEmptyValues(spec Spec, args []string, flags *flagValues) error {
	for i, value := range args {
		if strings.TrimSpace(value) != "" {
			continue
		}
		name := ""
		switch {
		case i < len(spec.Args):
			name = spec.Args[i].Name
		case len(spec.Args) > 0 && spec.Args[len(spec.Args)-1].Variadic:
			name = spec.Args[len(spec.Args)-1].Name
		}
		return usageErr("Argument <%s> ist leer — Variable gesetzt? Aufruf: %s", name, spec.Usage())
	}
	check := func(name string) error {
		for _, value := range flags.all(name) {
			if strings.TrimSpace(value) == "" {
				return usageErr("--%s ist leer — Variable gesetzt? Ohne Wert weglassen statt leer übergeben.", name)
			}
		}
		return nil
	}
	for _, flag := range spec.Flags {
		if isIDFlag(flag) {
			if err := check(flag.Name); err != nil {
				return err
			}
		}
	}
	for name := range idGlobals {
		if flags.has(name) {
			if err := check(name); err != nil {
				return err
			}
		}
	}
	return nil
}

// --- Policy ---------------------------------------------------------------

// matchablePath macht aus dem Escape-Hatch-Argument einen Pfad, der sich gegen
// die Registry-Templates prüfen lässt.
func matchablePath(raw string) string {
	path := strings.TrimSpace(raw)
	if idx := strings.IndexAny(path, "?#"); idx >= 0 {
		path = path[:idx]
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return path
}

func allRisks() map[Risk]bool {
	return map[Risk]bool{RiskRead: true, RiskWrite: true, RiskExternal: true, RiskDestructive: true}
}

// resolveAllowedRisks bestimmt die lokale Policy. Fail-closed: Eine gesetzte,
// aber leere Liste (--allow "" oder IMMOJUMP_ALLOW=",") ist ein
// Konfigurationsfehler — nicht "dann eben alles erlauben". Gar keine Angabe
// bleibt "alles erlaubt".
func resolveAllowedRisks(flags *flagValues, getenv func(string) string) (map[Risk]bool, error) {
	if flags.bool("readonly") {
		return map[Risk]bool{RiskRead: true}, nil
	}

	raw, source := "", ""
	switch {
	case flags.has("allow"):
		raw, source = flags.get("allow"), "--allow"
	default:
		// Nur eine komplett leere Umgebungsvariable zählt als "nicht gesetzt"
		// — von einer fehlenden lässt sie sich nicht unterscheiden. Alles
		// andere (auch " " oder ",") ist eine Angabe und wird geprüft.
		if value := getenv("IMMOJUMP_ALLOW"); value != "" {
			raw, source = value, "IMMOJUMP_ALLOW"
		}
	}
	if source == "" {
		return allRisks(), nil
	}

	allowed := map[Risk]bool{}
	for _, part := range config.SplitCSV(raw) {
		level := Risk(part)
		switch level {
		case RiskRead, RiskWrite, RiskExternal, RiskDestructive:
			allowed[level] = true
		default:
			return nil, configErr(
				"Unbekanntes Risk-Level %q in %s. Erlaubt: read, write, external, destructive", part, source)
		}
	}
	if len(allowed) == 0 {
		return nil, configErr(
			"%s ist leer — mindestens ein Level aus read,write,external,destructive angeben, z. B. --allow read,write",
			source)
	}
	return allowed, nil
}

func joinRisks(allowed map[Risk]bool) string {
	var out []string
	for _, level := range []Risk{RiskRead, RiskWrite, RiskExternal, RiskDestructive} {
		if allowed[level] {
			out = append(out, string(level))
		}
	}
	if len(out) == 0 {
		return "nichts"
	}
	return strings.Join(out, ", ")
}

// --- Ausführung -----------------------------------------------------------

func (r *runner) outputOptions(flags *flagValues) output.Options {
	return output.Options{
		Pretty: flags.bool("pretty"),
		Fields: config.SplitCSV(flags.get("fields")),
		Table:  flags.bool("table") || r.envOutput() == "table",
	}
}

// envOutput liest IMMOJUMP_OUTPUT normalisiert. Geprüft wird der Wert in
// checkOutputEnv, bevor ein Request rausgeht.
func (r *runner) envOutput() string {
	return strings.ToLower(strings.TrimSpace(r.getenv(config.EnvOutput)))
}

// checkOutputEnv lehnt einen unbekannten Wert ab, statt still auf JSON
// zurückzufallen — sonst hielte der Aufrufer sein Format für gesetzt und
// bekäme wortlos ein anderes. Dieselbe Fail-closed-Regel wie bei --allow.
func (r *runner) checkOutputEnv() error {
	switch r.envOutput() {
	case "", "json", "table":
		return nil
	default:
		return configErr("%s kennt nur json oder table, bekommen: %q",
			config.EnvOutput, r.getenv(config.EnvOutput))
	}
}

// printVersion ist die eine Stelle, an der die Version rausgeht — `version`
// und `--version` sollen sich nie auseinanderentwickeln.
func (r *runner) printVersion() int {
	fmt.Fprintln(r.stdout, r.version)
	return 0
}

// loadConfigFile liest die Konfigurationsdatei und liefert ihren Pfad mit —
// auth und context brauchen beides, run nur das Ergebnis der Auflösung.
func (r *runner) loadConfigFile() (string, *config.File, error) {
	path := config.Path(r.getenv)
	file, err := config.Load(path)
	if err != nil {
		return "", nil, configErr("%s", err.Error())
	}
	return path, file, nil
}

func (r *runner) resolveConfig(flags *flagValues) (config.Resolved, error) {
	_, file, err := r.loadConfigFile()
	if err != nil {
		return config.Resolved{}, err
	}
	resolved, err := config.Resolve(file, config.Overrides{
		Context: flags.get("context"),
		BaseURL: flags.get("base-url"),
		Org:     flags.get("org"),
	}, r.getenv)
	if err != nil {
		return config.Resolved{}, configErr("%s", err.Error())
	}
	return resolved, nil
}

// DefaultRetries ist die Zahl der Wiederholungen idempotenter Aufrufe —
// zusammen mit dem ersten Versuch höchstens drei.
const DefaultRetries = 2

// parseRetries liest --retries: eine ganze Zahl ab 0.
func parseRetries(flags *flagValues) (int, error) {
	raw := strings.TrimSpace(flags.get("retries"))
	if !flags.has("retries") {
		return DefaultRetries, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, usageErr("--retries erwartet eine ganze Zahl ab 0, bekommen: %q", raw)
	}
	return n, nil
}

// parseTimeout liest --timeout; fallback gilt, wenn das Flag fehlt.
func parseTimeout(flags *flagValues, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(flags.get("timeout"))
	if raw == "" {
		return fallback, nil
	}
	seconds, err := strconv.ParseFloat(raw, 64)
	if err != nil || seconds <= 0 {
		return 0, usageErr("--timeout erwartet Sekunden als positive Zahl, bekommen: %q", raw)
	}
	return time.Duration(seconds * float64(time.Second)), nil
}

func (r *runner) newClient(resolved config.Resolved, flags *flagValues) (*api.Client, error) {
	return r.newClientWithTimeout(resolved, flags, api.DefaultTimeout)
}

// newClientWithTimeout baut den Client mit einem eigenen Default-Timeout —
// Uploads mit OCR brauchen länger als 60 s. Ein gesetztes --timeout gewinnt.
func (r *runner) newClientWithTimeout(resolved config.Resolved, flags *flagValues, fallback time.Duration) (*api.Client, error) {
	timeout, err := parseTimeout(flags, fallback)
	if err != nil {
		return nil, err
	}
	retries, err := parseRetries(flags)
	if err != nil {
		return nil, err
	}
	httpClient := r.http
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	}
	client := &api.Client{
		BaseURL: resolved.BaseURL,
		Org:     resolved.Org,
		Token:   resolved.Token,
		HTTP:    httpClient,
		// Auch ein injizierter Client muss den Timeout einhalten.
		Timeout:    timeout,
		UserAgent:  api.UserAgent + "/" + r.version,
		OnResponse: r.checkMinVersion,
		Env:        r.getenv,
		Retries:    retries,
		Sleep:      r.sleep,
		OnRetry: func(attempt, attempts int, wait time.Duration, err *api.Error) {
			details := map[string]any{
				"attempt":      attempt,
				"attempts":     attempts,
				"wait_seconds": wait.Seconds(),
			}
			if err.Status != 0 {
				details["http_status"] = err.Status
			}
			_ = output.WriteWarning(r.stderr, fmt.Sprintf(
				"%s — neuer Versuch %d von %d in %s", err.Message, attempt, attempts, wait), details)
		},
	}
	if flags.bool("verbose") {
		// Nur Methode und URL: Das Token steht im Header und hat auf stderr
		// nichts verloren — auch nicht gekürzt.
		client.Trace = func(method, url string) {
			_ = output.WriteTrace(r.stderr, method, url)
		}
	}
	return client, nil
}

func (r *runner) runHTTP(spec Spec, args []string, flags *flagValues) int {
	// auth login legt Contexts erst an — es darf deshalb nicht über die
	// strenge Context-Auflösung laufen.
	if spec.Special == SpecialAuthLogin {
		return r.runAuthLogin(spec, flags)
	}

	resolved, err := r.resolveConfig(flags)
	if err != nil {
		return r.fail(err)
	}
	if spec.Special == SpecialAuthStatus {
		return r.runAuthStatus(spec, resolved, flags)
	}

	if resolved.Token == "" {
		return r.fail(configErr(
			"Kein API-Token gefunden. Setze IMMOJUMP_TOKEN oder lege einen Context an: immojump auth login --context <name> --token <token>"))
	}

	switch spec.Special {
	case SpecialDocumentsAnalyze:
		if len(args) > 1 {
			return r.runDocumentsAnalyzeMany(spec, args, flags, resolved)
		}
	case SpecialDocumentsAnalyzeAll:
		return r.runDocumentsAnalyzeAll(flags, resolved)
	case SpecialDocumentsUpload:
		return r.runDocumentsUpload(args, flags, resolved)
	case SpecialUnitsImport:
		return r.runUnitsImport(args[0], flags, resolved)
	case SpecialUnitsFieldsGet:
		return r.runUnitsFieldsGet(args[0], flags, resolved)
	case SpecialUnitsFieldsSet:
		return r.runUnitsFieldsSet(args[0], flags, resolved)
	}

	request, err := r.buildRequest(spec, args, flags, resolved)
	if err != nil {
		return r.fail(err)
	}

	client, err := r.newClient(resolved, flags)
	if err != nil {
		return r.fail(err)
	}
	if spec.Paged && flags.bool("all") {
		return r.runAllPages(client, request, flags)
	}
	response, err := client.Do(*request)
	if err != nil {
		return r.fail(err)
	}
	render := r.render
	if spec.Special == SpecialImmobilienStand {
		render = r.renderStand
	}
	if err := render(response.Body, response.ContentType, flags); err != nil {
		return r.fail(err)
	}
	return 0
}

func (r *runner) runLocal(spec Spec, args []string, flags *flagValues) int {
	switch spec.Special {
	case SpecialVersion:
		return r.printVersion()
	case SpecialUpdate:
		return r.runUpdate(flags)
	case SpecialDocs:
		return r.runDocs(args)
	case SpecialSchema:
		return r.runSchema(args, flags)
	case SpecialContextList, SpecialContextCurrent, SpecialContextUse, SpecialContextDelete:
		return r.runContext(spec, args, flags)
	default:
		return r.fail(usageErr("Befehl %q ist nicht implementiert", spec.Name()))
	}
}

// --- Vorschläge -----------------------------------------------------------

func resourceNames() []string {
	out := make([]string, 0, len(Resources))
	for _, res := range Resources {
		out = append(out, res.Name)
	}
	return out
}

func verbNames(specs []Spec) []string {
	var out []string
	for _, spec := range specs {
		if spec.Verb != "" {
			out = append(out, spec.Verb)
		}
	}
	return out
}

func knownFlagNames() []string {
	out := make([]string, 0, len(flagKinds))
	for name := range flagKinds {
		out = append(out, name)
	}
	return out
}

// suggestion liefert " Meintest du …?" für nahe Treffer.
func suggestion(input string, candidates []string) string {
	var hits []string
	for _, candidate := range candidates {
		if editDistance(input, candidate) <= 2 || strings.HasPrefix(candidate, input) {
			hits = append(hits, candidate)
		}
	}
	if len(hits) == 0 {
		return ""
	}
	if len(hits) > 3 {
		hits = hits[:3]
	}
	return " Meintest du " + strings.Join(hits, ", ") + "?"
}

func editDistance(a, b string) int {
	ar, br := []rune(a), []rune(b)
	prev := make([]int, len(br)+1)
	curr := make([]int, len(br)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ar); i++ {
		curr[0] = i
		for j := 1; j <= len(br); j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			curr[j] = minOf(curr[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		copy(prev, curr)
	}
	return prev[len(br)]
}

func minOf(values ...int) int {
	best := values[0]
	for _, v := range values[1:] {
		if v < best {
			best = v
		}
	}
	return best
}
