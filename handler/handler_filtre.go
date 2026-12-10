package dino

import (
	"net/http"
	"net/url"
	"strings"
)

type Filtredino struct {
	Periode      string
	Alimentation string
}

type Filtresites struct {
	Pays               string
	Nombre_decouvertes string
}

func LireFiltreSites(r *http.Request) Filtresites {
	q := r.URL.Query()
	return Filtresites{
		Pays:               strings.TrimSpace(q.Get("country")),
		Nombre_decouvertes: strings.TrimSpace(q.Get("min_discoveries")),
	}
}

func (f Filtresites) Values() url.Values {
	v := url.Values{}
	if f.Pays != "" {
		v.Set("country", strings.ToLower(strings.Join(strings.Fields(f.Pays), "-")))
	}
	return v
}

func LireFiltreDino(r *http.Request) Filtredino {
	q := r.URL.Query()
	return Filtredino{
		Periode:      strings.TrimSpace(q.Get("period")),
		Alimentation: strings.TrimSpace(q.Get("diet")),
	}
}

func (f Filtredino) Values() url.Values {
	v := url.Values{}
	if f.Periode != "" {
		v.Set("period", f.Periode)
	}
	if f.Alimentation != "" {
		v.Set("diet", f.Alimentation)
	}
	return v
}
