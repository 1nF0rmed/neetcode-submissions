func containsNearbyDuplicate(nums []int, k int) bool {
	indices := make(map[int]int)

	for i, n := range nums {
		if idx, ok := indices[n]; ok {
			if (i-idx) <= k {
				return true;
			} else {
				indices[n] = i;
			}
		} else {
			indices[n] = i;
		}
	}

	return false;
}
