//go:build js

package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"syscall/js"

	"github.com/nogaretti/detached-head/internal/game"
	"github.com/nogaretti/detached-head/internal/pack"
)

var validName = regexp.MustCompile(`^[\w.-]+$`)

// no navegador o repo vem empacotado: index.html?repo=rastro baixa packs/rastro.pack
func main() {
	game.CanQuit = false

	search := js.Global().Get("location").Get("search").String()
	q, _ := url.ParseQuery(search[min(1, len(search)):])
	name := q.Get("repo")
	if name == "" || !validName.MatchString(name) {
		name = "detached-head"
	}

	status(fmt.Sprintf("baixando %s.pack...", name))
	data, err := fetch("packs/" + name + ".pack")
	if err != nil {
		status("não achei o repo " + name + " :(")
		return
	}
	p, err := pack.Read(bytes.NewReader(data))
	if err != nil {
		status("pacote com defeito: " + err.Error())
		return
	}

	status("")
	if err := play(p.Name, p.Eras, p); err != nil {
		status(err.Error())
	}
}

// fetch usa o fetch() do navegador; o net/http traria o TLS inteiro junto e deixava o wasm enorme
func fetch(path string) ([]byte, error) {
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)

	var onBody, onResp, onErr js.Func
	onErr = js.FuncOf(func(this js.Value, args []js.Value) any {
		done <- result{err: errors.New(args[0].Call("toString").String())}
		return nil
	})
	onBody = js.FuncOf(func(this js.Value, args []js.Value) any {
		buf := js.Global().Get("Uint8Array").New(args[0])
		data := make([]byte, buf.Get("length").Int())
		js.CopyBytesToGo(data, buf)
		done <- result{data: data}
		return nil
	})
	onResp = js.FuncOf(func(this js.Value, args []js.Value) any {
		resp := args[0]
		if !resp.Get("ok").Bool() {
			done <- result{err: fmt.Errorf("http %d", resp.Get("status").Int())}
			return nil
		}
		resp.Call("arrayBuffer").Call("then", onBody, onErr)
		return nil
	})
	defer onBody.Release()
	defer onResp.Release()
	defer onErr.Release()

	js.Global().Call("fetch", path).Call("then", onResp, onErr)
	r := <-done
	return r.data, r.err
}

// mostra uma mensagem no html enquanto o jogo não abre
func status(msg string) {
	if el := js.Global().Get("document").Call("getElementById", "status"); !el.IsNull() {
		el.Set("textContent", msg)
	}
}
