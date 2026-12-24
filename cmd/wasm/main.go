//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"

	"distortion/distortion"
)

var transformImageFunc js.Func

func main() {
	transformImageFunc = js.FuncOf(transformImage)
	js.Global().Set("transformImage", transformImageFunc)
	select {}
}

func transformImage(_ js.Value, args []js.Value) any {
	if len(args) != 2 {
		return errorResult("transformImage expects image bytes and a transformation name")
	}

	uint8Array := js.Global().Get("Uint8Array")
	if !args[0].InstanceOf(uint8Array) {
		return errorResult("image data must be a Uint8Array")
	}
	if args[1].Type() != js.TypeString {
		return errorResult("transformation name must be a string")
	}

	data := make([]byte, args[0].Get("byteLength").Int())
	if copied := js.CopyBytesToGo(data, args[0]); copied != len(data) {
		return errorResult(fmt.Sprintf("could not read image bytes: copied %d of %d", copied, len(data)))
	}

	result, format, err := distortion.TransformImage(data, args[1].String())
	if err != nil {
		return errorResult(err.Error())
	}

	resultBytes := uint8Array.New(len(result))
	js.CopyBytesToJS(resultBytes, result)
	value := js.Global().Get("Object").New()
	value.Set("ok", true)
	value.Set("data", resultBytes)
	value.Set("format", format)
	value.Set("error", "")
	return value
}

func errorResult(message string) js.Value {
	value := js.Global().Get("Object").New()
	value.Set("ok", false)
	value.Set("data", js.Global().Get("Uint8Array").New(0))
	value.Set("format", "")
	value.Set("error", message)
	return value
}
