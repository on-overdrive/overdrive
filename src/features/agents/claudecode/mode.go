package claudecode

// reportedModes gives the mode of the catalog for each permission mode Claude
// Code reports in its hooks.
var reportedModes = map[string]string{
	"default":           "default",
	"acceptEdits":       "acceptEdits",
	"auto":              "auto",
	"plan":              "plan",
	"bypassPermissions": "yolo",
}

// ReportedMode returns the mode of the catalog Claude Code reports, empty for
// one the catalog does not offer.
func (provider *Provider) ReportedMode(reported string) string {
	return reportedModes[reported]
}
