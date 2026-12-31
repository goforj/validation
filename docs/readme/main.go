// Package main projects runnable workflows and GoDoc into the library README.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// section associates an application-facing API with its authoritative program snippets.
type section struct {
	group       string
	apis        []string
	program     string
	snippets    []string
	description string
}

// sections curates consumer operations rather than enumerating implementation plumbing.
var sections = []section{
	{"Values", []string{"String", "Validate", "In"}, "quickstart", []string{"quickstart"}, ""},
	{"Formats", []string{"IsEmail", "IsURL"}, "formats", []string{"formats"}, ""},
	{"Conditions", []string{"Field"}, "patch", []string{"patch"}, "Optional"},
	{"Availability checks", []string{"Check"}, "httppatch", []string{"availability"}, "StringField.Check"},
	{"Collections", []string{"Group", "Slice", "Each"}, "nested", []string{"nested"}, ""},
	{"Custom rules", []string{"Using", "Invalid"}, "custom", []string{"custom_type", "custom"}, ""},
	{"Context", []string{"ValidateContext", "ContextRuleFunc"}, "context", []string{"context"}, ""},
	{"Domain values", []string{"Value", "RuleFunc"}, "domain", []string{"domain"}, ""},
	{"Errors", []string{"Label", "Message", "First", "Messages", "Issues"}, "errors", []string{"errors"}, ""},
	{"Catalog items", []string{"Match", "Min", "NotBlank"}, "constraints", []string{"constraints"}, "StringField.Match"},
	{"Print jobs", []string{"StartsWith", "MultipleOf"}, "advanced", []string{"print_run"}, "StringField.StartsWith"},
	{"Collection constraints", []string{"Map", "Unique", "UniqueBy", "HasKey", "OnlyKeys"}, "advanced", []string{"label_rule", "collection_rules"}, ""},
	{"Check a booking window", []string{"After", "Required"}, "time", []string{"time"}, ""},
	{"Optional inputs", []string{"Presence", "StringInput", "Nullable", "Optional", "Provided", "Null", "IsPresent", "IsNull", "Get"}, "presence", []string{"presence_rule", "presence", "presence_values", "optional"}, ""},
	{"Enroll a device", []string{"IsULID", "IsHostname", "IsMAC"}, "moreformats", []string{"moreformats"}, ""},
	{"Webhook events", []string{"IsUUIDv7", "IsUUIDv4", "IsUUID", "IsJSON", "IsBase64"}, "formats", []string{"event"}, "StringField.IsUUIDv7"},
	{"Network addresses", []string{"IsCIDR", "IsIP", "IsIPv4", "IsIPv6"}, "moreformats", []string{"network"}, "StringField.IsCIDR"},
	{"Device activation", []string{"IsE164", "IsBase64URL", "IsDigits", "Len"}, "moreformats", []string{"activation"}, "StringField.IsE164"},
	{"Product labels", []string{"IsAlphanumeric", "IsUppercase", "IsAlpha", "IsLowercase", "IsUTF8", "NotContains", "IsASCII", "EndsWith", "Contains"}, "constraints", []string{"productlabel"}, "StringField.IsAlphanumeric"},
	{"Local dates", []string{"IsDate", "IsDateIn"}, "time", []string{"pickup"}, "StringField.IsDate"},
	{"Numeric bounds", []string{"Number", "GreaterThan", "LessThan", "Between"}, "advanced", []string{"thresholds"}, "NumberField.Between"},
	{"Excluded values", []string{"NotEqual", "NotIn", "Equal"}, "advanced", []string{"release_channel"}, "StringField.NotIn"},
	{"Deployment approval", []string{"When", "Bool", "Accepted", "RequiredIf", "Max"}, "advanced", []string{"approval"}, "StringField.RequiredIf"},
	{"Renewal times", []string{"Time", "Before"}, "time", []string{"renewal"}, "TimeField.Before"},
	{"Composition", []string{"Any", "All", "Not"}, "policies", []string{"composition_rules", "composition"}, ""},
	{"Evaluation policy", []string{"New", "CollectAll", "StopOnFirstError", "FormatMessages"}, "policies", []string{"policies"}, ""},
	{"Exact decimals", []string{"Decimal", "MaxScale"}, "decimal", []string{"decimal"}, ""},
	{"Currencies", []string{"Currency", "USD", "EUR", "GBP"}, "currency", []string{"currency"}, ""},
}

// main fails visibly rather than leaving stale generated documentation on disk.
func main() {
	if err := generate(".."); err != nil {
		panic(err)
	}
}

// generate writes only after all source and navigation checks have passed.
func generate(root string) error {
	output, err := render(root, sections)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(output.readme), 0644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "docs", "api.md"), []byte(output.reference), 0644)
}

// manual keeps the task guide and the longer rule reference in separate documents.
type manual struct{ readme, reference string }

