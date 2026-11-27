package profile

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"text/template"

	"github.com/anthonycasarta/marmotopia/internal/home"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	var matched home.Marmot
	name := r.URL.Query().Get("name")
	tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/profile.html"))

	file, err := os.ReadFile("data/colony.json")
	if err != nil {
		log.Fatal(err)
	}
	var colony home.Colony
	if err := json.Unmarshal(file, &colony); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	for _, m := range colony.Marmots {
		if strings.EqualFold(m.Name, name) {
			matched = m
			break
		}
	}

	tmpl.ExecuteTemplate(w, "base.html", matched)
}
