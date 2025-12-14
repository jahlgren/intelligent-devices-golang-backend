package models

import "context"

type Reading struct {
	ID    		int     `json:"id"`
	DeviceID	string  `json:"device_id"`
	Type		string  `json:"type"`
	Value		int     `json:"value"`
	CreatedAt   string  `json:"created_at"`
}

type ReadingRepository interface {
	Create(data *Reading, ctx context.Context) error
	ReadAllByDeviceId(deviceId string, ctx context.Context) ([]*Reading, error)
	Delete(data *Reading, ctx context.Context) (int64, error)
}
