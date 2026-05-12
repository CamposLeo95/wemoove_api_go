package main

import (
	"wemoove-data-api/api/internal/bootstrap"
)

func main() {

    app := bootstrap.NewApp()

    app.Run(":8080")


}