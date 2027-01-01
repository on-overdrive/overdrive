package updates

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

// errStalled tells that a server stopped sending.
var errStalled = errors.New("the connection to GitHub stalled: check your network, then try again")

// stallTransport gives up on a request once nothing arrives for a while,
// however long the whole answer takes: a slow connection still downloads an
// update, which a timeout of the client would cut short.
type stallTransport struct {
	base  http.RoundTripper
	delay time.Duration
}

func (transport stallTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	requestContext, cancel := context.WithCancelCause(request.Context())
	timer := time.AfterFunc(transport.delay, func() { cancel(errStalled) })
	response, err := transport.base.RoundTrip(request.WithContext(requestContext))
	if err != nil {
		timer.Stop()
		err = stalledOr(requestContext, err)
		cancel(nil)
		return nil, err
	}
	response.Body = &stallBody{ReadCloser: response.Body, requestContext: requestContext, cancel: cancel, timer: timer, delay: transport.delay}
	return response, nil
}

// stallBody puts the end of its request off each time something arrives.
type stallBody struct {
	io.ReadCloser
	requestContext context.Context
	cancel         context.CancelCauseFunc
	timer          *time.Timer
	delay          time.Duration
}

func (body *stallBody) Read(buffer []byte) (int, error) {
	body.timer.Reset(body.delay)
	count, err := body.ReadCloser.Read(buffer)
	// Only the wait for the server counts, not what the reader does between.
	body.timer.Stop()
	if err != nil && !errors.Is(err, io.EOF) {
		err = stalledOr(body.requestContext, err)
	}
	return count, err
}

func (body *stallBody) Close() error {
	body.timer.Stop()
	err := body.ReadCloser.Close()
	body.cancel(nil)
	return err
}

// stalledOr returns the stall that ended a request, or its own error.
func stalledOr(requestContext context.Context, err error) error {
	if errors.Is(context.Cause(requestContext), errStalled) {
		return errStalled
	}
	return err
}
