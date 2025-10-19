package main

import "fmt"

type Result struct {
	Name string
	Url  string
}

type LocationArea struct {
	Count    int
	Next     string
	Previous string
	Results  []Result
}

func logLocArea(locAreas []Result) {
	for _, la := range locAreas {
		fmt.Println(la.Name)
	}
}
