package vector

var (
	heapEscapeFlag bool
	heapEscapePtr  *Vector
	_              = heapEscapePtr
)

// Forces escape to heap for vector.
func heapEscape(vec *Vector) {
	if heapEscapeFlag {
		heapEscapePtr = vec
	}
}
