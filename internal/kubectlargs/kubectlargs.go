// Package kubectlargs validates the arguments of a read-only kubectl
// invocation against a strict allowlist of verbs and, per verb, flags.
//
// An allowlist (rather than a denylist) is deliberate: kubectl has flags
// and behaviors that turn it into something much broader than "read a
// cluster" — --kubeconfig/--token/--as/--server repoint or re-credential
// it, -f/-k and the *-file output formats read arbitrary local files, and
// an unknown subcommand dispatches to any kubectl-* binary on PATH. Anything
// not listed here is rejected rather than reasoned about.
package kubectlargs

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

type spec struct {
	short string // e.g. "-n", or "" if none
	long  string // e.g. "--namespace"
	value bool   // takes a value (separate token or =value) rather than being a bool
	check func(value string) error
}

var (
	fNamespace     = spec{short: "-n", long: "--namespace", value: true}
	fAllNamespace  = spec{short: "-A", long: "--all-namespaces"}
	fSelector      = spec{short: "-l", long: "--selector", value: true}
	fFieldSel      = spec{long: "--field-selector", value: true}
	fTemplate      = spec{long: "--template", value: true}
	fAllowMissing  = spec{long: "--allow-missing-template-keys"}
	fShowLabels    = spec{long: "--show-labels"}
	fLabelColumns  = spec{short: "-L", long: "--label-columns", value: true}
	fSortBy        = spec{long: "--sort-by", value: true}
	fNoHeaders     = spec{long: "--no-headers"}
	fIgnoreNF      = spec{long: "--ignore-not-found"}
	fShowKind      = spec{long: "--show-kind"}
	fChunkSize     = spec{long: "--chunk-size", value: true}
	fSubresource   = spec{long: "--subresource", value: true}
	fReqTimeout    = spec{long: "--request-timeout", value: true}
	fShowEvents    = spec{long: "--show-events"}
	fContainer     = spec{short: "-c", long: "--container", value: true}
	fTail          = spec{long: "--tail", value: true}
	fSince         = spec{long: "--since", value: true}
	fSinceTime     = spec{long: "--since-time", value: true}
	fTimestamps    = spec{long: "--timestamps"}
	fPrevious      = spec{short: "-p", long: "--previous"}
	fLimitBytes    = spec{long: "--limit-bytes", value: true}
	fPrefix        = spec{long: "--prefix"}
	fAllContainer  = spec{long: "--all-containers"}
	fMaxLogReqs    = spec{long: "--max-log-requests", value: true}
	fContainers    = spec{long: "--containers"}
	fFor           = spec{long: "--for", value: true}
	fTypes         = spec{long: "--types", value: true}
	fAPIGroup      = spec{long: "--api-group", value: true}
	fNamespaced    = spec{long: "--namespaced"}
	fVerbs         = spec{long: "--verbs", value: true}
	fCached        = spec{long: "--cached"}
	fAPIVersion    = spec{long: "--api-version", value: true}
	fClient        = spec{long: "--client"}
	fList          = spec{long: "--list"}
	fQuiet         = spec{short: "-q", long: "--quiet"}
	fAll           = spec{long: "--all"}
	fTimeout       = spec{long: "--timeout", value: true}
	fRevision      = spec{long: "--revision", value: true}
	fWatch         = spec{short: "-w", long: "--watch"}
	fManaged       = spec{long: "--show-managed-fields"}
	fServerPrint   = spec{long: "--server-print"}
	fAllPods       = spec{long: "--all-pods"}
	fIgnoreErrors  = spec{long: "--ignore-errors"}
	fPodTimeout    = spec{long: "--pod-running-timeout", value: true}
	fShowSwap      = spec{long: "--show-swap"}
	fShowCapacity  = spec{long: "--show-capacity"}
	fSum           = spec{long: "--sum"}
	fProtobuf      = spec{long: "--use-protocol-buffers"}
	fCategories    = spec{long: "--categories", value: true}
	fMaxDepth      = spec{long: "--max-depth", value: true}
	fRecursiveR    = spec{short: "-R", long: "--recursive"}
	fWarnAsErrors  = spec{long: "--warnings-as-errors"}
	fNoCompression = spec{long: "--disable-compression"}
	fMatchVersion  = spec{long: "--match-server-version"}

	// Output formats differ by verb: most use kubectl's printer formats,
	// explain uses its own. Neither may include the *-file variants
	// (go-template-file, jsonpath-file, custom-columns-file, templatefile),
	// which read an arbitrary local file and print it.
	fOutput        = spec{short: "-o", long: "--output", value: true, check: checkPrinterFormat}
	fOutputExplain = spec{short: "-o", long: "--output", value: true, check: checkExplainFormat}
)

