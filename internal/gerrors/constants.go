package gerrors

import (
	"fmt"
	"math/rand/v2"
)

type GrottoError int

const (
	NoError GrottoError = iota
	PortInUse
	PathDoesNotExist
	CannotCastToString
)

func (ge GrottoError) String() string {
	switch ge {
	case NoError:
		return "no error"
	case PortInUse:
		return "port in use"
	case PathDoesNotExist:
		return "path does not exist"
	case CannotCastToString:
		return "cannot cast value to string"
	default:
		return fmt.Sprintf("guru meditation #%08X.%08X",
			rand.Int64(), rand.Int64())
	}
}
