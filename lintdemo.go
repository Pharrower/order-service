// lintdemo.go — демонстрация ошибки, которую ловит golangci-lint (errcheck).
package main

import "os"

// RemoveTemp ignore the error on purpose.
func RemoveTemp() {
	os.Remove("tmp.txt") // errcheck: return value of os.Remove is not checked
}
