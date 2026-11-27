package activity

import (
	"net/http"
	"text/template"
)

func ActivityHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/activity.html"))

	tmpl.ExecuteTemplate(w, "base.html", nil)
}
