package prepare

import "github.com/go-gl/gl/all-core/gl"

func CString(s string) *uint8 {
	return gl.Str(s + "\x00")
}

func Check(e error) {
    if e != nil {
        panic(e)
    }
}
