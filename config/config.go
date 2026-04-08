package config

import (
	"fmt"
	"os"

	yaml "gopkg.in/yaml.v2"
)

type KeyOp struct {
	Key      string   `yaml:"key"`
	Extra    []string `yaml:"extra,omitempty"`
	Mod      string   `yaml:"mod,omitempty"`
	Delay    int      `yaml:"delay,omitempty"`
	Duration int      `yaml:"duration,omitempty"`
}

type KeyMacro struct {
	Overlay   int     `yaml:"overlay,omitempty"`
	Loop      bool    `yaml:"loop,omitempty"`
	LoopDelay int     `yaml:"loopDelay,omitempty"`
	Duration  int     `yaml:"duration,omitempty"`
	Delay     int     `yaml:"delay,omitempty"`
	Toggle    bool    `yaml:"toggle,omitempty"`
	Keys      []KeyOp `yaml:"keys"`
}

type Config struct {
	VendorCode         uint16              `yaml:"vendor"`
	ProductCode        uint16              `yaml:"product"`
	DefaultDelay       int                 `yaml:"defaultDelay"`
	DefaultDuration    int                 `yaml:"defaultDuration"`
	DefaultLoopDelay   int                 `yaml:"defaultLoopDelay"`
	PassThroughDefault bool                `yaml:"passThroughDefault"`
	RedLed             string              `yaml:"redLed"`
	BlueLEDstring      string              `yaml:"blueLed"`
	GreenLedstring     string              `yaml:"greenLed"`
	KeyMakros          map[string]KeyMacro `yaml:"key_macros"`
	RedMakros          map[string]KeyMacro `yaml:"key_macros_red"`
	GreenMakros        map[string]KeyMacro `yaml:"key_macros_green"`
	BlueMakros         map[string]KeyMacro `yaml:"key_macros_blue"`
}

var myConfig *Config
var cfgPath string

func ReloadConfig() *Config {
	myConfig = nil
	return GetConfig(cfgPath)
}

func GetConfig(path string) *Config {
	if myConfig != nil {
		return myConfig
	}
	cfgPath = path
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("%v", err)
		os.Exit(1)
	}
	var cfg Config
	var tempcfg Config

	// Check to see which default config to use
	err = yaml.Unmarshal(data, &tempcfg)
	if err != nil {
		fmt.Printf("%v", err)
		os.Exit(1)
	}

	if tempcfg.PassThroughDefault {
		// err = yaml.Unmarshal([]byte(passThroughDefaultConfig), &cfg)
		// if err != nil {
		// 	fmt.Printf("%v", err)
		// 	os.Exit(1)
		// }
	} else {
		// Load normal Defaults
		err = yaml.Unmarshal([]byte(defaultConfig), &cfg)
		if err != nil {
			fmt.Printf("%v", err)
			os.Exit(1)
		}
	}

	// Load User config over the top of defaults
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		fmt.Printf("%v", err)
		os.Exit(1)
	}
	myConfig = &cfg
	fmt.Printf("Config loaded\n")

	return myConfig
}

func Dump() {
	out, err := yaml.Marshal(myConfig)
	if err == nil {
		fmt.Printf("%s\n", string(out))
	} else {
		fmt.Printf("%v\n", err)
	}
}
