package main

import (
	"log"

	"github.com/KulaginNikita/comment-tree/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		log.Fatalf("application error: %v", err)
	}
}
