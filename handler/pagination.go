package dino

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// LireLimit choisit d'abord la limite de l'adresse, puis celle du cookie.
func LireLimit(r *http.Request, defaut int) int {
	if limit, ok := lireLimit(r.URL.Query().Get("limit")); ok {
		return limit
	}
	if cookie, err := r.Cookie("limit"); err == nil {
		if limit, ok := lireLimit(cookie.Value); ok {
			return limit
		}
	}
	if defaut == 10 || defaut == 20 || defaut == 40 {
		return defaut
	}
	return 20
}

// HandleLimit valide et mémorise la limite choisie par le visiteur.
func HandleLimit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulaire invalide", http.StatusBadRequest)
		return
	}
	limit, ok := lireLimit(r.Form.Get("limit"))
	if !ok {
		http.Error(w, "Valeur de limite invalide", http.StatusBadRequest)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "limit",
		Value:    strconv.Itoa(limit),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, cheminRetourLocal(r.Form.Get("retour")), http.StatusSeeOther)
}

func lireLimit(value string) (int, bool) {
	limit, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || (limit != 10 && limit != 20 && limit != 40) {
		return 0, false
	}
	return limit, true
}

func lirePage(r *http.Request) (int, error) {
	value := strings.TrimSpace(r.URL.Query().Get("page"))
	if value == "" {
		return 1, nil
	}
	page, err := strconv.Atoi(value)
	if err != nil || page < 1 {
		return 0, errors.New("page invalide")
	}
	return page, nil
}

func cheminRetourLocal(value string) string {
	if !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") || strings.Contains(value, "\\") {
		return "/"
	}
	u, err := url.ParseRequestURI(value)
	if err != nil || u.IsAbs() || u.Host != "" {
		return "/"
	}
	return value
}

func cheminRetourSansLimit(r *http.Request) string {
	params := cloneValues(r.URL.Query())
	params.Del("limit")
	if encoded := params.Encode(); encoded != "" {
		return r.URL.Path + "?" + encoded
	}
	return r.URL.Path
}

func cloneValues(values url.Values) url.Values {
	copie := make(url.Values, len(values))
	for key, value := range values {
		copie[key] = slices.Clone(value)
	}
	return copie
}
