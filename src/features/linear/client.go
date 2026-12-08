package linear

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const requestTimeout = 10 * time.Second

// DefaultEndpoint is the GraphQL API of Linear.
const DefaultEndpoint = "https://api.linear.app/graphql"

// oauthTokenPrefix starts the tokens of OAuth applications, sent as bearer
// tokens; personal API keys are sent as they are.
const oauthTokenPrefix = "lin_oauth_"

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type graphQLError struct {
	Message    string `json:"message"`
	Extensions struct {
		Code string `json:"code"`
		Type string `json:"type"`
	} `json:"extensions"`
}

// query runs a GraphQL query and decodes its data into target.
func query(client *http.Client, endpoint string, apiKey string, document string, variables map[string]any, target any) error {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	body, err := json.Marshal(graphQLRequest{Query: document, Variables: variables})
	if err != nil {
		return fmt.Errorf("encoding the Linear query: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("preparing the Linear request: %w", err)
	}
	authorization := apiKey
	if strings.HasPrefix(apiKey, oauthTokenPrefix) {
		authorization = "Bearer " + apiKey
	}
	request.Header.Set("Authorization", authorization)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	response, err := client.Do(request)
	if err != nil {
		return failures.Wrap(failures.KindNotFound, "could not reach Linear", err)
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK, http.StatusBadRequest:
		// GraphQL failures come with either status and are read below.
	case http.StatusUnauthorized, http.StatusForbidden:
		return refusedKey()
	case http.StatusTooManyRequests:
		return failures.New(failures.KindConflict, "Linear limits the requests: try again in a minute")
	default:
		return failures.New(failures.KindConflict, fmt.Sprintf("Linear answered %s", response.Status))
	}

	var envelope struct {
		Data   json.RawMessage `json:"data"`
		Errors []graphQLError  `json:"errors"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		return failures.Wrap(failures.KindConflict, "Linear sent an unexpected answer", err)
	}
	if len(envelope.Errors) > 0 {
		return failureOf(envelope.Errors[0])
	}
	if err := json.Unmarshal(envelope.Data, target); err != nil {
		return failures.Wrap(failures.KindConflict, "Linear sent an unexpected answer", err)
	}
	return nil
}

func refusedKey() error {
	return failures.New(failures.KindInvalidInput, "Linear refused the API key: check it in the settings")
}

// failureOf turns the first GraphQL error into a failure the frontend shows.
func failureOf(graphQL graphQLError) error {
	code := strings.ToUpper(graphQL.Extensions.Code)
	switch {
	case strings.Contains(code, "AUTHENTICATION") || strings.Contains(strings.ToLower(graphQL.Extensions.Type), "authentication"):
		return refusedKey()
	case strings.Contains(strings.ToLower(graphQL.Message), "not found"):
		return failures.New(failures.KindNotFound, graphQL.Message)
	default:
		return failures.New(failures.KindConflict, "Linear: "+graphQL.Message)
	}
}
