package main

import (
	"os"
)

// Page is a wiki page backed by a text file named after its title.
type Page struct {
	Title string
	Body  []byte
}

// save writes the page body to Title.txt.
func (p *Page) save() error {
	filename := p.Title + ".txt"
	return os.WriteFile(filename, p.Body, 0600)
}

// loadPage reads Title.txt into a Page.
func loadPage(title string) (*Page, error) {
	filename := title + ".txt"
	body, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return &Page{Title: title, Body: body}, nil
}
