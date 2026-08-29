package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(dataString string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		err := dp.Parse(v)

		if err != nil {
			log.Print(err)
			continue
		}

		data, err := dp.ActionInfo()

		if err != nil {
			log.Print(err)
			continue
		}

		fmt.Println(data)
	}
}
