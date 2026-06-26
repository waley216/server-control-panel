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
	// config := s.configStorage.Config
	// password := ""
	// passwordIsFromCookie := false
	// err := r.ParseForm()
	// if err != nil {
	// 	fmt.Printf("Error parsing form: %s\n", err)
	// 	return false
	// } else {
	// 	password = r.PostForm.Get("password")
	// }
	// cookie, err := r.Cookie("password")
	// if err != nil {
	// 	if err != http.ErrNoCookie {
	// 		fmt.Printf("Error getting cookie: %s\n", err)
	// 	}
	// } else if cookie != nil && cookie.Value != "" {
	// 	password = cookie.Value
	// 	passwordIsFromCookie = true
	// }
	// if password == config.Password {
	// 	if !passwordIsFromCookie {
	// 		newCookie := &http.Cookie{
	// 			Name:     "password",
	// 			Value:    password,
	// 			Path:     "/",
	// 			MaxAge:   config.PasswordCookieExpirationTime, // 1 hour in seconds
	// 			HttpOnly: true,
	// 			SameSite: http.SameSiteLaxMode,
	// 		}
	// 		http.SetCookie(w, newCookie)
	// 	}
	// 	return true
	// }
	// if passwordIsFromCookie {
	// 	newCookie := &http.Cookie{
	// 		Name:     "password",
	// 		Value:    "",
	// 		Path:     "/",
	// 		MaxAge:   0, // 1 hour in seconds
	// 		HttpOnly: true,
	// 		SameSite: http.SameSiteLaxMode,
	// 	}
	// 	http.SetCookie(w, newCookie)
	// }
}
