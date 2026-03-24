module github.com/GusTheSadGeek/gostromo

go 1.24.5

require (
	github.com/grafov/evdev v1.0.0
	github.com/karalabe/usb v0.0.2
	github.com/sashko/go-uinput v0.0.0-20250718151327-faf003f14a20
	github.com/sirupsen/logrus v1.9.4
	gopkg.in/yaml.v2 v2.4.0
)

replace github.com/GusTheSadGeek/evdev => ../evdev

require golang.org/x/sys v0.13.0 // indirect
