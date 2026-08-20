package project04loganb73

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func Crawl(rootUrl string, storage Index) (urlsVisited map[string]struct{}) {

	hrefsAdded := 0
	//pipe approach
	downloadChan := make(chan string, 5000) //arbitrary size, try running it???
	downloadChan <- rootUrl

	urlsVisited = make(map[string]struct{}) //does this line need to exist???
	stopWordsMap := BuildStopWordsMap()

	parsedRootUrl, err := url.Parse(rootUrl) //parse root url string into url struct to check host
	if err != nil {
		fmt.Printf("error parsing url: %s\n", rootUrl)
		return
	}
	breakoutCheckHost := parsedRootUrl.Host //do NOT crawl if this isn't the host of the link you're trying to download
	robotsUrl := parsedRootUrl.Scheme + "://" + parsedRootUrl.Host + "/robots.txt"
	fmt.Printf("robots url: %s\n", robotsUrl)
	robotsDownloadCode, robotsRawHtml := Download(robotsUrl) //download current url
	if robotsDownloadCode == -1 {                            //skip this iteration and continue with download queue if error downloading a given page
		fmt.Printf("error downloading robots.txt at %s\n", robotsUrl)
		return nil
	}
	rules := ReadRobots(robotsRawHtml)

	//loop over download queue until no more urls to crawl are found
	for currentUrl := range downloadChan {

		_, visited := urlsVisited[currentUrl] //check if we've been here before

		//page processing in function to make use of early returns without breaking out of crawl
		processPage := func() error {
			parsedUrl, err := url.Parse(currentUrl) //get the host of current url so we can clean hrefs properly
			if err != nil {
				fmt.Printf("error parsing url: %s\n", currentUrl)
				return err
			}
			host := parsedUrl.Host
			if host != breakoutCheckHost { //make sure host to crawl is under our root's host
				return nil
			}

			time.Sleep(time.Duration(rules.CrawlDelay) * time.Millisecond)
			downloadReturnCode, rawHTML := Download(currentUrl) //download current url
			if downloadReturnCode == -1 {                       //skip this iteration and continue with download queue if error downloading a given page
				fmt.Printf("error crawling %s\n", currentUrl)
				return nil
			}

			words, hrefs := Extract(string(rawHTML))

			for _, href := range hrefs { //clean and add new urls to queue
				matched := false
				cleanedHref := CleanHref(host, href)
				for offLimitUrl := range rules.Disallows {
					regexUrl, err := regexp.Compile(offLimitUrl)
					if err != nil {
						fmt.Printf("error compiling regexp: %s\n", err.Error())
					} else {
						matched = regexUrl.MatchString(cleanedHref)
						if matched {
							continue
						}
					}
				}
				if !matched {
					downloadChan <- cleanedHref
					hrefsAdded++
				}
			}

			//count words in current doc
			currentDocInfo := storage.GetDocInfo(currentUrl)
			wordsToIndex := map[string]int{}
			for _, word := range words { //add words to II if necessary

				//don't index if word is a stop word
				_, isStopWord := stopWordsMap[word]
				if isStopWord {
					continue
				}

				//only insert stems into index
				word, err = Stem(word)
				if err != nil {
					fmt.Printf("error stemming before array entry: %s\n", err.Error())
				}
				_, exists := wordsToIndex[word]
				if exists {
					wordsToIndex[word]++
				} else {
					wordsToIndex[word] = 1
				}
				currentDocInfo.wordCount++
			}

			err = storage.SetDocInfo(currentUrl, currentDocInfo) //set struct held here to the one with the updated info from words loop
			if err != nil {
				fmt.Printf("error in SetDocInfo(%s)\n", currentUrl)
				return err
			}

			//write all words to index
			go storage.ProcessPage(currentUrl, wordsToIndex)

			return nil
		}

		if !visited { //only process if it hasn't been visited before
			err := processPage()
			if err != nil {
				fmt.Printf("error returned by processPage, check message above\n")
			}
		}

		urlsVisited[currentUrl] = struct{}{} //add this url to the urls already checked so we don't check it again
	}

	fmt.Printf("left crawl loop\n")
	return urlsVisited
}

