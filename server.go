package project04loganb73

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strings"
)

type resultStruct struct {
	PageTitle string
	URL       string
}

func RunServer(myIndex Index) {

	//serve robots.txt
	http.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "top10/robots.txt")
	})

	//set up handler for directory top10
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		rawRequest := r.RequestURI
		unescapedRequest, err := url.PathUnescape(rawRequest)
		if err != nil {
			fmt.Printf("error in PathUnescape: %s\n", err.Error())
		}
		fmt.Printf("request: %s\n", unescapedRequest)
		if strings.Contains(unescapedRequest, "top10") {
			http.ServeFile(w, r, "."+unescapedRequest)
		}

	})

	//setup search engine handler
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) { //term request form
		fmt.Printf("request: %s\n", r.RequestURI)
		http.ServeFile(w, r, "search.html")
	})
	http.HandleFunc("/results", func(w http.ResponseWriter, r *http.Request) { //results of search
		fmt.Printf("got to results\n")

		parsedUri, err := url.ParseRequestURI(r.RequestURI)
		if err != nil {
			fmt.Printf("error in results handler\n")
		}
		fmt.Printf("%s\n", parsedUri)
		parsedQuery, err := url.ParseQuery(parsedUri.RawQuery)
		if err != nil {
			fmt.Printf("error in query parser\n")
		}
		searchTerm := parsedQuery.Get("searchBar")
		searchTerm, err = Stem(searchTerm)
		if err != nil {
			fmt.Printf("error stemming searchTerm\n")
		}
		hits := myIndex.Search(searchTerm)
		t, err := template.ParseFiles("./top10/resultsTemplate.html")
		if err != nil {
			fmt.Printf("error parsing template: %s\n", err.Error())
		}
		results := []resultStruct{}
		for _, hit := range hits {
			hitStruct := resultStruct{hit.url, hit.url}
			results = append(results, hitStruct)
		}
		t.Execute(w, results)
	})

	s := &http.Server{
		Addr: ":3030",
	}
	go s.ListenAndServe()
}
