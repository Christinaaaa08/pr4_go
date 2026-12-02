package repository

import (
	"errors"
	"sort"
	"sync"

	"device-registry/internal/domain"
)

var ErrAlreadyExists = errors.New("device already exists")

type DeviceRepository interface {
	GetAll() []domain.Device
	GetByID(id string) (domain.Device, bool)
	Create(device domain.Device) error
}

type InMemoryDeviceRepository struct {
	mu      sync.RWMutex
	devices map[string]domain.Device
}

func NewInMemoryDeviceRepository() *InMemoryDeviceRepository {
	return &InMemoryDeviceRepository{devices: make(map[string]domain.Device)}
}

func (r *InMemoryDeviceRepository) GetAll() []domain.Device {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]domain.Device, 0, len(r.devices))
	for _, d := range r.devices {
		list = append(list, d)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

func (r *InMemoryDeviceRepository) GetByID(id string) (domain.Device, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	d, ok := r.devices[id]
	return d, ok
}

func (r *InMemoryDeviceRepository) Create(device domain.Device) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.devices[device.ID]; exists {
		return ErrAlreadyExists
	}
	r.devices[device.ID] = device
	return nil
}
