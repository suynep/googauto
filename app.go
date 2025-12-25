package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/suyash-vrit/GoogleMapsInfo/tests"
	"github.com/suyash-vrit/GoogleMapsInfo/ui"
	"github.com/suyash-vrit/GoogleMapsInfo/utils"
)

const TEST bool = false

func main() {
	// utils.ParseResponseJson(utils.DummyData)

	allFlags := utils.FLAGS

	flag.Parse()

	search := *allFlags["search"]

	if !TEST {
		if *allFlags["cities"] != "" {
			cities := utils.ParseCitiesFile(*allFlags["cities"])
			for _, city := range cities {
				*allFlags["search"] = fmt.Sprintf("%s %s", search, city)
				ui.DisplayStylisticOp(*allFlags["search"], "")
				websitesPath := utils.GetPlaces(city)
				fmt.Printf("%s", websitesPath)

				time.Sleep(2 * time.Second)
				// ui.Main()

				// exe, err := os.Executable()
				// if err != nil {
				// 	log.Fatal(err)
				// }
				// projectRoot := filepath.Dir(exe)

				runner := NewScraperRunner()

				if err := EnsureContactScraperPy(runner.ProjectRoot); err != nil {
					log.Fatalf("Failed to prepare contactscraper-py: %v", err)
				}

				err := runner.RunScraper(
					"--file", fmt.Sprintf("%s", filepath.Join("..", "Websites", fmt.Sprintf("%s.txt", websitesPath))),
					"--log",
				)

				if err != nil {
					log.Fatalf("Scraper failed: %v", err)
				}

				fmt.Println("Scraper completed successfully!")
			}
		} else {

			websitesPath := utils.GetPlaces("")
			fmt.Printf("%s", websitesPath)

			time.Sleep(2 * time.Second)
			// ui.Main()

			// exe, err := os.Executable()
			// if err != nil {
			// 	log.Fatal(err)
			// }
			// projectRoot := filepath.Dir(exe)

			runner := NewScraperRunner()

			if err := EnsureContactScraperPy(runner.ProjectRoot); err != nil {
				log.Fatalf("Failed to prepare contactscraper-py: %v", err)
			}

			err := runner.RunScraper(
				"--file", fmt.Sprintf("%s", filepath.Join("..", "Websites", fmt.Sprintf("%s.txt", websitesPath))),
				"--log",
			)
			if err != nil {
				log.Fatalf("Scraper failed: %v", err)
			}

			fmt.Println("Scraper completed successfully!")
		}
	} else {
		// tests.TestParseCitiesFile()
		tests.TestGetPlaces()
	}
}
