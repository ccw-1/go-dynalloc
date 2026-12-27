//go:build !zos

package dynalloc

// executeRequest is stubbed on non-z/OS platforms.
func executeRequest(req *Request, op string) (*Result, error) {
	return nil, ErrUnsupported
}
