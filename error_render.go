package main

import (
	"fmt"
	"net/http"
)

type ErrorData struct {
	PageType  string
	ErrorText string
}

func (s *ControlPanelServer) renderError(errorText string, w http.ResponseWriter, r *http.Request) {
	data := ErrorData{
		PageType:  "error",
		ErrorText: errorText,
	}
	err := s.templates.ExecuteTemplate(w, "base", data)
	if err != nil {
		fmt.Printf("Error executing template: %s\n", err.Error())
	}
}
