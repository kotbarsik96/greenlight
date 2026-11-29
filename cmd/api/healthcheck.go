package main

import (
	"net/http"
)

func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	data := envelope{
		"status": "available",
		"system_info": envelope{
			"environment": app.config.env,
			"version":     version,
		},
	}

	if err := app.writeJSON(w, 200, data, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
