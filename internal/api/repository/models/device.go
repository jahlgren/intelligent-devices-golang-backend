package models

import "context"

type Device struct {
	ID    		string  `json:"id"`
	Description string  `json:"description"`
	CreatedAt   string  `json:"created_at"`
}

type DeviceRepository interface {
	Create(device *Device, ctx context.Context) error
	ReadOne(id string, ctx context.Context) (*Device, error)
	ReadMany(page int, rowsPerPage int, ctx context.Context) ([]*Device, error)
	Update(device *Device, ctx context.Context) (int64, error)
	Delete(device *Device, ctx context.Context) (int64, error)
}
