package config

type Address struct {
	Host string `yaml:"host" env:"HOST"`
	Port string `yaml:"port" env:"PORT"`
}

func (a Address) String() string {
	return a.Host + ":" + a.Port
}
