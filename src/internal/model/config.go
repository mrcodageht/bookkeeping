package model

type Config struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Output  struct {
		ErrorFile string `yaml:"error"`
		Result    string `yaml:"result"`
	}
}
