package main

import (
	"fmt"
	"math"
)

// Задание 1. Структура персоны с полями имя и возраст, вывод информации о человеке

type Chelovek struct {
	Imya    string
	Vozrast int
}

func (c Chelovek) Info() {
	fmt.Printf("Имя: %s, Возраст: %d\n", c.Imya, c.Vozrast)
}

func Zadanie1() {
	fmt.Println("=== Задание 1 ===")
	chelovek := Chelovek{Imya: "Булат", Vozrast: 20}
	chelovek.Info()
}

// Задание 2. Метод дня рождения для персоны

func (c *Chelovek) Birthday() {
	c.Vozrast++
}

func Zadanie2() {
	fmt.Println("\n=== Задание 2 ===")
	chelovek := Chelovek{Imya: "Булат", Vozrast: 20}
	fmt.Println("До дня рождения:")
	chelovek.Info()
	chelovek.Birthday()
	fmt.Println("После дня рождения:")
	chelovek.Info()
}

// Задание 3. Структура круга с полем радиус, метод вычисления площади круга

type Krug struct {
	Radius float64
}

func (k Krug) Ploshad() float64 {
	return math.Pi * k.Radius * k.Radius
}

func Zadanie3() {
	fmt.Println("\n=== Задание 3 ===")
	krug := Krug{Radius: 5}
	fmt.Printf("Площадь круга с радиусом %.1f = %.2f\n", krug.Radius, krug.Ploshad())
}

// Задание 4. Интерфейс фигуры с методом Area(), реализация для прямоугольника и круга

type Figura interface {
	Area() float64
}

type Pryamougolnik struct {
	Shirina float64
	Vysota  float64
}

func (p Pryamougolnik) Area() float64 {
	return p.Shirina * p.Vysota
}

func (k Krug) Area() float64 {
	return math.Pi * k.Radius * k.Radius
}

func Zadanie4() {
	fmt.Println("\n=== Задание 4 ===")
	var krug Figura = Krug{Radius: 3}
	var pryamougolnik Figura = Pryamougolnik{Shirina: 4, Vysota: 5}
	fmt.Printf("Площадь круга: %.2f\n", krug.Area())
	fmt.Printf("Площадь прямоугольника: %.2f\n", pryamougolnik.Area())
}

// Задание 5. Функция, принимающая срез фигуры с выводащей площадью кадого объекта

func VyvestiPloshadi(figury []Figura) {
	for i, f := range figury {
		fmt.Printf("Фигура %d: площадь = %.2f\n", i+1, f.Area())
	}
}

func Zadanie5() {
	fmt.Println("\n=== Задание 5 ===")
	figury := []Figura{
		Krug{Radius: 3},
		Pryamougolnik{Shirina: 4, Vysota: 5},
		Krug{Radius: 1.5},
		Pryamougolnik{Shirina: 2, Vysota: 7},
	}
	VyvestiPloshadi(figury)
}

// Задание 6. Интерфейс Stringer и его реализация для книги

type Stringer interface {
	String() string
}

type Kniga struct {
	Nazvanie string
	Avtor    string
	God      int
}

func (k Kniga) String() string {
	return fmt.Sprintf("Книга: «%s», автор: %s, год: %d", k.Nazvanie, k.Avtor, k.God)
}

func Zadanie6() {
	fmt.Println("\n=== Задание 6 ===")
	var s Stringer = Kniga{Nazvanie: "Война и мир", Avtor: "Л.Н. Толстой", God: 1869}
	fmt.Println(s.String())

	fmt.Println("Через fmt.Println (использует String()):")
	kniga := Kniga{Nazvanie: "Преступление и наказание", Avtor: "Ф.М. Достоевский", God: 1866}
	fmt.Println(kniga)
}

// Вывод

func main() {
	Zadanie1()
	Zadanie2()
	Zadanie3()
	Zadanie4()
	Zadanie5()
	Zadanie6()
}