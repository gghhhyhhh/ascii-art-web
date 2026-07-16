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
	// Définit les routes du serveur
	http.HandleFunc("/", accueil)
	http.HandleFunc("/ascii-art", asciiArt)

	http.ListenAndServe(":8080", nil)
}

// mets l'URL pour afficher la page
func accueil(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "Template not found", 404)
		return
	}

	//parcours le dossier templates pour afficher le dossier 
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template not found", 404)
		return
	}

	tmpl.Execute(w, nil)
}

func asciiArt(w http.ResponseWriter, r *http.Request) {
	// Accepte uniquement les requêtes POST du formulaire
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 400)
		return
	}

	// Récupère le texte et la bannière choisie par l'utilisateur
	texte := r.FormValue("text")
	banniere := r.FormValue("banner")

	// Vérifie que l'utilisateur a bien rempli les champs
	if texte == "" || banniere == "" {
		http.Error(w, "Bad request", 400)
		return
	}

	// Vérifie que la bannière correspond à un fichier existant
	if banniere != "standard" && banniere != "shadow" && banniere != "thinkertoy" {
		http.Error(w, "Bad request", 400)
		return
	}

	// Lit le fichier contenant les caractères ASCII
	contenu, err := os.ReadFile(banniere + ".txt")
	if err != nil {
		http.Error(w, "Banner not found", 404)
		return
	}

	// Transforme le contenu du fichier en tableau de lignes
	contenuTexte := strings.ReplaceAll(string(contenu), "\r\n", "\n")
	lignesFichier := strings.Split(contenuTexte, "\n")

	// Sépare le texte entré par l'utilisateur en plusieurs lignes
	texte = strings.ReplaceAll(texte, "\r\n", "\n")
	lignesInput := strings.Split(texte, "\n")

	resultat := ""

	// Génère l'ASCII art pour chaque ligne du texte
	for _, ligne := range lignesInput {

		// Gère les retours à la ligne dans le texte
		if ligne == "" {
			resultat += "\n"
			continue
		}

		// Convertit la ligne en caractères ASCII
		resultat += affichageLigne(ligne, lignesFichier)
	}

	// Recharge le template avec le résultat affiché
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template not found", 500)
		return
	}

	// Envoie le résultat au fichier HTML
	data := PageData{Resultat: resultat}
	tmpl.Execute(w, data)
}

func affichageLigne(mot string, lignesFichier []string) string {
	resultat := ""

	// Chaque caractère ASCII possède 8 lignes de hauteur
	for i := 0; i < 8; i++ {
		rangee := ""

		// Parcourt chaque caractère du texte donné
		for _, car := range mot {

			// Trouve l'emplacement du caractère dans le fichier bannière
			position := (int(car)-32)*9 + 1

			// Ajoute la ligne correspondante du caractère
			rangee += lignesFichier[position+i]
		}

		resultat += rangee + "\n"
	}

	return resultat
}
