package contexts

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

const frontmatterDelimiter = "---"

// profileFrontmatter is the YAML header of a profile file.
type profileFrontmatter struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Files       []string `yaml:"files"`
}

// parseProfileFile splits a profile file into its YAML header and its
// Markdown body, which holds the instructions.
func parseProfileFile(content string) (profileFrontmatter, string, error) {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	if !strings.HasPrefix(normalized, frontmatterDelimiter+"\n") {
		return profileFrontmatter{}, strings.TrimSpace(normalized), nil
	}
	rest := strings.TrimPrefix(normalized, frontmatterDelimiter+"\n")
	header, body, found := strings.Cut(rest, "\n"+frontmatterDelimiter)
	if !found {
		return profileFrontmatter{}, "", fmt.Errorf("the profile header is not closed by %s", frontmatterDelimiter)
	}

	var frontmatter profileFrontmatter
	if err := yaml.Unmarshal([]byte(header), &frontmatter); err != nil {
		return profileFrontmatter{}, "", fmt.Errorf("parsing the profile header: %w", err)
	}
	return frontmatter, strings.TrimSpace(body), nil
}

// formatProfileFile writes a profile back to its file format.
func formatProfileFile(frontmatter profileFrontmatter, instructions string) (string, error) {
	header, err := yaml.Marshal(frontmatter)
	if err != nil {
		return "", err
	}
	return frontmatterDelimiter + "\n" + string(header) + frontmatterDelimiter + "\n" + strings.TrimSpace(instructions) + "\n", nil
}
