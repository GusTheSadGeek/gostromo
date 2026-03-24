package state

var debug bool

func SetDebug(f bool) {
	debug = f
}
func GetDebug() bool {
	return debug
}
