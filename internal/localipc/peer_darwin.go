package localipc

/*
#cgo CFLAGS: -fmodules -fobjc-arc -x objective-c
#cgo LDFLAGS: -framework Foundation -framework Security
int verifyLocalApp(int fd, int orchard);
*/
import "C"

func verifyPeer(fd uintptr, name string) bool {
	var orchard C.int
	if name == Orchard {
		orchard = 1
	}
	return C.verifyLocalApp(C.int(fd), orchard) == 1
}
