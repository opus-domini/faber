package spec

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/lang"
	"github.com/opus-domini/faber/internal/markdown"
)

// Labels of the list under the title of a record. They stay the same in every language, like the labels of a choice.
const (
	trackLabel        = "Track"
	statusLabel       = "Status"
	decidedBy         = "Decided by"
	requirementsLabel = "Requirements"
	planLabel         = "Plan"
	executionLabel    = "Execution"

	standardTrack      = "standard"
	compactTrack       = "standard (compact)"
	architecturalTrack = "architectural"
)

const (
	scopeLink = "- **" + requirementsLabel + "** [requirements.md](requirements.md)"
	planLink  = "- **" + planLabel + "** [plan.md](plan.md)"
	proofLink = "- **" + executionLabel + "** [execution.md](execution.md)"
)

// headerFields holds the fields of each header, in the order of the file.
var headerFields = map[string][]string{
	Requirements: {trackLabel, statusLabel, decidedBy, choiceDateField, sourceField},
	Plan:         {requirementsLabel, statusLabel, decidedBy, choiceDateField, sourceField},
	Research:     {examinedLabel},
	Execution:    {requirementsLabel, planLabel},
	Review:       {requirementsLabel, planLabel, executionLabel},
}

var (
	fieldLine  = regexp.MustCompile(`^- \*\*([^*]+)\*\*(?: +(.*))?$`)
	fieldStart = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s+[*_]{2}\s*([^*_:]+?)\s*:?\s*[*_]{2}`)
	recordMark = regexp.MustCompile(`^<!-- faber:([a-z]+) (v[0-9]+) (\S+) -->$`)
)

// recordFormat is the one that all records share. A reader of another one would
// have to guess.
const recordFormat = "v8"

func marker(kind, language string) string {
	return "<!-- faber:" + kind + " " + recordFormat + " " + language + " -->"
}

// recordLanguage reads the language that the first line of a record names.
func recordLanguage(kind string, source []byte) (string, bool) {
	first, _, _ := bytes.Cut(source, []byte("\n"))
	m := recordMark.FindStringSubmatch(strings.TrimSuffix(string(first), "\r"))
	if m == nil || m[1] != kind || m[2] != recordFormat || lang.Validate(m[3]) != nil || lang.Normalize(m[3]) != m[3] {
		return "", false
	}
	return m[3], true
}

// portuguese tells which headings Faber writes in a record.
func (d *Document) portuguese() bool { return lang.Template(d.language) == "pt-BR" }

// field is one line of a header: - **Label** value.
type field struct {
	label, value string
	// line is the source line, and from, start and end are the offsets of the
	// line, of its value and of the end of both.
	line, from, start, end int
}

// readFields reads the fields on the consecutive lines that open a passage. A
// line that is no field of the given order gets an issue, and so does a field
// further down, before the next heading.
func readFields(lines []markdown.Line, order []string) (fields []field, issues []markdown.Issue) {
	issue := func(line int, format string, args ...any) {
		issues = append(issues, headerIssue(line, format, args...))
	}
	next, last := 0, 0
	for len(lines) > 0 && lines[0].List && (last == 0 || lines[0].Number == last+1) {
		l := lines[0]
		count := max(1, l.ItemLines)
		last = l.Number + count - 1
		lines = lines[count:]
		m := fieldLine.FindStringSubmatch(l.Raw)
		if m == nil || count != 1 {
			issue(l.Number, "Write one field a line, such as - **%s** value", order[0])
		}
		if m == nil {
			continue
		}
		at := slices.Index(order, m[1])
		repeated := slices.ContainsFunc(fields, func(f field) bool { return f.label == m[1] })
		switch {
		case at < 0:
			issue(l.Number, "Unknown field %s. Expected %s", m[1], strings.Join(order, ", "))
			continue
		case repeated:
			issue(l.Number, "Repeated field %s", m[1])
			continue
		case at < next:
			issue(l.Number, "Keep the fields in this order: %s", strings.Join(order, ", "))
		case !strings.HasPrefix(l.WithLabels, m[1]):
			issue(l.Number, "Keep the field %s visible", m[1])
		}
		next = max(next, at+1)
		end := l.Offset + len(l.Raw)
		fields = append(fields, field{label: m[1], value: strings.TrimSpace(m[2]), line: l.Number, from: l.Offset, start: end - len(m[2]), end: end})
	}
	return fields, append(issues, strayFields(lines, order)...)
}

// strayFields finds the fields written below the list, before the next heading.
func strayFields(lines []markdown.Line, order []string) (issues []markdown.Issue) {
	for _, l := range lines {
		if l.Level > 0 {
			break
		}
		if m := fieldStart.FindStringSubmatch(l.Raw); l.List && m != nil && slices.Contains(order, m[1]) {
			issues = append(issues, headerIssue(l.Number, "Keep %s at the top, with the other fields", m[1]))
		}
	}
	return issues
}

func headerIssue(line int, format string, args ...any) markdown.Issue {
	return markdown.Issue{Line: line, Code: "header", Message: fmt.Sprintf(format, args...)}
}

// header is the metadata of a record. Its approval lines go from the status to
// the comment with the digests, and only Faber writes them.
type header struct {
	kind     string
	fields   []field
	issues   []markdown.Issue
	from, to int
	note     approvalNote
}

func (h header) field(label string) (field, bool) {
	i := slices.IndexFunc(h.fields, func(f field) bool { return f.label == label })
	if i < 0 {
		return field{}, false
	}
	return h.fields[i], true
}

func (h header) value(label string) string {
	f, _ := h.field(label)
	return f.value
}

func readHeader(kind string, source []byte, lines []markdown.Line) header {
	h := header{kind: kind}
	if len(lines) > 0 && lines[0].Level == 1 {
		lines = lines[1:]
	}
	h.fields, h.issues = readFields(lines, headerFields[kind])
	h.check()
	status, ok := h.field(statusLabel)
	if !ok {
		return h
	}
	h.from, h.to = status.from, h.fields[len(h.fields)-1].end
	h.note, h.to = readApprovalNote(source, h.to)
	return h
}

// check covers what an author can write. The approval verifies its own lines.
func (h *header) check() {
	required := map[string][2]string{
		trackLabel: {standardTrack, ""}, statusLabel: {GatePending, ""},
		requirementsLabel: {"[requirements.md](requirements.md)", "exact"}, planLabel: {"[plan.md](plan.md)", "exact"},
		executionLabel: {"[execution.md](execution.md)", "exact"}, examinedLabel: {"YYYY-MM-DD on the revision", ""},
	}
	for _, label := range headerFields[h.kind] {
		want, needed := required[label]
		f, ok := h.field(label)
		// A review can come before the plan and the execution.
		if !needed || !ok && h.kind == Review && label != requirementsLabel {
			continue
		}
		if !ok {
			h.issues = append(h.issues, headerIssue(1, "Add - **%s** %s to the list under the title", label, want[0]))
			continue
		}
		if problem := valueProblem(label, f.value, want[0], want[1] != ""); problem != "" {
			h.issues = append(h.issues, headerIssue(f.line, "%s", problem))
		}
	}
}

func valueProblem(label, value, want string, exact bool) string {
	switch {
	case exact && value != want, label == examinedLabel && !validReading(value):
		return "Expected - **" + label + "** " + want
	case label == trackLabel && !slices.Contains([]string{standardTrack, compactTrack, architecturalTrack}, value):
		return "Choose standard, standard (compact) or architectural"
	case label == statusLabel && !slices.Contains(headerStates, value):
		return "Expected - **Status** pending. Only `faber approve` records a decision"
	}
	return ""
}

func (d *Document) inspectHeader(kind string, lines []markdown.Line) {
	h := readHeader(kind, d.source, lines)
	d.head = &h
	if status, ok := h.field(statusLabel); ok && status.value == GateApproved && h.note.bound == "" && !d.tracesApproval() {
		d.Problem(status.line, "approval", "Nobody approved this text with Faber. Write - **Status** pending, without the lines that name a person. Only `faber approve` records a decision")
	}
	for _, issue := range h.issues {
		d.Problem(issue.Line, issue.Code, issue.Message)
	}
}

// header reads the header once. A version from the Git history has no other
// inspection.
func (d *Document) header() header {
	if d.head == nil {
		kind := strings.TrimSuffix(path.Base(d.Path), ".md")
		h := readHeader(kind, d.source, markdown.Parse(d.source))
		d.head = &h
	}
	return *d.head
}
