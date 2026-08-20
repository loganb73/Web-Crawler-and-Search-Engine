package project04loganb73

import (
	"fmt"
	"testing"
	"time"
)

func TestRunServer(t *testing.T) {
	fmt.Printf("TestRunServer running\n")
	myDb := NewDbIndex(false)
	RunServer(myDb)

	for {
		time.Sleep(10 * time.Second)
	}
}
