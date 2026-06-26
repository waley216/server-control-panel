package main

import (
	"fmt"
	"net/http"
)

type LoginData struct {
	PageType       string
	WrongPassword  bool
	OriginalUrl    string
	OriginalMethod string
	OriginalForm   string
}

func (s *ControlPanelServer) renderLoginForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		fmt.Printf("Error parsing form: %s\n", err)
		return
	}
	data := LoginData{
		PageType:       "login",
		WrongPassword:  r.Form.Get("wrong_password") == "true",
		OriginalUrl:    r.Form.Get("original_url"),
		OriginalMethod: r.Form.Get("original_method"),
		OriginalForm:   r.Form.Get("original_form"),
	}
	err = s.templates.ExecuteTemplate(w, "base", data)
	if err != nil {
		fmt.Printf("Error executing template: %s\n", err.Error())
		return
	}
}
