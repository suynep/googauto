package utils

import (
	"bytes"
	"encoding/json"
	_ "flag"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/suyash-vrit/GoogleMapsInfo/fileio"
	"github.com/suyash-vrit/GoogleMapsInfo/types"
	"github.com/suyash-vrit/GoogleMapsInfo/ui"
)

var DOTENV_FILEPATH string = filepath.Join(".", ".env")
var FLAGS map[string]*string = GetFlags()
var RETRIES = 60 // for fetching n(results) > 60 (not the best way, but the only way that struck me)
var ENVS = getEnv(DOTENV_FILEPATH)
var GoogleApiKeyInject = "" // --!!--

// 👇️👇️ was done for injecting API key to the binary; NOT A GOOD IDEA!! 😭
func getEnv(path string) map[string]string {
	envs, _ := godotenv.Read(DOTENV_FILEPATH)

	if envs["GOOGLE_API_KEY"] == "" {
		envs["GOOGLE_API_KEY"] = GoogleApiKeyInject
	}

	return envs
}

// 👆️👆️

func Check(e error) {
	if e != nil {
		panic(e)
	}
}

func GetPage(isNextPage bool, pageToken string) types.PlacesResponse { // circuit-breakers/makers for flow-control
	var jsonBody []byte
	if isNextPage {
		jsonBody = []byte(fmt.Sprintf(`{
			"textQuery": "%s",
			"pageToken": "%s"
		}`, *FLAGS["search"], pageToken))
	} else {
		jsonBody = []byte(fmt.Sprintf(`{
			"textQuery": "%s"
		}`, *FLAGS["search"]))
	}

	req, err := http.NewRequest("POST", "https://places.googleapis.com/v1/places:searchText", bytes.NewBuffer(jsonBody))

	Check(err)

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Goog-Api-Key", ENVS["GOOGLE_API_KEY"])
	req.Header.Set("X-Goog-FieldMask", "places.id,places.displayName,places.nationalPhoneNumber,next_page_token,places.websiteUri")

	// create the http client
	client := &http.Client{}
	resp, err := client.Do(req)

	Check(err)

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)

	Check(err)

	places := ParseResponseJson(string(body))
	return places
}

// main loop
func GetPlaces(city string) string {
	// flag.Parse()

	fetchedCount := 0
	current := make([]types.Place, 0)

	if ENVS["GOOGLE_API_KEY"] == "" && GoogleApiKeyInject == "" {
		ui.GetKeyInput(&ENVS)
	}

	isNextPage := true
	pageToken := ""

	// ---------Flag Set Mecha----------
	if *FLAGS["search"] == "" {
		ui.GetSearchInput(&FLAGS)
		*FLAGS["search"] = fmt.Sprintf("%s %s", *FLAGS["search"], city)
	}

	if *FLAGS["number"] == "" {
		ui.GetNumberInput(&FLAGS)
	}
	// ---------------------------------

	number, err := strconv.Atoi(*FLAGS["number"]) // number = 60 is the default
	Check(err)

	for fetchedCount < number && RETRIES > -1 {
		placesResponse := GetPage(isNextPage, pageToken)
		current = RemoveDuplicates(current, placesResponse.Places)
		fetchedCount = len(current)
		ui.DisplayStylisticOp(fmt.Sprintf("Results count: %d\n", fetchedCount), "")

		if placesResponse.PageToken != "" {
			isNextPage = true
			pageToken = placesResponse.PageToken
		} else {
			isNextPage = false
		}
	}

	jsonDataForWrite, err := json.MarshalIndent(current, "", "  ")
	Check(err)
	search := *FLAGS["search"]
	fileio.WriteToJSON(search, fmt.Sprintf("%v", string(jsonDataForWrite)))
	fileio.WriteToCSV(search, current)

	websites := fileio.WriteOnlyWebsites(search, current)

	// var quitConfirmation rune
	// ui.DisplayStylisticOp("\n\nEnter `q` to quit: ", ui.Red)
	// fmt.Scan(&quitConfirmation)

	// if quitConfirmation == rune('q') {
	// 	os.Exit(0)
	// }

	return websites
}

func RemoveDuplicates(current []types.Place, newData []types.Place) []types.Place {
	seen := make(map[string]bool)
	result := make([]types.Place, 0, len(current)+len(newData))

	// add all existing places
	for _, p := range current {
		if !seen[p.Id] {
			seen[p.Id] = true
			result = append(result, p)
		}
	}

	// add new places that we haven't seen yet
	for _, p := range newData {
		if !seen[p.Id] {
			seen[p.Id] = true
			result = append(result, p)
		}
	}

	if slices.Equal(result, current) {
		RETRIES -= 1
	}

	return result
}
