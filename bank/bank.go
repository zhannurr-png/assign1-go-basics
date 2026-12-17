package bank

import "fmt"

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []string
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("Deposit amount must be greater than 0")
	}
	a.Balance += amount
	transaction := fmt.Sprintf("Deposit: +%.2f", amount)
	a.Transactions = append(a.Transactions, transaction)
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("Withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("Insufficient funds")
	}
	a.Balance -= amount
	transaction := fmt.Sprintf("Withdraw: -%.2f", amount)
	a.Transactions = append(a.Transactions, transaction)
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
