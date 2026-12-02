//go:build !gofanostd
// +build !gofanostd

package mem

func Panic(msg interface{}) {
	panic(msg)
}
