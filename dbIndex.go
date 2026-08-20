package project04loganb73

import (
	"database/sql"
	"fmt"
	"sort"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func (myDb *dbIndex) Search(searchTerm string) (hits docInfoSlice) {

	//get wordId for full query
	rows, err := myDb.conn.Query(`SELECT (ID) FROM words WHERE stem = ?`, searchTerm)
	if err != nil {
		fmt.Printf("error retrieving wordId: %s\n", err.Error())
	}
	var wordId int
	for rows.Next() {
		err = rows.Scan(&wordId)
		if err != nil {
			fmt.Printf("error scanning rows in wordId query: %s\n", err.Error())
		}
	}

	//get document frequency (df)
	rows, err = myDb.conn.Query(`SELECT COUNT(*) FROM freqs WHERE wordId = ?`, wordId)
	if err != nil {
		fmt.Printf("error getting doc count in search: %s\n", err.Error())
	}
	var df int
	for rows.Next() {
		err = rows.Scan(&df)
		if err != nil {
			fmt.Printf("error scanning row for df: %s\n", err.Error())
		}
	}

	//get all urls word was found in
	rows, err = myDb.conn.Query(`SELECT urlId, count FROM freqs WHERE wordId = ?`, wordId)
	if err != nil {
		fmt.Printf("error retrieving (urlId, count) in search: %s\n", err.Error())
	}

	//loop over rows returned and fill docInfo
	for rows.Next() {
		currentDocInfo := docInfo{}
		var currentUrlId int
		err = rows.Scan(&currentUrlId, &currentDocInfo.appearencesOfCurrentTerm)
		if err != nil {
			fmt.Printf("error scanning rows in wordId query: %s\n", err.Error())
		}

		//get total words in doc and url string
		docRow := myDb.conn.QueryRow(`SELECT url, wordCount FROM docs WHERE ID = ?`, currentUrlId)
		err = docRow.Scan(&currentDocInfo.url, &currentDocInfo.wordCount)
		if err != nil {
			fmt.Printf("error getting url and wordCount: %s\n", err.Error())
		}
		//calculate tfidf
		currentDocInfo.TfIdf = TfIdf(currentDocInfo.appearencesOfCurrentTerm, currentDocInfo.wordCount, df)
		//append currentDocInfo to hits
		hits = append(hits, currentDocInfo)
	}
	sort.Sort(hits)
	return hits
}

func (myDb *dbIndex) ProcessPage(currentUrl string, wordsToIndex map[string]int) error {

	//startTime := time.Now()
	//fmt.Printf("processing %s\n", currentUrl)

	myDb.conn.Exec(`BEGIN TRANSACTION;`)

	for stemmedWord, appearences := range wordsToIndex {

		//vars to scan results of queries into
		var urlId int
		wordId := -1

		//check if word is already in words
		row := myDb.conn.QueryRow(`SELECT ID FROM words WHERE stem = ?`, stemmedWord)
		row.Scan(&wordId)

		if wordId != -1 { //if word already exists in index
			//get ID of url
			row = myDb.conn.QueryRow(`SELECT ID FROM docs WHERE url = ?`, currentUrl)
			row.Scan(&urlId)
		} else { //if word does NOT exist in index yet
			//insert word into words
			_, err := myDb.conn.Exec(`INSERT INTO words(stem) VALUES (?)`, stemmedWord)
			if err != nil {
				fmt.Printf("error inserting stem into words db: %s\n", err.Error())
			}
			//get ID of word
			row := myDb.conn.QueryRow(`SELECT ID FROM words WHERE stem = ?`, stemmedWord)
			row.Scan(&wordId)

			//get ID of url
			row = myDb.conn.QueryRow(`SELECT ID FROM docs WHERE url = ?`, currentUrl)
			row.Scan(&urlId)
		}

		//add info for rest of tables
		_, err := myDb.conn.Exec(`INSERT INTO freqs(wordId, urlId, count) VALUES (?, ?, ?)`, wordId, urlId, appearences)
		if err != nil {
			fmt.Printf("error inserting many vals into db, wordId=%d, urlId=%d: %s\n", wordId, urlId, err.Error())
		}
	}
	//wait for database to get unlocked
	for {
		_, err := myDb.conn.Exec(`COMMIT;`)
		if err == nil {
			break
		} else {
			fmt.Printf("error committing to db: %s\n", err.Error())
			time.Sleep(100 * time.Millisecond)
		}
	}
	//myDb.conn.Exec(`COMMIT;`)

	//endTime := time.Now()
	//fmt.Printf("finished processing after %d seconds\n", endTime.Sub(startTime))
	return nil
}

func (myDb *dbIndex) GetDocInfo(url string) docInfo {
	return docInfo{}
}

func (myDb *dbIndex) SetDocInfo(currentUrl string, currentDocInfo docInfo) error {
	_, err := myDb.conn.Exec(`INSERT INTO docs(url, wordCount) VALUES(?, ?);`, currentUrl, currentDocInfo.wordCount)
	if err != nil {
		fmt.Printf("error inserting doc info: %s\n", err.Error())
		return err
	}
	return nil
}

func NewDbIndex(resetMem bool) Index {
	//connect to db
	configuredConn, err := sql.Open("sqlite3", "./p03.db")
	if err != nil {
		fmt.Printf("error connecting to db: %s\n", err.Error())
	}

	//pass in true to clear database
	var configString string
	if resetMem {
		configString = `PRAGMA foreign_keys = OFF;
		DELETE FROM freqs;
		DELETE FROM docs;
		DELETE FROM words;
		PRAGMA foreign_keys = ON;
		PRAGMA synchronous = OFF;
		PRAGMA journal_mode = MEMORY;`
	} else {
		configString = `PRAGMA foreign_keys = OFF;
		PRAGMA foreign_keys = ON
		PRAGMA synchronous = OFF;
		PRAGMA journal_mode = MEMORY;;
		`
	}

	_, err = configuredConn.Exec(configString)
	if err != nil {
		fmt.Printf("error turning foreign keys on: %s\n", err.Error())
	}

	myDb := dbIndex{conn: configuredConn}
	return &myDb
}

func (myDb *dbIndex) CheckDbSize() (docsLen int) {
	queryString := `SELECT COUNT(*) FROM docs`
	myDb.mu.Lock()
	rows, err := myDb.conn.Query(queryString)
	if err != nil {
		fmt.Printf("error getting size of docs table: %s\n", err.Error())
		return -1
	}
	myDb.mu.Unlock()
	var docs int
	for rows.Next() {
		err = rows.Scan(&docs)
		if err != nil {
			fmt.Printf("error scanning row for docs table size: %s\n", err.Error())
		}
	}
	return docs
}
