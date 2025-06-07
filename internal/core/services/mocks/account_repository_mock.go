package mocks

import (
	"financial-control/internal/core/domain"
	"github.com/stretchr/testify/mock"
)

type AccountRepositoryMock struct {
	mock.Mock
}

func (m *AccountRepositoryMock) Save(account domain.Account) error {
	args := m.Called(account)
	return args.Error(0)
}

func (m *AccountRepositoryMock) FindByID(id string) (domain.Account, error) {
	args := m.Called(id)
	// Need to handle the case where the first argument might not be a domain.Account
	// if an error is returned and no account is expected.
	if args.Get(0) == nil {
		return domain.Account{}, args.Error(1)
	}
	return args.Get(0).(domain.Account), args.Error(1)
}

func (m *AccountRepositoryMock) Update(account domain.Account) error {
	args := m.Called(account)
	return args.Error(0)
}

func (m *AccountRepositoryMock) FindAll() ([]domain.Account, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Account), args.Error(1)
}
