package storage

import (
	"errors"
	"sync"

	"russ-bassett-orders-api/models"
)

type Store struct {
	mu     sync.RWMutex
	orders map[int]models.Order
	nextID int
}

func NewStore() *Store {
	return &Store{
		orders: make(map[int]models.Order),
		nextID: 1,
	}
}

func (s *Store) Create(order models.Order) models.Order {
	s.mu.Lock()
	defer s.mu.Unlock()

	order.ID = s.nextID
	s.nextID++

	s.orders[order.ID] = order
	return order
}

func (s *Store) GetAll() []models.Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]models.Order, 0, len(s.orders))
	for _, o := range s.orders {
		list = append(list, o)
	}
	return list
}

func (s *Store) Get(id int) (models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	order, ok := s.orders[id]
	if !ok {
		return models.Order{}, errors.New("order not found")
	}
	return order, nil
}

func (s *Store) Update(id int, updated models.Order) (models.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.orders[id]
	if !ok {
		return models.Order{}, errors.New("order not found")
	}

	updated.ID = id
	s.orders[id] = updated
	return updated, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.orders[id]; !ok {
		return errors.New("order not found")
	}

	delete(s.orders, id)
	return nil
}
