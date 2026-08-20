package project04loganb73

import (
	"fmt"
	"net/url"
)

func CleanHref(host, href string) string {

	parsedUrl, err := url.Parse(href)

	if err != nil { //error checking on url.Parse
		fmt.Printf("error parsing href %s\n", href)
		return ""
	}

	if parsedUrl.Scheme == "" { //add scheme if necessary
		parsedUrl.Scheme = "https"
	}
	if parsedUrl.Host == "" { //add host if necessary
		parsedUrl.Host = host
	}

	return parsedUrl.String()
}
