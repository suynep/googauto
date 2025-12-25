package fileio

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"

	"github.com/suyash-vrit/GoogleMapsInfo/types"
	"github.com/suyash-vrit/GoogleMapsInfo/ui"

	"github.com/google/uuid"
)

var JSON_DIR_PATH string = filepath.Join(".", "FetchedJSON")
var CSV_DIR_PATH string = filepath.Join(".", "FetchedCSV")
var WEB_DIR_PATH string = filepath.Join(".", "Websites")

func Check(e error) {
	if e != nil {
		panic(e)
	}
}

func WriteToJSON(path, data string) {
	_, err := os.Stat(JSON_DIR_PATH)
	if os.IsNotExist(err) {
		fmt.Printf("Directory %s doesn't exist. Creating...\n", JSON_DIR_PATH)
		err := os.Mkdir(JSON_DIR_PATH, 0755)
		Check(err)
	} else if err != nil {
		fmt.Printf("Error reading Directory stats")
	}

	path = fmt.Sprintf("%s-%s", path, uuid.NewString())

	FILE := filepath.Join(JSON_DIR_PATH, fmt.Sprintf("%s.json", path))

	err = os.WriteFile(FILE, []byte(data), 0644)
	Check(err)

	ui.DisplayStylisticOp(fmt.Sprintf("JSON file saved at: %s", FILE), ui.LightPink)
}

func WriteToCSV(path string, places []types.Place) {
	_, err := os.Stat(CSV_DIR_PATH)
	if os.IsNotExist(err) {
		fmt.Printf("Directory %s doesn't exist. Creating...\n", CSV_DIR_PATH)
		err := os.Mkdir(CSV_DIR_PATH, 0755)
		Check(err)
	} else if err != nil {
		fmt.Printf("Error reading Directory stats")
	}

	path = fmt.Sprintf("%s-%s", path, uuid.NewString())

	FILE := filepath.Join(CSV_DIR_PATH, fmt.Sprintf("%s.csv", path))

	file, err := os.Create(FILE)

	Check(err)

	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{"name", "phone", "website"}

	writer.Write(header)

	for _, p := range places {
		writer.Write([]string{
			p.DisplayName.Text,
			p.NationalPhoneNumber,
			p.WebsiteUri,
		})
	}

	ui.DisplayStylisticOp(fmt.Sprintf("CSV file saved at: %s", FILE), ui.LightPink)

}

func WriteOnlyWebsites(path string, places []types.Place) string {
	_, err := os.Stat(WEB_DIR_PATH)
	if os.IsNotExist(err) {
		fmt.Printf("Directory %s doesn't exist. Creating...\n", WEB_DIR_PATH)
		err := os.Mkdir(WEB_DIR_PATH, 0755)
		Check(err)
	} else if err != nil {
		fmt.Printf("Error reading Directory stats")
	}

	path = fmt.Sprintf("%s-%s", path, uuid.NewString())

	FILE := filepath.Join(WEB_DIR_PATH, fmt.Sprintf("%s.txt", path))

	file, err := os.Create(FILE)

	Check(err)

	defer file.Close()

	b := ""

	for d := range places {
		b += fmt.Sprintf("%s\n", places[d].WebsiteUri)
	}

	os.WriteFile(FILE, []byte(b), 0644)

	return path
}
