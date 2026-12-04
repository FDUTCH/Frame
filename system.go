package Frame

import (
	"io"
)

type System interface {
	io.Closer
	Init(f *Frame)
}
