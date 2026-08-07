package main

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	balance float64
}

func (b *BankAccount) Deposit(amount float64) {
	if amount > 0 {
		b.balance += amount
	}
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount > b.balance {
		return errors.New("insufficient funds")
	}
	b.balance -= amount
	return nil
}

func (b *BankAccount) Balance() float64 {
	return b.balance
}

type SavingsAccount struct {
	BankAccount
	InterestRate float64
}

func (s *SavingsAccount) ApplyInterest() {
	interest := s.Balance() * (s.InterestRate / 100)
	s.Deposit(interest)
}

func main() {
	savings := SavingsAccount{InterestRate: 5.0}

	savings.Deposit(100.0)
	fmt.Printf("Balance: $%.2f\n", savings.Balance())

	_ = savings.Withdraw(30.0)
	fmt.Printf("Balance after withdrawal: $%.2f\n", savings.Balance())

	savings.ApplyInterest()
	fmt.Printf("Balance after interest: $%.2f\n", savings.Balance())
}
