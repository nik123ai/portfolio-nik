package storage

import (
	"errors"
	"sync"
	"time"

	"bank-system/models"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrAccountNotFound = errors.New("account not found")
	ErrInsufficient    = errors.New("insufficient funds")
	ErrInvalidAmount   = errors.New("amount must be positive")
	ErrSameAccount     = errors.New("cannot transfer to same account")
)

type Storage struct {
	mu           sync.RWMutex
	Users        map[int]models.User
	Accounts     map[int]models.Account
	Transactions []models.Transaction

	nextUserID    int
	nextAccountID int
	nextTxID      int
}

func NewStorage() *Storage {
	return &Storage{
		Users:    make(map[int]models.User),
		Accounts: make(map[int]models.Account),
	}
}

func (s *Storage) CreateUser(name string) models.User {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextUserID++

	user := models.User{
		ID:   s.nextUserID,
		Name: name,
	}

	s.Users[user.ID] = user

	return user
}

func (s *Storage) CreateAccount(userID int) (models.Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.Users[userID]; !ok {
		return models.Account{}, ErrUserNotFound
	}

	s.nextAccountID++

	account := models.Account{
		ID:      s.nextAccountID,
		UserID:  userID,
		Balance: 0,
	}

	s.Accounts[account.ID] = account

	return account, nil
}

func (s *Storage) GetAccount(id int) (models.Account, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	account, ok := s.Accounts[id]

	return account, ok
}

func (s *Storage) Deposit(id int, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	account, ok := s.Accounts[id]
	if !ok {
		return ErrAccountNotFound
	}

	account.Balance += amount
	s.Accounts[id] = account

	s.addTransaction(0, id, amount, "deposit")

	return nil
}

func (s *Storage) Withdraw(id int, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	account, ok := s.Accounts[id]
	if !ok {
		return ErrAccountNotFound
	}

	if account.Balance < amount {
		return ErrInsufficient
	}

	account.Balance -= amount
	s.Accounts[id] = account

	s.addTransaction(id, 0, amount, "withdraw")

	return nil
}

func (s *Storage) Transfer(fromID, toID int, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	if fromID == toID {
		return ErrSameAccount
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	from, ok := s.Accounts[fromID]
	if !ok {
		return ErrAccountNotFound
	}

	to, ok := s.Accounts[toID]
	if !ok {
		return ErrAccountNotFound
	}

	if from.Balance < amount {
		return ErrInsufficient
	}

	from.Balance -= amount
	to.Balance += amount

	s.Accounts[fromID] = from
	s.Accounts[toID] = to

	s.addTransaction(fromID, toID, amount, "transfer")

	return nil
}

func (s *Storage) addTransaction(
	fromID int,
	toID int,
	amount int64,
	txType string,
) {
	s.nextTxID++

	tx := models.Transaction{
		ID:        s.nextTxID,
		FromID:    fromID,
		ToID:      toID,
		Amount:    amount,
		Type:      txType,
		CreatedAt: time.Now(),
	}

	s.Transactions = append(s.Transactions, tx)
}

func (s *Storage) GetTransactions(accountID int) []models.Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.Transaction, 0)

	for _, tx := range s.Transactions {
		if tx.FromID == accountID || tx.ToID == accountID {
			result = append(result, tx)
		}
	}

	return result
}
