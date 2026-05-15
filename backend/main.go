package main

import "github.com/go-fuego/fuego"

func main() {
	s := fuego.NewServer()
	fuego.Get(s, "/api/hello", func(c fuego.ContextNoBody) (string, error) {
		return "Hello from Go!", nil
	})
	s.Run()
}
