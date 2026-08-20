package project04loganb73

import "sort"

func Search(searchTerm string, myIndex Index) (hits docInfoSlice) {

	hits = myIndex.Search(searchTerm)
	sort.Sort(hits)
	return hits
}
