package main

import (
	"encoding/json"
	"fmt"
	"kenttonino/Labs-Golang/utils"
	"log"
	"os"
)

type Human struct {
	Name       string `json:"name"`
	Profession string `json:"profession"`
}

func main() {
	utils.NewLine(2)

	data, err := os.ReadFile("./src_json/data.json")
	if err != nil {
		log.Fatal(err)
	}

	var human Human
	err = json.Unmarshal(data, &human)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Name: %s \n", human.Name)
	fmt.Printf("Profession: %s\n", human.Profession)

	utils.NewLine(2)
}
