package commands

import (
	"errors"
	"sync"
)

var (
	ErrOutOfOrder       = errors.New("out-of-order command")
	ErrSequenceConflict = errors.New("command sequence conflict")
)

type SequenceStore interface {
	Next(missionID string) (uint64, error)
	Current(missionID string) (uint64, error)
}

type MemorySequenceStore struct {
	mu       sync.Mutex
	sequences map[string]uint64
}

func NewMemorySequenceStore() *MemorySequenceStore {
	return &MemorySequenceStore{sequences: make(map[string]uint64)}
}

func (s *MemorySequenceStore) Next(missionID string) (uint64, error) {
	if missionID == "" {
		return 0, errors.New("mission_id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sequences[missionID]++
	return s.sequences[missionID], nil
}

func (s *MemorySequenceStore) Current(missionID string) (uint64, error) {
	if missionID == "" {
		return 0, errors.New("mission_id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sequences[missionID], nil
}

type OrderValidator struct {
	mu       sync.Mutex
	lastSeen map[string]uint64
}

func NewOrderValidator() *OrderValidator {
	return &OrderValidator{lastSeen: make(map[string]uint64)}
}

func (v *OrderValidator) Accept(command Command) error {
	if command.MissionID == "" || command.Sequence == 0 {
		return ErrOutOfOrder
	}
	v.mu.Lock()
	defer v.mu.Unlock()

	last := v.lastSeen[command.MissionID]
	if command.Sequence <= last {
		if command.Sequence == last {
			return ErrSequenceConflict
		}
		return ErrOutOfOrder
	}
	v.lastSeen[command.MissionID] = command.Sequence
	return nil
}