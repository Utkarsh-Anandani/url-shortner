package helpers

import (
	"os"
	"strings"
	"github.com/asaskevich/govalidator"
)

func EnforceHTTP(url string) string {
	if url[:4] != "http" {
		return "http://" + url
	}
	return url
}

func ValidateURL(url string) bool {
	if !govalidator.IsURL(url) {
		return false
	}
	
	if url == os.Getenv("DOMAIN") {
		return false
	}
	
	newURL := strings.Replace(url, "http://", "", 1)
	newURL = strings.Replace(newURL, "https://", "", 1)
	newURL = strings.Replace(newURL, "www.", "", 1)
	newURL = strings.Split(newURL, "/")[0]

	if newURL == os.Getenv("DOMAIN") {
		return false
	}

	return true
}