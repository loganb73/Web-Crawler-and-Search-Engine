package project04loganb73

import (
	"fmt"
	"strconv"
	"testing"
)

//uncomment to run alone, throws errors if server is started multiple times

func TestTfIdf(t *testing.T) {
	fmt.Printf("TestTfIdf running\n")
	// search results for 'logan'
	loganExpectedResults := []string{
		"https://www.usfca.edu/magazine/summer-2018/alumni/class-notes 0.000013868663754247278",
		"https://www.usfca.edu/magazine/summer-2019/alumni/class-notes 0.000013636053726051682",
		"https://www.usfca.edu/magazine/december-2019/alumni/class-notes 0.000011837121212121212",
		"https://www.usfca.edu/event/faculty-librarians-and-staff-verse-national-poetry-month-celebration/12202490 0.000010358400662937642",
		"https://www.usfca.edu/faculty/kae-mccarty 0.00001030078285949732",
		"https://www.usfca.edu/law/programs/areas-of-study/corporate-commercial-law 0.000010218679746576742",
		"https://www.usfca.edu/law/school-life-careers/career-services/get-hands-on-experience 0.00000988972951589774",
		"https://www.usfca.edu/magazine/december-2021/alumni/in-memoriam 0.000009414866073530104",
		"https://www.usfca.edu/law/alumni/magazine 0.000008943743851176102",
		"https://www.usfca.edu/magazine/summer-2016/alumni/class-notes 0.000006712310377231844",
		"https://www.usfca.edu/magazine/december-2021/alumni/class-notes 0.0000064047138694078846",
		"https://www.usfca.edu/magazine/december-2020/alumni/class-notes 0.000006387531538436971",
		"https://www.usfca.edu/magazine/may-2021/alumni/class-notes 0.0000058474402830161095",
		"https://www.usfca.edu/arts-sciences/programs/graduate/data-science/practicum 0.000003069933075458955",
		"https://www.usfca.edu/data-institute/memberships-projects/projects 0.0000030444180594879287",
	}

	myDb := NewDbIndex(false)
	go RunServer(myDb)
	loganHits := Search("logan", myDb)

	i := 0
	for _, hit := range loganHits {
		hitString := hit.url + " " + strconv.FormatFloat(hit.TfIdf, 'f', -1, 64)
		if hitString != loganExpectedResults[i] {
			t.Errorf("mismatch results: got on top expected on bottom vv\n%s\n%s\n\n", hitString, loganExpectedResults[i])
		}
		i++
	}

}
