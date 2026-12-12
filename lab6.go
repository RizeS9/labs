package main

import (
	"errors"
	"fmt"
)
var (
	ErrInvalidAmount          = errors.New("сумма должна быть больше нуля")
	ErrInsufficientFunds      = errors.New("недостаточно золота")
	ErrInvalidInitialBalance  = errors.New("начальный баланс не может быть отрицательным")
	ErrEmptyPlayerName        = errors.New("имя игрока не может быть пустым")
	ErrLoggerRequired         = errors.New("необходимо передать журнал транзакций")
	ErrTooManyInitialBalances = errors.New("можно указать только один начальный баланс")
)

const (
	TransactionDeposit    = "Пополнение"
	TransactionWithdrawal = "Списание"
)

type TransactionLogger interface {
	LogTransaction(playerName, operation string, amount int)
}
type ConsoleTransactionLogger struct{}

func (l *ConsoleTransactionLogger) LogTransaction(playerName, operation string, amount int) {
	fmt.Printf("Игрок %s: %s %d золота\n",
		playerName, operation, amount)
}

type GameWallet struct {
	playerName string
	balance    int
	logger     TransactionLogger
}

func NewGameWallet(playerName string, logger TransactionLogger, initialBalance ...int) (*GameWallet, error) {

	if playerName == "" {
		return nil, ErrEmptyPlayerName
	}

	if logger == nil {
		return nil, ErrLoggerRequired
	}

	if len(initialBalance) > 1 {
		return nil, ErrTooManyInitialBalances
	}

	balance := 0

	if len(initialBalance) == 1 {
		balance = initialBalance[0]
	}

	if balance < 0 {
		return nil, ErrInvalidInitialBalance
	}

	return &GameWallet{
		playerName: playerName,
		balance:    balance,
		logger:     logger,
	}, nil
}

func (w *GameWallet) AddCoins(amount int) error {

	if amount <= 0 {
		return ErrInvalidAmount
	}

	w.balance += amount

	w.logger.LogTransaction(
		w.playerName,
		TransactionDeposit,
		amount,
	)

	return nil
}
func (w *GameWallet) SpendCoins(amount int) error {

	if amount <= 0 {
		return ErrInvalidAmount
	}

	if amount > w.balance {
		return ErrInsufficientFunds
	}

	w.balance -= amount

	w.logger.LogTransaction(
		w.playerName,
		TransactionWithdrawal,
		amount,
	)

	return nil
}
func (w *GameWallet) GetBalance() int {
	return w.balance
}
func main() {
	logger := &ConsoleTransactionLogger{}

	wallet, err := NewGameWallet("Лучник", logger, 100)

	if err != nil {
		fmt.Println("Текст ошибки:", err)
		return
	}
	fmt.Println("Начальный баланс:", wallet.GetBalance())

	wallet.AddCoins(50)
	wallet.SpendCoins(30)

	fmt.Println("Итоговый баланс:", wallet.GetBalance())
}
