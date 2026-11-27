package colony

import (
	"net/http"
	"text/template"
)

func ColonyHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/colony.html"))

	tmpl.ExecuteTemplate(w, "base.html", nil)
}
