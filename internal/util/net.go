package util

// inspired by
// https://coolaj86.com/articles/how-to-test-if-a-port-is-available-in-go/
// func IsPortAvailable(port int) (bool, error) {
// 	address := fmt.Sprintf(":%d", port)
// 	ln, err := net.Listen("tcp", address)
// 	if err != nil {
// 		return false, err
// 	}
// 	defer ln.Close()
// 	return true, nil
// }
