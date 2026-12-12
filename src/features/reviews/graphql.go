package reviews

import (
	"encoding/json"
	"net/http"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// callGraphQL posts a query to the GraphQL endpoint of a forge. Errors the
// forge reports next to partial data are returned as problems; without any
// data, the first one is the failure.
func callGraphQL(client *http.Client, request apiRequest, query string, variables map[string]any, target any) ([]error, error) {
	var answer struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	request.method = http.MethodPost
	request.body = map[string]any{"query": query, "variables": variables}
	if err := call(client, request, &answer); err != nil {
		return nil, err
	}
	problems := []error{}
	for _, graphQLError := range answer.Errors {
		problems = append(problems, failures.New(failures.KindConflict, request.service+": "+graphQLError.Message))
	}
	if len(answer.Data) == 0 || string(answer.Data) == "null" {
		if len(problems) > 0 {
			return nil, problems[0]
		}
		return nil, failures.New(failures.KindConflict, request.service+" sent an unexpected answer")
	}
	if err := json.Unmarshal(answer.Data, target); err != nil {
		return problems, failures.Wrap(failures.KindConflict, request.service+" sent an unexpected answer", err)
	}
	return problems, nil
}
