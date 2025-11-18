package main

import (
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"

	g "maragu.dev/gomponents"
	hx "maragu.dev/gomponents-htmx"
	hxtp "maragu.dev/gomponents-htmx/http"
	"maragu.dev/gomponents/html"
)

func main() {
	addr := "0.0.0.0:8080"

	uiMux := buildRouter()

	mux := http.NewServeMux()
	mux.Handle("/", uiMux)

	fmt.Printf("Starting server on http://%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func buildRouter() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /people", handleGetPeople())
	mux.Handle("POST /people", handlePostPeople())
	mux.Handle("DELETE /people/{id}", handleDeletePeople())
	return mux
}

// ========= Model ==========

type Person struct {
	Index int
	Name  string
	Age   int
}

var people_index = 0
var people []Person

func createPerson(name string, age int) {
	person := Person{
		Index: people_index,
		Name:  name,
		Age:   age,
	}
	people = append(people, person)
	people_index += 1
}

func deletePerson(index int) {
	for i, p := range people {
		if p.Index == index {
			people = slices.Delete(people, i, i+1)
			return
		}
	}
}

// ============ Route Handlers ============

func handleGetPeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if hxtp.IsBoosted(r.Header) {
			personList(people).Render(w)
		} else {
			peoplePage().Render(w)
		}
	}
}

func handlePostPeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// parse people form
		r.ParseForm()
		name := r.FormValue("name")
		age, err := strconv.Atoi(r.FormValue("age"))
		if err != nil {
			// bad age
		}

		// create person
		createPerson(name, age)

		// render html
		if hxtp.IsBoosted(r.Header) {
			personList(people).Render(w)
		} else {
			peoplePage().Render(w)
		}
	}
}

func handleDeletePeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// parse input
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			// bad id
		}

		// delete person
		deletePerson(id)

		// render html
		if hxtp.IsBoosted(r.Header) {
			personList(people).Render(w)
		} else {
			peoplePage().Render(w)
		}
	}
}

// ============ HTMX Components ===========

func peoplePage() g.Node {
	return html.Doctype(
		html.HTML(
			html.Head(
				html.Script(html.Src("https://unpkg.com/htmx.org")),
			),
			html.Body(
				personList(people),
			),
		),
	)
}

func personList(people []Person) g.Node {

	newPersonToolbar := html.Div(
		html.Form(
			html.Input(html.Name("name")),
			html.Input(html.Name("age")),
			html.Button(
				hx.Boost("true"),
				hx.Post("/people"),
				hx.Target("#people-list"),
				html.Label(g.Text("Create")),
			),
		),
	)

	return html.Div(
		html.ID("people-list"),
		html.H2(g.Text("People")),
		newPersonToolbar,
		g.Map(people, personRow),
	)
}

func personRow(person Person) g.Node {
	return html.Div(
		html.Span(g.Text(person.Name)),
		html.Span(g.Text("Age: "), g.Text(strconv.Itoa(person.Age))),
		html.Button(
			hx.Delete("/people/"+strconv.Itoa(person.Index)),
			hx.Target("#people-list"),
			html.Label(g.Text("Delete")),
		),
	)
}
