func mergeAlternately(word1 string, word2 string) string {
	leftPointer := 0
	rightPointer := 0

	baseString := ""

	for leftPointer<len(word1) && rightPointer<len(word2) {
		baseString += string(word1[leftPointer]) + string(word2[rightPointer])
		leftPointer += 1
		rightPointer += 1
	}

	for leftPointer<len(word1){
		baseString += string(word1[leftPointer])
		leftPointer += 1
	}

	for rightPointer<len(word2) {
		baseString += string(word2[rightPointer])
		rightPointer += 1
	}

	return baseString
}
