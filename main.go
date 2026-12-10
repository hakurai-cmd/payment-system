package main

import (
	"errors"
	"fmt"
)

type User struct {
	ID      string
	Name    string
	Balance float64
}

func (u *User) Deposit(amount float64) error {
	u.Balance += amount
	return nil
}

func (u *User) Withdraw(amount float64) error {
	if u.Balance >= amount {
		u.Balance -= amount
		return nil
	}

	return errors.New("insufficient funds")
}

func main() {
	user := &User{ID: "1", Name: "Tima", Balance: 1000}

	user.Deposit(200)
	fmt.Println("Balance after deposit:", user.Balance)

	err := user.Withdraw(300)
	if err != nil {
		fmt.Println("Withdraw error:", err)
	}
	fmt.Println("Balance after withdraw:", user.Balance)

	err = user.Withdraw(5000)
	if err != nil {
		fmt.Println("Withdraw error:", err)
	}
	fmt.Println("Balance:", user.Balance)
}
