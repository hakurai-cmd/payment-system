package main

import (
	"errors"
	"fmt"
	"sync"
)

type User struct {
	ID      string
	Name    string
	Balance float64
	mu      sync.Mutex
}

func (u *User) Deposit(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.Balance += amount
	return nil
}

func (u *User) Withdraw(amount float64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.Balance >= amount {
		u.Balance -= amount
		return nil
	}

	return errors.New("insufficient funds")
}

type Transaction struct {
	FromID string
	ToID   string
	Amount float64
}

type PaymentSystem struct {
	Users            map[string]*User
	TransactionQueue []Transaction
}

func (ps *PaymentSystem) AddUser(user *User) {
	ps.Users[user.ID] = user
}

func (ps *PaymentSystem) AddTransaction(t Transaction) {
	ps.TransactionQueue = append(ps.TransactionQueue, t)
}

func (ps *PaymentSystem) ProcessingTransactions(t Transaction) error {
	// Находим отправителя
	fromUser, ok := ps.Users[t.FromID]
	if !ok {
		return errors.New("sender not found")
	}

	// Находим получателя
	toUser, ok := ps.Users[t.ToID]
	if !ok {
		return errors.New("receiver not found")
	}

	// Снимаем деньги у отправителя
	err := fromUser.Withdraw(t.Amount)
	if err != nil {
		return err
	}

	// Зачисляем деньги получателю
	err = toUser.Deposit(t.Amount)
	if err != nil {
		return err
	}

	return nil
}

// Воркер берёт транзакции из канала, пока канал не закроют
func (ps *PaymentSystem) Worker(ch <-chan Transaction, wg *sync.WaitGroup) {
	defer wg.Done()

	for transaction := range ch {
		err := ps.ProcessingTransactions(transaction)
		if err != nil {
			fmt.Println("Transaction error:", err)
		}
	}
}

func main() {
	// Инициализируем систему
	ps := &PaymentSystem{
		Users: make(map[string]*User),
	}

	// Создаём пользователей
	user1 := &User{ID: "1", Name: "Tima", Balance: 1000}
	user2 := &User{ID: "2", Name: "Alex", Balance: 500}

	// Добавляем пользователей в систему
	ps.AddUser(user1)
	ps.AddUser(user2)

	// Создаём транзакции
	ps.AddTransaction(Transaction{FromID: "1", ToID: "2", Amount: 200})
	ps.AddTransaction(Transaction{FromID: "2", ToID: "1", Amount: 50})

	// Канал под все транзакции
	ch := make(chan Transaction, len(ps.TransactionQueue))

	var wg sync.WaitGroup

	// Запускаем 3 воркера
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go ps.Worker(ch, &wg)
	}

	// Отправляем транзакции в канал
	for _, transaction := range ps.TransactionQueue {
		ch <- transaction
	}

	// Закрываем канал, чтобы воркеры вышли из цикла
	close(ch)

	// Ждём всех воркеров
	wg.Wait()

	fmt.Println("User 1 balance:", user1.Balance)
	fmt.Println("User 2 balance:", user2.Balance)
}
