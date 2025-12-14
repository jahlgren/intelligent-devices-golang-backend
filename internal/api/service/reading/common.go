package reading

import (
	"context"
	"goapi/internal/api/repository/models"
)

type ReadingService interface {
	Create(data *models.Reading, ctx context.Context) error
	ReadAllByDeviceId(deviceId string, ctx context.Context) ([]*models.Reading, error)
	Delete(data *models.Reading, ctx context.Context) (int64, error)
	Validate(data *models.Reading) error
}

type ReadingError struct {
	Message string
}

func (de ReadingError) Error() string {
	return de.Message
}
