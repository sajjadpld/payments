package utils

import (
	"log"
)

// Preload prints the logged file and line in stdout
func Preload() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
