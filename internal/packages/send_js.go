package packages

import (
	"errors"
	"syscall/js"
)

// send does the same as in send.go on our website, where a browser runs this code. It uses
// the browser's own fetch, because net/http would double the size of the download.
func send(address, kind string, question []byte) (status int, answer []byte, err error) {
	body := js.Global().Get("Uint8Array").New(len(question))
	js.CopyBytesToJS(body, question)
	res, err := wait(js.Global().Call("fetch", address, map[string]any{
		"method":         "POST",
		"headers":        map[string]any{"Content-Type": kind},
		"body":           body,
		"redirect":       "error", // the question only goes to this address, never to one that an answer names
		"credentials":    "omit",
		"referrerPolicy": "no-referrer",
		"signal":         js.Global().Get("AbortSignal").Call("timeout", 60_000),
	}))
	if err != nil {
		return 0, nil, err
	}
	data, err := wait(res.Call("arrayBuffer"))
	if err != nil {
		return 0, nil, err
	}
	data = js.Global().Get("Uint8Array").New(data)
	answer = make([]byte, data.Length())
	js.CopyBytesToGo(answer, data)
	return res.Get("status").Int(), answer, nil
}

// wait returns the result of a Promise.
func wait(promise js.Value) (result js.Value, err error) {
	done := make(chan struct{})
	then := js.FuncOf(func(_ js.Value, args []js.Value) any {
		result = args[0]
		close(done)
		return nil
	})
	defer then.Release()
	failed := js.FuncOf(func(_ js.Value, args []js.Value) any {
		err = errors.New(args[0].Call("toString").String())
		close(done)
		return nil
	})
	defer failed.Release()
	promise.Call("then", then, failed)
	<-done
	return result, err
}
