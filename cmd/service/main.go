package main

import (
	"context"
	"fmt"

	"github.com/Nihal1203/oms/internal/app"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("This is the entry point of this function ")
	_ = godotenv.Load()

	ctx := context.Background()
	// fmt.Println(ctx)
	app.Run(ctx)
}
