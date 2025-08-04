package utils

import (
	"golang.org/x/crypto/bcrypt"
	"path/filepath"
)

func PasswordHash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err

}
func PasswordVerify(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// BackwardDir 回退给定路径 n 级目录
func BackwardDir(path string, n int) string {
	dir := filepath.Clean(path)
	for i := 0; i < n; i++ {
		dir = filepath.Dir(dir)
	}
	return dir
}
