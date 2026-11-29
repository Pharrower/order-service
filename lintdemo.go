// +build ignore

package main

import "os"

// RemoveTemp — намеренная ошибка: возвращаемое значение os.Remove игнорируется
func RemoveTemp() {
	_ = os.Remove("tmp.txt") // errcheck: return value of os.Remove is not checked
}
