package main

import (
	"fmt"
	"strings"
)

type Contact struct {
	Name  string
	Phone string
	Age   int
}

var phoneBook []Contact
func isValidPhone(phone string) bool {
	if len(phone) != 9 {
		return false
	}
	for _, char := range phone {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func main() {
	var command string

	fmt.Println("Команды: добавить, список, найти, удалить, выход")

	for {
		fmt.Print("\nВведите команду: ")
		fmt.Scan(&command)

		switch strings.ToLower(command) {
		case "добавить":
			var c Contact
			fmt.Print("Имя: ")
			fmt.Scan(&c.Name)

			for {
				fmt.Print("Телефон (9 цифр): ")
				fmt.Scan(&c.Phone)
				if isValidPhone(c.Phone) {
					break
				}
				fmt.Println("Ошибка: номер должен состоять ровно из 9 цифр!")
			}

			fmt.Print("Возраст: ")
			fmt.Scan(&c.Age)
			
			phoneBook = append(phoneBook, c)
			fmt.Println("Готово!")

		case "список":
			if len(phoneBook) == 0 {
				fmt.Println("Пусто")
			}
			for _, c := range phoneBook {
				fmt.Println(c.Name, "-", c.Phone, "(", c.Age, "лет)")
			}

		case "найти":
			var search string
			fmt.Print("Кого ищем? ")
			fmt.Scan(&search)
			found := false
			for _, c := range phoneBook {
				if strings.EqualFold(c.Name, search) {
					fmt.Println("Найден:", c.Name, c.Phone, c.Age)
					found = true
				}
			}
			if !found {
				fmt.Println("Не найден")
			}

		case "удалить":
			var name string
			fmt.Print("Имя для удаления: ")
			fmt.Scan(&name)

			for i, c := range phoneBook {
				if strings.EqualFold(c.Name, name) {
					phoneBook = append(phoneBook[:i], phoneBook[i+1:]...)
					fmt.Println("Удалено")
					break
				}
			}
		case "выход":
			return
		}
		
	}


}

// func 