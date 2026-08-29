package personaldata

import "fmt"

type Personal struct {
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	template := `Имя: %s
Вес: %.2f
Рост: %.2f
`

	fmt.Printf(template, p.Name, p.Weight, p.Height)
}
