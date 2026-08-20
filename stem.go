package project04loganb73

import (
	"fmt"

	"github.com/kljensen/snowball"
)

func Stem(wordToStem string) (stemmedWord string, err error) {

	stemmedWord, err = snowball.Stem(wordToStem, "english", true)
	if err != nil {
		fmt.Printf("error stemming %s\n", wordToStem)
		return wordToStem, err
	}

	return stemmedWord, err
}
