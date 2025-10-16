package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, key := range dataset {
		if dp.Parse(key) != nil {
			log.Printf("error progressing in dp.Parse(): %v", dp.Parse(key))
		} else {
			result, err := dp.ActionInfo()
			if err != nil {
				log.Printf("error processing in dp.ActionInfo(): %v", err)
			} else {
				fmt.Println(result)
			}
		}

	}
}