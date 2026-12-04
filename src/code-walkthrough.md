# Code Walkthrough: `wiki.go` and `main.go`

This document explains the two Go files in `src/` in very simple language.
The goal is not to teach all of Go. The goal is to help you read this small
program and understand what every line does.

---

## 1. What is this program?

It is a very small "wiki" web server.

- A wiki is a collection of pages.
- Each page has a **title** and a **body** (the text inside the page).
- Each page is saved as a plain text file on disk, for example `test.txt`.
- The user can look at a page, edit a page, and save a page in the browser.

The program is split into two files:

| File | Job |
|------|-----|
| `wiki.go` | The "storage" layer. Reads and writes pages on disk. |
| `main.go` | The "web" layer. Handles HTTP requests and shows HTML. |

A good way to remember it:

> `wiki.go` = **what a page is and how to store it**
> `main.go` = **how a browser talks to us**

---

## 2. Tiny Go vocabulary (only what you need)

Before reading the code, learn these six ideas.

### 2.1 Package

```go
package main
```

Every Go file starts with a package name. Files in the same folder with the
same package name can use each other's functions. Both files here use
`package main`, so `main.go` can call `loadPage` from `wiki.go`.

`package main` is special: it is the package that produces a runnable program.
The entry point is always `func main()`.

### 2.2 Import

```go
import (
    "os"
)
```

An import is a list of other packages (libraries) we want to use.
`os` is the standard package for talking to the operating system, such as
reading and writing files.

### 2.3 Struct (a custom data type)

```go
type Page struct {
    Title string
    Body  []byte
}
```

Think of a `struct` as a **box with labeled slots**.

- `Page` is our new type.
- It has two slots: `Title` and `Body`.
- `Title` is a `string` (text).
- `Body` is `[]byte` (a slice of bytes, which is how Go stores raw text/binary
  data when reading files).

You can create one like this:

```go
p := Page{Title: "test", Body: []byte("hello")}
```

The `:=` means "create a new variable and let Go guess its type".

### 2.4 Pointer (`*`)

```go
func (p *Page) save() error
```

A pointer is an **address** of a value, not the value itself.

- `Page` = the actual box.
- `*Page` = "a note that tells you where the box is".

Why use a pointer? So we can pass a page around without copying the whole box.
When the box is large, passing the address is cheaper.

You call a method on a pointer with `.` just like normal:

```go
p.save()
```

Go automatically turns `p` into `&p` for you.

### 2.5 Method

```go
func (p *Page) save() error {
    ...
}
```

A method is a function that belongs to a type. The part in parentheses before
the name, `(p *Page)`, is called the **receiver**.

Read `func (p *Page) save() error` as:

> "A function named `save`, attached to a `*Page`, that returns an `error`."

So `p.save()` means "run the `save` method of this page".

### 2.6 Error

```go
func (p *Page) save() error
```

Go does not use exceptions. Instead, functions that can fail return an `error`
as an extra return value.

The pattern is almost always:

```go
result, err := doSomething()
if err != nil {
    // something went wrong
}
```

`nil` means "no error".

---

## 3. `wiki.go` line by line

Here is the full file again with a simple explanation.

### 3.1 Package and import

```go
package main

import (
    "os"
)
```

We are building a runnable program, and we need the `os` package for files.

### 3.2 The `Page` box

```go
type Page struct {
    Title string
    Body  []byte
}
```

A page is a title plus a body. The body is stored as `[]byte` because
`os.ReadFile` returns bytes. A `string` in Go is also made of bytes, so
`[]byte("hello")` converts text to bytes.

### 3.3 Saving a page

```go
func (p *Page) save() error {
    filename := p.Title + ".txt"
    return os.WriteFile(filename, p.Body, 0600)
}
```

Step by step:

1. `filename := p.Title + ".txt"` builds the file name.
   If the title is `test`, the file name is `test.txt`.
2. `os.WriteFile(filename, p.Body, 0600)` writes the body bytes to that file.
3. `0600` is a file permission setting. It means:
   - `6` = read and write for the owner.
   - `0` = no permission for the group.
   - `0` = no permission for everyone else.
4. `return ...` sends the error from `os.WriteFile` back to the caller.
   If writing worked, the error is `nil`.

Simple version:

> Take the title, add `.txt`, and write the body into that file.

### 3.4 Loading a page

```go
func loadPage(title string) (*Page, error) {
    filename := title + ".txt"
    body, err := os.ReadFile(filename)
    if err != nil {
        return nil, err
    }
    return &Page{Title: title, Body: body}, nil
}
```

Step by step:

1. Build the file name: `title + ".txt"`.
2. `os.ReadFile` reads the whole file. It returns two things:
   - `body`: the bytes that were read.
   - `err`: `nil` if it worked, or an error if the file does not exist, etc.
3. If `err != nil`, the file was not readable. We return:
   - `nil` for the page (there is no page), and
   - `err` so the caller can decide what to do.
