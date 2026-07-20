package main

import (
	"errors"
	"fmt"
)

type Account struct {
	AccountNumber string
	Balance       float64
	OwnerName     string
}

func (a *Account) Deposit(amount float64) error {
	if amount < 0 {
		return errors.New("Deposit amount must be positive")
	}

	a.Balance += amount
	fmt.Println("Deposited: ", amount, " New Balance: ", a.Balance)
	return nil
}

func (a *Account) Withdraw(amount float64) error {
	if amount < 0 {
		return errors.New("Withdrawal amount must be positive")
	}

	if amount > a.Balance {
		return errors.New("Insufficient funds")
	}

	a.Balance -= amount
	fmt.Println("Withdrew:", amount, "New Balance:", a.Balance)
	return nil
}

func (a *Account) GetBalance() float64 {
	return a.Balance
}

func (a *Account) String() string {
	return fmt.Sprintf("Account: %s, Owner: %s, Balance: %.2f", a.AccountNumber, a.OwnerName, a.Balance)
}

type SavingsAccount struct {
	Account
	InterestRate float64
}

func (s *SavingsAccount) AddInterest() {
	interest := s.Balance * s.InterestRate
	err := s.Deposit(interest)
	if err != nil {
		fmt.Println("Error adding interest:", err.Error())
	}
}

type OverdraftAccount struct {
	Account
	OverdraftLimit float64
}

func (o *OverdraftAccount) Withdraw(amount float64) error {
	if amount < 0 {
		return errors.New("Withdrawal amount must be positive")
	}

	if amount > o.Balance+o.OverdraftLimit {
		return errors.New("Insufficient funds, overdraft limit exceeded")
	}

	o.Balance -= amount
	fmt.Println("Withdrew:", amount, "New Balance:", o.Balance)
	return nil
}

func main() {

	savAcc := SavingsAccount{
		Account: Account{
			AccountNumber: "SA123",
			Balance:       1000.0,
			OwnerName:     "Alice",
		},
		InterestRate: 0.05,
	}

	savAcc.Deposit(500)
	savAcc.Withdraw(200)
	savAcc.AddInterest()
	savAccErr := savAcc.Withdraw(2000) // This should trigger an error for insufficient funds
	if savAccErr != nil {
		fmt.Println("Error:", savAccErr.Error())
	}
	fmt.Println(savAcc.String())

	overAcc := OverdraftAccount{
		Account: Account{
			AccountNumber: "OA456",
			Balance:       500.0,
			OwnerName:     "Bob",
		},
		OverdraftLimit: 300.0,
	}

	err := overAcc.Withdraw(700)
	if err != nil {
		fmt.Println("Error:", err.Error())
	}
	fmt.Println(overAcc.String())
}