var globalFlags = []spec{fNamespace, fReqTimeout, fWarnAsErrors, fNoCompression, fMatchVersion}

var (
	topPod  = []spec{fAllNamespace, fContainers, fFieldSel, fNoHeaders, fSelector, fShowSwap, fSortBy, fSum, fProtobuf}
	topNode = []spec{fNoHeaders, fSelector, fShowCapacity, fShowSwap, fSortBy, fProtobuf}
)

var commands = map[string][]spec{
	"get": {
		fAllNamespace, fSelector, fFieldSel, fOutput, fTemplate, fAllowMissing, fShowLabels, fLabelColumns,
		fSortBy, fNoHeaders, fIgnoreNF, fShowKind, fChunkSize, fSubresource, fManaged, fServerPrint,
	},
	"describe": {fAllNamespace, fSelector, fShowEvents, fChunkSize},
	"logs": {
		fContainer, fTail, fSince, fSinceTime, fTimestamps, fPrevious, fLimitBytes, fPrefix, fAllContainer,
		fAllPods, fIgnoreErrors, fPodTimeout, fMaxLogReqs, fSelector,
	},
	"top pod":   topPod,
	"top pods":  topPod,
	"top po":    topPod,
	"top node":  topNode,
	"top nodes": topNode,
	"top no":    topNode,
	"events": {
		fAllNamespace, fFor, fTypes, fNoHeaders, fOutput, fTemplate, fAllowMissing, fChunkSize, fManaged,
	},
	"api-resources": {fAPIGroup, fNamespaced, fVerbs, fCached, fCategories, fOutput, fNoHeaders, fSortBy, fManaged},
	"api-versions":  {},
	"explain":       {fRecursiveR, fAPIVersion, fMaxDepth, fOutputExplain},
	"version":       {fClient, fOutput},
	"wait": {
		fAllNamespace, fSelector, fFieldSel, fAll, fFor, fTimeout, fOutput, fTemplate, fAllowMissing, fManaged,
	},
	"auth can-i":      {fAllNamespace, fList, fSubresource, fNoHeaders, fQuiet},
	"auth whoami":     {fOutput, fTemplate, fAllowMissing, fManaged},
	"rollout history": {fSelector, fRevision, fOutput, fTemplate, fAllowMissing, fManaged},
	"rollout status":  {fSelector, fRevision, fWatch, fTimeout},
}

