package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// fetchTimeout bounds a request of a plugin.
	fetchTimeout = 30 * time.Second
	// maximumFetchResponse bounds the body of a response given to a plugin.
	maximumFetchResponse = 8 * 1024 * 1024
	// maximumFetchRedirects bounds the redirects followed, all on the origin
	// the plugin may reach.
	maximumFetchRedirects = 5
)

// fetchRequest is an HTTP request a plugin sends.
type fetchRequest struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

// fetchResponse is the answer given back to the plugin.
type fetchResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body"`
}

func readFetchRequest(raw json.RawMessage) (fetchRequest, string, error) {
	request, err := decodeParameters[fetchRequest](raw)
	if err != nil {
		return request, "", err
	}
	origin, err := originOf(request.URL)
	if err != nil {
		return request, "", err
	}
	if request.Method == "" {
		request.Method = http.MethodGet
	}
	request.Method = strings.ToUpper(request.Method)
	return request, origin, nil
}

func fetchPermission(raw json.RawMessage) (Permission, string, error) {
	request, origin, err := readFetchRequest(raw)
	if err != nil {
		return "", "", err
	}
	detail := request.Method + " " + request.URL
	names := make([]string, 0, len(request.Headers))
	for name := range request.Headers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		detail += "\n" + name + ": " + detailPart(request.Headers[name])
	}
	if request.Body != "" {
		detail += "\n\n" + detailPart(request.Body)
	}
	return Permission(networkPermissionPrefix + origin), detail, nil
}

func fetch(ctx context.Context, _ *Service, _ loadedPlugin, raw json.RawMessage) (any, error) {
	request, origin, err := readFetchRequest(raw)
	if err != nil {
		return nil, failures.Wrap(failures.KindInvalidInput, err.Error(), err)
	}
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	outgoing, err := http.NewRequestWithContext(ctx, request.Method, request.URL, strings.NewReader(request.Body))
	if err != nil {
		return nil, failures.Wrap(failures.KindInvalidInput, "invalid request: "+err.Error(), err)
	}
	for name, value := range request.Headers {
		outgoing.Header.Set(name, value)
	}
	client := &http.Client{CheckRedirect: func(redirected *http.Request, previous []*http.Request) error {
		if len(previous) >= maximumFetchRedirects {
			return errors.New("too many redirects")
		}
		if target, err := originOf(redirected.URL.String()); err != nil || target != origin {
			return fmt.Errorf("the redirect to %s leaves %s", redirected.URL.Redacted(), origin)
		}
		return nil
	}}
	response, err := client.Do(outgoing)
	if err != nil {
		return nil, fmt.Errorf("requesting %s: %w", request.URL, err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(response.Body, maximumFetchResponse+1))
	if err != nil {
		return nil, fmt.Errorf("reading the response of %s: %w", request.URL, err)
	}
	if len(body) > maximumFetchResponse {
		return nil, failures.New(failures.KindInvalidInput, fmt.Sprintf("the response is larger than %d MiB", maximumFetchResponse/1024/1024))
	}
	headers := map[string]string{}
	for name := range response.Header {
		headers[strings.ToLower(name)] = response.Header.Get(name)
	}
	return fetchResponse{Status: response.StatusCode, Headers: headers, Body: string(body)}, nil
}
