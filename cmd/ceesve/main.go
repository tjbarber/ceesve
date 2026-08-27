package main

import (
	"fmt"
	"log"
	"os"

	tea "charm.land/bubbletea/v2"

	"ceesve/internal/document"
	"ceesve/internal/models"
)

func main() {
	var filePath string

	if len(os.Args) < 2 {
		fmt.Println("No file path specified")
		os.Exit(1)
	} else {
		filePath = os.Args[1]
	}

	d, err := document.Load(filePath)

	if err != nil {
		fmt.Printf("File failed to open with error: %v\n", err)
		os.Exit(1)
	}

	editorModel := models.InitEditor(d)
	p := tea.NewProgram(editorModel)

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
