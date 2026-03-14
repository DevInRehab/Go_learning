package main

import (
	"io"
	"log"
	"os"
	"strings"
)

func main() {

	if len(os.Args) < 2 {
		log.Println("usage : go run main.go <name> ")
		os.Exit(1)
	}
	name := os.Args[1]

	tpl := `
	<!DOCTYPE html>
	<html lang="en">
	<head>
	<meta charset="UTF-8">
	<title>Hello World!</title>
	</head>
	<body>
	<h1>` + name + `</h1>
	</body>
	</html>
	`
	nf, err := os.Create("index.html")
	if err != nil {
		log.Fatal("error creating file", err)
	}
	defer nf.Close()
	io.Copy(nf, strings.NewReader(tpl))
}
