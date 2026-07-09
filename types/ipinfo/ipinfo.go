package ipinfo

import (
	"fmt"
	"log"
	"strconv"
	"strings"
)

// Reponse - encodes such JSON into a struct:
//
//	{
//	  "ip": "178.255.93.241",
//	  "hostname": "e6-1qr.bana.io",
//	  "city": "London",
//	  "region": "England",
//	  "country": "GB",
//	  "loc": "51.5085,-0.1257",
//	  "org": "AS201838 Community Fibre Limited",
//	  "postal": "WC2N",
//	  "timezone": "Europe/London",
//	  "readme": "https://ipinfo.io/missingauth"
//	}
type Response struct {
	Ip       string `json:"ip,omitempty"`
	Hostname string `json:"hostname,omitempty"`
	City     string `json:"city,omitempty"`
	Region   string `json:"region,omitempty"`
	Country  string `json:"country,omitempty"`
	Loc      string `json:"loc,omitempty"`
	Org      string `json:"org,omitempty"`
	Postal   string `json:"postal,omitempty"`
	Timezone string `json:"timezone,omitempty"`
	Readme   string `json:"readme,omitempty"`
}

// Latitude - returns the latitude from the `loc` field, which is a string of the form "latitude,longitude".
// Example: `"loc": "51.5085,-0.1257"`.
func (r *Response) Latitude() float64 {
	coords := strings.Split(r.Loc, ",")
	if len(coords) != 2 {
		log.Fatal(fmt.Errorf("invalid loc format: %s", r.Loc))
	}
	latitude, err := strconv.ParseFloat(coords[0], 64)
	if err != nil {
		log.Fatal(fmt.Errorf("invalid latitude format: %s", coords[0]))
	}
	return latitude
}

// Longitude - returns the longitude from the `loc` field, which is a string of the form "latitude,longitude".
// Example: `"loc": "51.5085,-0.1257"`.
func (r *Response) Longitude() float64 {
	coords := strings.Split(r.Loc, ",")
	if len(coords) != 2 {
		log.Fatal(fmt.Errorf("invalid loc format: %s", r.Loc))
	}
	longitude, err := strconv.ParseFloat(coords[1], 64)
	if err != nil {
		log.Fatal(fmt.Errorf("invalid longitude format: %s", coords[1]))
	}
	return longitude
}
