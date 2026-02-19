//go:build js && wasm
// +build js,wasm

package main

import (
	"bytes"
	"syscall/js"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

var document = js.Global().Get("document")

func getElementByID(id string) js.Value {
	return document.Call("getElementById", id)
}

func renderEditor(parent js.Value) js.Value {
	editorMarkup := `
		<div id="editor" style="display: flex; flex-flow: row wrap; gap: 10px;">
			<textarea id="markdown" style="width: 48%; height: 400px; padding: 10px; font-family: monospace;" placeholder="Type your markdown here..."></textarea>
			<div id="preview" style="width: 48%; height: 400px; padding: 10px; border: 1px solid #ccc; overflow-y: auto; background: #f9f9f9;"></div>
			<div style="width: 100%;">
				<button id="render" style="padding: 8px 16px; margin-right: 10px;">Render Markdown</button>
				<button id="stop" style="padding: 8px 16px;" disabled>Stop</button>
			</div>
		</div>
	`
	parent.Call("insertAdjacentHTML", "beforeend", editorMarkup)
	return getElementByID("editor")
}

func main() {
	// Create goldmark instance with GFM extensions
	mdParser := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Table,
			extension.Strikethrough,
		),
	)

	quit := make(chan struct{}, 0)

	editor := renderEditor(document.Get("body"))
	markdownInput := getElementByID("markdown")
	preview := getElementByID("preview")
	renderButton := getElementByID("render")
	stopButton := getElementByID("stop")

	stopButton.Set("disabled", false)
	stopButton.Set("onclick", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		println("stopping")
		stopButton.Set("disabled", true)
		quit <- struct{}{}
		return nil
	}))

	renderButton.Set("onclick", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		md := markdownInput.Get("value").String()
		var buf bytes.Buffer
		if err := mdParser.Convert([]byte(md), &buf); err != nil {
			preview.Set("innerHTML", "Error: "+err.Error())
			return nil
		}
		preview.Set("innerHTML", buf.String())
		return nil
	}))

	// Also render on input for live preview
	markdownInput.Call("addEventListener", "input", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		md := markdownInput.Get("value").String()
		var buf bytes.Buffer
		if err := mdParser.Convert([]byte(md), &buf); err != nil {
			preview.Set("innerHTML", "Error: "+err.Error())
			return nil
		}
		preview.Set("innerHTML", buf.String())
		return nil
	}))

	<-quit
	editor.Call("remove")
}
