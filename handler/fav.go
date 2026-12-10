package dino

import (
	"encoding/json"
	"os"
	"strings"
)

var cheminFichierFavoris = "favoris.json"

func LireFavoris() ([]string, error) {
	return lireFavoris()
}

func lireFavoris() ([]string, error) {
	contenu, err := os.ReadFile(cheminFichierFavoris)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	if len(strings.TrimSpace(string(contenu))) == 0 {
		return []string{}, nil
	}

	var favoris []string
	err = json.Unmarshal(contenu, &favoris)
	if err != nil {
		return nil, err
	}
	return favoris, nil
}

func BasculerFavori(slug string) error {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return os.ErrInvalid
	}

	favoris, err := lireFavoris()
	if err != nil {
		return err
	}

	for i, favori := range favoris {
		if favori == slug {
			favoris = append(favoris[:i], favoris[i+1:]...)
			return ecrireFavoris(favoris)
		}
	}

	return ecrireFavoris(append(favoris, slug))
}

func ecrireFavoris(favoris []string) error {
	contenu, err := json.MarshalIndent(favoris, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(cheminFichierFavoris, contenu, 0600)
}
