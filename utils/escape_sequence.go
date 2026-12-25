package utils

import "fmt"

func NewLine(num_lines int8) {
	for i := 0; i < int(num_lines); i++ {
		fmt.Println()
	}
}