// render builds README sections from checked GoDoc symbols and executable sources.
func render(root string, entries []section) (manual, error) {
	symbols, err := readSymbols(root)
	if err != nil {
		return manual{}, err
	}
	template, err := os.ReadFile(filepath.Join(root, "docs", "README.tmpl"))
	if err != nil {
		return manual{}, err
	}
	var index, examples strings.Builder
	sources := []string{"[createpost](examples/createpost/main.go)"}
	index.WriteString("| Group | Functions |\n| ---: | :--- |\n")
	index.WriteString("| **Model input** | [Validator.Patch](../README.md#patch-a-model) · [input.Define · Rules.Field · Validator.Decode](../README.md#bind-json-to-selected-model-fields) · [Validator.Validate · SameAs · RequiredWhen](../README.md#validating-a-registration) |\n")
	lastGroup := ""
	seen := make(map[string]bool)
	programs := make(map[string]bool)
	for _, entry := range entries {
		path := "examples/" + entry.program + "/main.go"
		source, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			return manual{}, err
		}
		var blocks []string
		demonstrated := make(map[string]bool)
		for _, id := range entry.snippets {
			snippet, err := extract(string(source), id)
			if err != nil {
				return manual{}, fmt.Errorf("%s: %w", path, err)
			}
			names, err := calls(snippet)
			if err != nil {
				return manual{}, err
			}
			for name := range names {
				demonstrated[name] = true
			}
			blocks = append(blocks, snippet)
		}
		// Preserve links to the original reference headings alongside the task headings.
		if entry.group == "Enroll a device" {
			examples.WriteString("<a id=\"device-enrollment\"></a>\n\n")
		}
		if entry.group == "Check a booking window" {
			examples.WriteString("<a id=\"dates-and-times\"></a>\n\n")
		}
		if lastGroup != entry.group {
			fmt.Fprintf(&examples, "## %s\n\n", entry.group)
			lastGroup = entry.group
		}
		var links []string
		for _, api := range entry.apis {
			if symbols[api] == "" {
				return manual{}, fmt.Errorf("missing GoDoc API %s", api)
			}
			if !demonstrated[api] {
				return manual{}, fmt.Errorf("snippet does not demonstrate %s", api)
			}
			anchor := strings.ToLower(strings.ReplaceAll(api, ".", "-"))
			if seen[anchor] {
				return manual{}, fmt.Errorf("duplicate API anchor %s", anchor)
			}
			seen[anchor] = true
			links = append(links, "["+api+"](#"+anchor+")")
			fmt.Fprintf(&examples, "<a id=\"%s\"></a>\n\n", anchor)
		}
		fmt.Fprintf(&index, "| **%s** | %s |\n", entry.group, strings.Join(links, " · "))
		description := entry.description
		if description == "" {
			description = entry.apis[0]
		}
		if symbols[description] == "" {
			return manual{}, fmt.Errorf("missing GoDoc description %s", description)
		}
		fmt.Fprintf(&examples, "### %s\n\n%s\n\n", strings.Join(entry.apis, " · "), strings.TrimSpace(symbols[description]))
		for _, block := range blocks {
			fmt.Fprintf(&examples, "```go\n%s```\n\n", block)
		}
		if entry.program == "currency" {
			examples.WriteString("See the [complete currency selector list](#currency-selectors).\n\n")
		}
		if !programs[entry.program] {
			sources = append(sources, fmt.Sprintf("[%s](%s)", entry.program, path))
			programs[entry.program] = true
		}
	}
	currencies, err := currencySelectors(symbols)
	if err != nil {
		return manual{}, err
	}
	sourceLinks := strings.Join(sources, " · ")
	replacements := []struct{ key, value string }{
		{"{{INDEX}}", strings.ReplaceAll(index.String(), "](../README.md#", "](#")},
		{"{{EXAMPLES}}", examples.String()},
		{"{{CURRENCIES}}", currencies},
		{"{{SOURCES}}", sourceLinks},
	}
	for _, snippet := range []struct{ program, id string }{
		{"createpost", "post_fields"}, {"createpost", "post_decode"}, {"createpost", "post_patch"},
		{"quickstart", "registration"}, {"quickstart", "validate_registration"},
		{"quickstart", "quickstart_errors"}, {"httppatch", "http_patch"},
	} {
		source, err := os.ReadFile(filepath.Join(root, "examples", snippet.program, "main.go"))
		if err != nil {
			return manual{}, err
		}
		block, err := extract(string(source), snippet.id)
		if err != nil {
			return manual{}, err
		}
		replacements = append(replacements, struct{ key, value string }{"{{" + strings.ToUpper(snippet.id) + "}}", block})
	}
	output := string(template)
	for _, replacement := range replacements {
		if strings.Count(output, replacement.key) != 1 {
			return manual{}, fmt.Errorf("template requires one %s marker", replacement.key)
		}
		output = strings.Replace(output, replacement.key, replacement.value, 1)
	}
	reference := "# Validation API examples\n\n[Model validation guide](../README.md) · [All field methods](https://pkg.go.dev/goforj.dev/validation/input#Field) · [Package reference](https://pkg.go.dev/goforj.dev/validation)\n\n" +
		index.String() + "\n## Runnable programs\n\n" + strings.ReplaceAll(sourceLinks, "](examples/", "](../examples/") + "\n\n" + examples.String() +
		"<a id=\"currency-selectors\"></a>\n\n## Currency selectors\n\n" + currencies
	return manual{readme: output, reference: reference}, nil
}

