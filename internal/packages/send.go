//go:build !js

package packages

import (
	"bytes"
	"io"
	"net/http"
	"time"
)

var client = http.Client{
	Timeout: maxWait,
	// The questions only go to the two addresses, never to one that an answer names.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

const maxWait = 60 * time.Second

// send makes a POST request.
func send(address, kind string, question []byte) (status int, answer []byte, err error) {
	res, err := client.Post(address, kind, bytes.NewReader(question))
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	answer, err = io.ReadAll(io.LimitReader(res.Body, maxAnswer))
	return res.StatusCode, answer, err
}
