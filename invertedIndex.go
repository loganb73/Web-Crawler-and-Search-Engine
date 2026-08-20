package project04loganb73

import (
	"fmt"
	"sort"
)

func (myIndex *invertedIndex) Search(searchTerm string) (hits docInfoSlice) {
	//only return hits if search term was found in corpus
	results, existsInCorpus := myIndex.ii[searchTerm]
	if !existsInCorpus {
		return nil
	}

	//loop over appearences and fill docInfoStruct
	for url, appearences := range results {
		fmt.Printf("%s found %d times in %s\n", searchTerm, myIndex.ii[searchTerm][url], url)
		currentDocInfo := myIndex.corpusInfo[url]
		currentDocInfo.currentSearchTerm = searchTerm
		currentDocInfo.TfIdf = TfIdf(appearences, myIndex.corpusInfo[url].wordCount, len(myIndex.ii[searchTerm]))
		currentDocInfo.url = url
		currentDocInfo.appearencesOfCurrentTerm = appearences
		myIndex.corpusInfo[url] = currentDocInfo
		hits = append(hits, currentDocInfo)
	}
	sort.Sort(hits)
	return hits
}

func (myIndex *invertedIndex) AddToIndex(url string, stems []string) error {
	return nil
}

func (myIndex *invertedIndex) ProcessPage(currentUrl string, wordsToIndex map[string]int) error {

	for stemmedWord, appearences := range wordsToIndex {

		_, exists := myIndex.ii[stemmedWord]
		if !exists {
			myIndex.ii[stemmedWord] = make(map[string]int)
			myIndex.ii[stemmedWord][currentUrl] = appearences
		} else {
			myIndex.ii[stemmedWord][currentUrl] += appearences
		}
	}

	return nil
}

func (myIndex *invertedIndex) GetDocInfo(url string) docInfo {
	_, exists := myIndex.corpusInfo[url]
	if !exists {
		return docInfo{wordCount: 0, url: url}
	}
	return myIndex.corpusInfo[url]
}

func (myIndex *invertedIndex) SetDocInfo(currentUrl string, currentDocInfo docInfo) error {
	myIndex.corpusInfo[currentUrl] = currentDocInfo
	return nil
}

func NewInvertedIndex() Index {
	emptyInvertedIndex := make(map[string]map[string]int)
	emptyCorpusInfo := make(map[string]docInfo)
	myIndex := invertedIndex{ii: emptyInvertedIndex, corpusInfo: emptyCorpusInfo}
	return &myIndex
}

func (myIndex *invertedIndex) CheckDbSize() int {
	return 0
}
