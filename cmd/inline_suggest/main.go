package main

import (
	"log"
	"os"

	"inline_suggest/internal/llm"
	"inline_suggest/internal/plugin"

	"github.com/neovim/go-client/nvim"
)

func main() {
	f, _ := os.OpenFile("/tmp/inline_suggest.log", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
	log.SetOutput(f)
	log.SetFlags(log.Ltime | log.Lshortfile)
	log.Println("🚀 Inline Suggest Process Started!")

	stdout := os.Stdout
	os.Stdout = os.Stderr

	// AIサーバーのURL（Llama.cppなど）を指定
	// Raspberry Piや別マシンのIPを使用する場合はここを変更します
	aiClient := llm.NewLlamaClient("http://172.19.80.1:8080/infill")

	v, err := nvim.New(os.Stdin, stdout, os.Stderr, log.Printf)
	if err != nil {
		log.Fatalf("Fatal: %v", err)
	}

	handler := plugin.NewHandler(v, aiClient)
	v.RegisterHandler("GhostTextUpdate", handler.OnTextChanged)

	log.Println("🔌 Handler registered, starting Serve()...")

	if err := v.Serve(); err != nil {
		log.Fatalf("Fatal: %v", err)
	}
}
