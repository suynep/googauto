package utils

import (
	"bufio"
	"encoding/json"
	"os"

	"github.com/suyash-vrit/GoogleMapsInfo/types"
)

// for testing purposes; don't want to make an API fkn request every fkn time :)
var DummyData string = `{
  "places": [
    {
      "nationalPhoneNumber": "980-2315591",
      "displayName": {
        "text": "Wizonbiz - Best Digital Marketing Agency in Nepal",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "981-0796743",
      "displayName": {
        "text": "Infinity Digital Agency",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "980-6965455",
      "displayName": {
        "text": "Trilogy Digital Media",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "984-2341367",
      "displayName": {
        "text": "Prajwal Karki - Digital Marketing & SEO Expert In Nepal",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "980-1184971",
      "displayName": {
        "text": "Adbhud Marketing",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "980-8042707",
      "displayName": {
        "text": "Sharda Production",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "980-1848769",
      "displayName": {
        "text": "Plus Point Solution - Digital Marketing Company In Nepal",
        "languageCode": "en"
      }
    },
    {
      "displayName": {
        "text": "IJD",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "986-3992047",
      "displayName": {
        "text": "Digital Terai",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "980-2349637",
      "displayName": {
        "text": "Chaitanya Design",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "01-4576397",
      "displayName": {
        "text": "Aastha Advertising Agency",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "01-5338338",
      "displayName": {
        "text": "Kritya Hub",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "982-3364817",
      "displayName": {
        "text": "Cherie Digital Tech Pvt. Ltd",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "981-8097976",
      "displayName": {
        "text": "eLance Digital Media - Digital Marketing Company In Nepal",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "980-2344244",
      "displayName": {
        "text": "Biz Ad Cart",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "980-2346555",
      "displayName": {
        "text": "Gripas Marketing - Complete Digital Marketing Agency in Kathmandu",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "980-1136041",
      "displayName": {
        "text": "ACT360 Digital Marketing",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "985-1189233",
      "displayName": {
        "text": "Gurkha Technology",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "01-4536465",
      "displayName": {
        "text": "Advertising Nepal Pvt. Ltd.",
        "languageCode": "en"
      }
    },
    {
      "nationalPhoneNumber": "01-5268490",
      "displayName": {
        "text": "Marching Ants | Best Digital Marketing Agency in Nepal",
        "languageCode": "en"
      }
    }
  ]
}
`

func ParseResponseJson(data string) types.PlacesResponse {
	var PlacesResp types.PlacesResponse
	err := json.Unmarshal([]byte(data), &PlacesResp)
	Check(err)

	return PlacesResp
}

func ParseCitiesFile(filepath string) []string {
	cities := make([]string, 0)

	file, err := os.Open(filepath)

	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		cities = append(cities, scanner.Text())
	}

	return cities
}