var deniedCommands = map[string]string{
	"alpha":           "experimental commands",
	"annotate":        "changes objects",
	"apply":           "changes objects",
	"attach":          "attaches to a running container",
	"auth reconcile":  "writes RBAC objects",
	"autoscale":       "creates autoscalers",
	"certificate":     "approves or denies certificate requests",
	"cluster-info":    "its dump subcommand writes local files",
	"completion":      "prints shell completion code, nothing about the cluster",
	"config":          "reads and changes local kubeconfig files",
	"cordon":          "changes nodes",
	"cp":              "copies files to and from containers",
	"create":          "creates objects",
	"debug":           "starts debug containers and pods",
	"delete":          "deletes objects",
	"diff":            "reads local files and needs write access for the server-side dry run",
	"drain":           "evicts pods",
	"edit":            "changes objects",
	"exec":            "runs commands in containers",
	"expose":          "creates services",
	"kuberc":          "reads and changes the local kuberc file",
	"kustomize":       "reads local files",
	"label":           "changes objects",
	"options":         "prints help, nothing about the cluster",
	"patch":           "changes objects",
	"plugin":          "lists and runs local kubectl plugins",
	"port-forward":    "opens a tunnel into the cluster",
	"proxy":           "opens a tunnel into the cluster",
	"replace":         "changes objects",
	"rollout pause":   "changes objects",
	"rollout restart": "changes objects",
	"rollout resume":  "changes objects",
	"rollout undo":    "changes objects",
	"run":             "creates pods",
	"scale":           "changes objects",
	"set":             "changes objects",
	"taint":           "changes nodes",
	"uncordon":        "changes nodes",
}

var deniedFlags = map[string]string{
	"--as":                               "changes the identity",
	"--as-group":                         "changes the identity",
	"--as-uid":                           "changes the identity",
	"--as-user-extra":                    "changes the identity",
	"--cache-dir":                        "writes local files",
	"--certificate-authority":            "reads local files and changes the TLS trust",
	"--client-certificate":               "reads local files and changes the credentials",
	"--client-key":                       "reads local files and changes the credentials",
	"--cluster":                          "points kubectl at another cluster",
	"--context":                          "points kubectl at another cluster or user",
	"--filename":                         "reads local files",
	"--follow":                           "streams until the call is cancelled",
	"--insecure-skip-tls-verify":         "turns off TLS verification",
	"--insecure-skip-tls-verify-backend": "turns off TLS verification of the kubelet",
	"--kubeconfig":                       "reads another kubeconfig",
	"--kuberc":                           "reads a local preferences file",
	"--kustomize":                        "reads local files",
	"--local":                            "works on local files instead of the cluster",
	"--output-watch-events":              "only has an effect with --watch",
	"--password":                         "supplies other credentials",
	"--profile":                          "writes profiling files",
	"--profile-output":                   "writes profiling files",
	"--proxy-url":                        "sends the requests through another proxy",
	"--raw":                              "reads any API path, including non-resource endpoints like /metrics",
	"--recursive":                        "reads local directories",
	"--server":                           "points kubectl at another API server",
	"--tls-server-name":                  "changes the TLS server name check",
	"--token":                            "supplies other credentials",
	"--user":                             "uses other credentials",
	"--username":                         "supplies other credentials",
	"--watch":                            "streams until the call is cancelled",
	"--watch-only":                       "streams until the call is cancelled",
	"-f":                                 "--filename reads local files, --follow streams until the call is cancelled",
	"-k":                                 "--kustomize reads local files",
	"-R":                                 "--recursive reads local directories",
	"-s":                                 "--server points kubectl at another API server",
	"-w":                                 "--watch streams until the call is cancelled",
}

func isParent(name string) bool {
	for path := range commands {
		if parent, _, nested := strings.Cut(path, " "); nested && parent == name {
			return true
		}
	}
	return false
}

func subcommandsOf(parent string) []string {
	var out []string
	for path := range commands {
		if p, sub, nested := strings.Cut(path, " "); nested && p == parent {
			out = append(out, sub)
		}
	}
	slices.Sort(out)
	return out
}

func denial(reason string) string {
	if reason == "" {
		return ""
	}
	return " (" + reason + ")"
}

var printerFormats = []string{
	"", "json", "yaml", "name", "wide", "jsonpath", "jsonpath-as-json", "go-template", "template", "custom-columns",
}

var explainFormats = []string{"plaintext", "plaintext-openapiv2"}

func formatName(value string) string {
	name, _, _ := strings.Cut(value, "=")
	return name
}

