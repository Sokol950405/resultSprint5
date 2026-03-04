package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, value := range dataset {
		err := dp.Parse(value)
		if err != nil {
			log.Println(err)
		}
		str, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
		}
		fmt.Println(str)
	}
}
