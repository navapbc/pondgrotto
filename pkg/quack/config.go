package quack

type Config struct {
	Host           string `validate:"required"`
	Token          string `validate:"required,min=32"`
	Port           int    `validate:"required,min=1024,max=49152"`
	DisableSSL     bool
	Serve          bool
	LogLevel       string
	ExtensionsPath string
}
