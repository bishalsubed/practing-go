package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// func numberAnalyzer(input int) {
// 	if input%2 == 0 {
// 		fmt.Println("Even")
// 	} else {
// 		fmt.Println("Odd")
// 	}

// 	if input < 0 {
// 		fmt.Println("Negative")
// 	} else if input > 0 {
// 		fmt.Println("Positive")
// 	} else {
// 		fmt.Println("Zero")
// 	}

// 	if input%3 == 0 {
// 		fmt.Println("Divisible by 3")
// 	} else {
// 		fmt.Println("Not divisible by 3")
// 	}

// 	if input%5 == 0 {
// 		fmt.Println("Divisible by 5")
// 	} else {
// 		fmt.Println("Not divisible by 5")
// 	}
// }

// func miniCalculator(num1 float32, num2 float32, operation int) float32 {
// 	var result float32
// 	switch operation {
// 	case 1:
// 		result = num1 + num2
// 	case 2:
// 		result = num1 - num2
// 	case 3:
// 		result = num1 * num2
// 	case 4:
// 		result = num1 / num2
// 	}
// 	return result
// }

// func arrDetails(arr []int) (int, float32, int, int) {
// 	var sum int
// 	var average float32
// 	var largest int
// 	var smallest int
// 	largest = arr[0]
// 	smallest = arr[0]
// 	for i := 0; i < len(arr); i++ {
// 		if arr[i] > largest {
// 			largest = arr[i]
// 		}
// 		if arr[i] < smallest {
// 			smallest = arr[i]
// 		}
// 		sum += arr[i]
// 	}
// 	average = float32(sum / len(arr))
// 	return sum, average, largest, smallest
// }

// func contains(nums []int, num int) bool {
// 	doesExists := false
// 	for _, v := range nums {
// 		if v == num {
// 			doesExists = true
// 			break
// 		}
// 	}
// 	return doesExists
// }

// func remove(nums []int, num int) []int {
// 	newArr := make([]int, 0, len(nums))
// 	for _, v := range nums {
// 		if v != num {
// 			newArr = append(newArr, v)
// 		}
// 	}
// 	return newArr
// }

// func insert(nums []int, value int, index int) []int {
// 	if len(nums) == index {
// 		nums = append(nums, value)
// 	} else if len(nums) < index {
// 		for i := len(nums); i <= index; i++ {
// 			if i == index {
// 				nums = append(nums, value)
// 			} else {
// 				nums = append(nums, 0)
// 			}
// 		}
// 	} else {
// 		nums[index] = value
// 	}

// 	return nums
// }

// func wordCounter(sentence string) map[string]int {
// 	wordMap := make(map[string]int)
// 	var part string
// 	for i := 0; i < len(sentence); i++ {
// 		if string(sentence[i]) == " " {
// 			wordMap[part] = wordMap[part] + 1
// 			part = ""
// 		} else {
// 			part += string(sentence[i])
// 		}
// 	}
// 	return wordMap
// }

// func gradesDetails(grades map[string]int) (string, int, []string) {
// 	var topScorer string
// 	var sum int
// 	passedStudents := make([]string, 1, 1)

// 	for k, v := range grades {
// 		if topScorer == "" {
// 			topScorer = k
// 		} else if v > grades[topScorer] {
// 			topScorer = k
// 		}
// 		if v > 75 {
// 			passedStudents = append(passedStudents, k)
// 		}
// 		sum += v
// 	}
// 	averageScore := int(sum / len(grades))
// 	return topScorer, averageScore, passedStudents
// }

// func makeCount() func() int {
// 	var count int = 0

// 	return func() int {
// 		count += 1
// 		return count
// 	}
// }

// type BankAccount struct {
// 	Owner   string
// 	Balance float64
// }

// func newBankAccount(owner string, balance float64) *BankAccount {
// 	newAcc := BankAccount{
// 		Owner:   owner,
// 		Balance: balance,
// 	}
// 	return &newAcc
// }

// func (b *BankAccount) Deposit(money float64) {
// 	b.Balance = b.Balance + money
// }

// func (b *BankAccount) Withdraw(money float64) {
// 	if b.Balance > money {
// 		b.Balance = b.Balance - money
// 	}
// }

// func (b BankAccount) Display() (string, float64) {
// 	return b.Owner, b.Balance
// }

type Contact struct {
	Name  string
	Phone string
}

func newContact(name string, phone string) *Contact {
	contact := Contact{
		Name:  name,
		Phone: phone,
	}
	return &contact
}

func filterContact(contacts []Contact, phone string, name string) []Contact {
	var newArr []Contact
	for _, v := range contacts {
		if v.Name != name && v.Phone != phone {
			newArr = append(newArr, v)
		}
	}
	return newArr
}

func main() {
	var contacts []Contact
	number := make(map[string]string)
	fmt.Println("1. Add Contact\n2. List Contacts\n3. Search Contact\n4. Delete Contact\n5. Exit")
	for {
		var input int
		fmt.Println("\nWhat do you want to perform?")
		fmt.Scanf("%d", &input)

		switch input {
		case 1:
			var name string
			var phone string
			reader := bufio.NewReader(os.Stdin)
			fmt.Println("\nEnter Name:")
			input, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error: ", err)
				break
			}
			name = strings.TrimSpace(input)
			if len(name) < 3 {
				fmt.Println("Name cant be less than 3 characters")
				break
			}
			fmt.Println("Enter Phone Number:")
			fmt.Scanf("%s", &phone)

			if len(phone) < 10 {
				fmt.Println("Phone Number cant be less than 10 characters")
				break
			}

			if number[phone] == "" {
				contact := newContact(name, phone)
				contacts = append(contacts, *contact)
				number[phone] = name
				fmt.Println("Successfully Added")
			} else {
				fmt.Println("Contact Already Exists")
				fmt.Println("\nName:", number[phone], " Contact:", phone)
			}

		case 2:
			if len(contacts) > 0 {
				for _, v := range contacts {
					fmt.Println("\nName:", v.Name, " Contact:", v.Phone)
				}
			} else {
				fmt.Println("NO Contacts Found")
			}
		case 3:
			var search string
			reader := bufio.NewReader(os.Stdin)
			fmt.Println("Enter the name of person")
			input, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error", err)
				break
			}
			search = strings.ToLower(strings.TrimSpace(input))
			if len(search) < 1 {
				fmt.Println("Search cant be empty")
				break
			}
			var searchMatch []Contact

			for _, v := range contacts {
				name := strings.ToLower(v.Name)
				if name[0] == search[0] {
					doesMatch := true
					for i := 1; i < len(search); i++ {
						if name[i] != search[i] {
							doesMatch = false
							break
						}
					}
					if doesMatch {
						searchMatch = append(searchMatch, v)
					}
				}
			}
			if len(searchMatch) > 0 {
				fmt.Println("\nMatching List: ")
				for _, v := range searchMatch {
					fmt.Println("Name:", v.Name, " Contact:", v.Phone)
				}
			} else {
				fmt.Println("NO Such contacts Found")
			}

		case 4:
			var phone string
			fmt.Println("Enter Phone Number:")
			fmt.Scanf("%s", &phone)
			if len(phone) < 10 {
				fmt.Println("Phone Number cant be less than 10 characters")
				break
			}
			if number[phone] == "" {
				fmt.Println("No Such Contact Exists!")
			} else {
				contacts = filterContact(contacts, phone, number[phone])
				delete(number, phone)
				fmt.Println("Contact deleted")
			}
		case 5:
			fmt.Println("Closing the Program")
			os.Exit(0)
		default:
			fmt.Println("Invalid Input!")
		}

	}
}