func checkPrinterFormat(value string) error {
	if !slices.Contains(printerFormats, formatName(value)) {
		return fmt.Errorf("output format %q is not allowed (file-reading formats like go-template-file are rejected); allowed: %s",
			formatName(value), strings.Join(printerFormats[1:], ", "))
	}
	return nil
}

func checkExplainFormat(value string) error {
	if !slices.Contains(explainFormats, value) {
		return fmt.Errorf("output format %q is not allowed for explain; allowed: %s", value, strings.Join(explainFormats, ", "))
	}
	return nil
}

func sortedVerbs() []string {
	var out []string
	for path := range commands {
		verb, _, _ := strings.Cut(path, " ")
		if !slices.Contains(out, verb) {
			out = append(out, verb)
		}
	}
	slices.Sort(out)
	return out
}

func flagNames(flags []spec) string {
	names := make([]string, 0, len(flags))
	for _, f := range flags {
		if f.short != "" {
			names = append(names, f.short+"/"+f.long)
		} else {
			names = append(names, f.long)
		}
	}
	slices.Sort(names)
	return strings.Join(names, " ")
}

// Validate reports whether args (everything after "kubectl") is a
// permitted read-only invocation: its first token must be an allowed verb
// (no leading flags, so the verb can't be obscured), and every later
// token starting with "-" must be a flag allowed for that verb. Tokens
// not starting with "-" are positionals (resource types, names, ...).
func Validate(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("args must not be empty; the first element is the kubectl verb, one of: %s", strings.Join(sortedVerbs(), ", "))
	}
	for _, a := range args {
		if strings.ContainsRune(a, 0) {
			return fmt.Errorf("args must not contain NUL bytes")
		}
	}

	verb, rest := args[0], args[1:]
	if strings.ContainsFunc(verb, unicode.IsSpace) {
		return fmt.Errorf("kubectl verb %q is not allowed: verb and subcommand are separate elements", verb)
	}
	if isParent(verb) {
		var sub string
		if len(rest) > 0 {
			sub = rest[0]
		}
		if _, ok := commands[verb+" "+sub]; !ok {
			return fmt.Errorf("kubectl %s requires one of the subcommands: %s%s",
				verb, strings.Join(subcommandsOf(verb), ", "), denial(deniedCommands[verb+" "+sub]))
		}
		verb, rest = verb+" "+sub, rest[1:]
	}
	flags, ok := commands[verb]
	if !ok {
		return fmt.Errorf("kubectl verb %q is not allowed%s (the first element must be the verb, with no leading flags); allowed verbs: %s",
			verb, denial(deniedCommands[verb]), strings.Join(sortedVerbs(), ", "))
	}
	flags = append(slices.Clip(flags), globalFlags...)

	index := make(map[string]spec, len(flags)*2)
	for _, f := range flags {
		index[f.long] = f
		if f.short != "" {
			index[f.short] = f
		}
	}

	for i := 0; i < len(rest); i++ {
		tok := rest[i]
		if tok == "--" {
			return fmt.Errorf(`"--" is not allowed`)
		}
		if !strings.HasPrefix(tok, "-") || tok == "-" {
			continue // positional
		}

		name, value, hasValue := strings.Cut(tok, "=")
		f, ok := index[name]
		if !ok {
			return fmt.Errorf("flag %q is not allowed for `kubectl %s`%s; allowed flags: %s", name, verb, denial(deniedFlags[name]), flagNames(flags))
		}

		if f.value {
			if !hasValue {
				i++
				if i >= len(rest) {
					return fmt.Errorf("flag %q requires a value", name)
				}
				value = rest[i]
			}
		} else if hasValue && value != "true" && value != "false" {
			return fmt.Errorf("flag %q is a boolean; got value %q", name, value)
		}

		if f.check != nil {
			if err := f.check(value); err != nil {
				return fmt.Errorf("flag %q: %w", name, err)
			}
		}
	}
	return nil
}
