package main

import (
	"fmt"
	"net/http"
)

type LoginForwardedField struct {
	Name  string
	Value string
}

type LoginData struct {
	PageType        string
	CurrentPath     string
	WrongPassword   bool
	ForwardedFields []LoginForwardedField
}

func (s *ControlPanelServer) renderLogin(w http.ResponseWriter, r *http.Request) bool {
	config := s.configStorage.Config
	password := ""
	passwordIsFromCookie := false
	err := r.ParseForm()
	if err != nil {
		fmt.Printf("Error parsing form: %s\n", err)
	} else {
		password = r.PostForm.Get("password")
	}
	cookie, err := r.Cookie("password")
	if err != nil {
		if err != http.ErrNoCookie {
			fmt.Printf("Error getting cookie: %s\n", err)
		}
	} else if cookie != nil && cookie.Value != "" {
		password = cookie.Value
		passwordIsFromCookie = true
	}
	if password == config.Password {
		if !passwordIsFromCookie {
			newCookie := &http.Cookie{
				Name:     "password",
				Value:    password,
				Path:     "/",
				MaxAge:   config.PasswordCookieExpirationTime, // 1 hour in seconds
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			}
			http.SetCookie(w, newCookie)
		}
		return true
	}
	if passwordIsFromCookie {
		newCookie := &http.Cookie{
			Name:     "password",
			Value:    "",
			Path:     "/",
			MaxAge:   0, // 1 hour in seconds
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		}
		http.SetCookie(w, newCookie)
	}
	data := LoginData{
		PageType:        "login",
		CurrentPath:     r.URL.Path,
		WrongPassword:   password != "" && !passwordIsFromCookie,
		ForwardedFields: make([]LoginForwardedField, 0, len(r.PostForm)),
	}
	for name, values := range r.PostForm {
		if name != "password" && len(values) > 0 {
			data.ForwardedFields = append(data.ForwardedFields, LoginForwardedField{
				Name:  name,
				Value: values[0],
			})
		}
	}
	err = s.templates.ExecuteTemplate(w, "base", data)
	if err != nil {
		fmt.Printf("Error executing template: %s\n", err.Error())
	}
	return false
}
