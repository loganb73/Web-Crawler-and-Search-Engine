package project04loganb73

func TfIdf(appearences, wordCount, docsContainingTargetWord int) float64 {
	appearenceFloat := float64(appearences)
	var tf float64 = appearenceFloat / float64(wordCount)
	tfidf := tf / float64(docsContainingTargetWord)

	return tfidf
}