4. If reading worked, we build a `Page` with `&Page{...}` and return it.
   - `&Page{...}` means "create a Page value and give me its address".
   - This matches the return type `*Page`.
   - The second return value is `nil`, meaning "no error".

Simple version:

> Open `title.txt`, read everything, and give back a Page.

---

## 4. `main.go` line by line

### 4.1 Imports

```go
import (
    "html/template"
    "fmt"
    "log"
    "net/http"
)
```

- `html/template`: fills HTML templates with data (safe for HTML).
- `fmt`: formatted text, like printing.
- `log`: prints log messages and can stop the program on fatal errors.
- `net/http`: the web server and HTTP helpers.

### 4.2 A leftover demo handler

```go
func handler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hi there, I love %s!", r.URL.Path[1:])
}
```

This is not used (the route is commented out in `main`). It is here only for
learning. It writes a greeting to the browser.

- `w http.ResponseWriter` is the thing you write the response into.
- `r *http.Request` is the incoming request from the browser.
- `r.URL.Path[1:]` removes the first character `/`. So `/foo` becomes `foo`.

You can ignore this function when studying the app.

### 4.3 Rendering a template

```go
func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
    t, err := template.ParseFiles(tmpl + ".html")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    err = t.Execute(w, p)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}
```

A template is an HTML file with holes in it. The holes look like
`{{.Title}}`. We "fill" the holes with a `Page`.

Step by step:

1. `tmpl + ".html"` builds a file name. If `tmpl` is `"view"`, it loads
   `view.html`. If `tmpl` is `"edit"`, it loads `edit.html`.
2. `template.ParseFiles(...)` reads and parses that HTML file.
   If the file is missing or broken, `err` is not `nil`.
3. If parsing failed, we send an HTTP 500 error to the browser and `return`
   (stop this function).
4. `t.Execute(w, p)` fills the template holes with the page data and writes
   the result directly to the browser (`w`).
5. If executing failed, we send a 500 error.

Simple version:

> Read an HTML file, put the page data into its holes, and send it to the browser.

### 4.4 Viewing a page

```go
func viewHandler(w http.ResponseWriter, r *http.Request) {
    title := r.URL.Path[len("/view/"):]
    p, err := loadPage(title)
    if err != nil {
        http.Redirect(w, r, "/edit/"+title, http.StatusFound)
        return
    }
    renderTemplate(w, "view", p)
}
```

When the browser asks for `/view/test`:

1. `r.URL.Path` is `"/view/test"`.
2. `len("/view/")` is `6`. So `r.URL.Path[6:]` is `"test"`.
   That is the title.
3. `loadPage("test")` tries to read `test.txt`.
4. If the file does not exist (`err != nil`), we **redirect** the browser to
   the edit page for that title. This lets the user create the page.
   - `StatusFound` is HTTP 302, a temporary redirect.
   - `return` stops the function after redirecting.
5. If the page loaded, render `view.html` with the page.

Simple version:

> Show the page. If it does not exist, send the user to the editor to create it.

### 4.5 Editing a page

```go
func editHandler(w http.ResponseWriter, r *http.Request) {
    title := r.URL.Path[len("/edit/"):]
    p, err := loadPage(title)
    if err != nil {
        p = &Page{Title: title}
    }
    renderTemplate(w, "edit", p)
}
```

When the browser asks for `/edit/test`:

1. Get the title the same way as before, but strip `"/edit/"`.
2. Try to load the page.
3. If it does not exist, create an empty page with only the title.
   The body stays empty so the user can type into it.
4. Render `edit.html` with the page.

Notice we do **not** redirect here. We still show the editor.

Simple version:

> Show the editor. If the page is new, start with an empty body.

### 4.6 Saving a page

```go
func saveHandler(w http.ResponseWriter, r *http.Request) {
    title := r.URL.Path[len("/save/"):]
    body := r.FormValue("body")
    p := &Page{Title: title, Body: []byte(body)}
    err := p.save()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    http.Redirect(w, r, "/view/"+title, http.StatusFound)
}
```

When the user clicks **Save** in the edit form:

1. The form posts to `/save/test`.
2. Get the title from the URL.
3. `r.FormValue("body")` reads the text from the form field named `body`.
   This is the text the user typed in the textarea.
4. Build a `Page` from the title and the body bytes.
5. Call `p.save()` to write `test.txt` to disk.
6. If saving failed, send a 500 error and stop.
7. If saving worked, redirect the browser to `/view/test` so the user sees
   the saved page.

Simple version:

> Take the typed text, save it to a file, and show the page.

### 4.7 The entry point

```go
func main() {
    // http.HandleFunc("/", handler)
    http.HandleFunc("/view/", viewHandler)
    http.HandleFunc("/edit/", editHandler)
    http.HandleFunc("/save/", saveHandler)
    log.Fatal(http.ListenAndServe(":8080", nil))

    // we have test.txt so see http://localhost:8080/view/test
}
```

This is where the program starts.

1. `http.HandleFunc("/view/", viewHandler)` says:
   "When a request path starts with `/view/`, call `viewHandler`."
