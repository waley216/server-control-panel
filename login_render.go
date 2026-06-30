package main

import (
	"fmt"
	"net/http"
	"net/url"
)

type PostRedirectField struct {
	Name  string
	Value string
}

type PostRedirectData struct {
	OriginalUrl    string
	OriginalFields []PostRedirectField
	Nonce          string
}

func (s *ControlPanelServer) renderLogin(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		fmt.Printf("Error parsing form: %s\n", err)
		return
	}
	password := r.Form.Get("password")
	originalUrl := r.Form.Get("original_url")
	originalMethod := r.Form.Get("original_method")
	originalForm := r.Form.Get("original_form")
	config := s.configStorage.Config
	if password != config.Password {
		f := make(url.Values)
		f["original_url"] = []string{originalUrl}
		f["original_method"] = []string{originalMethod}
		f["original_form"] = []string{originalForm}
		f["wrong_password"] = []string{"true"}
		http.Redirect(w, r, fmt.Sprintf("/login_form?%s", f.Encode()), http.StatusSeeOther)
		return
	}
	newCookie := &http.Cookie{
		Name:     "password",
		Value:    password,
		Path:     "/",
		MaxAge:   config.PasswordCookieExpirationTime, // 1 hour in seconds
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, newCookie)
	originalFormParsed, err := url.ParseQuery(originalForm)
	if err != nil {
		fmt.Printf("Error parsing original form: %s\n", err)
		return
	}
	if originalMethod == http.MethodGet {
		http.Redirect(w, r, fmt.Sprintf("%s?%s", originalUrl, originalFormParsed.Encode()), http.StatusSeeOther)
	} else {
		data := PostRedirectData{
			OriginalUrl:    originalUrl,
			OriginalFields: make([]PostRedirectField, 0, len(originalFormParsed)),
			Nonce:          getNonce(r.Context()),
		}
		for name, values := range originalFormParsed {
			for _, value := range values {
				data.OriginalFields = append(data.OriginalFields, PostRedirectField{Name: name, Value: value})
			}
		}
		err = s.templates.ExecuteTemplate(w, "post_redirect", data)
		if err != nil {
			fmt.Printf("Error executing template: %s\n", err.Error())
		}
	}
	// TODO render post form with immediate redirect and handle and all fields forwarded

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
