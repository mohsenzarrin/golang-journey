package main

import (
	"errors"
	"fmt"
)

type Shape interface {
	calcArea() (float32, error)
}
type Rectangle struct {
	width  int
	height int
}
type Circle struct {
	radious float32
}

func (c Circle) calcArea() (float32, error) {
	if c.radious <= 0 {
		return 0, errors.New("value should gt 0")
	}
	return c.radious * c.radious * 3.14, nil
}
func (r Rectangle) calcArea() (float32, error) {
	if r.width == 0 && r.height == 0 {
		return 0, errors.New("width & height are zero")
	}
	return float32(r.width * r.height), nil
}
func doCalcAreas(shapes []Shape) error {
	for _, shape := range shapes {
		v, e := shape.calcArea()
		if e != nil {
			return errors.New(e.Error())
		}
		fmt.Printf("area : %v \n", v)
	}
	return nil
}

func doCalcArea(shape Shape) error {
	v, e := shape.calcArea()
	if e != nil {
		return errors.New(e.Error())
	}
	fmt.Printf("area : %v \n", v)
	return nil
}
func main() {
	circle := Circle{radious: 0}
	err := doCalcArea(circle)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(".....................")
	circle = Circle{5}
	rect := Rectangle{10, 12}
	shapes := []Shape{circle, rect}
	doCalcAreas(shapes)

}
