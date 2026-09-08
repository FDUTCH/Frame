package Frame

import (
	"io"
)

type System interface {
	io.Closer
	Init(f *Frame)
}

func AddSystem[T System](f *Frame, system T) {
	f.AddSystem(system)
}

func GetSystem[T System](f *Frame) T {
	return f.GetSystem[T]()
}
