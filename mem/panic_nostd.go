//go:build gofanostd
// +build gofanostd

package mem

func Panic(_ interface{}) {
	panic(nil)
}
