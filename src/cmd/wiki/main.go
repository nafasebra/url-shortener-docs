// Command wiki runs the standalone wiki demo. It is not part of the URL
// shortener service.
package main

import (
	"html/template"
	"log"
	"net/http"
)

// renderTemplate parses and executes a wiki template for p.
func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
	t, err := template.ParseFiles("templates/" + tmpl + ".html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	err = t.Execute(w, p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// viewHandler renders an existing page or redirects to the editor.
func viewHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/view/"):]
	p, err := loadPage(title)
	if err != nil {
		http.Redirect(w, r, "/edit/"+title, http.StatusFound)
		return
	}
	renderTemplate(w, "view", p)
}

// editHandler renders the editor for a new or existing page.
func editHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/edit/"):]
	log.Printf("edit: requested page %q", title)
	p, err := loadPage(title)
	if err != nil {
		log.Printf("edit: page %q not found, starting a new page", title)
		p = &Page{Title: title}
	}
	renderTemplate(w, "edit", p)
}

// saveHandler persists the submitted page body.
func saveHandler(w http.ResponseWriter, r *http.Request) {
	title := r.URL.Path[len("/save/"):]
	body := r.FormValue("body")
	log.Printf("save: saving page %q (%d bytes)", title, len(body))
	p := &Page{Title: title, Body: []byte(body)}
	err := p.save()
	if err != nil {
		log.Printf("save: failed to save page %q: %v", title, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("save: page %q saved", title)
	http.Redirect(w, r, "/view/"+title, http.StatusFound)
}

// main starts the wiki demo server on port 8080.
func main() {
	log.Print("Server is started on 8080...")

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/view/", viewHandler)
	http.HandleFunc("/edit/", editHandler)
	http.HandleFunc("/save/", saveHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))

	// we have test.txt so see http://localhost:8080/view/test
}
