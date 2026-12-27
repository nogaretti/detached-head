//go:build js

package save

import (
	"fmt"
	"syscall/js"
)

const key = "detached-head"

// só de encostar no localStorage o navegador pode dar erro (aba privada, cookies bloqueados),
// e no Go isso chega como panic
func guard(err *error) {
	if e := recover(); e != nil {
		*err = fmt.Errorf("localStorage: %v", e)
	}
}

func read() (b []byte, err error) {
	defer guard(&err)
	if v := js.Global().Get("localStorage").Call("getItem", key); v.Type() == js.TypeString {
		b = []byte(v.String())
	}
	return b, nil
}

func write(b []byte) (err error) {
	defer guard(&err)
	js.Global().Get("localStorage").Call("setItem", key, string(b))
	return nil
}
