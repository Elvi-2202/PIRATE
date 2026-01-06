package main

import (
	"flag"
	"fmt"
	"MyGeneratorPrime/csvparser"
	"MyGeneratorPrime/pdf"
	"MyGeneratorPrime/pirate"
)

func main() {
	modeFile := flag.Bool("file", false, "")
	modeCli := flag.Bool("cli", false, "")

	pathPtr := flag.String("path", "", "")
	namePtr := flag.String("name", "LUFFY", "")
	primePtr := flag.String("prime", "3,000,000,000", "")
	imgPtr := flag.String("img", "luffy.jpg", "")
	outPtr := flag.String("out", ".", "")

	flag.Parse()

	saver, err := pdf.New(*outPtr)
	if err != nil {
		fmt.Println("Erreur dossier de sortie :", err)
		return
	}

	if *modeFile {
		if *pathPtr == "" {
			fmt.Println("Erreur: -path requis")
			return
		}

		pirates, err := csvparser.Parse(*pathPtr)
		if err != nil {
			fmt.Println("Erreur CSV:", err)
			return
		}

		for _, p := range pirates {
			err = saver.Save(p)
			if err != nil {
				fmt.Printf("Erreur pour %s: %v\n", p.Name, err)
			} else {
				fmt.Printf("PDF généré pour: %s\n", p.Name)
			}
		}

	} else if *modeCli {
		p, err := pirate.New(*namePtr, *primePtr, *imgPtr)
		if err != nil {
			fmt.Println("Erreur de validation :", err)
			return
		}

		err = saver.Save(p)
		if err != nil {
			fmt.Println("Erreur lors de la création du PDF :", err)
			return
		}

		fmt.Println("Succès !")
		fmt.Println("name:", p.Name)
		fmt.Println("prime:", p.Prime)
		fmt.Println("PDF généré avec succès dans :", *outPtr)
	} else {
		fmt.Println("Usage: -file -path <csv> OU -cli -name <nom> -prime <prime> -img <img>")
	}
}