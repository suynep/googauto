package tests

import (
	"fmt"

	"github.com/suyash-vrit/GoogleMapsInfo/utils"
)

func TestParseCitiesFile() {

	filepath := "./aus_cities" // dummy, requires contextualization

	fmt.Printf("%#v", utils.ParseCitiesFile(filepath))
}

func TestGetPlaces() {
	city := "Baltimore, Maryland"

	fmt.Printf("\n%s\n", utils.GetPlaces(city))
}
