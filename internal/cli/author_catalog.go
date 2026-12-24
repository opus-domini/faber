package cli

const (
	statusField    = "status"
	dateField      = "date"
	adrEditCommand = "adr edit"
)

// authorCatalog says what the commands that prepare a proposal accept, and
// within which limits. The command list alone names no operation.
type authorCatalog struct {
	Limits     authorBounds       `json:"limits"`
	Operations []authorCapability `json:"operations"`
}

type authorCapability struct {
	Role      string   `json:"role"`
	Command   string   `json:"command"`
	Subject   string   `json:"subject"`
	Action    string   `json:"action"`
	Phase     string   `json:"phase"`
	Fields    []string `json:"fields,omitempty"`
	Relations []string `json:"relations,omitempty"`
	Refusal   string   `json:"refusal"`
}

func authorCapabilities() authorCatalog {
	return authorCatalog{Limits: authorLimits(), Operations: portalCapabilities()}
}
