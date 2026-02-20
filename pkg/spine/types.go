package spine

import "io"

type Ctx interface {
	Get(key string) (any, bool)
	BodyReader() io.ReadCloser
}
