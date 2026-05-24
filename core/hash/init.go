package hash

import "github.com/ZSLTChenXiYin/MyGO/hash"

var (
	password_hasher *hash.PasswordHasher
)

func Init() error {
	password_hasher = hash.NewPasswordHasher()

	return nil
}

func PasswordHasher() *hash.PasswordHasher {
	return password_hasher
}
