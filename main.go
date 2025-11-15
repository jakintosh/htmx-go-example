package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	g "maragu.dev/gomponents"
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
	mux.Handle("GET /example", handleExample())
	return mux
}

type Person struct {
	Name string
	Age  int
}

var people_index = 0
var people map[int]Person

func createPerson(name string, age int) {
	person := Person{
		Name: name,
		Age:  age,
	}
	people[people_index] = person
	people_index += 1
}

func deletePerson(index int) {
	delete(people, index)
}

func handlePeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}

func personList(people []Person) g.Node {
	return html.Div(
		g.Map(people, personRow),
	)
}

func personRow(person Person) g.Node {
	return html.Div(
		html.P(g.Text(person.Name)),
		html.P(g.Text("Age: "), g.Text(strconv.Itoa(person.Age))),
		button(),
	)
}

func button() g.Node {
	return html.Button()
}

func handleExample() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

	}
}
