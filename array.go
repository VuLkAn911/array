package main

import "fmt"

func main() {
	// Sub 1
	exiForRun := []string{"run", "jumping"}
	exiForWalking := []string{"walking", "fastwalking"}
	exi3 := len(exiForRun)
	exi4 := len(exiForWalking)
	fmt.Println(exi3)
	fmt.Println(exi4)

	// Sub 2
	subjectlist := []string{"Физика", "Химия", "География"}

	fmt.Println(subjectlist[0])
	fmt.Println(subjectlist[len(subjectlist)-1])
	subjectlist[1] = "Биология"
	fmt.Println(subjectlist)

	// Sub 3

	arr := []string{"Tom", "35", "New York"}

	name := arr[0]
	age := arr[1]
	city := arr[2]

	fmt.Println(name, age, city)

	// Sub 4

	numberlist := []int{1, 2, 3, 4, 5}

	found := false

	for _, v := range numberlist {
		if v == 3 {
			found = true
			break
		}

	}
	if found {
		fmt.Println("Число 3 есть в массиве")
	} else {
		fmt.Println("Числа 3 отсутсвтует в массиве")
	}

	//sub 5

	friendlist := []string{"Alice", "Bob", "Charlie"}

	found2 := false

	for _, v := range friendlist {
		if v == "Bekbolat" {
			found2 = true
			break
		}
	}
	if found2 {
		fmt.Println("Мне очень повезло")
	} else {
		fmt.Println("Мне не повезло")
	}

	// sub 6

	firstlist := []int{1, 2, 3}
	secondlist := []int{1, 2, 4}

	equal := true

	if len(firstlist) != len(secondlist) {
		equal = false

	} else {
		for i := range firstlist {
			if firstlist[i] != secondlist[i] {
				equal = false
				break
			}
		}
	}

	if equal {
		fmt.Println("Массивы равны")
	} else {
		fmt.Println("Массивы не равны")
	}

	// sub 7

	myWishList := []string{"Путешествие", "Новый телефон", "Книга"}

	friendsWishList := []string{"Путешествие", "Новый телефон", "Книга"}

	var registrationList []string

	for _, gift := range myWishList {
		registrationList = append(registrationList, gift)
	}

	for _, gift := range friendsWishList {
		registrationList = append(registrationList, gift)
	}

	fmt.Println(registrationList)

	// sub 8

	toyList := []string{"Car", "Doll", "Ball"}

	testToyList := []string{"Car", "Doll", "Ball"}

	testToyList[1] = "Boat"

	fmt.Println(toyList)
	fmt.Println(testToyList)
	
}
