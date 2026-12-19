package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/zhannurr-png/assign1-go-basics/bank"
	"github.com/zhannurr-png/assign1-go-basics/company"
	"github.com/zhannurr-png/assign1-go-basics/library"
	"github.com/zhannurr-png/assign1-go-basics/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1: Go Basics ===")
		fmt.Println("1. Library")
		fmt.Println("2. Shapes")
		fmt.Println("3. Company")
		fmt.Println("4. Bank")
		fmt.Println("0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			library.RunMenu(scanner)
		case "2":
			runShapesDemo()
		case "3":
			runCompanyDemo()
		case "4":
			bank.RunMenu(scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}

func runShapesDemo() {
	figures := []shapes.Shape{
		shapes.Rectangle{Width: 4, Height: 3},
		shapes.Circle{Radius: 1},
		shapes.Square{Side: 2},
		shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	fmt.Println("\n=== Shapes ===")
	for _, figure := range figures {
		fmt.Printf("%-10T area: %.2f perimeter: %.2f\n", figure, figure.Area(), figure.Perimeter())
	}
}

func runCompanyDemo() {
	myCompany := company.NewCompany()
	employee1 := company.FullTimeEmployee{ID: 1, Name: "Aiym", MonthlySalary: 700000}
	employee2 := company.PartTimeEmployee{ID: 2, Name: "Balnur", HourlyRate: 3000, HoursWorked: 8}
	fmt.Println("\n=== Company ===")
	if err := myCompany.AddEmployee(1, employee1); err != nil {
		fmt.Println("Error: ", err)
	}
	if err := myCompany.AddEmployee(2, employee2); err != nil {
		fmt.Println("Error: ", err)
	}
	myCompany.ListEmployees()
}