func ReadRobots(rawHtml []byte) (rules robotRules) {

	rules.CrawlDelay = 100 //default ms delay
	rules.Disallows = make(map[string]struct{})
	currentUserAgent := ""

	lines := strings.FieldsFunc(string(rawHtml), func(c rune) bool {
		return (c == '\n') //splits if char is anything BUT a letter or number
	})
	for _, line := range lines {
		if strings.Contains(line, "User-agent") {
			currentUserAgent = strings.Split(line, " ")[1]
		}
		if currentUserAgent == "*" {
			if strings.Contains(line, "Disallow") {
				disallow := strings.Split(line, " ")[1]
				disallow = strings.ReplaceAll(disallow, "*", ".*")
				rules.Disallows[disallow] = struct{}{}
			}
			if strings.Contains(line, "Crawl-delay") {
				delayString := strings.Split(line, " ")[1]
				delay, err := strconv.Atoi(delayString)
				if err != nil {
					fmt.Printf("error converting crawl delay string: %s\n", err.Error())
				} else {
					rules.CrawlDelay = 1000 * delay
				}
			}
		}

	}
	return rules
}

func PipeCrawl(rootUrl string, storage Index) (urlsVisited map[string]struct{}) {

	//pipe approach
	downloadChan := make(chan string, 10000) //arbitrary size, try running it???
	downloadChan <- rootUrl
	downloadOutputChan := make(chan downloadContainer, 10000)

	urlsVisited = make(map[string]struct{}) //does this line need to exist???

	parsedRootUrl, err := url.Parse(rootUrl) //parse root url string into url struct to check host
	if err != nil {
		fmt.Printf("error parsing url: %s\n", rootUrl)
		return
	}
	breakoutCheckHost := parsedRootUrl.Host //do NOT crawl if this isn't the host of the link you're trying to download
	fmt.Printf("breakoutCheckHost is %s\n", breakoutCheckHost)
	robotsUrl := parsedRootUrl.Scheme + "://" + parsedRootUrl.Host + "/robots.txt"
	fmt.Printf("robots url: %s\n", robotsUrl)
	robotsDownloadCode, robotsRawHtml := Download(robotsUrl) //download current url
	if robotsDownloadCode == -1 {                            //skip this iteration and continue with download queue if error downloading a given page
		fmt.Printf("error downloading robots.txt at %s\n", robotsUrl)
		return nil
	}
	rules := ReadRobots(robotsRawHtml)

	crawlDelayTime := time.Duration(rules.CrawlDelay) * time.Millisecond
	go PipeDownload(crawlDelayTime, downloadChan, downloadOutputChan)
	go PipeProcessPage(downloadOutputChan, downloadChan, breakoutCheckHost, rules, storage)

	pagesVisited := 0
	for {
		time.Sleep(2 * time.Minute)
		docs := storage.CheckDbSize()
		fmt.Printf("there are %d docs\n", docs)
		if docs == pagesVisited {
			break
		} else {
			pagesVisited = docs
		}
	}

	close(downloadChan)
	close(downloadOutputChan)
	return urlsVisited
}

