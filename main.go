package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	var filePath string

	if len(os.Args) < 2 {
		fmt.Println("No file path specified")
		os.Exit(1)
	} else {
		filePath = os.Args[1]
	}

	document, err := LoadDocument(filePath)

	if err != nil {
		fmt.Printf("File failed to open with error: %v\n", err)
		os.Exit(1)
	}

	editorModel := initEditorModal(document)
	p := tea.NewProgram(editorModel, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
