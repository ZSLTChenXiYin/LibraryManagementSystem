package validate

import (
	"github.com/ZSLTChenXiYin/MyGO/validate"
)

var (
	val *validate.Validator
)

func Init() error {
	val = validate.NewValidator()

	err := val.Init()
	if err != nil {
		return err
	}

	return nil
}

func Validate(a any) error {
	return val.Validate(a)
}
