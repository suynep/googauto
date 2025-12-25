package utils

import "flag"

func GetFlags() map[string]*string {

	// !priority: Create a Search Term Flag; would allow for a streamlined data testing mecha
	// I won't be delving much into the realm of Generic (Type-Agnostic) Data Structures; will stick to creating a map of str:str (or any, with a circumambulance around strings, basically)

	var flags map[string]*string = make(map[string]*string)

	var searchFlag *string = flag.String("search", "", "Keywords to search for in Google's Places API")
	var numberFlag *string = flag.String("number", "", "Number of Results to show")
	var citiesFileFlag *string = flag.String("cities", "", "File containing a new-line separated list of cities to scrape for")

	flags["search"] = searchFlag
	flags["number"] = numberFlag
	flags["cities"] = citiesFileFlag

	return flags
}