// readSymbols keeps public descriptions owned by GoDoc in their implementation files.
func readSymbols(root string) (map[string]string, error) {
	result := make(map[string]string)
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, entry.Name()), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		for _, declaration := range file.Decls {
			switch d := declaration.(type) {
			case *ast.FuncDecl:
				if d.Doc != nil {
					result[d.Name.Name] = d.Doc.Text()
					if d.Recv != nil {
						receiver := d.Recv.List[0].Type
						if pointer, ok := receiver.(*ast.StarExpr); ok {
							receiver = pointer.X
						}
						switch typed := receiver.(type) {
						case *ast.IndexExpr:
							receiver = typed.X
						case *ast.IndexListExpr:
							receiver = typed.X
						}
						if named, ok := receiver.(*ast.Ident); ok {
							result[named.Name+"."+d.Name.Name] = d.Doc.Text()
						}
					}
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if named, ok := spec.(*ast.TypeSpec); ok && d.Doc != nil {
						result[named.Name.Name] = d.Doc.Text()
					}
				}
			}
		}
	}
	return result, nil
}

// extract requires unique ordered snippet boundaries and removes only common indentation.
func extract(source, id string) (string, error) {
	begin, end := "// snippet:"+id+"\n", "// endsnippet:"+id+"\n"
	if strings.Count(source, begin) != 1 || strings.Count(source, end) != 1 {
		return "", fmt.Errorf("missing or duplicate snippet %s", id)
	}
	_, after, _ := strings.Cut(source, begin)
	code, _, ok := strings.Cut(after, end)
	if !ok {
		return "", fmt.Errorf("reversed snippet boundaries %s", id)
	}
	lines := strings.Split(strings.TrimRight(code, "\t \n"), "\n")
	indent := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		count := len(line) - len(strings.TrimLeft(line, "\t "))
		if indent < 0 || count < indent {
			indent = count
		}
	}
	if indent < 0 {
		return "", fmt.Errorf("empty snippet %s", id)
	}
	for i, line := range lines {
		if len(line) >= indent {
			lines[i] = line[indent:]
		}
	}
	return strings.Join(lines, "\n") + "\n", nil
}

// calls checks demonstrated syntax inside the snippet's own section.
func calls(code string) (map[string]bool, error) {
	file, err := parser.ParseFile(token.NewFileSet(), "snippet.go", "package snippet\n"+code, 0)
	if err != nil {
		file, err = parser.ParseFile(token.NewFileSet(), "snippet.go", "package snippet\nfunc example(){\n"+code+"\n}", 0)
	}
	if err != nil {
		return nil, err
	}
	result := make(map[string]bool)
	ast.Inspect(file, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			function := call.Fun
			if index, ok := function.(*ast.IndexExpr); ok {
				function = index.X
			}
			if selector, ok := function.(*ast.SelectorExpr); ok {
				result[selector.Sel.Name] = true
			}
		}
		return true
	})
	return result, nil
}

// currencySelectors projects the generated fluent API without maintaining a second code list.
func currencySelectors(symbols map[string]string) (string, error) {
	var codes []string
	for name := range symbols {
		code, ok := strings.CutPrefix(name, "CurrencyField.")
		if ok && len(code) == 3 && code == strings.ToUpper(code) {
			codes = append(codes, code)
		}
	}
	if len(codes) == 0 {
		return "", fmt.Errorf("missing currency selector documentation")
	}
	sort.Strings(codes)
	groups := make(map[string][]string)
	var initials []string
	for _, code := range codes {
		initial := code[:1]
		if len(groups[initial]) == 0 {
			initials = append(initials, initial)
		}
		groups[initial] = append(groups[initial], "."+code+"()")
	}
	var output strings.Builder
	fmt.Fprintf(&output, "<details>\n<summary>All %d currency selectors</summary>\n\n| Initial | Selectors |\n| :--- | :--- |\n", len(codes))
	for _, initial := range initials {
		fmt.Fprintf(&output, "| %s | %s |\n", initial, strings.Join(groups[initial], " · "))
	}
	output.WriteString("\n</details>\n")
	return output.String(), nil
}
