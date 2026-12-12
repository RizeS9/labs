package main

import (
	"errors"
	"testing"
)
type TransactionRecord struct {
	PlayerName string
	Operation  string
	Amount     int
}

// Мок журнала транзакций
type MockTransactionLogger struct {
	Calls []TransactionRecord
}
func (m *MockTransactionLogger) LogTransaction(playerName, operation string, amount int) {

	m.Calls = append(m.Calls, TransactionRecord{
		PlayerName: playerName,
		Operation:  operation,
		Amount:     amount,
	})
}

func newTestWallet(t *testing.T, balance ...int) (*GameWallet, *MockTransactionLogger) {

	t.Helper()

	mockLogger := &MockTransactionLogger{}

	wallet, err := NewGameWallet("Archer", mockLogger, balance...)

	if err != nil {
		t.Fatalf("Ошибка, не удалось создать кошелёк: %v", err)
	}

	return wallet, mockLogger
}

// Тестирование конструктора
func TestNewGameWallet(t *testing.T) {

	t.Run("Баланс по умолчанию", func(t *testing.T) {

		wallet, _ := newTestWallet(t)

		if wallet.GetBalance() != 0 {
			t.Errorf("Ожидался баланс 0, получен %d", wallet.GetBalance())
		}
	})

	t.Run("Создание с начальным балансом", func(t *testing.T) {

		wallet, _ := newTestWallet(t, 100)

		if wallet.GetBalance() != 100 {
			t.Errorf("Ожидался баланс 100, получен %d", wallet.GetBalance())
		}
	})
	t.Run("Отрицательный начальный баланс", func(t *testing.T) {

		mock := &MockTransactionLogger{}

		_, err := NewGameWallet("Archer", mock, -100)

		if !errors.Is(err, ErrInvalidInitialBalance) {
			t.Errorf("Ожидалась ошибка отрицательного баланса, получено: %v", err)
		}
	})

	t.Run("Пустое имя игрока", func(t *testing.T) {

		mock := &MockTransactionLogger{}

		_, err := NewGameWallet("", mock)

		if !errors.Is(err, ErrEmptyPlayerName) {
			t.Errorf("Ожидалась ошибка пустого имени, получено: %v", err)
		}
	})

	t.Run("Отсутствие журнала", func(t *testing.T) {

		_, err := NewGameWallet("Archer", nil)
		if !errors.Is(err, ErrLoggerRequired) {
			t.Errorf("Ожидалась ошибка отсутствия журнала, получено: %v", err)
		}
	})

	t.Run("Несколько начальных балансов", func(t *testing.T) {

		mock := &MockTransactionLogger{}

		_, err := NewGameWallet("Archer", mock, 100, 200)

		if !errors.Is(err, ErrTooManyInitialBalances) {
			t.Errorf("Ожидалась ошибка количества аргументов, получено: %v", err)
		}
	})
}

// Успешное пополнение баланса
func TestAddCoins(t *testing.T) {

	wallet, mock := newTestWallet(t, 100)

	err := wallet.AddCoins(50)

	if err != nil {
		t.Fatalf("Не ожидалась ошибка при пополнении: %v", err)
	}

	if wallet.GetBalance() != 150 {
		t.Errorf("Ожидался баланс 150, получен %d", wallet.GetBalance())
	}
	if len(mock.Calls) != 1 {
		t.Fatalf("Ожидалась 1 транзакция, получено %d", len(mock.Calls))
	}
	call := mock.Calls[0]

	if call.PlayerName != "Archer" ||
		call.Operation != TransactionDeposit ||
		call.Amount != 50 {
		t.Errorf("Некорректная запись транзакции: %+v", call)
	}
}

// Попытка пополнить баланс некорректной суммой
func TestAddCoinsInvalidAmount(t *testing.T) {

	testCases := []struct {
		name   string
		amount int
	}{
		{"Нулевая сумма", 0},
		{"Отрицательная сумма", -10},
	}
	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			wallet, mock := newTestWallet(t, 100)

			err := wallet.AddCoins(testCase.amount)

			if !errors.Is(err, ErrInvalidAmount) {
				t.Errorf("Ожидалась ошибка некорректной суммы, получено: %v", err)
			}

			if wallet.GetBalance() != 100 {
				t.Errorf("Баланс изменился: ожидалось 100, получено %d",
					wallet.GetBalance())
			}
			if len(mock.Calls) != 0 {
				t.Errorf("Некорректная операция не должна записываться в журнал")
			}
		})
	}
}

// Успешное списание средств
func TestSpendCoins(t *testing.T) {

	wallet, mock := newTestWallet(t, 100)

	err := wallet.SpendCoins(40)

	if err != nil {
		t.Fatalf("Не ожидалась ошибка при списании: %v", err)
	}
	if wallet.GetBalance() != 60 {
		t.Errorf("Ожидался баланс 60, получен %d", wallet.GetBalance())
	}

	if len(mock.Calls) != 1 {
		t.Fatalf("Ожидалась 1 транзакция, получено %d", len(mock.Calls))
	}

	call := mock.Calls[0]

	if call.PlayerName != "Archer" ||
		call.Operation != TransactionWithdrawal ||
		call.Amount != 40 {

		t.Errorf("Некорректная запись транзакции: %+v", call)
	}
}

// Попытка списать больше средств, чем есть на балансе
func TestSpendCoinsInsufficientFunds(t *testing.T) {

	wallet, mock := newTestWallet(t, 100)

	err := wallet.SpendCoins(150)

	if !errors.Is(err, ErrInsufficientFunds) {
		t.Errorf("Ожидалась ошибка недостатка средств, получено: %v", err)
	}

	if wallet.GetBalance() != 100 {
		t.Errorf("Баланс не должен измениться, получено %d", wallet.GetBalance())
	}
	if len(mock.Calls) != 0 {
		t.Errorf("Неуспешная операция не должна записываться в журнал")
	}
}

// Попытка списать некорректную сумму
func TestSpendCoinsInvalidAmount(t *testing.T) {

	testCases := []struct {
		name   string
		amount int
	}{
		{"Нулевая сумма", 0},
		{"Отрицательная сумма", -10},
	}
	for _, testCase := range testCases {

		t.Run(testCase.name, func(t *testing.T) {

			wallet, mock := newTestWallet(t, 100)

			err := wallet.SpendCoins(testCase.amount)

			if !errors.Is(err, ErrInvalidAmount) {
				t.Errorf("Ожидалась ошибка некорректной суммы, получено: %v", err)
			}

			if wallet.GetBalance() != 100 {
				t.Errorf("Баланс изменился: ожидалось 100, получено %d",
					wallet.GetBalance())
			}

			if len(mock.Calls) != 0 {
				t.Errorf("Некорректная операция не должна записываться в журнал")
			}
		})
	}
}

// Проверка баланса после нескольких операций
func TestBalanceAfterMultipleOperations(t *testing.T) {

	wallet, mock := newTestWallet(t, 100)

	err := wallet.AddCoins(50)

	if err != nil {
		t.Fatal(err)
	}
	err = wallet.SpendCoins(20)

	if err != nil {
		t.Fatal(err)
	}
	err = wallet.AddCoins(10)

	if err != nil {
		t.Fatal(err)
	}
	if wallet.GetBalance() != 140 {
		t.Errorf("Ожидался баланс 140, получен %d", wallet.GetBalance())
	}

	if len(mock.Calls) != 3 {
		t.Errorf("Ожидалось 3 транзакции, получено %d", len(mock.Calls))
	}
}
