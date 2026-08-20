package project04loganb73

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func Download(rootUrl string) (returnCode int, rawHtml []byte) {
	debug := false //change to true to see debug prints

	resp, err := http.Get(rootUrl)

	if err != nil {
		return -1, rawHtml
	}

	rawHtml, _ = io.ReadAll(resp.Body)
	if debug {
		fmt.Println(string(rawHtml))
	}

	return 0, rawHtml
}

func PipeDownload(crawlDelay time.Duration, downloadChan chan string, downloadOutputChan chan downloadContainer) {
	debug := false //change to true to see debug prints
	var rawHtml []byte

	for rootUrl := range downloadChan {
		time.Sleep(crawlDelay)
		resp, err := http.Get(rootUrl)

		if err != nil {
			fmt.Printf("error downloading %s: %s\n", rootUrl, err.Error())
			continue
			//downloadOutputChan <- downloadContainer{-1, rawHtml, rootUrl}
		}

		rawHtml, _ = io.ReadAll(resp.Body)
		if debug {
			fmt.Println(string(rawHtml))
		}
		respType := http.DetectContentType(rawHtml)
		fmt.Printf("respType: %s\n", respType)
		if respType != "application/pdf" { //ignore pdfs AGAIN AHHH
			downloadOutputChan <- downloadContainer{0, rawHtml, rootUrl}
		}
	}
}
