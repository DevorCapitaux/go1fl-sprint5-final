package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, datastring := range dataset {
		if err := dp.Parse(datastring); err != nil {
			log.Printf("Ошибка парсинга строки %q: %v\n", datastring, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка формирования информации о строке %q: %v\n", datastring, err)
			continue
		}

		fmt.Println(info)
	}
}
