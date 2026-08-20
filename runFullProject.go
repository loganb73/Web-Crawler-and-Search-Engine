package project04loganb73

import (
	"time"
)

func RunFullProject() {
	//VV switch these to clear the memory for a new crawl VV
	//myIndex := NewDbIndex(false)
	myIndex := NewDbIndex(true)

	//start server
	RunServer(myIndex)
	time.Sleep(3 * time.Second)
	PipeCrawl("https://www.usfca.edu", myIndex)
}
