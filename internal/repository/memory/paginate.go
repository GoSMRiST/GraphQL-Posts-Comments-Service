package memory

func paginate[T any](list []T, limit, offset int) []T {
	if offset >= len(list) {
		return []T{}
	}

	end := offset + limit
	if end > len(list) {
		end = len(list)
	}

	return list[offset:end]
}

func toSet[T comparable](items []T) map[T]bool {
	set := make(map[T]bool, len(items))

	for _, item := range items {
		set[item] = true
	}

	return set
}
