package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error

	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for i, data := range dataset {

		current := dp

		err := current.Parse(data)
		if err != nil {
			log.Printf("ошибка парсинга данных в строке %d ('%s'): %v", i, data, err)
			continue
		}

		info, err := current.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования информации в строке %d: %v", i, err)
			continue
		}

		fmt.Println(info)
	}
}
