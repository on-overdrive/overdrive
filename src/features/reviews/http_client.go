package reviews

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const requestTimeout = 15 * time.Second

// apiRequest is one call to the API of a service.
type apiRequest struct {
	service       string
	method        string
	address       string
	authorization string
	headers       map[string]string
	body          any
}

// errNotFoundResponse is a 404, which often means "nothing yet", such as a
// branch never built.
var errNotFoundResponse = failures.New(failures.KindNotFound, "not found")

// call sends the request and decodes the JSON answer into target, if any.
func call(client *http.Client, request apiRequest, target any) error {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	var body io.Reader
	if request.body != nil {
		encoded, err := json.Marshal(request.body)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	httpRequest, err := http.NewRequestWithContext(ctx, request.method, request.address, body)
	if err != nil {
		return failures.Wrap(failures.KindInvalidInput, "the "+request.service+" address is not valid", err)
	}
	httpRequest.Header.Set("Accept", "application/json")
	if request.body != nil {
		httpRequest.Header.Set("Content-Type", "application/json")
	}
	if request.authorization != "" {
		httpRequest.Header.Set("Authorization", request.authorization)
	}
	for name, value := range request.headers {
		httpRequest.Header.Set(name, value)
	}

	response, err := client.Do(httpRequest)
	if err != nil {
		return failures.Wrap(failures.KindNotFound, "could not reach "+request.service, err)
	}
	defer response.Body.Close()

	switch {
	case response.StatusCode == http.StatusUnauthorized:
		return failures.New(failures.KindInvalidInput, request.service+" refused the token")
	case response.StatusCode == http.StatusForbidden:
		return failures.New(failures.KindInvalidInput, request.service+" denied access with this token")
	case response.StatusCode == http.StatusNotFound:
		return errNotFoundResponse
	case response.StatusCode >= http.StatusBadRequest:
		return failures.New(failures.KindConflict, fmt.Sprintf("%s answered %s%s", request.service, response.Status, apiMessage(response.Body)))
	}
	if target == nil {
		return nil
	}
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return failures.Wrap(failures.KindConflict, request.service+" sent an unexpected answer", err)
	}
	return nil
}

// apiMessage reads the message of an error answer, as GitHub and Gitea send it.
func apiMessage(body io.Reader) string {
	var answer struct {
		Message string `json:"message"`
		Errors  []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if json.NewDecoder(io.LimitReader(body, 1<<16)).Decode(&answer) != nil || answer.Message == "" {
		return ""
	}
	if len(answer.Errors) > 0 && answer.Errors[0].Message != "" {
		return ": " + answer.Errors[0].Message
	}
	return ": " + answer.Message
}
