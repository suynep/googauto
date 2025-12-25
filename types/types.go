package types

type PlacesResponse struct {
	Places    []Place `json:"places,omitempty"`
	PageToken string  `json:"nextPageToken,omitempty"`
}

type Place struct {
	Id                  string `json:"id,omitempty"`
	WebsiteUri          string `json:"websiteUri,omitempty"`
	NationalPhoneNumber string `json:"nationalPhoneNumber,omitempty"`
	DisplayName         struct {
		Text         string `json:"text,omitempty"`
		LanguageCode string `json:"languageCode,omitempty"`
	} `json:"displayName"`
}
