//go:build !windows

package dashboard

import "os"

// prepareOutput has nothing to do here: only Windows must be told to understand
// terminal codes.
func prepareOutput(*os.File) (restore func(), err error) { return func() {}, nil }
