package project04loganb73

import (
	"database/sql"
	"sync"
)

// pipe containers
type downloadContainer struct {
	returnCode int
	rawHtml    []byte
	rootUrl    string
}

// methods defined in invertedIndex.go
type invertedIndex struct {
	ii         map[string]map[string]int //[stem][url]appearences
	corpusInfo map[string]docInfo        //[url]docInfo
}

// methods defined in dbIndex.go
type dbIndex struct {
	conn *sql.DB
	mu   sync.Mutex
}

type docInfo struct {
	wordCount                int
	currentSearchTerm        string
	appearencesOfCurrentTerm int
	TfIdf                    float64
	url                      string
}
type docInfoSlice []docInfo

type robotRules struct {
	UserAgent  string
	Disallows  map[string]struct{}
	CrawlDelay int
}

// type invertedIndex and dbIndex implement this interface
type Index interface {
	Search(searchTerm string) docInfoSlice
	GetDocInfo(url string) docInfo
	SetDocInfo(currentUrl string, currentDocInfo docInfo) error
	ProcessPage(currentUrl string, wordsToIndex map[string]int) error
	CheckDbSize() int
}

// sort interface functions
func (corpusInfo docInfoSlice) Len() int {
	return len(corpusInfo)
}

func (corpusInfo docInfoSlice) Less(i, j int) bool {
	return corpusInfo[i].TfIdf > corpusInfo[j].TfIdf
}

func (corpusInfo docInfoSlice) Swap(i, j int) {
	corpusInfo[i], corpusInfo[j] = corpusInfo[j], corpusInfo[i]
}