func PipeProcessPage(downloadOutputChan chan downloadContainer, downloadChan chan string, breakoutCheckHost string, rules robotRules, storage Index) {

	urlsVisited := make(map[string]struct{})
	urlsSentToPipe := make(map[string]struct{})
	stopWordsMap := BuildStopWordsMap()
	pagesProcessed := 0
	regexPdfString := ".*.pdf"
	regexPdfObj, err := regexp.Compile(regexPdfString)
	if err != nil {
		fmt.Printf("error parssing regexPdfString")
	}

	//loop over download queue until no more urls to crawl are found
	for currentPage := range downloadOutputChan {

		_, visited := urlsVisited[currentPage.rootUrl] //check if we've been here before

		//page processing in function to make use of early returns without breaking out of crawl
		processPageConcurrent := func() error {
			parsedUrl, err := url.Parse(currentPage.rootUrl) //get the host of current url so we can clean hrefs properly
			if err != nil {
				fmt.Printf("error parsing url: %s\n", currentPage.rootUrl)
				return err
			}

			host := parsedUrl.Host
			//fmt.Printf("host of href: %s\n", host)
			if host != breakoutCheckHost { //make sure host to crawl is under our root's host
				return nil
			}

			if currentPage.returnCode == -1 { //skip this iteration and continue with download queue if error downloading a given page
				fmt.Printf("error downloading %s\n", currentPage.rootUrl)
				return nil
			}

			words, hrefs := Extract(string(currentPage.rawHtml))

			for _, href := range hrefs { //clean and add new urls to queue
				matched := false

				if len(href) > 0 { //why are there 0 length hrefs bruh
					if href[0] == '#' { //ignore in page refs
						continue
					}
				}
				cleanedHref := CleanHref(host, href)

				parsedHref, err := url.Parse(cleanedHref) //parse root url string into url struct to check host
				if err != nil {
					fmt.Printf("error parsing url: %s\n", parsedHref)
					continue
				}
				if parsedHref.Scheme != "https" { //skip 'tel' and 'mailto' schemes
					continue
				}
				if parsedHref.Host != breakoutCheckHost { //skip anything outside of usf site (duplicate code?? delete the other check if this works)
					continue
				}
				matched = regexPdfObj.MatchString(cleanedHref)
				if matched { //skip pdfs
					continue
				}
				for offLimitUrl := range rules.Disallows { //check if it's mentioned in disallows
					regexUrl, err := regexp.Compile(offLimitUrl)
					if err != nil {
						fmt.Printf("error compiling regexp: %s\n", err.Error())
					} else {
						matched = regexUrl.MatchString(cleanedHref)
						if matched {
							continue
						}
					}
				}
				if !matched {
					//fmt.Printf("writing into downloadChan: %s\n", cleanedHref)
					_, written := urlsSentToPipe[cleanedHref]
					if !written { //only write if url hasn't been in channel before
						downloadChan <- cleanedHref
						urlsSentToPipe[cleanedHref] = struct{}{}
					}
				}
			}

			//count words in current doc
			currentDocInfo := storage.GetDocInfo(currentPage.rootUrl)
			wordsToIndex := map[string]int{}
			for _, word := range words { //add words to II if necessary

				//don't index if word is a stop word
				_, isStopWord := stopWordsMap[word]
				if isStopWord {
					continue
				}

				//only insert stems into index
				word, err = Stem(word)
				if err != nil {
					fmt.Printf("error stemming before array entry: %s\n", err.Error())
				}
				_, exists := wordsToIndex[word]
				if exists {
					wordsToIndex[word]++
				} else {
					wordsToIndex[word] = 1
				}
				currentDocInfo.wordCount++
			}

			err = storage.SetDocInfo(currentPage.rootUrl, currentDocInfo) //set struct held here to the one with the updated info from words loop
			if err != nil {
				fmt.Printf("error in SetDocInfo(%s)\n", currentPage.rootUrl)
				return err
			}

			//write all words to index
			storage.ProcessPage(currentPage.rootUrl, wordsToIndex)

			return nil
		}

		if !visited { //only process if it hasn't been visited before
			pagesProcessed++
			fmt.Printf("processing page %d: %s\n", pagesProcessed, currentPage.rootUrl)
			err := processPageConcurrent()
			if err != nil {
				fmt.Printf("error returned by processPage, check message above\n")
			}
		}

		urlsVisited[currentPage.rootUrl] = struct{}{} //add this url to the urls already checked so we don't check it again
	}
}
