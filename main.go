package main

import (
	"html/template"
	"net/http"
	"os"
	"strings"

)

type PageData struct {
	Resultat string
	Erreur   string
}

func main() {
	http.HandleFunc("/", accueil)
	http.HandleFunc("/ascii-art", asciiArt)

	http.ListenAndServe(":8080", nil)
}

func accueil( w http.ResponseWriter, r *http.Request) {
	if r .URL.Path != "/" {
		http.Error(w, "Template not found", 404)
		return
	}
   tmpl, err := template.ParseFiles("templates/index.html")
   if err != nil {
	http.Error(w, "Template not found", 404)
	return

   }

   tmpl.Execute(w, nil)

}

func asciiArt(w http.ResponseWriter, r *http.Request) {
	if r .Method != http.MethodPost {
		http.Error(w, "Method not allowed", 400)
		return
	}


texte := r .FormValue("text")
banniere := r .FormValue("banner")

if texte == "" || banniere == "" {
 http.Error(w, "Bad request", 400)
 return
}

if banniere != "standard" && banniere != "shadow" && banniere != "thinkertoy" {
	http.Error(w, "Bad request", 400)
	return
}
contenu, err := os.ReadFile(banniere + ".txt")
if err != nil {
	http.Error(w, "Banner not found", 404)
	return
}

contenuTexte := strings.ReplaceAll(string(contenu), "\r\n", "\n")
lignesFichier := strings.Split(contenuTexte, "\n")
texte = strings.ReplaceAll(texte, "\r\n", "\n")
lignesInput := strings.Split(texte, "\n")

resultat := ""
for _, ligne := range lignesInput {
	if ligne == "" {
		resultat += "\n"
		continue
	}
	resultat += affichageLigne(ligne, lignesFichier)

}

tmpl, err := template.ParseFiles("templates/index.html")
if err != nil {
	http.Error(w, "Template not found", 500)
	return
}

data := PageData{Resultat: resultat}
tmpl.Execute(w, data)

}

func affichageLigne(mot string, lignesFichier []string) string {
	resultat := ""
	for i := 0; i < 8; i++ {
		rangee := ""
		for _, car := range mot {
			position := (int(car)-32)*9 + 1
			rangee += lignesFichier[position+i]
		}
		resultat += rangee + "\n"
	}
	return resultat
}