package graphann

// emptyIfNil points a nil list at an empty one. The server encodes an unset
// list as null, and a caller that dereferences the nil pointer panics.
func emptyIfNil[T any](list **[]T) {
	if *list == nil {
		*list = &[]T{}
	}
}
