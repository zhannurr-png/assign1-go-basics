package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func RunMenu(scanner *bufio.Scanner) {
	account := BankAccount{
		AccountNumber: "KZ3456",
		HolderName:    "Zhannur",
		Balance:       100000,
	}

	for {
		fmt.Println("\n=== Bank Account Menu ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("5. Back")
		fmt.Print("Choose an option: ")
		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1":
			fmt.Println("Enter deposit amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error, please enter a valid number")
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful")
			}
		case "2":
			fmt.Println("Enter withdraw amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error, please enter a valid number")
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdraw successful")
			}
		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())
		case "4":
			fmt.Println("\n=== Transaction History ===")
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions found")
				continue
			}
			for i, transaction := range account.Transactions {
				fmt.Printf("%d. %s\n", i+1, transaction)
			}
		case "5":
			fmt.Println("Returning to main menu...")
			return
		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}
