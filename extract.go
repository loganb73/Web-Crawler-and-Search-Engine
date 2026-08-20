package project04loganb73

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func Extract(rawHTML string) (words []string, hrefs []string) {

	//parse returns the root node of the html tree
	root, err := html.Parse(strings.NewReader(rawHTML))
	if err != nil {
		fmt.Printf("error parsing html: %s\n", err.Error())
	}

	//traverse tree built by parser
	for n := range root.Descendants() {
		//href processing
		if n.Type == html.ElementNode && n.DataAtom == atom.A { //elements that might contain hrefs
			for _, a := range n.Attr { //add to hrefs slice when target is found THESE ARE NOT CLEANED URLS YET JUST THE RAW REFERENCE
				if a.Key == "href" {
					//fmt.Println(a.Val)
					hrefs = append(hrefs, a.Val)
					break
				}
			}
		}

		//word processing
		if n.Type == html.TextNode { //text contained here for words slice

			isStyle := false
			//loop over n.Attr to see if it's style information
			if n.Parent.Data == "style" {
				isStyle = true
			}

			//only process if it's not style information
			if !isStyle {
				splitString := strings.FieldsFunc(n.Data, func(c rune) bool {
					return (!unicode.IsLetter(c) && !unicode.IsNumber(c)) //splits if char is anything BUT a letter or number
				})

				//loop over the array of words returned by FieldsFunc and add them to full words slice
				words = append(words, splitString...)
			}
		}
	}

	return words, hrefs
}

func PipeExtract(rawHtml string, downloadChan chan string, wordsChan, hrefsChan chan string) {

	//parse returns the root node of the html tree
	root, err := html.Parse(strings.NewReader(rawHtml))
	if err != nil {
		fmt.Printf("error parsing html: %s\n", err.Error())
	}

	//traverse tree built by parser
	for n := range root.Descendants() {
		//href processing
		if n.Type == html.ElementNode && n.DataAtom == atom.A { //elements that might contain hrefs
			for _, a := range n.Attr { //add to hrefs slice when target is found THESE ARE NOT CLEANED URLS YET JUST THE RAW REFERENCE
				if a.Key == "href" {
					hrefsChan <- a.Val
					break
				}
			}
		}

		//word processing
		if n.Type == html.TextNode { //text contained here for words slice

			isStyle := false
			//loop over n.Attr to see if it's style information
			if n.Parent.Data == "style" {
				isStyle = true
			}

			//only process if it's not style information
			if !isStyle {
				splitString := strings.FieldsFunc(n.Data, func(c rune) bool {
					return (!unicode.IsLetter(c) && !unicode.IsNumber(c)) //splits if char is anything BUT a letter or number
				})

				//loop over the array of words returned by FieldsFunc and write them to words channel
				for _, word := range splitString {
					wordsChan <- word
				}
			}
		}
	}
}
