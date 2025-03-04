package main

import (
	"adjustcpurequest/pkg"
)

func main() {
	err := pkg.QueryAndWrite()
	if err != nil {
		panic(err.Error())
	}
}
