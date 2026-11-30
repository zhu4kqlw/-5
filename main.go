package main

import "fmt"

func main() {
    
    fmt.Println("---Задание 1---")

    var schooling int
    schooling = 8
    fmt.Println("Years finished at school", schooling)
    
    schooling = schooling + 1
    fmt.Println("Количество лет обучения после обновления:", schooling)

    fmt.Println("---Задание 2---")
    var name string = "Vladislav"

    fmt.Println("Имя:", name)

    name = "Прасковья"

    fmt.Println("Новое имя:", name)

    fmt.Println("---Задание 3---")

    var steps int
    steps = 0
    
    fmt.Println("Шагов в начале дня:", steps)

    steps = 2000
    fmt.Println("Обновленное значение шагов:", steps)

    fmt.Println("Хорошая работа! Вы уже на пути к своей ежедневной цели")

    fmt.Println("---Задание 4---")

    var largeNumber int
    largeNumber = 6000000
    fmt.Println("Большое число:", largeNumber)


    fmt.Println("---Задание 5---")

    const breakTime = 15

    fmt.Println("Длительность перемены:", breakTime)


}

//ошибка потому что это константа, а не переменная. В переменную можно закинуть несколько вещей и менять их местами, а также удалять или добавлять новые. А константа, это коробка, куда можно запихнуть одну или несколько вещей, но менять их нельзя.

