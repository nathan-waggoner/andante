package main

func Filter[T any](s []T, predicate func(T) bool) []T {
	var result []T
	for _, item := range s {
		if predicate(item) {
			result = append(result, item)
		}
	}
	return result
}

func Map[T, M any](s []T, f func(T) M) []M {
	result := make([]M, len(s))
	for i, v := range s {
		result[i] = f(v)
	}
	return result
}
