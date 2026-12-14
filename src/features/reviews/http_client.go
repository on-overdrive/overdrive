package reviews

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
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
		return failures.Wrap(failures.KindNotFound, "could not reach "+request.service+": "+unreachableReason(err), err)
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

// unreachableReason says why a request got no answer, such as an unknown
// host or a refused certificate, without repeating the method and address.
// A redirect loop names where it was heading, which tells what sends it.
func unreachableReason(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Sprintf("no answer within %s", requestTimeout)
	}
	var addressError *url.Error
	if errors.As(err, &addressError) {
		reason := addressError.Err.Error()
		if strings.HasSuffix(reason, " redirects") {
			// The query is left out: a login page may put a session in it.
			target, _, _ := strings.Cut(addressError.URL, "?")
			reason += ", the last one to " + target
		}
		return reason
	}
	return err.Error()
}

// apiMessage reads the message of an error answer, as GitHub, GitLab, Gitea
// and Sonar send it. GitLab may send a list, or the messages of each field.
func apiMessage(body io.Reader) string {
	var answer struct {
		Message json.RawMessage `json:"message"`
		Error   string          `json:"error"`
		Errors  []struct {
			Message string `json:"message"`
			// Msg is where Sonar writes it.
			Msg string `json:"msg"`
		} `json:"errors"`
	}
	// A part of another shape, such as errors GitHub sends as plain texts,
	// must not hide the message next to it.
	var shapeError *json.UnmarshalTypeError
	if err := json.NewDecoder(io.LimitReader(body, 1<<16)).Decode(&answer); err != nil && !errors.As(err, &shapeError) {
		return ""
	}
	if len(answer.Errors) > 0 {
		if message := firstNonEmpty(answer.Errors[0].Message, answer.Errors[0].Msg); message != "" {
			return ": " + message
		}
	}
	if message := firstNonEmpty(flatMessage(answer.Message), answer.Error); message != "" {
		return ": " + message
	}
	return ""
}

// flatMessage is a message sent as a text, as a list of texts, or as the
// texts of each field.
func flatMessage(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return strings.Join(list, ", ")
	}
	var fields map[string][]string
	if json.Unmarshal(raw, &fields) != nil {
		return ""
	}
	parts := []string{}
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		parts = append(parts, field+" "+strings.Join(fields[field], ", "))
	}
	return strings.Join(parts, "; ")
}
