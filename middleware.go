package main

import (
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

type DynamicPage func(w http.ResponseWriter, r *http.Request)

func isStaticAsset(path string) bool {
	staticExtensions := []string{".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".woff", ".woff2", ".ttf"}
	ext := strings.ToLower(filepath.Ext(path))
	for _, staticExt := range staticExtensions {
		if ext == staticExt {
			return true
		}
	}
	return false
}

// Middleware to add security and caching headers
func addSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Security headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Content Security Policy (adjust as needed for your application)
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:;")

		// Set appropriate Content-Type based on file extension
		ext := strings.ToLower(filepath.Ext(r.URL.Path))
		switch ext {
		case ".css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case ".js":
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		case ".json":
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		case ".png":
			w.Header().Set("Content-Type", "image/png")
		case ".jpg", ".jpeg":
			w.Header().Set("Content-Type", "image/jpeg")
		case ".gif":
			w.Header().Set("Content-Type", "image/gif")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case ".ico":
			w.Header().Set("Content-Type", "image/x-icon")
		case ".html", ".htm":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		default:
			// For other files, let the file server determine the type
			if ext == "" {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
			}
		}

		// Caching headers (adjust cache duration as needed)
		if isStaticAsset(r.URL.Path) {
			w.Header().Set("Cache-Control", "public, max-age=3600") // 1 hour for static assets
		} else {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		}

		next.ServeHTTP(w, r)
	})
}

func (s *ControlPanelServer) redirectToLoginForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()
	if err != nil {
		fmt.Printf("Error parsing form: %s\n", err)
		return
	}
	f := make(url.Values)
	f["original_url"] = []string{r.URL.Path}
	f["original_method"] = []string{r.Method}
	f["original_form"] = []string{r.Form.Encode()}
	http.Redirect(w, r, fmt.Sprintf("/login_form?%s", f.Encode()), http.StatusTemporaryRedirect)
}

func (s *ControlPanelServer) checkAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		config := s.configStorage.Config
		cookie, err := r.Cookie("password")
		if err != nil {
			s.redirectToLoginForm(w, r)
			return
		}
		password := cookie.Value
		if password != config.Password {
			s.redirectToLoginForm(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// func (s *ControlPanelServer) addDynamicPages(next http.Handler, dynamicPages map[string]DynamicPage) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		page, ok := dynamicPages[r.URL.Path]
// 		if ok {
// 			if s.renderLogin(w, r) {
// 				page(w, r)
// 			}
// 		} else {
// 			next.ServeHTTP(w, r)
// 		}
// 	})
// }

// func (s *ControlPanelServer) CreateHandlerWithMiddleware(dynamicPages map[string]DynamicPage) http.Handler {
// 	fs := http.FileServer(http.Dir("./static"))
// 	return addSecurityHeaders(s.addDynamicPages(fs, dynamicPages))
// }
