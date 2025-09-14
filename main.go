package main

import (
	"fmt"
	//"image/color"
)

//in dev branch

type Car struct {
	regNum   string
	carColor string
}

type ParkingSpace struct {
	spots    map[int]string
	colorMap map[string][]string
	carMap   map[string]int
	cars     map[string]Car
}

func (p *ParkingSpace) ini() {
	p.carMap = make(map[string]int)
	p.cars = make(map[string]Car)
	p.colorMap = make(map[string][]string)
	p.spots = make(map[int]string)
}

func (p *ParkingSpace) AddSpot(i int) {
	p.spots[i] = ""
}

func (p *ParkingSpace) CheckAvailability(i int) bool {
	return p.spots[i] == ""
}

func (p *ParkingSpace) AddCar(id int, car *Car) {
	if !p.CheckAvailability(id) {

	}
	p.spots[id] = car.regNum
	p.colorMap[car.carColor] = append(p.colorMap[car.carColor], car.regNum)
	p.carMap[car.regNum] = id
	p.cars[car.regNum] = *car
}

func (p *ParkingSpace) RemoveCar(regNum string) {
	spot := p.carMap[regNum]
	//delete(p.spots,spot)
	p.spots[spot] = ""
	//delete(p.colorMap,)
	if len(p.colorMap[p.cars[regNum].regNum]) == 1 {
		delete(p.colorMap, regNum)
	} else {
		//
	}
	delete(p.carMap, regNum)
}

func (p *ParkingSpace) getCarsByColor(c string) {
	for _, val := range p.colorMap[c] {
		fmt.Println(" Reg Num : ", val)
	}
}

/*
1. Registration numbers of all cars of a particular colour.
2. Slot number in which a car with a given registration number is parked.
3. Slot numbers of all slots where a car of a particular colour is parked.
*/

func main() {
	car := Car{
		regNum:   "KA0123",
		carColor: "blue",
	}
	car2 := Car{
		regNum:   "KA0124",
		carColor: "red",
	}
	car3 := Car{
		regNum:   "KA0125",
		carColor: "blue",
	}
	ps := new(ParkingSpace)
	ps.ini()
	for i := 0; i < 5; i++ {
		ps.AddSpot(1)
	}
	if ps.CheckAvailability(2) {
		ps.AddCar(2, &car)
	}

	ps.AddCar(1, &car2)
	ps.AddCar(3, &car3)
	ps.RemoveCar("KA0124")
	ps.getCarsByColor("blue")
}
