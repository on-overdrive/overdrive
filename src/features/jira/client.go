package jira

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const requestTimeout = 10 * time.Second

// credentials authenticate the requests: Jira Cloud takes the email and an
// API token, Jira Server and Data Center a personal access token alone.
type credentials struct {
	siteURL string
	email   string
	token   string
}

func (credentials credentials) authorization() string {
	if credentials.email == "" {
		return "Bearer " + credentials.token
	}
	pair := credentials.email + ":" + credentials.token
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(pair))
}

// Paths of the REST API: version 2 is served by every Jira edition; Jira
// Cloud searches only through version 3.
const (
	apiVersion2 = "/rest/api/2/"
	apiVersion3 = "/rest/api/3/"
)

// get reads a JSON resource of the REST API, such as "/rest/api/2/myself",
// into target.
func get(client *http.Client, credentials credentials, path string, query url.Values, target any) error {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	address := credentials.siteURL + path
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return failures.Wrap(failures.KindInvalidInput, "the Jira site URL is not valid", err)
	}
	request.Header.Set("Authorization", credentials.authorization())
	request.Header.Set("Accept", "application/json")

	response, err := client.Do(request)
	if err != nil {
		return failures.Wrap(failures.KindNotFound, "could not reach Jira at "+credentials.siteURL, err)
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return failures.New(failures.KindInvalidInput, "Jira refused the credentials: check the email and the API token")
	case http.StatusForbidden:
		return failures.New(failures.KindInvalidInput, "Jira denied access with these credentials")
	case http.StatusNotFound:
		return failures.New(failures.KindNotFound, "Jira has no "+strings.TrimPrefix(strings.TrimPrefix(path, apiVersion2), apiVersion3))
	default:
		return failures.New(failures.KindConflict, fmt.Sprintf("Jira answered %s", response.Status))
	}
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return failures.Wrap(failures.KindConflict, "Jira sent an unexpected answer: is "+credentials.siteURL+" a Jira site?", err)
	}
	return nil
}

// plainText reads a description: plain text in the REST API version 2, or a
// document of the Atlassian format some sites send anyway.
func plainText(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var document any
	if json.Unmarshal(raw, &document) != nil {
		return ""
	}
	var builder strings.Builder
	collectText(document, &builder)
	return strings.TrimSpace(builder.String())
}

// collectText appends the text nodes of a document, a line per block.
func collectText(node any, builder *strings.Builder) {
	object, ok := node.(map[string]any)
	if !ok {
		return
	}
	if text, ok := object["text"].(string); ok {
		builder.WriteString(text)
	}
	children, _ := object["content"].([]any)
	for _, child := range children {
		collectText(child, builder)
	}
	switch object["type"] {
	case "paragraph", "heading", "listItem", "codeBlock", "hardBreak":
		builder.WriteString("\n")
	}
}
