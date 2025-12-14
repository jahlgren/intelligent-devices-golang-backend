package device

import (
	"context"
	"goapi/internal/api/repository/models"
)

type DeviceService interface {
	Create(device *models.Device, ctx context.Context) error
	ReadOne(id string, ctx context.Context) (*models.Device, error)
	ReadMany(page int, rowsPerPage int, ctx context.Context) ([]*models.Device, error)
	Update(device *models.Device, ctx context.Context) (int64, error)
	Delete(device *models.Device, ctx context.Context) (int64, error)
	Validate(device *models.Device) error
}

type DeviceError struct {
	Message string
}

func (de DeviceError) Error() string {
	return de.Message
}
