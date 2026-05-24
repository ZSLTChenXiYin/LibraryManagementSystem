package conf

import "github.com/ZSLTChenXiYin/MyGO/configure"

var (
	conf = &configure.StandardConfig{}
)

func Init() error {
	err := configure.NewViperConfig(conf).Init("conf/lms", nil)
	if err != nil {
		return err
	}

	return nil
}

func Conf() *configure.StandardConfig {
	return conf
}
