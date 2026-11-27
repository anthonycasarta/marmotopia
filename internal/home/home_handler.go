package home

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"text/template"
)

type Marmot struct {
	Name     string `json:"name"`
	Location string `json:"location"`
	Activity string `json:"activity"`
}

type Colony struct {
	Marmots []Marmot `json:"marmots"`
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	var colony Colony
	tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/home.html"))

	file, err := os.Open("data/colony.json")
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	dec := json.NewDecoder(file)
	err = dec.Decode(&colony)
	if err != nil {
		log.Fatal(err)
	}

	tmpl.ExecuteTemplate(w, "base.html", colony)
}