2. Do the same for `/edit/` and `/save/`.
3. `http.ListenAndServe(":8080", nil)` starts the web server on port 8080.
   - It blocks forever, waiting for requests.
   - It only returns if something goes wrong.
4. `log.Fatal(...)` prints the error and exits the program if that happens.

Then you open `http://localhost:8080/view/test` in a browser.

---

## 5. How the pieces work together

### Flow: viewing a page

```
Browser  --- GET /view/test --->  viewHandler
                                     |
                                     +--> loadPage("test") --> test.txt
                                     |
                                     +--> renderTemplate("view", page)
                                              |
                                              +--> view.html filled with data
```

### Flow: creating or editing a page

```
Browser  --- GET /edit/test --->  editHandler
                                     |
                                     +--> loadPage("test")
                                     |       |
                                     |       +-- missing? use empty Page
                                     |
                                     +--> renderTemplate("edit", page)
                                              |
                                              +--> edit.html with textarea
```

### Flow: saving a page

```
Browser  --- POST /save/test --->  saveHandler
  (form body)                        |
                                     +--> read form value "body"
                                     |
                                     +--> p.save() --> test.txt
                                     |
                                     +--> redirect to /view/test
```

---

## 6. The two HTML templates

### `view.html`

```html
<h1>{{.Title}}</h1>

<p>[<a href="/edit/{{.Title}}">edit</a>]</p>

<div>{{printf "%s" .Body}}</div>
```

- `{{.Title}}` is replaced with the page title.
- The link goes to `/edit/<title>`.
- `{{printf "%s" .Body}}` turns the byte body into readable text.

### `edit.html`

```html
<h1>Editing {{.Title}}</h1>

<form action="/save/{{.Title}}" method="POST">
<div><textarea name="body" rows="20" cols="80">{{printf "%s" .Body}}</textarea></div>
<div><input type="submit" value="Save"></div>
</form>
```

- The form posts to `/save/<title>`.
- The textarea contains the current body.
- `r.FormValue("body")` in `saveHandler` reads this textarea because its
  `name` is `body`.

---

## 7. Questions you might have

### Why `[]byte` and not `string` for `Body`?

`os.ReadFile` returns `[]byte`. You could convert it to `string`, but `[]byte`
is what we write back to disk, so keeping it as bytes avoids extra conversions.
In templates, `printf "%s"` treats those bytes as text.

### Why do we use `*Page` everywhere?

Because we pass pages between functions. A pointer means "go look at the page
stored over there" instead of copying the whole page. It is also required by
the method definition `func (p *Page) save()`.

### Why return `nil, err` instead of just stopping?

Go wants callers to decide what to do. `wiki.go` only loads files. `main.go`
decides that a missing page should redirect to the editor. Keeping the decision
in the web layer makes `wiki.go` reusable.

### Why is there a `handler` function that is never used?

It is a leftover demonstration of an HTTP handler. The route is commented out,
so it is dead code. You can safely ignore it or delete it.

### Where do the `.txt` files come from?

`saveHandler` writes them. `test.txt` already exists in the folder, which is
why `/view/test` works immediately.

### Is this safe for real use?

No. This is a learning program. In real code you would also:

- Check and handle errors from `t.Execute` (it does now).
- Prevent titles like `../secret` from escaping the folder.
- Use multiple users, a real database, and authentication.

---

## 8. A simpler mental model

Read the code as four English sentences:

1. `wiki.go`: "A page has a title and a body. Saving writes a file named
   after the title. Loading reads that file."
2. `main.go` view: "Show the page, or send the user to edit it if it is missing."
3. `main.go` edit: "Show a text box with the page body."
4. `main.go` save: "Take the text box text, save it, then show the page again."

Everything else is Go syntax around those four ideas.

---

## 9. Try it yourself

1. Run the program:

   ```sh
   go run .
   ```

   (Run this inside `src/`, where `go.mod` lives.)

2. Open `http://localhost:8080/view/test`.

3. Click **edit**, change the text, click **Save**.

4. Look at `test.txt` in the folder. Your text is there.

5. Try `http://localhost:8080/view/hello`. It has no file, so you are
   redirected to the editor. Save it and a new `hello.txt` appears.

### Small exercises

1. Change the page title shown on the browser without changing `test.txt`.
   Hint: edit the URL, not the file.
2. Make `saveHandler` print the title to the console with `log.Println(title)`.
3. Add a link in `view.html` back to the home page.
4. Delete the unused `handler` function and confirm the program still runs.
5. Change the port `8080` to `9090` and open the new address.

---

## 10. One-paragraph summary

`wiki.go` defines a `Page` (title + body), saves it to `<title>.txt`, and loads
it back. `main.go` starts an HTTP server with three routes: `/view/` loads a
page and renders `view.html`, `/edit/` loads or creates a page and renders
`edit.html`, and `/save/` reads the submitted form, saves the page, and
redirects to the view. Templates fill HTML holes with page data. That is the
whole program.
